// Package role menangani endpoint di bawah /roles,
// meniru RoleController pada backend Spring Boot asli.
// Izin tersimpan di tabel join role_*_permissions sebagai ordinal INTEGER
// yang dipetakan ke PermissionEntity frontend berdasarkan urutan deklarasi.
package role

import (
	"context"
	"strconv"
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
	g := r.Group("/roles", middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

// PermissionEntities urutan enum PermissionEntity di frontend.
var PermissionEntities = []string{
	"PEOPLE_AND_TEAMS", "CATEGORIES", "WORK_ORDERS", "PREVENTIVE_MAINTENANCES",
	"ASSETS", "PARTS_AND_MULTIPARTS", "PURCHASE_ORDERS", "METERS",
	"VENDORS_AND_CUSTOMERS", "FILES", "LOCATIONS", "SETTINGS",
	"REQUESTS", "ANALYTICS",
}

// permTables memetakan key JSON -> (tabel, kolom).
var permTables = []struct {
	key   string
	table string
	col   string
}{
	{"createPermissions", "role_create_permissions", "create_permissions"},
	{"viewPermissions", "role_view_permissions", "view_permissions"},
	{"viewOtherPermissions", "role_view_other_permissions", "view_other_permissions"},
	{"editOtherPermissions", "role_edit_other_permissions", "edit_other_permissions"},
	{"deleteOtherPermissions", "role_delete_other_permissions", "delete_other_permissions"},
}

// PermissionsMap membaca izin sebuah role sebagai map key -> []nama entity.
func PermissionsMap(ctx context.Context, db *pgxpool.Pool, roleID int64) map[string][]string {
	out := map[string][]string{}
	for _, p := range permTables {
		rows, err := db.Query(ctx,
			`SELECT `+p.col+` FROM `+p.table+` WHERE role_id=$1`, roleID)
		if err != nil {
			out[p.key] = []string{}
			continue
		}
		list := []string{}
		for rows.Next() {
			var v *int
			if err := rows.Scan(&v); err != nil || v == nil {
				continue
			}
			if *v >= 0 && *v < len(PermissionEntities) {
				list = append(list, PermissionEntities[*v])
			}
		}
		rows.Close()
		if list == nil {
			list = []string{}
		}
		out[p.key] = list
	}
	return out
}

// FullPermissions dipakai untuk admin: semua entity di semua key.
func FullPermissions() map[string][]string {
	out := map[string][]string{}
	for _, p := range permTables {
		cp := append([]string{}, PermissionEntities...)
		out[p.key] = cp
	}
	return out
}

const columns = `id, name, description, external_id, paid, code, role_type, company_settings_id`

type roleRow struct {
	ID          int64
	Name        string
	Description *string
	ExternalID  *string
	Paid        bool
	Code        *int
	RoleType    *int
	SettingsID  int64
}

func scanRole(s interface{ Scan(...interface{}) error }) (roleRow, error) {
	var r roleRow
	err := s.Scan(&r.ID, &r.Name, &r.Description, &r.ExternalID, &r.Paid,
		&r.Code, &r.RoleType, &r.SettingsID)
	return r, err
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) toJSON(ctx context.Context, r roleRow) fiber.Map {
	var users int64
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM own_user WHERE role_id=$1`, r.ID).Scan(&users)
	m := fiber.Map{
		"id": r.ID, "name": r.Name, "users": users,
		"externalId": strOrEmpty(r.ExternalID), "description": strOrEmpty(r.Description),
		"paid": r.Paid,
	}
	if r.Code != nil {
		m["code"] = *r.Code
	} else {
		m["code"] = nil
	}
	for k, v := range PermissionsMap(ctx, h.db, r.ID) {
		m[k] = v
	}
	return m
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

func (h *Handler) list(c *fiber.Ctx) error {
	ctx := context.Background()
	args := []interface{}{}
	where := ""
	if sid := h.settingsID(ctx, c); sid != nil {
		args = append(args, *sid)
		where = " WHERE company_settings_id=$1"
	}
	rows, err := h.db.Query(ctx,
		`SELECT `+columns+` FROM role`+where+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			continue
		}
		out = append(out, h.toJSON(ctx, r))
	}
	return c.JSON(out)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	ctx := context.Background()
	r, err := scanRole(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM role WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "role not found"})
	}
	return c.JSON(h.toJSON(ctx, r))
}

func (h *Handler) savePerms(ctx context.Context, roleID int64, req map[string]interface{}) {
	for _, p := range permTables {
		raw, ok := req[p.key].([]interface{})
		if !ok {
			continue
		}
		_, _ = h.db.Exec(ctx, `DELETE FROM `+p.table+` WHERE role_id=$1`, roleID)
		for _, v := range raw {
			idx := -1
			switch t := v.(type) {
			case string:
				for i, name := range PermissionEntities {
					if name == t {
						idx = i
						break
					}
				}
			case float64:
				idx = int(t)
			}
			if idx >= 0 && idx < len(PermissionEntities) {
				_, _ = h.db.Exec(ctx,
					`INSERT INTO `+p.table+` (role_id, `+p.col+`) VALUES ($1,$2)`, roleID, idx)
			}
		}
	}
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	name, _ := req["name"].(string)
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	ctx := context.Background()
	sid := h.settingsID(ctx, c)
	var settingsID interface{}
	if sid != nil {
		settingsID = *sid
	}
	desc, _ := req["description"].(string)
	var r roleRow
	err := h.db.QueryRow(ctx,
		`INSERT INTO role (name, description, paid, code, role_type, company_settings_id)
		 VALUES ($1,$2,false,0,0,$3) RETURNING `+columns,
		name, desc, settingsID).Scan(
		&r.ID, &r.Name, &r.Description, &r.ExternalID, &r.Paid,
		&r.Code, &r.RoleType, &r.SettingsID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	h.savePerms(ctx, r.ID, req)
	return c.Status(fiber.StatusCreated).JSON(h.toJSON(ctx, r))
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	id := c.Params("id")
	allowed := map[string]string{"name": "name", "description": "description"}
	setParts, args := []string{}, []interface{}{}
	for k, v := range req {
		if col, ok := allowed[k]; ok {
			setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
			args = append(args, v)
		}
	}
	if len(setParts) > 0 {
		args = append(args, id)
		_, _ = h.db.Exec(ctx,
			`UPDATE role SET `+strings.Join(setParts, ", ")+` WHERE id=$`+strconv.Itoa(len(args)), args...)
	}
	var roleID int64
	if _, err := strconv.ParseInt(id, 10, 64); err == nil {
		roleID, _ = strconv.ParseInt(id, 10, 64)
	}
	h.savePerms(ctx, roleID, req)
	r, err := scanRole(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM role WHERE id=$1`, id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "role not found"})
	}
	return c.JSON(h.toJSON(ctx, r))
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM role WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "role not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
