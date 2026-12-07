// Package parttransaction menangani transaksi stok sparepart IN/OUT/ADJUSTMENT
// ala spirit, terintegrasi AXIIS: catat transaksi + update stok otomatis.
package parttransaction

import (
	"context"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func New(db *pgxpool.Pool, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Routes(r fiber.Router) {
	g := r.Group("/part-transactions", middleware.JWTProtected(h.cfg))
	g.Post("/", h.create)           // single atau multi-item
	g.Post("/search", h.search)     // riwayat
	g.Get("/low-stock", h.lowStock) // stok menipis (qty <= min_quantity)
	g.Get("/:id<int>", h.getByID)   // bukti transaksi (dipakai halaman/QR)
}

type TxItem struct {
	PartID      int64   `json:"partId"`
	Type        string  `json:"type"` // IN, OUT, ADJUSTMENT
	Quantity    float64 `json:"quantity"`
	Notes       string  `json:"notes"`
	PhotoURL    string  `json:"photoUrl"`
	Destination string  `json:"destination"` // tujuan pengambilan (OUT, wajib)
	WorkOrderID *int64  `json:"workOrderId"` // link ke Work Order (opsional)
	PickerName  string  `json:"pickerName"`  // nama pengambil (OUT, wajib)
}

type Tx struct {
	ID          int64     `json:"id"`
	PartID      int64     `json:"partId"`
	PartName    string    `json:"partName"`
	UserID      *int64    `json:"userId"`
	Type        string    `json:"type"`
	Quantity    float64   `json:"quantity"`
	Notes       *string   `json:"notes"`
	PhotoURL    *string   `json:"photoUrl"`
	Destination *string   `json:"destination"`
	WorkOrderID *int64    `json:"workOrderId"`
	PickerName  *string   `json:"pickerName"`
	CreatedAt   time.Time `json:"createdAt"`
}

// create: catat satu/banyak transaksi sekaligus, update stok otomatis.
// Untuk OUT: validasi stok cukup. Untuk ADJUSTMENT: set stok ke quantity.
func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Items []TxItem `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil || len(req.Items) == 0 {
		// coba format single
		var single TxItem
		if err2 := c.BodyParser(&single); err2 != nil || single.PartID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "items wajib diisi"})
		}
		req.Items = []TxItem{single}
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	now := time.Now()

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	defer tx.Rollback(ctx)

	created := 0
	ids := []int64{}
	for _, it := range req.Items {
		if it.PartID == 0 || it.Quantity <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "partId dan quantity wajib valid"})
		}
		if it.Type != "IN" && it.Type != "OUT" && it.Type != "ADJUSTMENT" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "type harus IN/OUT/ADJUSTMENT"})
		}
		// OUT wajib: jumlah, tujuan, foto, nama pengambil (tanpa approval)
		if it.Type == "OUT" {
			if strings.TrimSpace(it.Destination) == "" {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "tujuan pengambilan wajib diisi untuk OUT"})
			}
			if strings.TrimSpace(it.PhotoURL) == "" {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "foto wajib diisi untuk OUT"})
			}
			if strings.TrimSpace(it.PickerName) == "" {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nama pengambil wajib diisi untuk OUT"})
			}
		}
		// FOR UPDATE: kunci baris part selama transaksi agar dua request
		// bersamaan tidak bisa membaca stok yang sama (race condition OUT).
		var curQty float64
		err := tx.QueryRow(ctx, `SELECT quantity FROM part WHERE id=$1 FOR UPDATE`, it.PartID).Scan(&curQty)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "part tidak ditemukan"})
		}
		var newQty float64
		switch it.Type {
		case "IN":
			newQty = curQty + it.Quantity
		case "OUT":
			if it.Quantity > curQty {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "stok tidak cukup"})
			}
			newQty = curQty - it.Quantity
		case "ADJUSTMENT":
			newQty = it.Quantity
		}
		if _, err := tx.Exec(ctx, `UPDATE part SET quantity=$1, updated_at=$2 WHERE id=$3`,
			int64(newQty), now, it.PartID); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update stok gagal"})
		}
		if it.WorkOrderID != nil {
			var woExists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM work_order WHERE id=$1 AND company_id=$2)`,
				*it.WorkOrderID, companyID).Scan(&woExists); err != nil || !woExists {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "work order tidak ditemukan"})
			}
		}
		var newTxID int64
		if err := tx.QueryRow(ctx,
			`INSERT INTO part_transaction (part_id, user_id, type, quantity, notes, photo_url, destination, work_order_id, picker_name, company_id, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
			it.PartID, uid, it.Type, it.Quantity, nullStr(it.Notes), nullStr(it.PhotoURL),
			nullStr(it.Destination), it.WorkOrderID, nullStr(it.PickerName), companyID, now).Scan(&newTxID); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "insert transaksi gagal"})
		}
		ids = append(ids, newTxID)
		created++
	}
	if err := tx.Commit(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "commit gagal"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"created": created, "ids": ids})
}

// getByID mengembalikan satu transaksi beserta nama part (untuk halaman bukti).
func (h *Handler) getByID(c *fiber.Ctx) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	var x Tx
	var qty float64
	err := h.db.QueryRow(ctx,
		`SELECT t.id, t.part_id, p.name, t.user_id, t.type, t.quantity, t.notes, t.photo_url,
		        t.destination, t.work_order_id, t.picker_name, t.created_at
		 FROM part_transaction t JOIN part p ON p.id=t.part_id
		 WHERE t.id=$1 AND t.company_id=$2`, c.Params("id"), companyID).Scan(
		&x.ID, &x.PartID, &x.PartName, &x.UserID, &x.Type, &qty, &x.Notes,
		&x.PhotoURL, &x.Destination, &x.WorkOrderID, &x.PickerName, &x.CreatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "transaksi tidak ditemukan"})
	}
	x.Quantity = qty
	return c.JSON(x)
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req struct {
		PartID      *int64 `json:"partId"`
		Type        string `json:"type"`
		Limit       int    `json:"limit"`
		WorkOrderID *int64 `json:"workOrderId"`
	}
	_ = c.BodyParser(&req)
	if req.Limit < 1 || req.Limit > 200 {
		req.Limit = 100
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	// filter opsional by work order (lihat transaksi untuk satu WO)
	q := `SELECT t.id, t.part_id, p.name, t.user_id, t.type, t.quantity, t.notes, t.photo_url, t.destination, t.work_order_id, t.picker_name, t.created_at
		  FROM part_transaction t JOIN part p ON p.id=t.part_id
		  WHERE t.company_id=$1`
	args := []interface{}{companyID}
	if req.PartID != nil {
		q += ` AND t.part_id=$` + itoa(len(args)+1)
		args = append(args, *req.PartID)
	}
	if req.Type != "" {
		q += ` AND t.type=$` + itoa(len(args)+1)
		args = append(args, req.Type)
	}
	if req.WorkOrderID != nil {
		q += ` AND t.work_order_id=$` + itoa(len(args)+1)
		args = append(args, *req.WorkOrderID)
	}
	q += ` ORDER BY t.created_at DESC LIMIT $` + itoa(len(args)+1)
	args = append(args, req.Limit)
	rows, err := h.db.Query(ctx, q, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []Tx{}
	for rows.Next() {
		var x Tx
		var qty float64
		if err := rows.Scan(&x.ID, &x.PartID, &x.PartName, &x.UserID, &x.Type, &qty, &x.Notes, &x.PhotoURL, &x.Destination, &x.WorkOrderID, &x.PickerName, &x.CreatedAt); err != nil {
			continue
		}
		x.Quantity = qty
		list = append(list, x)
	}
	cq := `SELECT COUNT(*) FROM part_transaction t WHERE t.company_id=$1`
	cargs := []interface{}{companyID}
	if req.PartID != nil {
		cq += ` AND t.part_id=$2`
		cargs = append(cargs, *req.PartID)
	}
	if req.Type != "" {
		cq += ` AND t.type=$` + itoa(len(cargs)+1)
		cargs = append(cargs, req.Type)
	}
	if req.WorkOrderID != nil {
		cq += ` AND t.work_order_id=$` + itoa(len(cargs)+1)
		cargs = append(cargs, *req.WorkOrderID)
	}
	var total int64
	_ = h.db.QueryRow(ctx, cq, cargs...).Scan(&total)
	return c.JSON(fiber.Map{"content": list, "totalElements": total})
}

// lowStock: part dengan quantity <= min_quantity (peringatan stok menipis ala spirit).
func (h *Handler) lowStock(c *fiber.Ctx) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	rows, err := h.db.Query(ctx,
		`SELECT id, name, quantity, min_quantity, unit FROM part
		 WHERE company_id=$1 AND quantity <= min_quantity ORDER BY quantity ASC LIMIT 200`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	type L struct {
		ID          int64   `json:"id"`
		Name        string  `json:"name"`
		Quantity    float64 `json:"quantity"`
		MinQuantity float64 `json:"minQuantity"`
		Unit        *string `json:"unit"`
	}
	list := []L{}
	for rows.Next() {
		var x L
		if err := rows.Scan(&x.ID, &x.Name, &x.Quantity, &x.MinQuantity, &x.Unit); err != nil {
			continue
		}
		list = append(list, x)
	}
	return c.JSON(list)
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}
