// Package assetdowntime menangani endpoint di bawah /asset-downtimes,
// meniru AssetDowntimeController pada backend Spring Boot asli.
// Tabel nyata memakai starts_on + duration (menit); endsAt dihitung.
package assetdowntime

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
	g := r.Group("/asset-downtimes", middleware.JWTProtected(h.cfg))
	g.Get("/asset/:id", h.byAsset)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, starts_on, duration, asset_id, company_id, created_at, updated_at`

func (h *Handler) toMap(id int64, startsOn *time.Time, duration *int64, assetID, companyID *int64,
	createdAt, updatedAt time.Time) fiber.Map {
	var endsAt *time.Time
	if startsOn != nil && duration != nil {
		e := startsOn.Add(time.Duration(*duration) * time.Minute)
		endsAt = &e
	}
	return fiber.Map{
		"id": id, "startsAt": startsOn, "endsAt": endsAt,
		"duration": duration, "assetId": assetID, "companyId": companyID,
		"createdAt": createdAt, "updatedAt": updatedAt,
	}
}

func (h *Handler) scanRow(s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var startsOn *time.Time
	var duration *int64
	var assetID, companyID *int64
	var createdAt, updatedAt time.Time
	if err := s.Scan(&id, &startsOn, &duration, &assetID, &companyID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	return h.toMap(id, startsOn, duration, assetID, companyID, createdAt, updatedAt), nil
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	m, err := h.scanRow(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM asset_downtime WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "downtime not found"})
	}
	return c.JSON(m)
}

func (h *Handler) byAsset(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM asset_downtime WHERE asset_id=$1 ORDER BY starts_on DESC NULLS LAST`,
		c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		m, err := h.scanRow(rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		StartsOn *time.Time `json:"startsOn"`
		StartsAt *time.Time `json:"startsAt"`
		Duration *int64     `json:"duration"`
		AssetID  *int64     `json:"assetId"`
	}
	if err := c.BodyParser(&req); err != nil || req.AssetID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "assetId is required"})
	}
	starts := req.StartsOn
	if starts == nil {
		starts = req.StartsAt
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	m, err := h.scanRow(h.db.QueryRow(context.Background(),
		`INSERT INTO asset_downtime (starts_on, duration, asset_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$5) RETURNING `+columns,
		starts, req.Duration, req.AssetID, companyID, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req struct {
		EndsAt   *time.Time `json:"endsAt"`
		Duration *int64     `json:"duration"`
		StartsOn *time.Time `json:"startsOn"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	id := c.Params("id")
	if req.Duration == nil && req.EndsAt != nil {
		var starts *time.Time
		_ = h.db.QueryRow(ctx, `SELECT starts_on FROM asset_downtime WHERE id=$1`, id).Scan(&starts)
		if starts != nil {
			d := int64(req.EndsAt.Sub(*starts).Minutes())
			if d < 0 {
				d = 0
			}
			req.Duration = &d
		}
	}
	setParts, args := []string{}, []interface{}{}
	if req.Duration != nil {
		setParts = append(setParts, "duration=$"+strconv.Itoa(len(args)+1))
		args = append(args, *req.Duration)
	}
	if req.StartsOn != nil {
		setParts = append(setParts, "starts_on=$"+strconv.Itoa(len(args)+1))
		args = append(args, *req.StartsOn)
	}
	if len(setParts) == 0 {
		return h.getByID(c)
	}
	setParts = append(setParts, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now(), id)
	m, err := h.scanRow(h.db.QueryRow(ctx,
		`UPDATE asset_downtime SET `+strings.Join(setParts, ", ")+` WHERE id=$`+strconv.Itoa(len(args))+` RETURNING `+columns, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "downtime not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM asset_downtime WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "downtime not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
