// Package workorderhistory menangani endpoint di bawah /work-order-histories.
//
// Modul ini read-only: histori ditulis otomatis oleh modul work-order,
// public request, issue, dan scheduler.
//
// Catatan: histori status Work Order disimpan pada tabel `wo_status_history`
// (dengan kolom from_status/to_status/note/changed_by), yang konsisten dengan
// tabel `work_order_history` (nama/aksi). Keduanya dibaca di sini supaya
// riwayat Work Order selalu terisi.
package workorderhistory

import (
	"context"
	"sort"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/enums"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"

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
	g := r.Group("/work-order-histories", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
}

const columns = `id, COALESCE(name,'') AS action, work_order_id, user_id, created_at`

func scanHistory(s interface{ Scan(...interface{}) error }) (models.WorkOrderHistory, error) {
	var wh models.WorkOrderHistory
	err := s.Scan(&wh.ID, &wh.Action, &wh.WorkOrderID, &wh.UserID, &wh.CreatedAt)
	return wh, err
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	wh, err := scanHistory(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM work_order_history WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "history not found"})
	}
	return c.JSON(wh)
}

// byWorkOrder: seluruh riwayat perubahan status sebuah Work Order.
// Sumber: wo_status_history (status transitions) digabung dengan
// work_order_history (catatan aksi manual).
func (h *Handler) byWorkOrder(c *fiber.Ctx) error {
	ctx := context.Background()
	woID := c.Params("id")

	// 1. Transisi status (wo_status_history).
	rows, err := h.db.Query(ctx,
		`SELECT id, from_status, to_status, changed_by, note, created_at
		 FROM wo_status_history WHERE work_order_id=$1 ORDER BY created_at ASC`, woID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	type statusEntry struct {
		ID         int64   `json:"id"`
		FromStatus *int    `json:"fromStatus"`
		ToStatus   int     `json:"toStatus"`
		ChangedBy  *int64  `json:"changedBy"`
		Note       *string `json:"note"`
		CreatedAt  string  `json:"createdAt"`
		Action     string  `json:"action"`
		Source     string  `json:"source"`
	}
	list := []statusEntry{}
	for rows.Next() {
		var e statusEntry
		var from *int
		var to int
		var changedBy *int64
		var note *string
		var createdAt interface{}
		if err := rows.Scan(&e.ID, &from, &to, &changedBy, &note, &createdAt); err != nil {
			continue
		}
		e.FromStatus = from
		e.ToStatus = to
		e.ChangedBy = changedBy
		e.Note = note
		e.Source = "STATUS"
		e.Action = statusAction(from, to, note)
		e.CreatedAt = fmtTime(createdAt)
		list = append(list, e)
	}
	rows.Close()

	// 2. Catatan aksi manual (work_order_history).
	if aRows, err := h.db.Query(ctx,
		`SELECT `+columns+` FROM work_order_history WHERE work_order_id=$1 ORDER BY created_at ASC`, woID); err == nil {
		for aRows.Next() {
			wh, err := scanHistory(aRows)
			if err != nil {
				continue
			}
			list = append(list, statusEntry{
				ID:        wh.ID,
				Action:    wh.Action,
				ChangedBy: wh.UserID,
				Source:    "ACTION",
				CreatedAt: wh.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			})
		}
		aRows.Close()
	}

	// Urutkan kronologis.
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].CreatedAt < list[j].CreatedAt
	})

	return c.JSON(list)
}

// statusAction membentuk label aksi yang mudah dibaca.
func statusAction(from *int, to int, note *string) string {
	name := func(v *int) string {
		if v == nil {
			return "-"
		}
		return enums.WorkOrderStatusToString[*v]
	}
	toPtr := to
	act := name(from) + " → " + name(&toPtr)
	if note != nil && *note != "" {
		act += " (" + *note + ")"
	}
	return act
}

func fmtTime(v interface{}) string {
	switch t := v.(type) {
	case time.Time:
		return t.Format("2006-01-02T15:04:05Z07:00")
	case string:
		return t
	}
	return ""
}

// Log mencatat entri histori; dipakai modul work-order saat status berubah.
func Log(ctx context.Context, db *pgxpool.Pool, workOrderID, userID int64, action string) {
	db.Exec(ctx,
		`INSERT INTO work_order_history (name, work_order_id, user_id, created_at)
		 VALUES ($1,$2,$3,NOW())`, action, workOrderID, userID)
}
