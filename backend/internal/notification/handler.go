// Package notification menangani endpoint di bawah /notifications,
// meniru NotificationController pada backend Spring Boot asli.
package notification

import (
	"context"
	"strconv"
	"strings"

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
	g := r.Group("/notifications", middleware.JWTProtected(h.cfg))
	g.Get("/", h.list)
	g.Post("/search", h.search)
	g.Get("/read-all", h.readAll)
	g.Get("/unread-count", h.unreadCount)
	g.Patch("/:id", h.markRead)
	g.Post("/push-token", h.pushToken)
}

const columns = `id, message, seen, notification_type, resource_id, user_id, created_at`

func scanNotification(s interface{ Scan(...interface{}) error }) (models.Notification, error) {
	var n models.Notification
	var typeInt *int
	err := s.Scan(&n.ID, &n.Message, &n.Seen, &typeInt, &n.ResourceID, &n.UserID, &n.CreatedAt)
	if err == nil && typeInt != nil {
		n.Type = "TYPE_" + string(rune('0'+*typeInt))
	}
	return n, err
}

func (h *Handler) list(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM notification WHERE user_id=$1 ORDER BY created_at DESC LIMIT 50`, uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			continue
		}
		list = append(list, n)
	}
	items := make([]interface{}, len(list))
	for i, n := range list {
		items[i] = n
	}
	return c.JSON(pagefmt.Response(items, int64(len(list)), 1, 50))
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req struct {
		Page     int   `json:"page"`
		PageSize int   `json:"pageSize"`
		Seen     *bool `json:"seen"`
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

	uid := middleware.CurrentUserID(c)
	where := []string{"user_id=$1"}
	args := []interface{}{uid}
	if req.Seen != nil {
		where = append(where, "seen=$"+strconv.Itoa(len(args)+1))
		args = append(args, *req.Seen)
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM notification WHERE `+strings.Join(where, " AND ")+
			` ORDER BY created_at DESC LIMIT $`+strconv.Itoa(len(args)+1)+
			` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, req.PageSize, offset)...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			continue
		}
		list = append(list, n)
	}
	items := make([]interface{}, len(list))
	for i, n := range list {
		items[i] = n
	}
	// Total dihitung untuk seluruh hasil filter (bukan panjang halaman ini),
	// supaya infinite scroll di frontend tahu masih ada halaman berikutnya.
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM notification WHERE `+strings.Join(where, " AND "),
		args...).Scan(&total)
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

// readAll meniru GET /notifications/read-all: tandai semua dibaca.
func (h *Handler) readAll(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	_, err := h.db.Exec(context.Background(),
		`UPDATE notification SET seen=true WHERE user_id=$1 AND seen=false`, uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update failed"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) unreadCount(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	var n int64
	if err := h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM notification WHERE user_id=$1 AND seen=false`, uid).Scan(&n); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"count": n})
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	n, err := scanNotification(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM notification WHERE id=$1 AND user_id=$2`,
		c.Params("id"), uid))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "notification not found"})
	}
	return c.JSON(n)
}

// markRead meniru PATCH /notifications/{id}: tandai satu notif dibaca.
func (h *Handler) markRead(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	var n models.Notification
	var typeInt *int
	err := h.db.QueryRow(context.Background(),
		`UPDATE notification SET seen=true WHERE id=$1 AND user_id=$2 RETURNING `+columns,
		c.Params("id"), uid).Scan(
		&n.ID, &n.Message, &n.Seen, &typeInt, &n.ResourceID, &n.UserID, &n.CreatedAt)
	if err == nil && typeInt != nil {
		n.Type = "TYPE_" + string(rune('0'+*typeInt))
	}
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "notification not found"})
	}
	return c.JSON(n)
}

// pushToken meniru POST /notifications/push-token: simpan token push device.
func (h *Handler) pushToken(c *fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.BodyParser(&req); err != nil || req.Token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "token is required"})
	}
	uid := middleware.CurrentUserID(c)
	_, err := h.db.Exec(context.Background(),
		`INSERT INTO push_token (user_id, token) VALUES ($1,$2)
		 ON CONFLICT (user_id, token) DO NOTHING`, uid, req.Token)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "save failed"})
	}
	return c.JSON(fiber.Map{"success": true})
}
