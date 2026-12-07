// Package relation menangani endpoint di bawah /relations.
// Tabel nyata: relation_type, child_id, parent_id, company_id.
package relation

import (
	"context"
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
	g := r.Group("/relations", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, relation_type, child_id, parent_id, company_id, created_at, updated_at`

func scanRelation(s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var relType *string
	var childID, parentID, companyID *int64
	var createdAt, updatedAt time.Time
	if err := s.Scan(&id, &relType, &childID, &parentID, &companyID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	t := ""
	if relType != nil {
		t = *relType
	}
	var parent, child interface{}
	if parentID != nil {
		parent = fiber.Map{"id": *parentID}
	}
	if childID != nil {
		child = fiber.Map{"id": *childID}
	}
	return fiber.Map{"id": id, "relationType": t, "parent": parent, "child": child,
		"createdAt": createdAt, "updatedAt": updatedAt}, nil
}

func nestedID(m map[string]interface{}) *int64 {
	if m == nil {
		return nil
	}
	switch v := m["id"].(type) {
	case float64:
		id := int64(v)
		return &id
	}
	return nil
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	m, err := scanRelation(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM relation WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "relation not found"})
	}
	return c.JSON(m)
}

func (h *Handler) byWorkOrder(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM relation WHERE child_id=$1 OR parent_id=$1 ORDER BY id ASC`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		m, err := scanRelation(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		RelationType string                 `json:"relationType"`
		Type         string                 `json:"type"`
		Parent       map[string]interface{} `json:"parent"`
		Child        map[string]interface{} `json:"child"`
		ParentID     *int64                 `json:"parentId"`
		ChildID      *int64                 `json:"childId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	t := req.RelationType
	if t == "" {
		t = req.Type
	}
	parent := req.ParentID
	if parent == nil {
		parent = nestedID(req.Parent)
	}
	child := req.ChildID
	if child == nil {
		child = nestedID(req.Child)
	}
	if parent == nil || child == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "parent and child are required"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	m, err := scanRelation(h.db.QueryRow(context.Background(),
		`INSERT INTO relation (relation_type, child_id, parent_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$5) RETURNING `+columns,
		t, child, parent, companyID, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		RelationType string `json:"relationType"`
		Type         string `json:"type"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	t := req.RelationType
	if t == "" {
		t = req.Type
	}
	m, err := scanRelation(h.db.QueryRow(context.Background(),
		`UPDATE relation SET relation_type=$1 WHERE id=$2 RETURNING `+columns,
		t, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "relation not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM relation WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "relation not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
