// Package preventivemaintenance menangani endpoint di bawah /preventive-maintenances,
// meniru PreventiveMaintenanceController pada backend Spring Boot asli.
package preventivemaintenance

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/enums"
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
	g := r.Group("/preventive-maintenances", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/:id", h.getByID)
	g.Get("/:id/recent-work-orders", h.recentWorkOrders)
	g.Post("/:id/trigger-work-order", h.triggerWorkOrder)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, COALESCE(custom_id,'') AS custom_id, COALESCE(name,'') AS name,
	COALESCE(title,'') AS title, COALESCE(description,'') AS description, priority, due_date,
	estimated_duration, required_signature, asset_id, location_id, primary_user_id, team_id,
	category_id, image_id, schedule_id, estimated_start_date, frequency_days,
	company_id, created_by, created_at, updated_at`

func scanPM(s interface{ Scan(...interface{}) error }) (models.PreventiveMaintenance, error) {
	var p models.PreventiveMaintenance
	err := s.Scan(&p.ID, &p.CustomID, &p.Name, &p.Title, &p.Description, &p.Priority,
		&p.DueDate, &p.EstimatedDuration, &p.RequiredSignature, &p.AssetID, &p.LocationID,
		&p.PrimaryUserID, &p.TeamID, &p.CategoryID, &p.ImageID, &p.ScheduleID,
		&p.EstimatedStartDate, &p.FrequencyDays, &p.CompanyID, &p.CreatedBy,
		&p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// enrichPM melengkapi entitas PM dengan objek bersarang (schedule, asset, location,
// primaryUser, team, category) serta schedule flat yang diharapkan frontend.
func (h *Handler) enrichPM(ctx context.Context, list []models.PreventiveMaintenance) []fiber.Map {
	out := make([]fiber.Map, 0, len(list))
	if len(list) == 0 {
		return out
	}
	userIDs := map[int64]bool{}
	assetIDs := map[int64]bool{}
	locIDs := map[int64]bool{}
	teamIDs := map[int64]bool{}
	catIDs := map[int64]bool{}
	schedIDs := map[int64]bool{}
	for _, p := range list {
		for _, id := range []*int64{p.PrimaryUserID, p.CreatedBy} {
			if id != nil {
				userIDs[*id] = true
			}
		}
		if p.AssetID != nil {
			assetIDs[*p.AssetID] = true
		}
		if p.LocationID != nil {
			locIDs[*p.LocationID] = true
		}
		if p.TeamID != nil {
			teamIDs[*p.TeamID] = true
		}
		if p.CategoryID != nil {
			catIDs[*p.CategoryID] = true
		}
		if p.ScheduleID != nil {
			schedIDs[*p.ScheduleID] = true
		}
	}
	ph := func(ids map[int64]bool) (string, []interface{}) {
		parts, args := []string{}, []interface{}{}
		for id := range ids {
			args = append(args, id)
			parts = append(parts, "$"+strconv.Itoa(len(args)))
		}
		return strings.Join(parts, ","), args
	}
	users := map[int64]fiber.Map{}
	if placeholders, args := ph(userIDs); placeholders != "" {
		if rows, err := h.db.Query(ctx,
			`SELECT id, first_name, last_name FROM own_user WHERE id IN (`+placeholders+`)`, args...); err == nil {
			for rows.Next() {
				var id int64
				var fn, ln string
				if err := rows.Scan(&id, &fn, &ln); err == nil {
					users[id] = fiber.Map{"id": id, "firstName": fn, "lastName": ln}
				}
			}
			rows.Close()
		}
	}
	loadMini := func(table string, ids map[int64]bool) map[int64]fiber.Map {
		m := map[int64]fiber.Map{}
		if placeholders, args := ph(ids); placeholders != "" {
			if rows, err := h.db.Query(ctx,
				`SELECT id, name FROM `+table+` WHERE id IN (`+placeholders+`)`, args...); err == nil {
				for rows.Next() {
					var id int64
					var name string
					if err := rows.Scan(&id, &name); err == nil {
						m[id] = fiber.Map{"id": id, "name": name}
					}
				}
				rows.Close()
			}
		}
		return m
	}
	assets := loadMini("asset", assetIDs)
	for id, mm := range assets {
		var customID *string
		_ = h.db.QueryRow(ctx, `SELECT custom_id FROM asset WHERE id=$1`, id).Scan(&customID)
		if customID != nil {
			mm["customId"] = *customID
		}
		assets[id] = mm
	}
	locations := loadMini("location", locIDs)
	teams := loadMini("team", teamIDs)
	cats := loadMini("work_order_category", catIDs)
	schedules := map[int64]fiber.Map{}
	if placeholders, args := ph(schedIDs); placeholders != "" {
		if rows, err := h.db.Query(ctx,
			`SELECT id, frequency, starts_on, ends_on, recurrence_type, recurrence_based_on, due_date_delay
			 FROM schedule WHERE id IN (`+placeholders+`)`, args...); err == nil {
			for rows.Next() {
				var id int64
				var freq *int
				var startsOn, endsOn *time.Time
				var recType, recBasedOn *string
				var dueDateDelay *int
				if err := rows.Scan(&id, &freq, &startsOn, &endsOn, &recType, &recBasedOn, &dueDateDelay); err == nil {
					sm := fiber.Map{"id": id}
					if freq != nil {
						sm["frequency"] = *freq
					}
					if startsOn != nil {
						sm["startsOn"] = *startsOn
					}
					if endsOn != nil {
						sm["endsOn"] = *endsOn
					}
					if recType != nil {
						sm["recurrenceType"] = *recType
					}
					if recBasedOn != nil {
						sm["recurrenceBasedOn"] = *recBasedOn
					}
					if dueDateDelay != nil {
						sm["dueDateDelay"] = *dueDateDelay
					}
					schedules[id] = sm
				}
			}
			rows.Close()
		}
	}
	// nextWorkOrderDate = due_date (dipakai kolom "Next WO" pada daftar)
	for _, p := range list {
		raw, _ := json.Marshal(p)
		var m fiber.Map
		_ = json.Unmarshal(raw, &m)
		if m == nil {
			m = fiber.Map{}
		}
		if p.PrimaryUserID != nil {
			if u, ok := users[*p.PrimaryUserID]; ok {
				m["primaryUser"] = u
			}
		}
		if p.AssetID != nil {
			if a, ok := assets[*p.AssetID]; ok {
				m["asset"] = a
			}
		}
		if p.LocationID != nil {
			if l, ok := locations[*p.LocationID]; ok {
				m["location"] = l
			}
		}
		if p.TeamID != nil {
			if tv, ok := teams[*p.TeamID]; ok {
				m["team"] = tv
			}
		}
		if p.CategoryID != nil {
			if cv, ok := cats[*p.CategoryID]; ok {
				m["category"] = cv
			}
		}
		if p.ScheduleID != nil {
			if sv, ok := schedules[*p.ScheduleID]; ok {
				m["schedule"] = sv
			}
		}
		m["tasks"] = []interface{}{}
		m["files"] = []interface{}{}
		if p.DueDate != nil {
			m["nextWorkOrderDate"] = *p.DueDate
		}
		out = append(out, m)
	}
	return out
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

type SearchRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Query    string `json:"query"`
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req SearchRequest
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

	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if req.Query != "" {
		where = append(where, "(name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR custom_id ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	query := `SELECT ` + columns + ` FROM preventive_maintenance` + whereStr +
		` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM preventive_maintenance`+whereStr, args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.PreventiveMaintenance{}
	for rows.Next() {
		p, err := scanPM(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, p)
	}
	items := make([]interface{}, 0, len(list))
	for _, v := range h.enrichPM(context.Background(), list) {
		items = append(items, v)
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	p, err := scanPM(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM preventive_maintenance WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "preventive maintenance not found"})
	}
	return c.JSON(h.enrichPM(context.Background(), []models.PreventiveMaintenance{p})[0])
}

// recentWorkOrders meniru GET /preventive-maintenances/{id}/recent-work-orders.
func (h *Handler) recentWorkOrders(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, title, description, status, priority, archived,
			due_date, completed_on, completed_by, asset_id, location_id, assignee_id,
			created_by, created_at, updated_at
		 FROM work_order WHERE parent_preventive_maintenance_id=$1
		 ORDER BY created_at DESC LIMIT 20`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.WorkOrder{}
	for rows.Next() {
		var w models.WorkOrder
		if err := rows.Scan(&w.ID, &w.CustomID, &w.Title, &w.Description, &w.Status,
			&w.Priority, &w.Archived, &w.DueDate, &w.CompletedOn, &w.CompletedBy,
			&w.AssetID, &w.LocationID, &w.PrimaryUserID, &w.CreatedBy,
			&w.CreatedAt, &w.UpdatedAt); err != nil {
			continue
		}
		list = append(list, w)
	}
	return c.JSON(list)
}

