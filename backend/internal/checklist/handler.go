// Package checklist menangani endpoint di bawah /checklists,
// meniru ChecklistController pada backend Spring Boot asli.
package checklist

import (
	"context"
	"strconv"
	"strings"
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
	g := r.Group("/checklists", middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, description, category, company_settings_id,
	created_at, updated_at`

func scanChecklist(s interface{ Scan(...interface{}) error }) (models.Checklist, error) {
	var cl models.Checklist
	err := s.Scan(&cl.ID, &cl.Name, &cl.Description, &cl.Category,
		&cl.CompanyID, &cl.CreatedAt, &cl.UpdatedAt)
	return cl, err
}

func (h *Handler) settingsID(ctx context.Context, c *fiber.Ctx) *int64 {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	if companyID == nil {
		return nil
	}
	var id int64
	if err := h.db.QueryRow(ctx,
		`SELECT id FROM company_settings WHERE company_id=$1 ORDER BY id ASC LIMIT 1`,
		*companyID).Scan(&id); err != nil {
		return nil
	}
	return &id
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	if sid := h.settingsID(context.Background(), c); sid != nil {
		*where = append(*where, "company_settings_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *sid)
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
		`SELECT `+columns+` FROM checklist`+whereStr+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Checklist{}
	for rows.Next() {
		cl, err := scanChecklist(rows)
		if err != nil {
			continue
		}
		list = append(list, cl)
	}
	return c.JSON(list)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	cl, err := scanChecklist(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM checklist WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "checklist not found"})
	}
	return c.JSON(cl)
}

type CreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	ctx := context.Background()
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	var settingsID interface{}
	if companyID != nil {
		var sid int64
		if err := h.db.QueryRow(ctx,
			`SELECT id FROM company_settings WHERE company_id=$1 ORDER BY id ASC LIMIT 1`,
			*companyID).Scan(&sid); err != nil {
			if err := h.db.QueryRow(ctx,
				`INSERT INTO company_settings (company_id) VALUES ($1) RETURNING id`,
				*companyID).Scan(&sid); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: settings"})
			}
		}
		settingsID = sid
	}
	now := time.Now()

	var cl models.Checklist
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO checklist
		 (name, description, category, company_settings_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$5)
		 RETURNING `+columns,
		req.Name, req.Description, req.Category, settingsID, uid, now).Scan(
		&cl.ID, &cl.Name, &cl.Description, &cl.Category,
		&cl.CompanyID, &cl.CreatedAt, &cl.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cl)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"name": "name", "description": "description", "category": "category",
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

	var cl models.Checklist
	err := h.db.QueryRow(context.Background(),
		`UPDATE checklist SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&cl.ID, &cl.Name, &cl.Description, &cl.Category,
		&cl.CompanyID, &cl.CreatedAt, &cl.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "checklist not found"})
	}
	return c.JSON(cl)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM checklist WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "checklist not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
