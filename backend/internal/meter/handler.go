// Package meter menangani endpoint di bawah /meters,
// meniru MeterController pada backend Spring Boot asli.
package meter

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
	g := r.Group("/meters", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/mini", h.mini)
	g.Get("/asset/:id", h.byAsset)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, unit, update_frequency, meter_category_id,
	asset_id, location_id, company_id, created_by, created_at, updated_at`

func scanMeter(s interface{ Scan(...interface{}) error }) (models.Meter, error) {
	var m models.Meter
	err := s.Scan(&m.ID, &m.Name, &m.Unit, &m.UpdateFrequency, &m.CategoryID,
		&m.AssetID, &m.LocationID, &m.CompanyID, &m.CreatedBy,
		&m.CreatedAt, &m.UpdatedAt)
	return m, err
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
	if req.Query != "" {
		where = append(where, "name ILIKE $"+strconv.Itoa(len(args)+1))
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	query := `SELECT ` + columns + ` FROM meter` + whereStr +
		` ORDER BY name ASC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM meter`+whereStr, args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Meter{}
	for rows.Next() {
		m, err := scanMeter(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, m)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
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
		`SELECT id, name, unit FROM meter`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, unit string
		if err := rows.Scan(&id, &name, &unit); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "name": name, "unit": unit})
	}
	return c.JSON(list)
}

func (h *Handler) byAsset(c *fiber.Ctx) error {
	where := []string{"asset_id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM meter WHERE `+strings.Join(where, " AND ")+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Meter{}
	for rows.Next() {
		m, err := scanMeter(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	m, err := scanMeter(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM meter WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "meter not found"})
	}
	return c.JSON(m)
}

type CreateRequest struct {
	Name            string `json:"name"`
	Unit            string `json:"unit"`
	UpdateFrequency int    `json:"updateFrequency"`
	CategoryID      *int64 `json:"categoryId"`
	AssetID         *int64 `json:"assetId"`
	LocationID      *int64 `json:"locationId"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()

	var m models.Meter
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO meter
		 (name, unit, update_frequency, meter_category_id, asset_id, location_id,
		  company_id, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)
		 RETURNING `+columns,
		req.Name, req.Unit, req.UpdateFrequency, req.CategoryID,
		req.AssetID, req.LocationID, companyID, uid, now).Scan(
		&m.ID, &m.Name, &m.Unit, &m.UpdateFrequency, &m.CategoryID,
		&m.AssetID, &m.LocationID, &m.CompanyID, &m.CreatedBy,
		&m.CreatedAt, &m.UpdatedAt)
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
	allowed := map[string]string{
		"name": "name", "unit": "unit", "updateFrequency": "update_frequency",
		"categoryId": "meter_category_id", "assetId": "asset_id", "locationId": "location_id",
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

	var m models.Meter
	err := h.db.QueryRow(context.Background(),
		`UPDATE meter SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&m.ID, &m.Name, &m.Unit, &m.UpdateFrequency, &m.CategoryID,
		&m.AssetID, &m.LocationID, &m.CompanyID, &m.CreatedBy,
		&m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "meter not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM meter WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "meter not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
