// Package vendor menangani endpoint di bawah /vendors,
// meniru VendorController pada backend Spring Boot asli.
package vendor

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
	g := r.Group("/vendors", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/mini", h.mini)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
	// Relasi vendor <-> mesin (many-to-many): vendor menyuplai mesin/bagian apa
	g.Get("/:id/assets", h.listAssets)
	g.Post("/:id/assets", h.linkAsset)
	g.Delete("/:id/assets/:assetId", h.unlinkAsset)
}

const columns = `id, name, email, phone, address, description, scope,
	contact_person, company_id, created_at, updated_at`

func scanVendor(s interface{ Scan(...interface{}) error }) (models.Vendor, error) {
	var v models.Vendor
	var email, phone, address, desc, scope, contact *string
	err := s.Scan(&v.ID, &v.Name, &email, &phone, &address,
		&desc, &scope, &contact, &v.CompanyID, &v.CreatedAt, &v.UpdatedAt)
	if err == nil {
		if email != nil {
			v.Email = *email
		}
		if phone != nil {
			v.Phone = *phone
		}
		if address != nil {
			v.Address = *address
		}
		if desc != nil {
			v.Description = *desc
		}
		v.Scope = scope
		v.ContactPerson = contact
	}
	return v, err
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
		where = append(where, "(name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR email ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM vendor`+whereStr+` ORDER BY name ASC LIMIT $`+
			strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, req.PageSize, offset)...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Vendor{}
	for rows.Next() {
		v, err := scanVendor(rows)
		if err != nil {
			continue
		}
		list = append(list, v)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM vendor`+whereStr, args...).Scan(&total)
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
		`SELECT id, name FROM vendor`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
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
	v, err := scanVendor(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM vendor WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "vendor not found"})
	}
	return c.JSON(v)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Name          string `json:"name"`
		Email         string `json:"email"`
		Phone         string `json:"phone"`
		Address       string `json:"address"`
		Description   string `json:"description"`
		Scope         string `json:"scope"`
		ContactPerson string `json:"contactPerson"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()

	v, err := scanVendor(h.db.QueryRow(context.Background(),
		`INSERT INTO vendor (name, email, phone, address, description, scope, contact_person, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING `+columns,
		req.Name, req.Email, req.Phone, req.Address, req.Description,
		nullStr(req.Scope), nullStr(req.ContactPerson), companyID, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	_ = uid
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"name": "name", "email": "email", "phone": "phone",
		"scope": "scope", "contactPerson": "contact_person",
		"address": "address", "description": "description",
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

	row := h.db.QueryRow(context.Background(),
		`UPDATE vendor SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...)
	v, err := scanVendor(row)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "vendor not found"})
	}
	return c.JSON(v)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM vendor WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "vendor not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// listAssets: mesin/bagian yang disuplai vendor ini.
func (h *Handler) listAssets(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT a.id, a.name, a.kode_bm, va.scope
		 FROM vendor_asset va JOIN asset a ON a.id = va.asset_id
		 WHERE va.vendor_id = $1 ORDER BY a.name`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, kodeBM, scope *string
		if err := rows.Scan(&id, &name, &kodeBM, &scope); err != nil {
			continue
		}
		out = append(out, fiber.Map{"id": id, "name": name, "kodeBm": kodeBM, "scope": scope})
	}
	return c.JSON(out)
}

// linkAsset: hubungkan vendor ke mesin/bagian dengan scope layanan.
func (h *Handler) linkAsset(c *fiber.Ctx) error {
	var req struct {
		AssetID int64  `json:"assetId"`
		Scope   string `json:"scope"`
	}
	if err := c.BodyParser(&req); err != nil || req.AssetID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "assetId wajib diisi"})
	}
	if _, err := h.db.Exec(context.Background(),
		`INSERT INTO vendor_asset (vendor_id, asset_id, scope) VALUES ($1,$2,$3)
		 ON CONFLICT (vendor_id, asset_id) DO UPDATE SET scope=EXCLUDED.scope`,
		c.Params("id"), req.AssetID, nullStr(req.Scope)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal menautkan: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// unlinkAsset: putuskan hubungan vendor-mesin.
func (h *Handler) unlinkAsset(c *fiber.Ctx) error {
	if _, err := h.db.Exec(context.Background(),
		`DELETE FROM vendor_asset WHERE vendor_id=$1 AND asset_id=$2`,
		c.Params("id"), c.Params("assetId")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	return c.JSON(fiber.Map{"success": true})
}
