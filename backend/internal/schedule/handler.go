// Package schedule menangani endpoint di bawah /schedules,
// meniru ScheduleController pada backend Spring Boot asli.
// Schedule menempel pada preventive maintenance.
package schedule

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
	g := r.Group("/schedules", middleware.JWTProtected(h.cfg))
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, frequency, starts_on, ends_on, preventive_maintenance_id`

type Schedule struct {
	ID                int64      `json:"id" db:"id"`
	Frequency         string     `json:"frequency" db:"frequency"`
	StartsOn          *time.Time `json:"startsOn" db:"starts_on"`
	EndsOn            *time.Time `json:"endsOn" db:"ends_on"`
	PreventiveMaintID *int64     `json:"preventiveMaintenanceId" db:"preventive_maintenance_id"`
}

func scanSchedule(s interface{ Scan(...interface{}) error }) (Schedule, error) {
	var sc Schedule
	err := s.Scan(&sc.ID, &sc.Frequency, &sc.StartsOn, &sc.EndsOn, &sc.PreventiveMaintID)
	return sc, err
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	sc, err := scanSchedule(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM schedule WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "schedule not found"})
	}
	return c.JSON(sc)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"frequency": "frequency", "startsOn": "starts_on", "endsOn": "ends_on",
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
	args = append(args, c.Params("id"))

	var sc Schedule
	err := h.db.QueryRow(context.Background(),
		`UPDATE schedule SET `+strings.Join(setParts, ", ")+
			` WHERE id=$`+strconv.Itoa(len(args))+` RETURNING `+columns,
		args...).Scan(&sc.ID, &sc.Frequency, &sc.StartsOn, &sc.EndsOn, &sc.PreventiveMaintID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "schedule not found"})
	}
	return c.JSON(sc)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM schedule WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "schedule not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
