// Package requestportal menangani endpoint di bawah /request-portals,
// meniru RequestPortalController pada backend Spring Boot asli.
package requestportal

import (
	"context"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	pagefmt "cmms-go/internal/page"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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
	g := r.Group("/request-portals", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Post("/", h.create)
	g.Get("/:id", h.getByID)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)

	// Public: portal bisa diakses tanpa login via UUID.
	r.Get("/request-portals/public/:uuid", h.getPublic)
}

const columns = `id, uuid, name, company_id, created_at, updated_at`

type Portal struct {
	ID        int64     `json:"id" db:"id"`
	UUID      string    `json:"uuid" db:"uuid"`
	Name      string    `json:"name" db:"name"`
	CompanyID *int64    `json:"companyId" db:"company_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

func scanPortal(s interface{ Scan(...interface{}) error }) (Portal, error) {
	var p Portal
	err := s.Scan(&p.ID, &p.UUID, &p.Name, &p.CompanyID, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (h *Handler) search(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM request_portal WHERE company_id=$1 ORDER BY name ASC`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []Portal{}
	for rows.Next() {
		p, err := scanPortal(rows)
		if err != nil {
			continue
		}
		list = append(list, p)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, int64(len(list)), 1, 50))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	p, err := scanPortal(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM request_portal WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	return c.JSON(p)
}

// getPublic meniru GET /request-portals/public/{uuid}: tanpa auth.
func (h *Handler) getPublic(c *fiber.Ctx) error {
	p, err := scanPortal(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM request_portal WHERE uuid=$1`, c.Params("uuid")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	return c.JSON(p)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	companyID := middleware.UserCompanyID(context.Background(), h.db, middleware.CurrentUserID(c))
	now := time.Now()
	var p Portal
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO request_portal (uuid, name, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING `+columns,
		uuid.NewString(), req.Name, companyID, now).Scan(
		&p.ID, &p.UUID, &p.Name, &p.CompanyID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		Name *string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	var p Portal
	err := h.db.QueryRow(context.Background(),
		`UPDATE request_portal SET name=COALESCE($1,name), updated_at=$2
		 WHERE id=$3 RETURNING `+columns,
		req.Name, time.Now(), c.Params("id")).Scan(
		&p.ID, &p.UUID, &p.Name, &p.CompanyID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	return c.JSON(p)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM request_portal WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
