// Package company menangani endpoint di bawah /companies,
// meniru CompanyController pada backend Spring Boot asli.
package company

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
	g := r.Group("/companies", middleware.JWTProtected(h.cfg))
	g.Get("/current", h.current)
	g.Get("/:id", h.getByID)
	g.Patch("/:id", h.patch)
}

const columns = `id, name, created_at, updated_at`

func scanCompany(s interface{ Scan(...interface{}) error }) (models.Company, error) {
	var co models.Company
	err := s.Scan(&co.ID, &co.Name, &co.CreatedAt, &co.UpdatedAt)
	return co, err
}

// current meniru GET /companies/current: company milik user saat ini.
func (h *Handler) current(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "company not found"})
	}
	co, err := scanCompany(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM company WHERE id=$1`, *companyID))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "company not found"})
	}
	return c.JSON(co)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	co, err := scanCompany(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM company WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "company not found"})
	}
	return c.JSON(withCompanySettings(co))
}

// withCompanySettings menambahkan objek companySettings default agar frontend
// tidak crash (frontend mengharapkan struktur nested lengkap).
// Objek subscription sudah dihapus: AXIIS tidak memakai paket langganan.
func withCompanySettings(co models.Company) fiber.Map {
	return fiber.Map{
		"id":        co.ID,
		"name":      co.Name,
		"createdAt": co.CreatedAt,
		"updatedAt": co.UpdatedAt,
		"companySettings": fiber.Map{
			"id": co.ID,
			"generalPreferences": fiber.Map{
				"id":                              1,
				"language":                        "EN",
				"dateFormat":                      "MMDDYY",
				"currency":                        fiber.Map{"id": 1, "code": "IDR", "symbol": "Rp", "name": "Rupiah Indonesia"},
				"businessType":                    "OTHER",
				"timeZone":                        "Asia/Jakarta",
				"daysBeforePrevMaintNotification": 7,
				"csvSeparator":                    ",",
				"autoAssignWorkOrders":            false,
			},
			"workOrderConfiguration": fiber.Map{
				"id":                           1,
				"disableClosedWorkOrders":      false,
				"disableWorkOrderOnComplete":   false,
				"workOrderFieldConfigurations": []interface{}{},
			},
			"workOrderRequestConfiguration": fiber.Map{
				"id":             1,
				"autoAssign":     false,
				"notifyOnCreate": true,
			},
		},
	}
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	var co models.Company
	err := h.db.QueryRow(context.Background(),
		`UPDATE company SET name=$1, updated_at=$2 WHERE id=$3 RETURNING `+columns,
		req.Name, time.Now(), c.Params("id")).Scan(
		&co.ID, &co.Name, &co.CreatedAt, &co.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "company not found"})
	}
	return c.JSON(co)
}
