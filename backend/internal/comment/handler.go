// Package comment menangani endpoint di bawah /comments,
// meniru CommentController pada backend Spring Boot asli.
package comment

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
	g := r.Group("/comments", middleware.JWTProtected(h.cfg))
	g.Post("/search/:workOrderId", h.search)
	g.Get("/count/:workOrderId", h.count)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, content, work_order_id, user_id, created_at, updated_at`

func scanComment(s interface{ Scan(...interface{}) error }) (models.Comment, error) {
	var cm models.Comment
	err := s.Scan(&cm.ID, &cm.Content, &cm.WorkOrderID, &cm.UserID,
		&cm.CreatedAt, &cm.UpdatedAt)
	return cm, err
}

func (h *Handler) search(c *fiber.Ctx) error {
	woID := c.Params("workOrderId")
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM comment WHERE work_order_id=$1 ORDER BY created_at ASC`, woID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Comment{}
	for rows.Next() {
		cm, err := scanComment(rows)
		if err != nil {
			continue
		}
		list = append(list, cm)
	}
	return c.JSON(list)
}

func (h *Handler) count(c *fiber.Ctx) error {
	var n int64
	err := h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM comment WHERE work_order_id=$1`, c.Params("workOrderId")).Scan(&n)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"count": n})
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	cm, err := scanComment(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM comment WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "comment not found"})
	}
	return c.JSON(cm)
}

type CreateRequest struct {
	Content     string `json:"content"`
	WorkOrderID *int64 `json:"workOrderId"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "content is required"})
	}
	uid := middleware.CurrentUserID(c)
	now := time.Now()

	var cm models.Comment
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO comment (content, work_order_id, user_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4) RETURNING `+columns,
		req.Content, req.WorkOrderID, uid, now).Scan(
		&cm.ID, &cm.Content, &cm.WorkOrderID, &cm.UserID,
		&cm.CreatedAt, &cm.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cm)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	content, ok := req["content"].(string)
	if !ok || content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "content is required"})
	}
	uid := middleware.CurrentUserID(c)
	var cm models.Comment
	err := h.db.QueryRow(context.Background(),
		`UPDATE comment SET content=$1, updated_at=$2 WHERE id=$3 AND user_id=$4
		 RETURNING `+columns,
		content, time.Now(), c.Params("id"), uid).Scan(
		&cm.ID, &cm.Content, &cm.WorkOrderID, &cm.UserID,
		&cm.CreatedAt, &cm.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "comment not found"})
	}
	return c.JSON(cm)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM comment WHERE id=$1 AND user_id=$2`, c.Params("id"), uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "comment not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
