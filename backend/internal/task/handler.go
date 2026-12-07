// Package task menangani endpoint di bawah /tasks.
// Baris task menunjuk task_base (label, task_type ordinal); API
// mengembalikan bentuk Task frontend (taskBase nested).
package task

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
	g := r.Group("/tasks", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
	g.Get("/preventive-maintenance/:id", h.byPM)
	g.Patch("/work-order/:id", h.replaceForWorkOrder)
	g.Patch("/preventive-maintenance/:id", h.replaceForPM)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

// TaskType urutan enum TaskType di frontend:
// SUBTASK, NUMBER, TEXT, INSPECTION, MULTIPLE, METER.
var taskTypes = []string{"SUBTASK", "NUMBER", "TEXT", "INSPECTION", "MULTIPLE", "METER"}

func taskTypeToStr(v *int) string {
	if v != nil && *v >= 0 && *v < len(taskTypes) {
		return taskTypes[*v]
	}
	return "TEXT"
}

func taskTypeToInt(s string) int {
	for i, name := range taskTypes {
		if name == s {
			return i
		}
	}
	return 2
}

const columns = `t.id, t.value, t.notes, t.work_order_id,
	t.preventive_maintenance_id::bigint, t.company_id, t.created_at, t.updated_at,
	tb.id, tb.label, tb.task_type`

func scanTask(s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var value, notes *string
	var woID *int64
	var pmID *int64
	var companyID *int64
	var createdAt, updatedAt time.Time
	var baseID *int64
	var label *string
	var baseType *int
	if err := s.Scan(&id, &value, &notes, &woID, &pmID, &companyID,
		&createdAt, &updatedAt, &baseID, &label, &baseType); err != nil {
		return nil, err
	}
	strVal := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	var base interface{}
	if baseID != nil {
		base = fiber.Map{"id": *baseID, "label": strVal(label), "taskType": taskTypeToStr(baseType)}
	}
	return fiber.Map{
		"id": id, "value": strVal(value), "notes": strVal(notes),
		"workOrderId": woID, "preventiveMaintenanceId": pmID,
		"taskBase": base, "images": []interface{}{},
		"createdAt": createdAt, "updatedAt": updatedAt,
	}, nil
}

func (h *Handler) listBy(c *fiber.Ctx, col, id string) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM task t LEFT JOIN task_base tb ON tb.id=t.task_base_id
		 WHERE t.`+col+`=$1 ORDER BY t.id ASC`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		m, err := scanTask(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) fetchByID(c *fiber.Ctx, id string) error {
	m, err := scanTask(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM task t LEFT JOIN task_base tb ON tb.id=t.task_base_id
		 WHERE t.id=$1`, id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}
	return c.JSON(m)
}

func (h *Handler) getByID(c *fiber.Ctx) error { return h.fetchByID(c, c.Params("id")) }

func (h *Handler) byWorkOrder(c *fiber.Ctx) error {
	return h.listBy(c, "work_order_id", c.Params("id"))
}
func (h *Handler) byPM(c *fiber.Ctx) error {
	// preventive_maintenance_id bertipe NUMERIC di DB.
	return h.listBy(c, "preventive_maintenance_id", c.Params("id"))
}

// ensureBase mencari/buat task_base untuk sebuah item.
func (h *Handler) ensureBase(ctx context.Context, companyID *int64, item map[string]interface{}) (int64, error) {
	var base map[string]interface{}
	if b, ok := item["taskBase"].(map[string]interface{}); ok {
		base = b
	}
	var baseID int64
	if base != nil {
		if f, ok := base["id"].(float64); ok && f > 0 {
			baseID = int64(f)
			var exists int64
			if err := h.db.QueryRow(ctx, `SELECT id FROM task_base WHERE id=$1`, baseID).Scan(&exists); err == nil {
				return baseID, nil
			}
		}
	}
	label, _ := item["label"].(string)
	if label == "" && base != nil {
		label, _ = base["label"].(string)
	}
	if label == "" {
		label = "Task"
	}
	ttype := 2
	if base != nil {
		if s, ok := base["taskType"].(string); ok {
			ttype = taskTypeToInt(s)
		}
	}
	now := time.Now()
	err := h.db.QueryRow(ctx,
		`INSERT INTO task_base (label, task_type, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING id`,
		label, ttype, companyID, now).Scan(&baseID)
	return baseID, err
}

func strField(item map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if s, ok := item[k].(string); ok {
			return s
		}
	}
	return ""
}

// replaceMany mengganti seluruh task milik WO/PM dengan daftar baru.
func (h *Handler) replaceMany(c *fiber.Ctx, col, id string) error {
	var items []map[string]interface{}
	if err := c.BodyParser(&items); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	if _, err := h.db.Exec(ctx, `DELETE FROM task WHERE `+col+`=$1`, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "replace failed"})
	}
	now := time.Now()
	for _, item := range items {
		baseID, err := h.ensureBase(ctx, companyID, item)
		if err != nil {
			continue
		}
		val := strField(item, "value")
		notes := strField(item, "notes")
		if col == "work_order_id" {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO task (value, notes, task_base_id, work_order_id, company_id, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$5,$6,$6)`, val, notes, baseID, id, companyID, now)
		} else {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO task (value, notes, task_base_id, preventive_maintenance_id, company_id, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$5,$6,$6)`, val, notes, baseID, id, companyID, now)
		}
	}
	return h.listBy(c, col, id)
}

func (h *Handler) replaceForWorkOrder(c *fiber.Ctx) error {
	return h.replaceMany(c, "work_order_id", c.Params("id"))
}

func (h *Handler) replaceForPM(c *fiber.Ctx) error {
	return h.replaceMany(c, "preventive_maintenance_id", c.Params("id"))
}

func (h *Handler) create(c *fiber.Ctx) error {
	var item map[string]interface{}
	if err := c.BodyParser(&item); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	baseID, err := h.ensureBase(ctx, companyID, item)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	var woID, pmID *int64
	if f, ok := item["workOrderId"].(float64); ok {
		v := int64(f)
		woID = &v
	} else if m, ok := item["workOrder"].(map[string]interface{}); ok {
		if f, ok := m["id"].(float64); ok {
			v := int64(f)
			woID = &v
		}
	}
	if f, ok := item["preventiveMaintenanceId"].(float64); ok {
		v := int64(f)
		pmID = &v
	}
	now := time.Now()
	var id int64
	err = h.db.QueryRow(ctx,
		`INSERT INTO task (value, notes, task_base_id, work_order_id, preventive_maintenance_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$7) RETURNING id`,
		strField(item, "value"), strField(item, "notes"), baseID, woID, pmID, companyID, now).Scan(&id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return h.fetchByID(c, strconv.FormatInt(id, 10))
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	sets, args := []string{}, []interface{}{}
	if v, ok := req["value"].(string); ok {
		sets = append(sets, "value=$"+strconv.Itoa(len(args)+1))
		args = append(args, v)
	}
	if v, ok := req["notes"].(string); ok {
		sets = append(sets, "notes=$"+strconv.Itoa(len(args)+1))
		args = append(args, v)
	}
	if len(sets) == 0 {
		return h.getByID(c)
	}
	sets = append(sets, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now(), c.Params("id"))
	var id int64
	err := h.db.QueryRow(context.Background(),
		`UPDATE task SET `+strings.Join(sets, ", ")+` WHERE id=$`+strconv.Itoa(len(args))+` RETURNING id`,
		args...).Scan(&id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}
	return h.getByID(c)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM task WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