// triggerWorkOrder meniru POST /preventive-maintenances/{id}/trigger-work-order:
// membuat work order baru dari template PM.
func (h *Handler) triggerWorkOrder(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"message": "Preventive maintenance berdiri sendiri dan tidak men-generate Work Order"})
}

type IDRef struct {
	ID *int64 `json:"id"`
}

func refID(r *IDRef) *int64 {
	if r == nil {
		return nil
	}
	return r.ID
}

// toPriority menerima priority sebagai angka atau string enum (LOW/MEDIUM/HIGH/NONE).
func toPriority(v interface{}) *int {
	switch t := v.(type) {
	case float64:
		i := int(t)
		return &i
	case int:
		i := t
		return &i
	case string:
		i := enums.IntOrString(enums.PriorityToInt, strings.ToUpper(t), 2)
		return &i
	}
	return nil
}

type CreateRequest struct {
	Name               string      `json:"name"`
	Title              string      `json:"title"`
	Description        string      `json:"description"`
	Priority           interface{} `json:"priority"`
	DueDate            *time.Time  `json:"dueDate"`
	EstimatedStartDate *time.Time  `json:"estimatedStartDate"`
	EstimatedDuration  *int        `json:"estimatedDuration"`
	RequiredSignature  *bool       `json:"requiredSignature"`
	FrequencyDays      *int        `json:"frequencyDays"`
	Asset              *IDRef      `json:"asset"`
	Location           *IDRef      `json:"location"`
	PrimaryUser        *IDRef      `json:"primaryUser"`
	Team               *IDRef      `json:"team"`
	Category           *IDRef      `json:"category"`
	// schedule (flat, sesuai form frontend)
	StartsOn          *time.Time `json:"startsOn"`
	EndsOn            *time.Time `json:"endsOn"`
	RecurrenceType    *string    `json:"recurrenceType"`
	RecurrenceBasedOn *string    `json:"recurrenceBasedOn"`
	Frequency         *int       `json:"frequency"`
	DueDateDelay      *int       `json:"dueDateDelay"`
}

