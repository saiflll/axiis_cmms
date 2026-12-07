// Package workload menangani endpoint di bawah /workload,
// meniru WorkloadController pada backend Spring Boot asli.
// Status WO integer (COMPLETE=3); assignee = primary_user_id.
package workload

import (
	"context"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/enums"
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
	g := r.Group("/workload", middleware.JWTProtected(h.cfg))
	g.Get("/overview", h.overview)
	g.Get("/unscheduled", h.unscheduled)
	g.Patch("/work-orders/:id/schedule", h.scheduleWorkOrder)
}

func statusName(v *int) string {
	if v == nil {
		return "OPEN"
	}
	if s, ok := enums.WorkOrderStatusToString[*v]; ok {
		return s
	}
	return "OPEN"
}

type woDTO struct {
	ID               int64
	CustomID         *string
	Title            string
	Status           *int
	EstimatedMinutes int64
	EstStart         *time.Time
	DueDate          *time.Time
	PrimaryUserID    *int64
}

func (h *Handler) fetchOpenWOs(ctx context.Context, companyID int64, userIDs []int64) []woDTO {
	args := []interface{}{}
	where := `WHERE archived=false AND status!=11` + companyCond("company_id", companyID, &args)
	if len(userIDs) > 0 {
		ph := []string{}
		for _, id := range userIDs {
			args = append(args, id)
			ph = append(ph, "$"+strconv.Itoa(len(args)))
		}
		where += " AND primary_user_id IN (" + strings.Join(ph, ",") + ")"
	}
	rows, err := h.db.Query(ctx,
		`SELECT id, custom_id, title, status, COALESCE(estimated_duration,0),
		 COALESCE(estimated_start_date, completed_on, created_at), due_date, primary_user_id
		 FROM work_order `+where+` ORDER BY created_at DESC LIMIT 10000`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []woDTO
	for rows.Next() {
		var w woDTO
		if err := rows.Scan(&w.ID, &w.CustomID, &w.Title, &w.Status,
			&w.EstimatedMinutes, &w.EstStart, &w.DueDate, &w.PrimaryUserID); err == nil {
			out = append(out, w)
		}
	}
	return out
}

func companyCond(col string, companyID int64, args *[]interface{}) string {
	if companyID <= 0 {
		return ""
	}
	*args = append(*args, companyID)
	return " AND " + col + "=$" + strconv.Itoa(len(*args))
}

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func isoVal(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

func woToMap(w woDTO) fiber.Map {
	return fiber.Map{
		"id": w.ID, "customId": strVal(w.CustomID), "title": w.Title,
		"status": statusName(w.Status), "estimatedDuration": w.EstimatedMinutes,
		"estimatedStartDate": isoVal(w.EstStart), "dueDate": isoVal(w.DueDate),
	}
}

// overview: beban kerja per hari per user dalam rentang.
func (h *Handler) overview(c *fiber.Ctx) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	var companyID int64
	if cid := middleware.UserCompanyID(ctx, h.db, uid); cid != nil {
		companyID = *cid
	}
	end := time.Now()
	start := end.AddDate(0, 0, -6)
	if s := c.Query("startDate"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			start = t
		} else if t, err := time.Parse("2006-01-02", s); err == nil {
			start = t
		}
	}
	if s := c.Query("endDate"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			end = t
		} else if t, err := time.Parse("2006-01-02", s); err == nil {
			end = t
		}
	}
	var userIDs []int64
	if s := c.Query("userIds"); s != "" {
		for _, part := range strings.Split(s, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
				userIDs = append(userIDs, id)
			}
		}
	}
	// user dalam scope
	uargs := []interface{}{}
	uwhere := ""
	if companyID > 0 {
		uargs = append(uargs, companyID)
		uwhere = " WHERE company_id=$1"
	}
	if len(userIDs) > 0 {
		ph := []string{}
		for _, id := range userIDs {
			uargs = append(uargs, id)
			ph = append(ph, "$"+strconv.Itoa(len(uargs)))
		}
		if uwhere == "" {
			uwhere = " WHERE "
		} else {
			uwhere += " AND "
		}
		uwhere += "id IN (" + strings.Join(ph, ",") + ")"
	}
	type user struct {
		id        int64
		firstName string
		lastName  string
	}
	var users []user
	rows, err := h.db.Query(ctx,
		`SELECT id, first_name, last_name FROM own_user`+uwhere+` ORDER BY first_name ASC`, uargs...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	for rows.Next() {
		var u user
		if err := rows.Scan(&u.id, &u.firstName, &u.lastName); err == nil {
			users = append(users, u)
		}
	}
	rows.Close()

	wos := h.fetchOpenWOs(ctx, companyID, userIDs)
	const capacityPerDay = 480
	days := []fiber.Map{}
	teamCap, teamAlloc := 0, 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		udays := []fiber.Map{}
		dayCap, dayAlloc := 0, 0
		for _, u := range users {
			// Jangan null: frontend mengiterasi array ini.
			uwos := []fiber.Map{}
			alloc := 0
			for _, w := range wos {
				if w.PrimaryUserID != nil && *w.PrimaryUserID == u.id &&
					w.EstStart != nil && w.EstStart.Format("2006-01-02") == dayStr {
					uwos = append(uwos, woToMap(w))
					alloc += int(w.EstimatedMinutes)
				}
			}
			dayCap += capacityPerDay
			dayAlloc += alloc
			udays = append(udays, fiber.Map{
				"userId": u.id, "fullName": u.firstName + " " + u.lastName,
				"capacityMinutes": capacityPerDay, "allocatedMinutes": alloc,
				"workOrders": uwos,
			})
		}
		teamCap += dayCap
		teamAlloc += dayAlloc
		days = append(days, fiber.Map{
			"date": dayStr, "dayOfWeek": d.Weekday().String(),
			"teamCapacityMinutes": dayCap, "teamAllocatedMinutes": dayAlloc,
			"users": udays,
		})
	}
	if days == nil {
		days = []fiber.Map{}
	}
	return c.JSON(fiber.Map{
		"startDate": start.Format("2006-01-02"), "endDate": end.Format("2006-01-02"),
		"teamCapacityMinutes": teamCap, "teamAllocatedMinutes": teamAlloc,
		"days": days,
	})
}

