// Package purchaseorder menangani endpoint di bawah /purchase-orders,
// meniru PurchaseOrderController pada backend Spring Boot asli.
package purchaseorder

import (
	"context"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/enums"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"
	pagefmt "cmms-go/internal/page"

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
	g := r.Group("/purchase-orders", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Patch("/:id/respond", h.respond)
	g.Delete("/:id", h.delete)
}

const poColumns = `id, name, status, category_id, company_id,
	created_by, created_at, updated_at, source, reference`

func scanPO(s interface{ Scan(...interface{}) error }) (models.PurchaseOrder, error) {
	var p models.PurchaseOrder
	var statusInt *int
	err := s.Scan(&p.ID, &p.Name, &statusInt, &p.CategoryID,
		&p.CompanyID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
		&p.Source, &p.Reference)
	if err == nil {
		p.Status = enums.StringOrInt(enums.ApprovalStatusToString, statusInt, "PENDING")
		if p.Source == "" {
			p.Source = "MANUAL"
		}
	}
	return p, err
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

type SearchRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Query    string `json:"query"`
	Status   string `json:"status"`
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req SearchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	} else if req.PageSize > 500 {
		// Jangan diam-diam reset ke 20: clamp di batas atas agar
		// permintaan besar (mis. ekspor / dropdown) tetap terpakai.
		req.PageSize = 500
	}
	offset := (req.Page - 1) * req.PageSize

	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if req.Status != "" {
		where = append(where, "status=$"+strconv.Itoa(len(args)+1))
		args = append(args, enums.IntOrString(enums.ApprovalStatusToInt, req.Status, 2))
	}
	if req.Query != "" {
		where = append(where, "name ILIKE $"+strconv.Itoa(len(args)+1))
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	query := `SELECT ` + poColumns + ` FROM purchase_order` + whereStr +
		` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM purchase_order`+whereStr, args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.PurchaseOrder{}
	for rows.Next() {
		p, err := scanPO(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, p)
	}
	items := make([]interface{}, len(list))
	for i := range list {
		h.attachParts(context.Background(), &list[i])
		items[i] = list[i]
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	p, err := scanPO(h.db.QueryRow(context.Background(),
		`SELECT `+poColumns+` FROM purchase_order WHERE `+strings.Join(where, " AND "), args...))
	if err == nil {
		h.attachParts(context.Background(), &p)
	}
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "purchase order not found"})
	}
	return c.JSON(p)
}

type CreateRequest struct {
	Name       string `json:"name"`
	CategoryID *int64 `json:"categoryId"`
	// Source: MANUAL (dibuat user) atau AUTO (dihasilkan sistem).
	Source string `json:"source"`
	// Reference: acuan dokumen (mis. "PR-AUTO-2026-10").
	Reference string `json:"reference"`
	// Items: daftar sparepart yang diminta.
	Items []struct {
		PartID   *int64 `json:"partId"`
		Quantity int    `json:"quantity"`
		Notes    string `json:"notes"`
	} `json:"items"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()

	var p models.PurchaseOrder
	var statusTmp *int
	pendingInt := enums.ApprovalStatusToInt["PENDING"]
	source := strings.ToUpper(strings.TrimSpace(req.Source))
	if source != "AUTO" {
		source = "MANUAL"
	}
	var reference *string
	if req.Reference != "" {
		reference = &req.Reference
	}
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO purchase_order
		 (name, status, category_id, company_id, created_by, created_at, updated_at, source, reference)
		 VALUES ($1,$2,$3,$4,$5,$6,$6,$7,$8)
		 RETURNING `+poColumns,
		req.Name, pendingInt, req.CategoryID, companyID, uid, now, source, reference).Scan(
		&p.ID, &p.Name, &statusTmp, &p.CategoryID,
		&p.CompanyID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt, &p.Source, &p.Reference)
	if err == nil {
		p.Status = enums.StringOrInt(enums.ApprovalStatusToString, statusTmp, "PENDING")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	// Simpan item (sparepart) yang diminta.
	for _, it := range req.Items {
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		var notes *string
		if it.Notes != "" {
			notes = &it.Notes
		}
		_, _ = h.db.Exec(context.Background(),
			`INSERT INTO purchase_order_part (purchase_order_id, part_id, quantity, notes, created_at)
			 VALUES ($1,$2,$3,$4,NOW())`, p.ID, it.PartID, qty, notes)
	}
	h.attachParts(context.Background(), &p)
	return c.Status(fiber.StatusCreated).JSON(p)
}

