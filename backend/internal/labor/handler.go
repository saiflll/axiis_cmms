// Package labor menangani endpoint di bawah /labors,
// meniru LaborController pada backend Spring Boot asli.
// Tabel nyata: duration (detik), hourly_rate, assigned_to_id,
// time_category_id, status, started_at, work_order_id, company_id.
package labor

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
	g := r.Group("/labors", middleware.JWTProtected(h.cfg))
	g.Get("/work-order/:id", h.byWorkOrder)
	g.Post("/work-order/:id", h.createForWorkOrder)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, duration, hourly_rate, include_to_total_time, logged,
	status, started_at, assigned_to_id, time_category_id, work_order_id,
	company_id, created_at, updated_at`

func statusToStr(s *int) string {
	if s != nil && *s == 1 {
		return "STOPPED"
	}
	return "RUNNING"
}

func statusToInt(s string) *int {
	if s == "STOPPED" {
		v := 1
		return &v
	}
	if s == "RUNNING" {
		v := 0
		return &v
	}
	return nil
}

func (h *Handler) scanLabor(ctx context.Context, s interface{ Scan(...interface{}) error }) (fiber.Map, error) {
	var id int64
	var duration, hourlyRate *int64
	var includeTotal, logged *bool
	var status *int
	var startedAt *time.Time
	var assignedTo, timeCat, woID, companyID *int64
	var createdAt, updatedAt time.Time
	if err := s.Scan(&id, &duration, &hourlyRate, &includeTotal, &logged,
		&status, &startedAt, &assignedTo, &timeCat, &woID, &companyID,
		&createdAt, &updatedAt); err != nil {
		return nil, err
	}
	hours := 0.0
	if duration != nil {
		hours = float64(*duration) / 3600.0
	}
	var assigned interface{}
	if assignedTo != nil {
		var fn, ln string
		_ = h.db.QueryRow(ctx, `SELECT first_name, last_name FROM own_user WHERE id=$1`, *assignedTo).Scan(&fn, &ln)
		assigned = fiber.Map{"id": *assignedTo, "firstName": fn, "lastName": ln}
	}
	var cat interface{}
	if timeCat != nil {
		var name string
		_ = h.db.QueryRow(ctx, `SELECT name FROM category WHERE id=$1`, *timeCat).Scan(&name)
		cat = fiber.Map{"id": *timeCat, "name": name}
	}
	return fiber.Map{
		"id": id, "duration": duration, "hours": hours,
		"hourlyRate": hourlyRate, "includeToTotalTime": includeTotal,
		"logged": logged, "status": statusToStr(status),
		"startedAt": startedAt, "assignedTo": assigned,
		"timeCategory": cat, "timeCategoryId": timeCat, "workOrderId": woID,
		"companyId": companyID, "createdAt": createdAt, "updatedAt": updatedAt,
	}, nil
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM labor WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "labor not found"})
	}
	return c.JSON(m)
}

func (h *Handler) byWorkOrder(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM labor WHERE work_order_id=$1 ORDER BY created_at ASC`,
		c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		m, err := h.scanLabor(context.Background(), rows)
		if err != nil {
			continue
		}
		list = append(list, m)
	}
	return c.JSON(list)
}

type laborReq struct {
	Duration           *int64                 `json:"duration"`
	Hours              *float64               `json:"hours"`
	HourlyRate         *int64                 `json:"hourlyRate"`
	IncludeToTotalTime *bool                  `json:"includeToTotalTime"`
	Logged             *bool                  `json:"logged"`
	Status             string                 `json:"status"`
	StartedAt          *time.Time             `json:"startedAt"`
	AssignedTo         map[string]interface{} `json:"assignedTo"`
	AssignedToID       *int64                 `json:"assignedToId"`
	TimeCategory       map[string]interface{} `json:"timeCategory"`
	TimeCategoryID     *int64                 `json:"timeCategoryId"`
	WorkOrder          map[string]interface{} `json:"workOrder"`
	WorkOrderID        *int64                 `json:"workOrderId"`
}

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

func (h *Handler) insert(c *fiber.Ctx, req laborReq, woID *int64) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	duration := req.Duration
	if duration == nil && req.Hours != nil {
		d := int64(*req.Hours * 3600)
		duration = &d
	}
	if duration == nil {
		d := int64(0)
		duration = &d
	}
	hourlyRate := req.HourlyRate
	if hourlyRate == nil {
		r := int64(0)
		hourlyRate = &r
	}
	includeTotal := req.IncludeToTotalTime
	if includeTotal == nil {
		b := true
		includeTotal = &b
	}
	logged := req.Logged
	if logged == nil {
		b := false
		logged = &b
	}
	assigned := req.AssignedToID
	if assigned == nil {
		assigned = nestedID(req.AssignedTo)
	}
	if assigned == nil {
		assigned = &uid
	}
	timeCat := req.TimeCategoryID
	if timeCat == nil {
		timeCat = nestedID(req.TimeCategory)
	}
	if woID == nil {
		woID = req.WorkOrderID
		if woID == nil {
			woID = nestedID(req.WorkOrder)
		}
	}
	if woID == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "workOrderId is required"})
	}
	now := time.Now()
	m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(),
		`INSERT INTO labor (duration, hourly_rate, include_to_total_time, logged,
		  status, started_at, assigned_to_id, time_category_id, work_order_id,
		  company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11) RETURNING `+columns,
		duration, hourlyRate, includeTotal, logged,
		statusToInt(req.Status), req.StartedAt, assigned, timeCat, woID,
		companyID, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req laborReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	return h.insert(c, req, nil)
}

