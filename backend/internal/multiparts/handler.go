// Package multiparts menangani endpoint di bawah /multi-parts,
// meniru MultiPartsController pada backend Spring Boot asli.
// Multi-part adalah template kumpulan part untuk pemakaian berulang.
package multiparts

import (
	"context"
	"strconv"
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
	g := r.Group("/multi-parts", middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Get("/mini", h.mini)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, company_id, created_by, created_at, updated_at`

type MultiPart struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedBy   *int64    `json:"createdBy" db:"created_by"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

func scanMP(s interface{ Scan(...interface{}) error }) (MultiPart, error) {
	var m MultiPart
	err := s.Scan(&m.ID, &m.Name, &m.CompanyID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func (h *Handler) list(c *fiber.Ctx) error {
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM multi_parts`+whereStr+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []MultiPart{}
	for rows.Next() {
		m, err := scanMP(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) mini(c *fiber.Ctx) error {
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT id, name FROM multi_parts`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "name": name})
	}
	return c.JSON(list)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	m, err := scanMP(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM multi_parts WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "multi-part not found"})
	}
	return c.JSON(m)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	var m MultiPart
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO multi_parts (name, company_id, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING `+columns,
		req.Name, companyID, uid, now).Scan(
		&m.ID, &m.Name, &m.CompanyID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{"name": "name", "description": "description"}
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

	var m MultiPart
	err := h.db.QueryRow(context.Background(),
		`UPDATE multi_parts SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&m.ID, &m.Name, &m.CompanyID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "multi-part not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM multi_parts WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "multi-part not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