// unscheduled: WO terbuka tanpa estimated_start_date.
func (h *Handler) unscheduled(c *fiber.Ctx) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	var companyID int64
	if cid := middleware.UserCompanyID(ctx, h.db, uid); cid != nil {
		companyID = *cid
	}
	statusFilter := map[int]bool{}
	if s := c.Query("statuses"); s != "" {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if v, ok := enums.WorkOrderStatusToInt[part]; ok {
				statusFilter[v] = true
			}
		}
	}
	wos := h.fetchOpenWOs(ctx, companyID, nil)
	statusCounts := map[string]int64{}
	var overdue, dueSoon int64
	now := time.Now()
	out := []fiber.Map{}
	for _, w := range wos {
		if w.EstStart != nil {
			continue
		}
		if len(statusFilter) > 0 {
			s := -1
			if w.Status != nil {
				s = *w.Status
			}
			if !statusFilter[s] {
				continue
			}
		}
		name := statusName(w.Status)
		statusCounts[name]++
		if w.DueDate != nil {
			if w.DueDate.Before(now) {
				overdue++
			} else if w.DueDate.Before(now.AddDate(0, 0, 3)) {
				dueSoon++
			}
		}
		out = append(out, woToMap(w))
	}
	if out == nil {
		out = []fiber.Map{}
	}
	return c.JSON(fiber.Map{
		"statusCounts": statusCounts, "overdueCount": overdue,
		"dueSoonCount": dueSoon, "workOrders": out,
	})
}

// scheduleWorkOrder meniru PATCH /workload/work-orders/{id}/schedule.
func (h *Handler) scheduleWorkOrder(c *fiber.Ctx) error {
	var req struct {
		LocalDate         *string `json:"localDate"`
		EstimatedDuration *int64  `json:"estimatedDuration"`
		PrimaryUserID     *int64  `json:"primaryUserId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	ctx := context.Background()
	id := c.Params("id")
	sets, args := []string{}, []interface{}{}
	if req.LocalDate != nil && *req.LocalDate != "" {
		if t, err := time.Parse(time.RFC3339, *req.LocalDate); err == nil {
			sets = append(sets, "estimated_start_date=$"+strconv.Itoa(len(args)+1))
			args = append(args, t)
		} else if t, err := time.Parse("2006-01-02", (*req.LocalDate)[:10]); err == nil {
			sets = append(sets, "estimated_start_date=$"+strconv.Itoa(len(args)+1))
			args = append(args, t)
		}
	}
	if req.EstimatedDuration != nil {
		sets = append(sets, "estimated_duration=$"+strconv.Itoa(len(args)+1))
		args = append(args, *req.EstimatedDuration)
	}
	if req.PrimaryUserID != nil {
		sets = append(sets, "primary_user_id=$"+strconv.Itoa(len(args)+1))
		args = append(args, *req.PrimaryUserID)
	}
	if len(sets) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	sets = append(sets, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now(), id)
	var woID int64
	var estStart *time.Time
	var puID *int64
	err := h.db.QueryRow(ctx,
		`UPDATE work_order SET `+strings.Join(sets, ", ")+` WHERE id=$`+strconv.Itoa(len(args))+
			` RETURNING id, estimated_start_date, primary_user_id`, args...).Scan(&woID, &estStart, &puID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	resp := fiber.Map{"userId": puID, "userFirstName": "", "userLastName": "",
		"estimatedStartDate": isoVal(estStart)}
	if puID != nil {
		var fn, ln string
		if err := h.db.QueryRow(ctx, `SELECT first_name, last_name FROM own_user WHERE id=$1`,
			*puID).Scan(&fn, &ln); err == nil {
			resp["userFirstName"], resp["userLastName"] = fn, ln
		}
	}
	_ = woID
	return c.JSON(resp)
}
