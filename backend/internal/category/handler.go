// Package category menyediakan handler CRUD generik untuk semua
// kategori (asset, part, work-order, purchase-order, meter, dst).
// Meniru pola XxxCategoryController pada backend Spring Boot asli.
package category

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

// Category adalah model generik untuk tabel kategori.
type Category struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

type Handler struct {
	db    *pgxpool.Pool
	cfg   *config.Config
	table string
}

func New(db *pgxpool.Pool, cfg *config.Config, table string) *Handler {
	return &Handler{db: db, cfg: cfg, table: table}
}

func (h *Handler) Routes(r fiber.Router, basePath string) {
	g := r.Group(basePath, middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, description, company_settings_id, created_at, updated_at`

func scanCategory(s interface{ Scan(...interface{}) error }) (Category, error) {
	var c Category
	err := s.Scan(&c.ID, &c.Name, &c.Description, &c.CompanyID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// settingsIDForCompany memetakan company user -> company_settings.id
// (tabel kategori memakai company_settings_id, bukan company_id).
func (h *Handler) settingsIDForCompany(ctx context.Context, c *fiber.Ctx) *int64 {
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
	if settingsID := h.settingsIDForCompany(context.Background(), c); settingsID != nil {
		*where = append(*where, "company_settings_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *settingsID)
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
		`SELECT `+columns+` FROM `+h.table+whereStr+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []Category{}
	for rows.Next() {
		cat, err := scanCategory(rows)
		if err != nil {
			continue
		}
		list = append(list, cat)
	}
	return c.JSON(list)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	cat, err := scanCategory(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM `+h.table+` WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "category not found"})
	}
	return c.JSON(cat)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	companyID := middleware.UserCompanyID(context.Background(), h.db, middleware.CurrentUserID(c))
	now := time.Now()

	// pastikan company_settings ada untuk company ini (kolom NOT NULL)
	var settingsID int64
	ctx := context.Background()
	if companyID != nil {
		err := h.db.QueryRow(ctx,
			`SELECT id FROM company_settings WHERE company_id=$1 ORDER BY id ASC LIMIT 1`,
			*companyID).Scan(&settingsID)
		if err != nil {
			if err := h.db.QueryRow(ctx,
				`INSERT INTO company_settings (company_id) VALUES ($1) RETURNING id`,
				*companyID).Scan(&settingsID); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: settings"})
			}
		}
	}

	var cat Category
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO `+h.table+` (name, description, company_settings_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING `+columns,
		req.Name, req.Description, settingsID, now).Scan(
		&cat.ID, &cat.Name, &cat.Description, &cat.CompanyID, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cat)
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

	var cat Category
	err := h.db.QueryRow(context.Background(),
		`UPDATE `+h.table+` SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&cat.ID, &cat.Name, &cat.Description, &cat.CompanyID, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "category not found"})
	}
	return c.JSON(cat)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM `+h.table+` WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "category not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