// createSchedule membuat baris schedule untuk PM bila ada tanggal mulai.
func (h *Handler) createSchedule(ctx context.Context, uid int64, freq int, startsOn, endsOn *time.Time, recType, recBasedOn *string, dueDateDelay *int) (*int64, error) {
	if startsOn == nil {
		return nil, nil
	}
	var sid int64
	err := h.db.QueryRow(ctx,
		`INSERT INTO schedule (created_at, updated_at, disabled, frequency, starts_on, ends_on,
		 recurrence_type, recurrence_based_on, due_date_delay, created_by)
		 VALUES (NOW(), NOW(), false, $1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		freq, startsOn, endsOn, recType, recBasedOn, dueDateDelay, uid).Scan(&sid)
	if err != nil {
		return nil, err
	}
	return &sid, nil
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	now := time.Now()

	freq := 30
	if req.FrequencyDays != nil && *req.FrequencyDays > 0 {
		freq = *req.FrequencyDays
	}
	sfreq := freq
	if req.Frequency != nil && *req.Frequency > 0 {
		sfreq = *req.Frequency
	}
	scheduleID, err := h.createSchedule(ctx, uid, sfreq, req.StartsOn, req.EndsOn,
		req.RecurrenceType, req.RecurrenceBasedOn, req.DueDateDelay)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "schedule create failed: " + err.Error()})
	}

	prio := 2
	if p := toPriority(req.Priority); p != nil {
		prio = *p
	}
	estDur := 0
	if req.EstimatedDuration != nil {
		estDur = *req.EstimatedDuration
	}
	reqSig := false
	if req.RequiredSignature != nil {
		reqSig = *req.RequiredSignature
	}

	// PM tanpa jatuh tempo tidak akan pernah dijadwalkan oleh scheduler
	// (dan tidak muncul di kalender). Turunkan dari startsOn / createdAt.
	dueDate := req.DueDate
	if dueDate == nil {
		base := now
		if req.StartsOn != nil {
			base = *req.StartsOn
		}
		d := base
		dueDate = &d
	}

	p, err := scanPM(h.db.QueryRow(ctx,
		`INSERT INTO preventive_maintenance
		 (name, title, description, priority, due_date, estimated_duration, required_signature,
		  asset_id, location_id, primary_user_id, team_id, category_id, schedule_id,
		  estimated_start_date, frequency_days, company_id, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$18)
		 RETURNING `+columns,
		req.Name, req.Title, req.Description, prio, dueDate, estDur, reqSig,
		refID(req.Asset), refID(req.Location), refID(req.PrimaryUser), refID(req.Team), refID(req.Category),
		scheduleID, req.EstimatedStartDate, freq, companyID, uid, now))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(h.enrichPM(ctx, []models.PreventiveMaintenance{p})[0])
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	id := c.Params("id")

	var oldScheduleID *int64
	_ = h.db.QueryRow(ctx, `SELECT schedule_id FROM preventive_maintenance WHERE id=$1`, id).Scan(&oldScheduleID)

	freq := 30
	if req.FrequencyDays != nil && *req.FrequencyDays > 0 {
		freq = *req.FrequencyDays
	}
	sfreq := freq
	if req.Frequency != nil && *req.Frequency > 0 {
		sfreq = *req.Frequency
	}
	scheduleID := oldScheduleID
	if req.StartsOn != nil {
		if oldScheduleID != nil {
			if _, err := h.db.Exec(ctx,
				`UPDATE schedule SET frequency=$1, starts_on=$2, ends_on=$3, recurrence_type=$4,
				 recurrence_based_on=$5, due_date_delay=$6, updated_at=NOW() WHERE id=$7`,
				sfreq, req.StartsOn, req.EndsOn, req.RecurrenceType, req.RecurrenceBasedOn,
				req.DueDateDelay, *oldScheduleID); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "schedule update failed: " + err.Error()})
			}
		} else {
			sid, err := h.createSchedule(ctx, uid, sfreq, req.StartsOn, req.EndsOn,
				req.RecurrenceType, req.RecurrenceBasedOn, req.DueDateDelay)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "schedule create failed: " + err.Error()})
			}
			scheduleID = sid
		}
	}

	prio := 2
	if p := toPriority(req.Priority); p != nil {
		prio = *p
	}
	estDur := 0
	if req.EstimatedDuration != nil {
		estDur = *req.EstimatedDuration
	}
	reqSig := false
	if req.RequiredSignature != nil {
		reqSig = *req.RequiredSignature
	}

	args := []interface{}{
		req.Name, req.Title, req.Description, prio, req.DueDate, estDur, reqSig,
		refID(req.Asset), refID(req.Location), refID(req.PrimaryUser), refID(req.Team),
		refID(req.Category), scheduleID, req.EstimatedStartDate, freq, id,
	}
	whereSQL := "id=$16"
	cWhere := []string{}
	h.companyScope(c, &cWhere, &args)
	if len(cWhere) > 0 {
		whereSQL += " AND " + cWhere[0]
	}
	p, err := scanPM(h.db.QueryRow(ctx,
		`UPDATE preventive_maintenance SET
		  name=$1, title=$2, description=$3, priority=$4, due_date=$5, estimated_duration=$6,
		  required_signature=$7, asset_id=$8, location_id=$9, primary_user_id=$10, team_id=$11,
		  category_id=$12, schedule_id=$13, estimated_start_date=$14, frequency_days=$15, updated_at=NOW()
		 WHERE `+whereSQL+` RETURNING `+columns, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "preventive maintenance not found"})
	}
	return c.JSON(h.enrichPM(ctx, []models.PreventiveMaintenance{p})[0])
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM preventive_maintenance WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "preventive maintenance not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
