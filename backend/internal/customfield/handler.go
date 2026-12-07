// Package customfield menangani endpoint di bawah /custom-fields,
// meniru CustomFieldController pada backend Spring Boot asli.
// Model FE (CustomField) dipetakan ke tabel company_custom_field;
// options tersimpan di company_custom_field_options.
package customfield

import (
	"context"
	"strconv"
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
	g := r.Group("/custom-fields", middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Post("/", h.create)
	g.Patch("/reorder", h.reorder)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, label, field_type, entity_type, required, copy_on_repeat,
	company_settings_id, created_at, updated_at, "order"`

type fieldRow struct {
	ID           int64
	Label        string
	FieldType    string
	EntityType   string
	Required     bool
	CopyOnRepeat bool
	SettingsID   int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Order        int
}

func scanField(s interface{ Scan(...interface{}) error }) (fieldRow, error) {
	var f fieldRow
	err := s.Scan(&f.ID, &f.Label, &f.FieldType, &f.EntityType, &f.Required,
		&f.CopyOnRepeat, &f.SettingsID, &f.CreatedAt, &f.UpdatedAt, &f.Order)
	return f, err
}

func (h *Handler) optionsOf(ctx context.Context, fieldID int64) []string {
	rows, err := h.db.Query(ctx,
		`SELECT option_value FROM company_custom_field_options WHERE field_id=$1 ORDER BY option_value ASC`, fieldID)
	if err != nil {
		return []string{}
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func (h *Handler) toJSON(ctx context.Context, f fieldRow) fiber.Map {
	return fiber.Map{
		"id": f.ID, "label": f.Label, "fieldType": f.FieldType,
		"entityType": f.EntityType, "required": f.Required,
		"copyOnRepeat": f.CopyOnRepeat, "options": h.optionsOf(ctx, f.ID),
		"order": f.Order, "createdAt": f.CreatedAt, "updatedAt": f.UpdatedAt,
	}
}

// settingsID resolve/create company_settings untuk company user.
func (h *Handler) settingsID(ctx context.Context, c *fiber.Ctx) (int64, error) {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	if companyID == nil {
		var id int64
		err := h.db.QueryRow(ctx,
			`SELECT id FROM company_settings ORDER BY id ASC LIMIT 1`).Scan(&id)
		return id, err
	}
	var id int64
	if err := h.db.QueryRow(ctx,
		`SELECT id FROM company_settings WHERE company_id=$1 ORDER BY id ASC LIMIT 1`,
		*companyID).Scan(&id); err != nil {
		if err := h.db.QueryRow(ctx,
			`INSERT INTO company_settings (company_id) VALUES ($1) RETURNING id`,
			*companyID).Scan(&id); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (h *Handler) list(c *fiber.Ctx) error {
	ctx := context.Background()
	settingsID, err := h.settingsID(ctx, c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	rows, err := h.db.Query(ctx,
		`SELECT `+columns+` FROM company_custom_field
		 WHERE company_settings_id=$1 ORDER BY "order" ASC, id ASC`, settingsID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		f, err := scanField(rows)
		if err != nil {
			continue
		}
		out = append(out, h.toJSON(ctx, f))
	}
	return c.JSON(out)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	ctx := context.Background()
	f, err := scanField(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM company_custom_field WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "custom field not found"})
	}
	return c.JSON(h.toJSON(ctx, f))
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Label        string   `json:"label"`
		FieldType    string   `json:"fieldType"`
		EntityType   string   `json:"entityType"`
		Required     bool     `json:"required"`
		CopyOnRepeat bool     `json:"copyOnRepeat"`
		Options      []string `json:"options"`
	}
	if err := c.BodyParser(&req); err != nil || req.Label == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "label is required"})
	}
	ctx := context.Background()
	settingsID, err := h.settingsID(ctx, c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "settings not found"})
	}
	now := time.Now()
	var f fieldRow
	err = h.db.QueryRow(ctx,
		`INSERT INTO company_custom_field
		 (label, field_type, entity_type, required, copy_on_repeat,
		  company_settings_id, created_at, updated_at, "order")
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$7,0) RETURNING `+columns,
		req.Label, req.FieldType, req.EntityType, req.Required,
		req.CopyOnRepeat, settingsID, now).Scan(
		&f.ID, &f.Label, &f.FieldType, &f.EntityType, &f.Required,
		&f.CopyOnRepeat, &f.SettingsID, &f.CreatedAt, &f.UpdatedAt, &f.Order)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	for _, opt := range req.Options {
		_, _ = h.db.Exec(ctx,
			`INSERT INTO company_custom_field_options (field_id, option_value) VALUES ($1,$2)`, f.ID, opt)
	}
	return c.Status(fiber.StatusCreated).JSON(h.toJSON(ctx, f))
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	id := c.Params("id")
	allowed := map[string]string{
		"label": "label", "fieldType": "field_type", "entityType": "entity_type",
		"required": "required", "copyOnRepeat": "copy_on_repeat", "order": `"order"`,
	}
	setParts, args := []string{}, []interface{}{}
	for k, v := range req {
		if k == "options" {
			continue
		}
		if col, ok := allowed[k]; ok {
			setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
			args = append(args, v)
		}
	}
	if opts, ok := req["options"].([]interface{}); ok {
		_, _ = h.db.Exec(ctx, `DELETE FROM company_custom_field_options WHERE field_id=$1`, id)
		for _, o := range opts {
			if s, ok := o.(string); ok {
				_, _ = h.db.Exec(ctx,
					`INSERT INTO company_custom_field_options (field_id, option_value) VALUES ($1,$2)`, id, s)
			}
		}
	}
	if len(setParts) == 0 && req["options"] == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	setParts = append(setParts, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now(), id)
	var f fieldRow
	err := h.db.QueryRow(ctx,
		`UPDATE company_custom_field SET `+joinParts(setParts)+` WHERE id=$`+strconv.Itoa(len(args))+
			` RETURNING `+columns, args...).Scan(
		&f.ID, &f.Label, &f.FieldType, &f.EntityType, &f.Required,
		&f.CopyOnRepeat, &f.SettingsID, &f.CreatedAt, &f.UpdatedAt, &f.Order)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "custom field not found"})
	}
	return c.JSON(h.toJSON(ctx, f))
}

func joinParts(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}

func (h *Handler) reorder(c *fiber.Ctx) error {
	var ids []int64
	if err := c.BodyParser(&ids); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	for i, id := range ids {
		_, _ = h.db.Exec(ctx,
			`UPDATE company_custom_field SET "order"=$1, updated_at=NOW() WHERE id=$2`, i+1, id)
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ctx := context.Background()
	id := c.Params("id")
	_, _ = h.db.Exec(ctx, `DELETE FROM company_custom_field_options WHERE field_id=$1`, id)
	ct, err := h.db.Exec(ctx, `DELETE FROM company_custom_field WHERE id=$1`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "custom field not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