// attachParts memuat daftar item PR beserta nama part.
func (h *Handler) attachParts(ctx context.Context, p *models.PurchaseOrder) {
	rows, err := h.db.Query(ctx,
		`SELECT pop.id, pop.purchase_order_id, pop.part_id, pop.quantity, pop.notes, pt.name
		 FROM purchase_order_part pop
		 LEFT JOIN part pt ON pt.id = pop.part_id
		 WHERE pop.purchase_order_id = $1 ORDER BY pop.id ASC`, p.ID)
	if err != nil {
		return
	}
	defer rows.Close()
	p.Parts = []models.PurchaseOrderPart{}
	for rows.Next() {
		var it models.PurchaseOrderPart
		var notes, partName *string
		if err := rows.Scan(&it.ID, &it.PurchaseOrderID, &it.PartID, &it.Quantity, &notes, &partName); err != nil {
			continue
		}
		it.Notes = notes
		it.PartName = partName
		p.Parts = append(p.Parts, it)
	}
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"name": "name", "categoryId": "category_id",
	}
	setParts, args := []string{}, []interface{}{}
	for k, v := range req {
		if col, ok := allowed[k]; ok {
			setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
			args = append(args, v)
		}
	}
	if len(setParts) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	setParts = append(setParts, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now())

	where := []string{"id=$" + strconv.Itoa(len(args)+1)}
	args = append(args, c.Params("id"))
	cWhere := []string{}
	h.companyScope(c, &cWhere, &args)
	where = append(where, cWhere...)

	var p models.PurchaseOrder
	var statusTmp *int
	err := h.db.QueryRow(context.Background(),
		`UPDATE purchase_order SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+poColumns, args...).Scan(
		&p.ID, &p.Name, &statusTmp, &p.CategoryID,
		&p.CompanyID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "purchase order not found"})
	}
	p.Status = enums.StringOrInt(enums.ApprovalStatusToString, statusTmp, p.Status)
	return c.JSON(p)
}

// respond meniru PATCH /purchase-orders/{id}/respond?approved=true|false.
// Menyetujui PO (status -> APPROVED) atau menolaknya (-> REJECTED).
func (h *Handler) respond(c *fiber.Ctx) error {
	approved, err := strconv.ParseBool(c.Query("approved", "false"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "approved query param is required"})
	}
	statusStr := "REJECTED"
	if approved {
		statusStr = "APPROVED"
	}
	status := enums.IntOrString(enums.ApprovalStatusToInt, statusStr, 1)

	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)

	var p models.PurchaseOrder
	var statusTmp2 *int
	pendingInt := enums.ApprovalStatusToInt["PENDING"]
	err = h.db.QueryRow(context.Background(),
		`UPDATE purchase_order SET status=$`+strconv.Itoa(len(args)+1)+`, updated_at=$`+strconv.Itoa(len(args)+2)+
			` WHERE `+strings.Join(where, " AND ")+` AND status=$`+strconv.Itoa(len(args)+3)+` RETURNING `+poColumns,
		append(args, status, time.Now(), pendingInt)...).Scan(
		&p.ID, &p.Name, &statusTmp2, &p.CategoryID,
		&p.CompanyID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "purchase order not found or not pending"})
	}
	p.Status = enums.StringOrInt(enums.ApprovalStatusToString, statusTmp2, "PENDING")
	return c.JSON(p)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM purchase_order WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "purchase order not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
