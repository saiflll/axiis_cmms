// Package final menangani endpoint sisa:
// /demo, /shift-configurations.
// Meniru controller-controller terkait pada backend Spring Boot asli.
package remaining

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
	jwt := middleware.JWTProtected(h.cfg)

	demo := r.Group("/demo", jwt)
	demo.Delete("/demo-data", h.deleteDemoData)

	shift := r.Group("/shift-configurations", jwt)
	shift.Get("/users", h.shiftUsers)
	shift.Patch("/user/:userId", h.patchShiftUser)
}

// deleteDemoData meniru DELETE /demo/demo-data.
func (h *Handler) deleteDemoData(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	// Hapus data demo milik company (is_demo=true), tabel utama saja.
	for _, t := range []string{"work_order", "asset", "part", "location"} {
		h.db.Exec(context.Background(),
			`DELETE FROM `+t+` WHERE company_id=$1 AND is_demo=true`, companyID)
	}
	return c.JSON(fiber.Map{"success": true})
}

// shiftUsers meniru GET /shift-configurations/users.
func (h *Handler) shiftUsers(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	rows, err := h.db.Query(context.Background(),
		`SELECT u.id, u.first_name, u.last_name, sc.shift_start, sc.shift_end
		 FROM own_user u LEFT JOIN shift_configuration sc ON sc.user_id=u.id
		 WHERE u.company_id=$1 ORDER BY u.first_name ASC`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var fn, ln string
		var start, end *string
		if err := rows.Scan(&id, &fn, &ln, &start, &end); err != nil {
			continue
		}
		list = append(list, fiber.Map{
			"userId": id, "firstName": fn, "lastName": ln,
			"shiftStart": start, "shiftEnd": end,
		})
	}
	return c.JSON(list)
}

// patchShiftUser meniru PATCH /shift-configurations/user/{userId}.
func (h *Handler) patchShiftUser(c *fiber.Ctx) error {
	var req struct {
		ShiftStart *string `json:"shiftStart"`
		ShiftEnd   *string `json:"shiftEnd"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	userID := c.Params("userId")
	_, err := h.db.Exec(context.Background(),
		`INSERT INTO shift_configuration (user_id, shift_start, shift_end, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$4)
		 ON CONFLICT (user_id) DO UPDATE
		 SET shift_start=COALESCE(EXCLUDED.shift_start, shift_configuration.shift_start),
		     shift_end=COALESCE(EXCLUDED.shift_end, shift_configuration.shift_end),
		     updated_at=EXCLUDED.updated_at`,
		userID, req.ShiftStart, req.ShiftEnd, time.Now())

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update failed"})
	}
	return c.JSON(fiber.Map{"success": true})
}