func (h *Handler) createForWorkOrder(c *fiber.Ctx) error {
	woID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid work order id"})
	}

	// Tangani start=true atau start=false untuk timer work order
	startQuery := c.Query("start")
	if startQuery != "" {
		startBool, _ := strconv.ParseBool(startQuery)
		uid := middleware.CurrentUserID(c)
		companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
		now := time.Now()

		if startBool {
			// Mulai timer: cek apakah ada labor logged=true untuk user & WO ini
			var existingID int64
			var existingStatus *int
			err := h.db.QueryRow(context.Background(),
				`SELECT id, status FROM labor WHERE work_order_id=$1 AND assigned_to_id=$2 AND logged=true LIMIT 1`,
				woID, uid).Scan(&existingID, &existingStatus)
			if err == nil {
				// Sudah ada: ubah status ke RUNNING (0) dan perbarui started_at
				statusRunning := 0
				m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(),
					`UPDATE labor SET status=$1, started_at=$2, updated_at=$2 WHERE id=$3 RETURNING `+columns,
					statusRunning, now, existingID))
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update timer failed"})
				}
				return c.JSON(m)
			}
			// Belum ada: insert baru dengan status RUNNING (0) dan logged=true
			statusRunning := 0
			trueVal := true
			zeroVal := int64(0)
			m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(),
				`INSERT INTO labor (duration, hourly_rate, include_to_total_time, logged,
				  status, started_at, assigned_to_id, time_category_id, work_order_id,
				  company_id, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,NULL,$8,$9,$10,$10) RETURNING `+columns,
				zeroVal, zeroVal, trueVal, trueVal,
				statusRunning, now, uid, woID, companyID, now))
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "start timer failed: " + err.Error()})
			}
			return c.Status(fiber.StatusCreated).JSON(m)
		} else {
			// Stop timer: cari timer yang sedang berjalan
			var existingID int64
			var existingDuration int64
			var startedAt *time.Time
			err := h.db.QueryRow(context.Background(),
				`SELECT id, duration, started_at FROM labor WHERE work_order_id=$1 AND assigned_to_id=$2 AND logged=true ORDER BY updated_at DESC LIMIT 1`,
				woID, uid).Scan(&existingID, &existingDuration, &startedAt)
			if err != nil {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "no running timer found"})
			}

			var elapsed int64
			if startedAt != nil {
				elapsed = int64(now.Sub(*startedAt).Seconds())
				if elapsed < 0 {
					elapsed = 0
				}
			}
			newDuration := existingDuration + elapsed
			statusStopped := 1
			m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(),
				`UPDATE labor SET duration=$1, status=$2, updated_at=$3 WHERE id=$4 RETURNING `+columns,
				newDuration, statusStopped, now, existingID))
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "stop timer failed"})
			}
			return c.JSON(m)
		}
	}

	var req laborReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	return h.insert(c, req, &woID)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req laborReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	sets, args := []string{}, []interface{}{}
	add := func(col string, v interface{}) {
		sets = append(sets, col+"=$"+strconv.Itoa(len(args)+1))
		args = append(args, v)
	}
	if req.Duration != nil {
		add("duration", *req.Duration)
	} else if req.Hours != nil {
		add("duration", int64(*req.Hours*3600))
	}
	if req.HourlyRate != nil {
		add("hourly_rate", *req.HourlyRate)
	}
	if req.IncludeToTotalTime != nil {
		add("include_to_total_time", *req.IncludeToTotalTime)
	}
	if req.Logged != nil {
		add("logged", *req.Logged)
	}
	if req.Status != "" {
		if v := statusToInt(req.Status); v != nil {
			add("status", *v)
		}
	}
	if req.StartedAt != nil {
		add("started_at", *req.StartedAt)
	}
	if a := req.AssignedToID; a != nil {
		add("assigned_to_id", *a)
	} else if a := nestedID(req.AssignedTo); a != nil {
		add("assigned_to_id", *a)
	}
	if tc := req.TimeCategoryID; tc != nil {
		add("time_category_id", *tc)
	} else if tc := nestedID(req.TimeCategory); tc != nil {
		add("time_category_id", *tc)
	}
	if len(sets) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "no fields to update"})
	}
	add("updated_at", time.Now())
	args = append(args, c.Params("id"))
	query := `UPDATE labor SET ` + strings.Join(sets, ", ") + ` WHERE id=$` + strconv.Itoa(len(args)) + ` RETURNING ` + columns
	m, err := h.scanLabor(context.Background(), h.db.QueryRow(context.Background(), query, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "labor not found"})
	}
	return c.JSON(m)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM labor WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "labor not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "deleted"})
}
