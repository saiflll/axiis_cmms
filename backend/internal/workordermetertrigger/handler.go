// Package workordermetertrigger menangani endpoint di bawah
// /work-order-meter-triggers. Kolom nyata mengikuti tabel DB.
package workordermetertrigger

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
	g := r.Group("/work-order-meter-triggers", middleware.JWTProtected(h.cfg))
	g.Get("/meter/:id", h.byMeter)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, name, description, trigger_condition, value, recurrent,
	wait_before, meter_id, asset_id, company_id, created_at, updated_at`

func scanTrigger(s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var name, desc, cond *string
	var value *float64
	var recurrent *bool
	var waitBefore *int64
	var meterID, assetID, companyID *int64
	var createdAt, updatedAt time.Time
	if err := s.Scan(&id, &name, &desc, &cond, &value, &recurrent,
		&waitBefore, &meterID, &assetID, &companyID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	strVal := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	return fiber.Map{
		"id": id, "name": strVal(name), "description": strVal(desc),
		"triggerCondition": strVal(cond), "value": value, "recurrent": recurrent,
		"waitBefore": waitBefore, "meterId": meterID, "assetId": assetID,
		"companyId": companyID, "createdAt": createdAt, "updatedAt": updatedAt,
	}, nil
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	m, err := scanTrigger(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM work_order_meter_trigger WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "trigger not found"})
	}
	return c.JSON(m)
}

func (h *Handler) byMeter(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM work_order_meter_trigger WHERE meter_id=$1 ORDER BY id ASC`,
		c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		m, err := scanTrigger(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Name             string  `json:"name"`
		Description      string  `json:"description"`
		TriggerCondition string  `json:"triggerCondition"`
		Value            float64 `json:"value"`
		Recurrent        *bool   `json:"recurrent"`
		WaitBefore       *int64  `json:"waitBefore"`
		MeterID          *int64  `json:"meterId"`
		AssetID          *int64  `json:"assetId"`
		Threshold        float64 `json:"threshold"`
	}
	if err := c.BodyParser(&req); err != nil || req.MeterID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "meterId is required"})
	}
	if req.Value == 0 {
		req.Value = req.Threshold
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	m, err := scanTrigger(h.db.QueryRow(context.Background(),
		`INSERT INTO work_order_meter_trigger
		 (name, description, trigger_condition, value, recurrent, wait_before,
		  meter_id, asset_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10) RETURNING `+columns,
		req.Name, req.Description, req.TriggerCondition, req.Value, req.Recurrent,
		req.WaitBefore, req.MeterID, req.AssetID, companyID, now))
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
		"name": "name", "description": "description",
		"triggerCondition": "trigger_condition", "value": "value",
		"recurrent": "recurrent", "waitBefore": "wait_before",
		"threshold": "value", "meterId": "meter_id", "assetId": "asset_id",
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
	args = append(args, time.Now(), c.Params("id"))
	m, err := scanTrigger(h.db.QueryRow(context.Background(),
		`UPDATE work_order_meter_trigger SET `+strings.Join(setParts, ", ")+
			` WHERE id=$`+strconv.Itoa(len(args))+` RETURNING `+columns, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "trigger not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM work_order_meter_trigger WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "trigger not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
