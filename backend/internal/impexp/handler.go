// Package impexp menangani endpoint /import dan /export,
// meniru ImportController dan ExportController pada backend Spring Boot asli.
//
// Import menerima CSV (multipart field "file") atau JSON (array objek) dan
// memasukkan baris-barisnya ke tabel terkait. Export mengembalikan CSV.
package impexp

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"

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
	jwt := middleware.JWTProtected(h.cfg)

	imp := r.Group("/import", jwt)
	imp.Get("/download-template", h.downloadTemplate)
	imp.Post("/work-orders", h.importWorkOrders)
	imp.Post("/assets", h.importAssets)
	imp.Post("/locations", h.importLocations)
	imp.Post("/meters", h.importMeters)
	imp.Post("/parts", h.importParts)
	imp.Post("/preventive-maintenances", h.importPMs)

	exp := r.Group("/export", jwt)
	exp.Get("/work-orders", h.exportWorkOrders)
	exp.Get("/assets", h.exportAssets)
	exp.Get("/locations", h.exportLocations)
	exp.Get("/parts", h.exportParts)
	exp.Get("/meters", h.exportMeters)
	exp.Get("/preventive-maintenances", h.exportPMs)
	exp.Get("/costs-times", h.exportCostsTimes)
	exp.Get("/part-transactions", h.exportPartTransactions)
}

// exportCSV menulis hasil query sebagai CSV download.
func (h *Handler) exportCSV(c *fiber.Ctx, filename, query string, args ...interface{}) error {
	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w := csv.NewWriter(c.Response().BodyWriter())
	defer w.Flush()

	fields := rows.FieldDescriptions()
	header := make([]string, len(fields))
	for i, f := range fields {
		header[i] = string(f.Name)
	}
	w.Write(header)

	for rows.Next() {
		vals, _ := rows.Values()
		rec := make([]string, len(vals))
		for i, v := range vals {
			rec[i] = fmt.Sprintf("%v", v)
		}
		w.Write(rec)
	}
	return nil
}

func (h *Handler) exportWorkOrders(c *fiber.Ctx) error {
	return h.exportCSV(c, "work-orders.csv",
		`SELECT id, custom_id, title, status, priority, created_at FROM work_order ORDER BY id ASC`)
}
func (h *Handler) exportAssets(c *fiber.Ctx) error {
	return h.exportCSV(c, "assets.csv",
		`SELECT id, custom_id, name, status, created_at FROM asset ORDER BY id ASC`)
}
func (h *Handler) exportLocations(c *fiber.Ctx) error {
	return h.exportCSV(c, "locations.csv",
		`SELECT id, custom_id, name, created_at FROM location ORDER BY id ASC`)
}
func (h *Handler) exportParts(c *fiber.Ctx) error {
	return h.exportCSV(c, "parts.csv",
		`SELECT id, name, quantity, cost FROM part ORDER BY id ASC`)
}
func (h *Handler) exportMeters(c *fiber.Ctx) error {
	return h.exportCSV(c, "meters.csv",
		`SELECT id, name, unit FROM meter ORDER BY id ASC`)
}
func (h *Handler) exportPMs(c *fiber.Ctx) error {
	return h.exportCSV(c, "preventive-maintenances.csv",
		`SELECT id, name, description, created_at FROM preventive_maintenance ORDER BY id ASC`)
}
func (h *Handler) exportCostsTimes(c *fiber.Ctx) error {
	return h.exportCSV(c, "costs-times.csv",
		`SELECT id, duration, hourly_rate, work_order_id, created_at FROM labor ORDER BY id ASC`)
}
func (h *Handler) exportPartTransactions(c *fiber.Ctx) error {
	return h.exportCSV(c, "part-transactions.csv",
		`SELECT id, part_id, type, quantity, created_at FROM part_transaction ORDER BY id ASC`)
}

// downloadTemplate mengembalikan header CSV sesuai entitas.
func (h *Handler) downloadTemplate(c *fiber.Ctx) error {
	entity := strings.ToUpper(c.Query("importEntity"))
	headers := map[string][]string{
		"WORK_ORDER":             {"id", "title", "description", "dueDate", "completedOn", "status", "estimatedDuration", "priority", "category"},
		"ASSET":                  {"id", "name", "description", "barcode", "status", "locationName", "category"},
		"LOCATION":               {"id", "name", "description", "address"},
		"PART":                   {"id", "name", "description", "barcode", "cost", "quantity"},
		"METER":                  {"id", "name", "description", "unit"},
		"PREVENTIVE_MAINTENANCE": {"id", "name", "description"},
	}
	cols, ok := headers[entity]
	if !ok {
		cols = []string{"id", "name", "description"}
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", `attachment; filename="template.csv"`)
	w := csv.NewWriter(c.Response().BodyWriter())
	defer w.Flush()
	_ = w.Write(cols)
	return nil
}
