// Package team menangani endpoint di bawah /teams,
// meniru TeamController pada backend Spring Boot asli.
package team

import (
	"context"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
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
	g := r.Group("/teams", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/mini", h.mini)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, description, company_id, created_at, updated_at`

func scanTeam(s interface{ Scan(...interface{}) error }) (models.Team, error) {
	var t models.Team
	err := s.Scan(&t.ID, &t.Name, &t.Description, &t.CompanyID, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req struct {
		Page     int    `json:"page"`
		PageSize int    `json:"pageSize"`
		Query    string `json:"query"`
	}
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
	if req.Query != "" {
		where = append(where, "name ILIKE $"+strconv.Itoa(len(args)+1))
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM team`+whereStr+` ORDER BY name ASC LIMIT $`+
			strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, req.PageSize, offset)...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Team{}
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			continue
		}
		list = append(list, t)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, int64(len(list)), 1, 50))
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
		`SELECT id, name FROM team`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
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
	t, err := scanTeam(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM team WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "team not found"})
	}
	return c.JSON(t)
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

	var t models.Team
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO team (name, description, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING `+columns,
		req.Name, req.Description, companyID, now).Scan(
		&t.ID, &t.Name, &t.Description, &t.CompanyID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	_ = uid
	return c.Status(fiber.StatusCreated).JSON(t)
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

	var t models.Team
	err := h.db.QueryRow(context.Background(),
		`UPDATE team SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&t.ID, &t.Name, &t.Description, &t.CompanyID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "team not found"})
	}
	return c.JSON(t)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM team WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "team not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
