// Package additionalcost menangani endpoint di bawah /additional-costs,
// meniru AdditionalCostController pada backend Spring Boot asli.
package additionalcost

import (
	"context"
	"fmt"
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
	g := r.Group("/additional-costs", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, description, cost, include_to_total_cost, assigned_to_id, category_id, work_order_id, created_at, updated_at`

func nestedID(m map[string]interface{}) *int64 {
	if m == nil {
		return nil
	}
	switch v := m["id"].(type) {
	case float64:
		id := int64(v)
		return &id
	case int64:
		return &v
	}
	return nil
}

func (h *Handler) scanCost(ctx context.Context, s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var description *string
	var cost int64
	var includeTotal bool
	var assignedToID, categoryID, woID *int64
	var createdAt, updatedAt time.Time

	err := s.Scan(&id, &description, &cost, &includeTotal, &assignedToID, &categoryID, &woID, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	var assigned interface{}
	if assignedToID != nil {
		var fn, ln string
		_ = h.db.QueryRow(ctx, `SELECT first_name, last_name FROM own_user WHERE id=$1`, *assignedToID).Scan(&fn, &ln)
		assigned = fiber.Map{"id": *assignedToID, "firstName": fn, "lastName": ln}
	}

	var cat interface{}
	if categoryID != nil {
		var name string
		_ = h.db.QueryRow(ctx, `SELECT name FROM category WHERE id=$1`, *categoryID).Scan(&name)
		cat = fiber.Map{"id": *categoryID, "name": name}
	}

	descStr := ""
	if description != nil {
		descStr = *description
	}

	return fiber.Map{
		"id":                 id,
		"description":        descStr,
		"cost":               cost,
		"includeToTotalCost": includeTotal,
		"assignedTo":         assigned,
		"category":           cat,
		"workOrderId":        woID,
		"createdAt":          createdAt,
		"updatedAt":          updatedAt,
	}, nil
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	ac, err := h.scanCost(context.Background(), h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM additional_cost WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "cost not found"})
	}
	return c.JSON(ac)
}

func (h *Handler) byWorkOrder(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM additional_cost WHERE work_order_id=$1 ORDER BY created_at ASC`,
		c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		ac, err := h.scanCost(context.Background(), rows)
		if err != nil {
			continue
		}
		list = append(list, ac)
	}
	return c.JSON(list)
}

type costReq struct {
	Description        string                 `json:"description"`
	Cost               interface{}            `json:"cost"`
	IncludeToTotalCost *bool                  `json:"includeToTotalCost"`
	WorkOrderID        *int64                 `json:"workOrderId"`
	WorkOrder          map[string]interface{} `json:"workOrder"`
	AssignedTo         map[string]interface{} `json:"assignedTo"`
	AssignedToID       *int64                 `json:"assignedToId"`
	Category           map[string]interface{} `json:"category"`
	CategoryID         *int64                 `json:"categoryId"`
}

func parseCost(v interface{}) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case int64:
		return val
	case int:
		return int64(val)
	case string:
		var f float64
		_, _ = fmt.Sscanf(strings.TrimSpace(val), "%f", &f)
		return int64(f)
	}
	return 0
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req costReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}

	woID := req.WorkOrderID
	if woID == nil {
		woID = nestedID(req.WorkOrder)
	}
	if woID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "workOrderId is required"})
	}

	assignedID := req.AssignedToID
	if assignedID == nil {
		assignedID = nestedID(req.AssignedTo)
	}

	catID := req.CategoryID
	if catID == nil {
		catID = nestedID(req.Category)
	}

	includeTotal := true
	if req.IncludeToTotalCost != nil {
		includeTotal = *req.IncludeToTotalCost
	}

	costVal := parseCost(req.Cost)

	now := time.Now()
	ac, err := h.scanCost(context.Background(), h.db.QueryRow(context.Background(),
		`INSERT INTO additional_cost (description, cost, include_to_total_cost, assigned_to_id, category_id, work_order_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$7) RETURNING `+columns,
		req.Description, costVal, includeTotal, assignedID, catID, woID, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(ac)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req costReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}

	assignedID := req.AssignedToID
	if assignedID == nil {
		assignedID = nestedID(req.AssignedTo)
	}

	catID := req.CategoryID
	if catID == nil {
		catID = nestedID(req.Category)
	}

	now := time.Now()
	var costParam *int64
	if req.Cost != nil {
		c := parseCost(req.Cost)
		costParam = &c
	}
	ac, err := h.scanCost(context.Background(), h.db.QueryRow(context.Background(),
		`UPDATE additional_cost
		 SET description=COALESCE($1, description),
		     cost=COALESCE($2, cost),
		     include_to_total_cost=COALESCE($3, include_to_total_cost),
		     assigned_to_id=COALESCE($4, assigned_to_id),
		     category_id=COALESCE($5, category_id),
		     updated_at=$6
		 WHERE id=$7 RETURNING `+columns,
		req.Description, costParam, req.IncludeToTotalCost, assignedID, catID, now, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "cost not found"})
	}
	return c.JSON(ac)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM additional_cost WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "cost not found"})
	}
	return c.JSON(fiber.Map{"success": true})
}
