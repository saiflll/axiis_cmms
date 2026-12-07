// Package location menangani endpoint di bawah /locations,
// meniru LocationController pada backend Spring Boot asli.
//
// Catatan: tabel location tidak punya kolom archived — DELETE di sini
// adalah hard delete, sama seperti LocationService.deleteByIdAndUser asli.
package location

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
	r.Get("/locations/public/mini/:uuid", h.publicMini)
	g := r.Group("/locations", middleware.JWTProtected(h.cfg))
	// Daftarkan path statis SEBELUM /:id agar tidak tertelan parameter.
	g.Post("/search", h.search)
	g.Get("/hierarchy", h.hierarchy)
	g.Get("/mini", h.mini)
	g.Get("/children/:id", h.children)
	g.Get("/children/:id/paginated", h.childrenPaginated)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const locationColumns = `id, custom_id, name, address, latitude, longitude,
	parent_location_id, company_id, created_by, created_at, updated_at`

func scanLocation(s interface {
	Scan(...interface{}) error
}) (models.Location, error) {
	var l models.Location
	err := s.Scan(
		&l.ID, &l.CustomID, &l.Name, &l.Address, &l.Latitude, &l.Longitude,
		&l.ParentLocationID, &l.CompanyID, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt)
	return l, err
}

// companyScope menambahkan filter company_id milik user saat ini
// (multi-company seperti CompanyAudit pada backend asli).
func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func buildWhere(where []string) string {
	if len(where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(where, " AND ")
}

// SearchRequest meniru body POST /locations/search (disederhanakan).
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
		q := "%" + req.Query + "%"
		where = append(where, "(name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR custom_id ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR address ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, q)
	}

	query := `SELECT ` + locationColumns + ` FROM location` + buildWhere(where) +
		` ORDER BY name ASC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM location`+buildWhere(where), args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()

	list := []models.Location{}
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, l)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	l, err := scanLocation(h.db.QueryRow(context.Background(),
		`SELECT `+locationColumns+` FROM location`+buildWhere(where), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "location not found"})
	}
	return c.JSON(l)
}

// hierarchy meniru GET /locations/hierarchy: struktur tree lokasi.
func (h *Handler) hierarchy(c *fiber.Ctx) error {
	// Untuk sekarang kembalikan list flat; frontend akan membangun tree-nya.
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+locationColumns+` FROM location`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
	if err != nil {
		return c.JSON([]interface{}{})
	}
	defer rows.Close()
	list := []models.Location{}
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			continue
		}
		list = append(list, l)
	}
	return c.JSON(list)
}

// children meniru GET /locations/children/{id}. id=0 berarti lokasi root.
func (h *Handler) children(c *fiber.Ctx) error {
	return h.childrenQuery(c, 0, 0)
}

func (h *Handler) childrenPaginated(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "0"))
	size, _ := strconv.Atoi(c.Query("size", "20"))
	if size < 1 || size > 100 {
		size = 20
	}
	return h.childrenQuery(c, page, size)
}

func (h *Handler) childrenQuery(c *fiber.Ctx, page, size int) error {
	id := c.Params("id")
	where := []string{}
	args := []interface{}{}
	if id == "0" {
		where = append(where, "parent_location_id IS NULL")
	} else {
		where = append(where, "parent_location_id=$"+strconv.Itoa(len(args)+1))
		args = append(args, id)
	}
	h.companyScope(c, &where, &args)

	query := `SELECT ` + locationColumns + ` FROM location` + buildWhere(where) + ` ORDER BY name ASC`
	if size > 0 {
		query += ` LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
		args = append(args, size, page*size)
	}
	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Location{}
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			continue
		}
		list = append(list, l)
	}
	if size > 0 {
		items := make([]interface{}, len(list))
		for i, v := range list {
			items[i] = v
		}
		return c.JSON(pagefmt.Response(items, int64(len(list)), 1, 50))
	}
	return c.JSON(list)
}

// mini meniru GET /locations/mini: daftar ringkas untuk dropdown.
func (h *Handler) mini(c *fiber.Ctx) error {
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, name FROM location`+buildWhere(where)+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var customID, name *string
		if err := rows.Scan(&id, &customID, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "customId": locStrOrEmpty(customID), "name": locStrOrEmpty(name)})
	}
	return c.JSON(list)
}

// CreateRequest untuk POST /locations.
type CreateRequest struct {
	Name             string   `json:"name"`
	Address          string   `json:"address"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	ParentLocationID *int64   `json:"parentLocationId"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()

	var l models.Location
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO location
		 (name, address, latitude, longitude, parent_location_id, company_id, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8)
		 RETURNING `+locationColumns,
		req.Name, req.Address, req.Latitude, req.Longitude,
		req.ParentLocationID, companyID, uid, now).Scan(
		&l.ID, &l.CustomID, &l.Name, &l.Address, &l.Latitude, &l.Longitude,
		&l.ParentLocationID, &l.CompanyID, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(l)
}

// PatchRequest untuk PATCH /locations/{id} (partial update).
type PatchRequest struct {
	Name             *string  `json:"name"`
	Address          *string  `json:"address"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	ParentLocationID *int64   `json:"parentLocationId"`
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req PatchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	id := c.Params("id")

	setParts := []string{}
	args := []interface{}{}
	add := func(col string, v interface{}) {
		setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
		args = append(args, v)
	}
	if req.Name != nil {
		add("name", *req.Name)
	}
	if req.Address != nil {
		add("address", *req.Address)
	}
	if req.Latitude != nil {
		add("latitude", *req.Latitude)
	}
	if req.Longitude != nil {
		add("longitude", *req.Longitude)
	}
	if req.ParentLocationID != nil {
		add("parent_location_id", *req.ParentLocationID)
	}
	if len(setParts) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	add("updated_at", time.Now())

	where := []string{"id=$" + strconv.Itoa(len(args)+1)}
	args = append(args, id)
	companyWhere := []string{}
	h.companyScope(c, &companyWhere, &args)
	where = append(where, companyWhere...)

	var l models.Location
	err := h.db.QueryRow(context.Background(),
		`UPDATE location SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+locationColumns, args...).Scan(
		&l.ID, &l.CustomID, &l.Name, &l.Address, &l.Latitude, &l.Longitude,
		&l.ParentLocationID, &l.CompanyID, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "location not found"})
	}
	return c.JSON(l)
}

// delete adalah hard delete (tabel location tidak punya kolom archived),
// sama seperti LocationService.deleteByIdAndUser pada backend asli.
func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM location WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "location not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

func locStrOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// publicMini meniru GET /locations/public/mini/{uuid} (publik).
func (h *Handler) publicMini(c *fiber.Ctx) error {
	var companyID int64
	if err := h.db.QueryRow(context.Background(),
		`SELECT company_id FROM request_portal WHERE uuid=$1`, c.Params("uuid")).Scan(&companyID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, name FROM location WHERE company_id=$1 ORDER BY name ASC`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var customID, name *string
		if err := rows.Scan(&id, &customID, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "customId": locStrOrEmpty(customID), "name": locStrOrEmpty(name)})
	}
	return c.JSON(list)
}
