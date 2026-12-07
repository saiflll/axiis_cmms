// Package reading menangani endpoint di bawah /readings,
// meniru ReadingController pada backend Spring Boot asli.
package reading

import (
	"context"
	"time"

	"cmms-go/internal/config"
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
	g := r.Group("/readings", middleware.JWTProtected(h.cfg))
	g.Get("/meter/:id", h.byMeter)
	g.Post("/meter/:id/histogram", h.histogram)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, value, meter_id, created_at`

func scanReading(s interface{ Scan(...interface{}) error }) (models.Reading, error) {
	var r models.Reading
	err := s.Scan(&r.ID, &r.Value, &r.MeterID, &r.CreatedAt)
	return r, err
}

// byMeter meniru GET /readings/meter/{id}: semua reading sebuah meter.
func (h *Handler) byMeter(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM reading WHERE meter_id=$1 ORDER BY created_at DESC LIMIT 200`,
		c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Reading{}
	for rows.Next() {
		r, err := scanReading(rows)
		if err != nil {
			continue
		}
		list = append(list, r)
	}
	return c.JSON(list)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Value   float64 `json:"value"`
		MeterID *int64  `json:"meterId"`
	}
	if err := c.BodyParser(&req); err != nil || req.MeterID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "meterId is required"})
	}
	now := time.Now()
	var r models.Reading
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO reading (value, meter_id, created_at) VALUES ($1,$2,$3) RETURNING `+columns,
		req.Value, req.MeterID, now).Scan(&r.ID, &r.Value, &r.MeterID, &r.CreatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(r)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		Value float64 `json:"value"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	var r models.Reading
	err := h.db.QueryRow(context.Background(),
		`UPDATE reading SET value=$1 WHERE id=$2 RETURNING `+columns,
		req.Value, c.Params("id")).Scan(&r.ID, &r.Value, &r.MeterID, &r.CreatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "reading not found"})
	}
	return c.JSON(r)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM reading WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "reading not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

// histogram meniru POST /readings/meter/{id}/histogram {start,end}.
func (h *Handler) histogram(c *fiber.Ctx) error {
	var req struct {
		Start *time.Time `json:"start"`
		End   *time.Time `json:"end"`
	}
	_ = c.BodyParser(&req)
	end := time.Now()
	if req.End != nil {
		end = *req.End
	}
	start := end.AddDate(0, 0, -30)
	if req.Start != nil {
		start = *req.Start
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT created_at::date, COALESCE(AVG(value),0), COUNT(*)
		 FROM reading WHERE meter_id=$1 AND created_at >= $2 AND created_at <= $3
		 GROUP BY 1 ORDER BY 1`, c.Params("id"), start, end)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	byDay := map[string]fiber.Map{}
	for rows.Next() {
		var d time.Time
		var avg float64
		var n int64
		if err := rows.Scan(&d, &avg, &n); err == nil {
			k := d.Format("2006-01-02")
			byDay[k] = fiber.Map{"date": k, "value": avg, "count": n}
		}
	}
	out := []fiber.Map{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		if v, ok := byDay[k]; ok {
			out = append(out, v)
		} else {
			out = append(out, fiber.Map{"date": k, "value": 0, "count": 0})
		}
		if len(out) > 366 {
			break
		}
	}
	return c.JSON(out)
}
