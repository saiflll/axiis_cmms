// Package partquantity menangani endpoint di bawah /part-quantities,
// meniru PartQuantityController pada backend Spring Boot asli.
package partquantity

import (
	"context"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"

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
	g := r.Group("/part-quantities", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
	g.Get("/purchase-order/:id", h.byPurchaseOrder)
	g.Patch("/work-order/:id", h.replaceForWorkOrder)
	g.Patch("/purchase-order/:id", h.replaceForPurchaseOrder)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, quantity, part_id, work_order_id, purchase_order_id, created_at, updated_at`

func scanPQ(s interface{ Scan(...interface{}) error }) (models.PartQuantity, error) {
	var pq models.PartQuantity
	var qty int
	err := s.Scan(&pq.ID, &qty, &pq.PartID, &pq.WorkOrderID,
		&pq.PurchaseOrderID, &pq.CreatedAt, &pq.UpdatedAt)
	pq.Quantity = float64(qty)
	return pq, err
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	pq, err := scanPQ(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM part_quantity WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part quantity not found"})
	}
	return c.JSON(pq)
}

func (h *Handler) listBy(c *fiber.Ctx, col string) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT pq.id, pq.quantity, pq.work_order_id, pq.purchase_order_id,
		 p.id, p.name, p.unit, p.cost, p.description
		 FROM part_quantity pq LEFT JOIN part p ON p.id=pq.part_id
		 WHERE pq.`+col+`=$1 ORDER BY pq.id ASC`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var qty int
		var woID, poID *int64
		var pid *int64
		var pname, punit, pdesc *string
		var pcost *int64
		if err := rows.Scan(&id, &qty, &woID, &poID, &pid, &pname, &punit, &pcost, &pdesc); err != nil {
			continue
		}
		part := fiber.Map{"id": pid, "name": strOrEmpty(pname), "unit": strOrEmpty(punit),
			"cost": pcost, "description": strOrEmpty(pdesc)}
		list = append(list, fiber.Map{"id": id, "quantity": qty, "part": part,
			"workOrderId": woID, "purchaseOrderId": poID})
	}
	return c.JSON(list)
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) byWorkOrder(c *fiber.Ctx) error     { return h.listBy(c, "work_order_id") }
func (h *Handler) byPurchaseOrder(c *fiber.Ctx) error { return h.listBy(c, "purchase_order_id") }

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Quantity        float64 `json:"quantity"`
		PartID          *int64  `json:"partId"`
		WorkOrderID     *int64  `json:"workOrderId"`
		PurchaseOrderID *int64  `json:"purchaseOrderId"`
	}
	if err := c.BodyParser(&req); err != nil || req.PartID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "partId is required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	var pq models.PartQuantity
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO part_quantity (quantity, part_id, work_order_id, purchase_order_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$6) RETURNING `+columns,
		int(req.Quantity), req.PartID, req.WorkOrderID, req.PurchaseOrderID, companyID, now).Scan(
		&pq.ID, &pq.Quantity, &pq.PartID, &pq.WorkOrderID,
		&pq.PurchaseOrderID, &pq.CreatedAt, &pq.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(pq)
}

// replaceMany mengganti seluruh part quantity milik WO/PO.
func (h *Handler) replaceMany(c *fiber.Ctx, col, id string, items []map[string]interface{}, idList []int64) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	now := time.Now()
	if _, err := h.db.Exec(ctx, `DELETE FROM part_quantity WHERE `+col+`=$1`, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "replace failed"})
	}
	for _, partID := range idList {
		_, _ = h.db.Exec(ctx,
			`INSERT INTO part_quantity (quantity, part_id, `+col+`, company_id, created_at, updated_at)
			 VALUES (1,$1,$2,$3,$4,$4)`, partID, id, companyID, now)
	}
	for _, item := range items {
		var partID int64
		if p, ok := item["part"].(map[string]interface{}); ok {
			if f, ok := p["id"].(float64); ok {
				partID = int64(f)
			}
		}
		if partID == 0 {
			if f, ok := item["partId"].(float64); ok {
				partID = int64(f)
			}
		}
		if partID == 0 {
			continue
		}
		qty := 1
		if f, ok := item["quantity"].(float64); ok && f > 0 {
			qty = int(f)
		}
		_, _ = h.db.Exec(ctx,
			`INSERT INTO part_quantity (quantity, part_id, `+col+`, company_id, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$5)`, qty, partID, id, companyID, now)
	}
	return h.listBy(c, col)
}

func (h *Handler) replaceForWorkOrder(c *fiber.Ctx) error {
	var raw []interface{}
	if err := c.BodyParser(&raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	var ids []int64
	var items []map[string]interface{}
	for _, v := range raw {
		switch t := v.(type) {
		case float64:
			ids = append(ids, int64(t))
		case map[string]interface{}:
			items = append(items, t)
		}
	}
	return h.replaceMany(c, "work_order_id", c.Params("id"), items, ids)
}

func (h *Handler) replaceForPurchaseOrder(c *fiber.Ctx) error {
	var raw []interface{}
	if err := c.BodyParser(&raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	var ids []int64
	var items []map[string]interface{}
	for _, v := range raw {
		switch t := v.(type) {
		case float64:
			ids = append(ids, int64(t))
		case map[string]interface{}:
			items = append(items, t)
		}
	}
	return h.replaceMany(c, "purchase_order_id", c.Params("id"), items, ids)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		Quantity *float64 `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil || req.Quantity == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "quantity is required"})
	}
	var pq models.PartQuantity
	err := h.db.QueryRow(context.Background(),
		`UPDATE part_quantity SET quantity=$1, updated_at=NOW() WHERE id=$2 RETURNING `+columns,
		int(*req.Quantity), c.Params("id")).Scan(
		&pq.ID, &pq.Quantity, &pq.PartID, &pq.WorkOrderID,
		&pq.PurchaseOrderID, &pq.CreatedAt, &pq.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part quantity not found"})
	}
	return c.JSON(pq)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM part_quantity WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part quantity not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
