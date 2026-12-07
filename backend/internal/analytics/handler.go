// Package analytics menangani endpoint di bawah /analytics/*,
// meniru controller analytics pada backend Spring Boot asli.
// Bentuk JSON mengikuti kontrak frontend (src/models/owns/analytics/*).
//
// Catatan pemetaan DB:
//   - work_order.status / priority / asset.status disimpan sebagai INTEGER
//     ordinal (lihat internal/enums): status COMPLETE=3,
//     priority NONE=0 LOW=1 MEDIUM=2 HIGH=3.
//   - Durasi (estimated_duration, labor.duration, asset_downtime.duration)
//     diasumsikan dalam MENIT sehingga dikonversi ke jam (/60).
package analytics

import (
	"context"
	"strconv"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/enums"
	"cmms-go/internal/middleware"
	"cmms-go/internal/pillars"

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

// DateRange menampung rentang tanggal dari body frontend {start, end}
// (serta alias startsAt/endsAt untuk kompatibilitas).
type DateRange struct {
	Start  *time.Time `json:"start"`
	End    *time.Time `json:"end"`
	Starts *time.Time `json:"startsAt"`
	Ends   *time.Time `json:"endsAt"`
}

func (h *Handler) Routes(r fiber.Router) {
	jwt := middleware.JWTProtected(h.cfg)

	wo := r.Group("/analytics/work-orders", jwt)
	wo.Post("/complete/overview", h.woCompleteOverview)
	wo.Post("/incomplete/overview", h.woIncompleteOverview)
	wo.Post("/incomplete/priority", h.woIncompleteByPriority)
	wo.Post("/incomplete/statuses", h.woIncompleteByStatus)
	wo.Post("/hours", h.woHours)
	wo.Post("/complete/counts/primaryUser", h.woCompleteByPrimaryUser)
	wo.Post("/complete/counts/completedBy", h.woCompleteByCompletedBy)
	wo.Post("/complete/counts/priority", h.woCompleteByPriority)
	wo.Post("/complete/counts/category", h.woCompleteByCategory)
	wo.Post("/complete/costs-time", h.woCompleteCostsTime)
	wo.Post("/complete/costs/date", h.woCompleteCostsByDate)
	wo.Post("/incomplete/age/assets", h.woIncompleteByAsset)
	wo.Post("/incomplete/age/users", h.woIncompleteByUser)
	wo.Post("/statuses", h.woStatusesByDate)
	wo.Get("/complete/counts/week", h.woCompleteCountsByWeek)
	wo.Get("/complete/time/week", h.woCompleteTimeByWeek)

	asset := r.Group("/analytics/assets", jwt)
	asset.Post("/time-cost", h.assetTimeCost)
	asset.Post("/overview", h.assetOverview)
	asset.Post("/:id<int>/overview", h.assetDetailsOverview)
	asset.Post("/costs/overview", h.assetsCosts)
	asset.Get("/meantimes", h.assetMeantimes)
	asset.Post("/downtimes", h.assetDowntimes)
	asset.Post("/mtbf", h.assetMTBF)
	asset.Post("/downtimes/costs", h.assetDowntimesCosts)
	asset.Post("/downtimes/costs/date", h.assetDowntimesCostsByDate)
	asset.Post("/downtimes/meantime/date", h.assetDowntimesMeantimeByDate)
	asset.Post("/repair-times", h.assetRepairTimes)

	part := r.Group("/analytics/parts", jwt)
	part.Post("/consumptions/overview", h.partConsumptionOverview)
	part.Post("/consumptions/date", h.partConsumptionsByDate)
	part.Post("/consumptions/assets", h.partConsumptionsByAsset)
	part.Post("/consumptions/pareto", h.partConsumptionsByPart)
	part.Post("/consumptions/parts-category", h.partConsumptionsByPartCategory)
	part.Post("/consumptions/work-order-category", h.partConsumptionsByWOCategory)

	req := r.Group("/analytics/requests", jwt)
	req.Post("/overview", h.requestOverview)
	req.Post("/priority", h.requestByPriority)
	req.Post("/cycle-time/date", h.requestCycleTimeByDate)
	req.Post("/received-and-resolved", h.requestReceivedResolved)
	req.Post("/counts/category", h.requestCountsByCategory)

	usr := r.Group("/analytics/users", jwt)
	usr.Get("/me/work-orders/overview", h.userWOOverview)
	usr.Get("/two-weeks/work-orders/:userId", h.userTwoWeeksWorkOrders)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

const completeStatus = 3 // enums: COMPLETE=3

// reqCompanyID mengembalikan company scope: query ?companyId= bila ada,
// selain itu company milik user dari JWT. 0 berarti tanpa filter.
func (h *Handler) reqCompanyID(c *fiber.Ctx) int64 {
	if q := c.Query("companyId"); q != "" {
		if id, err := strconv.ParseInt(q, 10, 64); err == nil && id > 0 {
			return id
		}
	}
	if id := middleware.UserCompanyID(context.Background(), h.db, middleware.CurrentUserID(c)); id != nil {
		return *id
	}
	return 0
}

// companyCond membangun " AND <col>=$n" + arg bila companyID > 0.
func companyCond(col string, companyID int64, args *[]interface{}) string {
	if companyID <= 0 {
		return ""
	}
	*args = append(*args, companyID)
	return " AND " + col + "=$" + strconv.Itoa(len(*args))
}

// bodyRange membaca {start,end} dari body. Default 30 hari terakhir.
func bodyRange(c *fiber.Ctx) (time.Time, time.Time) {
	var req DateRange
	_ = c.BodyParser(&req)
	end := time.Now()
	if req.End != nil {
		end = *req.End
	} else if req.Ends != nil {
		end = *req.Ends
	}
	start := end.AddDate(0, 0, -30)
	if req.Start != nil {
		start = *req.Start
	} else if req.Starts != nil {
		start = *req.Starts
	}
	return start, end
}

// rangeCond filter created_at pada rentang [start,end].
func rangeCond(start, end time.Time, args *[]interface{}) string {
	*args = append(*args, start, end)
	n := len(*args)
	return " AND created_at >= $" + strconv.Itoa(n-1) + " AND created_at <= $" + strconv.Itoa(n)
}

// rangeCondCol filter kolom tanggal lain pada rentang.
func rangeCondCol(col string, start, end time.Time, args *[]interface{}) string {
	*args = append(*args, start, end)
	n := len(*args)
	return " AND " + col + " >= $" + strconv.Itoa(n-1) + " AND " + col + " <= $" + strconv.Itoa(n)
}

func dayStr(t time.Time) string { return t.Format("2006-01-02") }

// fillDays mengembalikan daftar tanggal harian [start,end].
func fillDays(start, end time.Time) []string {
	s, e := dayStr(start), dayStr(end)
	var out []string
	for d := start; ; d = d.AddDate(0, 0, 1) {
		out = append(out, dayStr(d))
		if dayStr(d) == e || dayStr(d) > e || d.After(end.AddDate(0, 0, 1)) {
			break
		}
		_ = s
		if len(out) > 366 {
			break
		}
	}
	return out
}

type assetMini struct {
	ID         int64
	Name       string
	CustomID   string
	LocationID *int64
	ParentID   *int64
}

func (h *Handler) assetMinis(ctx context.Context, companyID int64) map[int64]assetMini {
	m := map[int64]assetMini{}
	args := []interface{}{}
	q := `SELECT id, name, custom_id, location_id, parent_id FROM asset WHERE 1=1` + companyCond("company_id", companyID, &args)
	rows, err := h.db.Query(ctx, q, args...)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var a assetMini
		if err := rows.Scan(&a.ID, &a.Name, &a.CustomID, &a.LocationID, &a.ParentID); err == nil {
			m[a.ID] = a
		}
	}
	return m
}

func assetMap(a assetMini) fiber.Map {
	return fiber.Map{"id": a.ID, "name": a.Name, "customId": a.CustomID,
		"locationId": a.LocationID, "parentId": a.ParentID}
}

type userMini struct {
	ID        int64
	FirstName string
	LastName  string
}

func (h *Handler) userMinis(ctx context.Context, companyID int64) map[int64]userMini {
	m := map[int64]userMini{}
	args := []interface{}{}
	q := `SELECT id, first_name, last_name FROM own_user WHERE 1=1` + companyCond("company_id", companyID, &args)
	rows, err := h.db.Query(ctx, q, args...)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var u userMini
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName); err == nil {
			m[u.ID] = u
		}
	}
	return m
}

func userMap(u userMini) fiber.Map {
	return fiber.Map{"id": u.ID, "firstName": u.FirstName, "lastName": u.LastName, "image": nil}
}

// woCostParts menghitung total biaya (additional + labor + part) untuk
// work order completed dalam scope. Mengembalikan total per WO.
func (h *Handler) woCompletedCostCTE() string {
	return `completed AS (
		SELECT id, completed_on, due_date, priority, category_id,
			primary_user_id, completed_by_id, asset_id
		FROM work_order WHERE status=3 AND archived=false`
}

// ---------------------------------------------------------------------------
// work-orders
// ---------------------------------------------------------------------------

func (h *Handler) woCompleteOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	var total, complete int64
	var compliant int64
	var avgCycle float64
	q := `SELECT COUNT(*),
		COUNT(*) FILTER (WHERE status=3),
		COUNT(*) FILTER (WHERE status=3 AND completed_on IS NOT NULL AND due_date IS NOT NULL AND completed_on <= due_date),
		COALESCE(AVG(EXTRACT(EPOCH FROM (completed_on - created_at))/3600) FILTER (WHERE status=3 AND completed_on IS NOT NULL),0)
		FROM work_order ` + where
	if err := h.db.QueryRow(ctx, q, args...).Scan(&total, &complete, &compliant, &avgCycle); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	// mtta: rata-rata jam dari dibuat sampai selesai (aproksimasi).
	return c.JSON(fiber.Map{"total": total, "complete": complete, "compliant": compliant,
		"avgCycleTime": avgCycle, "mtta": avgCycle})
}

func (h *Handler) woIncompleteOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status!=3` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	var total int64
	var avgAge float64
	q := `SELECT COUNT(*), COALESCE(AVG(EXTRACT(EPOCH FROM (NOW() - created_at))/3600),0)
		FROM work_order ` + where
	if err := h.db.QueryRow(ctx, q, args...).Scan(&total, &avgAge); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"total": total, "averageAge": avgAge})
}

func (h *Handler) woIncompleteByPriority(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status!=3` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	type agg struct {
		count int64
		hours float64
	}
	stats := map[int]*agg{0: {}, 1: {}, 2: {}, 3: {}}
	rows, err := h.db.Query(ctx,
		`SELECT COALESCE(priority,0), COUNT(*), COALESCE(SUM(estimated_duration),0)/60.0
		 FROM work_order `+where+` GROUP BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var p int
		var a agg
		if err := rows.Scan(&p, &a.count, &a.hours); err != nil {
			continue
		}
		if _, ok := stats[p]; !ok {
			stats[p] = &agg{}
		}
		stats[p].count += a.count
		stats[p].hours += a.hours
	}
	mk := func(p int) fiber.Map {
		return fiber.Map{"count": stats[p].count, "estimatedHours": stats[p].hours}
	}
	return c.JSON(fiber.Map{"none": mk(0), "low": mk(1), "medium": mk(2), "high": mk(3)})
}

func (h *Handler) woIncompleteByStatus(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	counts := map[int]int64{}
	var total int64
	rows, err := h.db.Query(ctx,
		`SELECT COALESCE(status,0), COUNT(*) FROM work_order `+where+` GROUP BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var s int
		var n int64
		if err := rows.Scan(&s, &n); err == nil {
			counts[s] = n
			total += n
		}
	}
	out := fiber.Map{"open": counts[0], "inProgress": counts[1],
		"onHold": counts[2], "complete": counts[3], "total": total}
	// Kunci numerik untuk seluruh status (0..11) supaya grafik dashboard
	// ikut menghitung DRAFT/APPROVED/PLANNED/... yang tidak punya kunci legacy.
	for s, n := range counts {
		out[strconv.Itoa(s)] = n
	}
	return c.JSON(out)
}

func (h *Handler) woHours(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	var estimated float64
	if err := h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(estimated_duration),0)/60.0 FROM work_order `+where, args...).Scan(&estimated); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	args2 := []interface{}{}
	where2 := `WHERE 1=1` + companyCond("labor.company_id", companyID, &args2) +
		` AND EXISTS (SELECT 1 FROM work_order wo WHERE wo.id=labor.work_order_id AND wo.status=3 AND wo.archived=false` +
		rangeCondCol("wo.created_at", start, end, &args2) + `)`
	var actual float64
	if err := h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(duration),0)/60.0 FROM labor `+where2, args2...).Scan(&actual); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"estimated": estimated, "actual": actual})
}

func (h *Handler) woCompleteByUserCol(c *fiber.Ctx, col string) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3 AND ` + col + ` IS NOT NULL` +
		companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	users := h.userMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT `+col+`, COUNT(*) FROM work_order `+where+` GROUP BY 1 ORDER BY 2 DESC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			continue
		}
		m := fiber.Map{"id": id, "firstName": "", "lastName": "", "image": nil, "count": n}
		if u, ok := users[id]; ok {
			m["firstName"], m["lastName"] = u.FirstName, u.LastName
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) woCompleteByPrimaryUser(c *fiber.Ctx) error {
	return h.woCompleteByUserCol(c, "primary_user_id")
}

func (h *Handler) woCompleteByCompletedBy(c *fiber.Ctx) error {
	return h.woCompleteByUserCol(c, "completed_by_id")
}

func (h *Handler) woCompleteByPriority(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	counts := map[int]int64{}
	rows, err := h.db.Query(ctx,
		`SELECT COALESCE(priority,0), COUNT(*) FROM work_order `+where+` GROUP BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var p int
		var n int64
		if err := rows.Scan(&p, &n); err == nil {
			counts[p] = n
		}
	}
	out := fiber.Map{}
	for i, name := range enums.PriorityToString {
		out[name] = counts[i]
	}
	return c.JSON(out)
}

func (h *Handler) woCompleteByCategory(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3` + companyCond("wo.company_id", companyID, &args) + rangeCondCol("wo.created_at", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT wo.category_id, c.name, COUNT(*)
		 FROM work_order wo LEFT JOIN work_order_category c ON c.id=wo.category_id `+where+` GROUP BY 1,2 ORDER BY 3 DESC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id *int64
		var name *string
		var n int64
		if err := rows.Scan(&id, &name, &n); err != nil {
			continue
		}
		m := fiber.Map{"count": n}
		if id == nil {
			m["id"], m["name"] = 0, "Uncategorized"
		} else {
			m["id"] = *id
			if name != nil {
				m["name"] = *name
			} else {
				m["name"] = "Uncategorized"
			}
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

// woCostTotals menghitung biaya WO completed dalam scope.
func (h *Handler) woCostTotals(ctx context.Context, companyID int64, start, end time.Time) (additional, labor, part float64, completed int64) {
	args := []interface{}{}
	where := `WHERE archived=false AND status=3` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM work_order `+where, args...).Scan(&completed)

	args2 := []interface{}{}
	w2 := `WHERE include_to_total_cost=true AND EXISTS (SELECT 1 FROM work_order wo WHERE wo.id=additional_cost.work_order_id
		AND wo.status=3 AND wo.archived=false` + companyCond("wo.company_id", companyID, &args2) + rangeCondCol("wo.created_at", start, end, &args2) + `)`
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(cost),0) FROM additional_cost `+w2, args2...).Scan(&additional)

	args3 := []interface{}{}
	w3 := `WHERE EXISTS (SELECT 1 FROM work_order wo WHERE wo.id=labor.work_order_id
		AND wo.status=3 AND wo.archived=false` + companyCond("wo.company_id", companyID, &args3) + rangeCondCol("wo.created_at", start, end, &args3) + `)`
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(duration/60.0*hourly_rate),0) FROM labor `+w3, args3...).Scan(&labor)

	args4 := []interface{}{}
	w4 := `WHERE EXISTS (SELECT 1 FROM work_order wo JOIN part p ON p.id=part_quantity.part_id
		WHERE wo.id=part_quantity.work_order_id AND wo.status=3 AND wo.archived=false` +
		companyCond("wo.company_id", companyID, &args4) + rangeCondCol("wo.created_at", start, end, &args4) + `)`
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id `+w4, args4...).Scan(&part)
	return additional, labor, part, completed
}

func (h *Handler) woCompleteCostsTime(c *fiber.Ctx) error {
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	additional, labor, part, completed := h.woCostTotals(context.Background(), companyID, start, end)
	total := additional + labor + part
	avg := 0.0
	if completed > 0 {
		avg = total / float64(completed)
	}
	var laborTime float64
	args := []interface{}{}
	w := `WHERE EXISTS (SELECT 1 FROM work_order wo WHERE wo.id=labor.work_order_id
		AND wo.status=3 AND wo.archived=false` + companyCond("wo.company_id", companyID, &args) + rangeCondCol("wo.created_at", start, end, &args) + `)`
	_ = h.db.QueryRow(context.Background(),
		`SELECT COALESCE(SUM(duration),0)/60.0 FROM labor `+w, args...).Scan(&laborTime)
	return c.JSON(fiber.Map{"total": total, "average": avg, "additionalCost": additional,
		"laborCost": labor, "partCost": part, "laborTime": laborTime})
}

func (h *Handler) woCompleteCostsByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	type sums struct{ part, additional, labor float64 }
	byDay := map[string]*sums{}
	acc := func(day string) *sums {
		if byDay[day] == nil {
			byDay[day] = &sums{}
		}
		return byDay[day]
	}
	args := []interface{}{}
	w := `WHERE wo.status=3 AND wo.archived=false AND wo.completed_on IS NOT NULL` +
		companyCond("wo.company_id", companyID, &args) + rangeCondCol("wo.completed_on", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT wo.completed_on::date, COALESCE(SUM(ac.cost),0)
		 FROM work_order wo LEFT JOIN additional_cost ac ON ac.work_order_id=wo.id AND ac.include_to_total_cost=true `+w+` GROUP BY 1`, args...)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var d time.Time
			var v float64
			if err := rows.Scan(&d, &v); err == nil {
				acc(dayStr(d)).additional = v
			}
		}
		rows.Close()
	}
	args2 := []interface{}{}
	w2 := `WHERE wo.status=3 AND wo.archived=false AND wo.completed_on IS NOT NULL` +
		companyCond("wo.company_id", companyID, &args2) + rangeCondCol("wo.completed_on", start, end, &args2)
	rows2, err := h.db.Query(ctx,
		`SELECT wo.completed_on::date, COALESCE(SUM(l.duration/60.0*l.hourly_rate),0)
		 FROM work_order wo LEFT JOIN labor l ON l.work_order_id=wo.id `+w2+` GROUP BY 1`, args2...)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var d time.Time
			var v float64
			if err := rows2.Scan(&d, &v); err == nil {
				acc(dayStr(d)).labor = v
			}
		}
		rows2.Close()
	}
	args3 := []interface{}{}
	w3 := `WHERE wo.status=3 AND wo.archived=false AND wo.completed_on IS NOT NULL` +
		companyCond("wo.company_id", companyID, &args3) + rangeCondCol("wo.completed_on", start, end, &args3)
	rows3, err := h.db.Query(ctx,
		`SELECT wo.completed_on::date, COALESCE(SUM(pq.quantity*p.cost),0)
		 FROM work_order wo LEFT JOIN part_quantity pq ON pq.work_order_id=wo.id
		 LEFT JOIN part p ON p.id=pq.part_id `+w3+` GROUP BY 1`, args3...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows3.Close()
	for rows3.Next() {
		var d time.Time
		var v float64
		if err := rows3.Scan(&d, &v); err == nil {
			acc(dayStr(d)).part = v
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		s := byDay[d]
		if s == nil {
			s = &sums{}
		}
		out = append(out, fiber.Map{"date": d, "partCost": s.part,
			"additionalCost": s.additional, "laborCost": s.labor})
	}
	return c.JSON(out)
}

func (h *Handler) woIncompleteByAsset(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status!=3 AND asset_id IS NOT NULL` +
		companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT asset_id, COUNT(*), COALESCE(AVG(EXTRACT(EPOCH FROM (NOW()-created_at))/3600),0)
		 FROM work_order `+where+` GROUP BY 1 ORDER BY 2 DESC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var n int64
		var age float64
		if err := rows.Scan(&id, &n, &age); err != nil {
			continue
		}
		m := fiber.Map{"count": n, "averageAge": age}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"], m["name"] = id, ""
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) woIncompleteByUserCol(c *fiber.Ctx, col string) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status!=3 AND ` + col + ` IS NOT NULL` +
		companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	users := h.userMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT `+col+`, COUNT(*), COALESCE(AVG(EXTRACT(EPOCH FROM (NOW()-created_at))/3600),0)
		 FROM work_order `+where+` GROUP BY 1 ORDER BY 2 DESC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var n int64
		var age float64
		if err := rows.Scan(&id, &n, &age); err != nil {
			continue
		}
		m := fiber.Map{"count": n, "averageAge": age}
		if u, ok := users[id]; ok {
			for k, v := range userMap(u) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) woIncompleteByUser(c *fiber.Ctx) error {
	return h.woIncompleteByUserCol(c, "primary_user_id")
}

func (h *Handler) woStatusesByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE archived=false` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	type counts struct{ o, p, h, f int64 }
	byDay := map[string]*counts{}
	rows, err := h.db.Query(ctx,
		`SELECT created_at::date, COALESCE(status,0), COUNT(*)
		 FROM work_order `+where+` GROUP BY 1,2`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var d time.Time
		var s int
		var n int64
		if err := rows.Scan(&d, &s, &n); err != nil {
			continue
		}
		k := dayStr(d)
		if byDay[k] == nil {
			byDay[k] = &counts{}
		}
		switch s {
		case 0:
			byDay[k].o = n
		case 1:
			byDay[k].p = n
		case 2:
			byDay[k].h = n
		case 3:
			byDay[k].f = n
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		cc := byDay[d]
		if cc == nil {
			cc = &counts{}
		}
		out = append(out, fiber.Map{"date": d, "open": cc.o, "inProgress": cc.p,
			"onHold": cc.h, "complete": cc.f})
	}
	return c.JSON(out)
}

func (h *Handler) woCompleteCountsByWeek(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3 AND completed_on IS NOT NULL
		AND completed_on >= NOW() - INTERVAL '12 weeks'` + companyCond("company_id", companyID, &args)
	type row struct {
		count, compliant, reactive int64
	}
	byWeek := map[string]*row{}
	rows, err := h.db.Query(ctx,
		`SELECT date_trunc('week', completed_on)::date, COUNT(*),
		 COUNT(*) FILTER (WHERE due_date IS NOT NULL AND completed_on <= due_date),
		 COUNT(*) FILTER (WHERE priority=3)
		 FROM work_order `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var d time.Time
		var r row
		if err := rows.Scan(&d, &r.count, &r.compliant, &r.reactive); err == nil {
			byWeek[dayStr(d)] = &r
		}
	}
	out := []fiber.Map{}
	for i := 11; i >= 0; i-- {
		d := dayStr(time.Now().AddDate(0, 0, -7*i))
		// samakan ke awal minggu (Senin)
		t, _ := time.Parse("2006-01-02", d)
		wd := int(t.Weekday())
		if wd == 0 {
			wd = 7
		}
		monday := dayStr(t.AddDate(0, 0, -(wd - 1)))
		r := byWeek[monday]
		if r == nil {
			r = &row{}
		}
		out = append(out, fiber.Map{"date": monday, "count": r.count,
			"compliant": r.compliant, "reactive": r.reactive})
	}
	return c.JSON(out)
}

func (h *Handler) woCompleteTimeByWeek(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	args := []interface{}{}
	where := `WHERE archived=false AND status=3 AND completed_on IS NOT NULL
		AND completed_on >= NOW() - INTERVAL '12 weeks'` + companyCond("company_id", companyID, &args)
	byWeek := map[string]*struct{ total, reactive int64 }{}
	rows, err := h.db.Query(ctx,
		`SELECT date_trunc('week', completed_on)::date, COUNT(*),
		 COUNT(*) FILTER (WHERE priority=3)
		 FROM work_order `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var d time.Time
		var t, r int64
		if err := rows.Scan(&d, &t, &r); err == nil {
			byWeek[dayStr(d)] = &struct{ total, reactive int64 }{t, r}
		}
	}
	out := []fiber.Map{}
	seen := map[string]bool{}
	for i := 11; i >= 0; i-- {
		t, _ := time.Parse("2006-01-02", dayStr(time.Now().AddDate(0, 0, -7*i)))
		wd := int(t.Weekday())
		if wd == 0 {
			wd = 7
		}
		monday := dayStr(t.AddDate(0, 0, -(wd - 1)))
		if seen[monday] {
			continue
		}
		seen[monday] = true
		v := byWeek[monday]
		if v == nil {
			v = &struct{ total, reactive int64 }{}
		}
		out = append(out, fiber.Map{"date": monday, "total": v.total, "reactive": v.reactive})
	}
	return c.JSON(out)
}

// ---------------------------------------------------------------------------
// assets
// ---------------------------------------------------------------------------

func (h *Handler) assetTimeCost(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	w := `WHERE wo.archived=false AND wo.asset_id IS NOT NULL` +
		companyCond("wo.company_id", companyID, &args) + rangeCondCol("wo.created_at", start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT wo.asset_id,
		 COALESCE(SUM((SELECT COALESCE(SUM(l.duration),0) FROM labor l WHERE l.work_order_id=wo.id)),0)/60.0,
		 COALESCE(SUM((SELECT COALESCE(SUM(ac.cost),0) FROM additional_cost ac WHERE ac.work_order_id=wo.id)),0)
		 FROM work_order wo `+w+` GROUP BY 1 ORDER BY 3 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var t, cost float64
		if err := rows.Scan(&id, &t, &cost); err != nil {
			continue
		}
		m := fiber.Map{"time": t, "cost": cost}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) assetDowntimeAgg(ctx context.Context, companyID int64, start, end time.Time, assetID *int64) (events int64, hours float64) {
	args := []interface{}{}
	w := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	if assetID != nil {
		args = append(args, *assetID)
		w += " AND asset_id=$" + strconv.Itoa(len(args))
	}
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*), COALESCE(SUM(duration),0)/60.0 FROM asset_downtime `+w, args...).Scan(&events, &hours)
	return events, hours
}

func (h *Handler) assetOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	events, hours := h.assetDowntimeAgg(ctx, companyID, start, end, nil)
	args := []interface{}{}
	var nAssets int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM asset WHERE 1=1`+companyCond("company_id", companyID, &args), args...).Scan(&nAssets)
	rangeHours := end.Sub(start).Hours()
	if rangeHours <= 0 {
		rangeHours = 24 * 30
	}
	availability := 100.0
	if nAssets > 0 {
		availability = 100 * (1 - hours/(float64(nAssets)*rangeHours))
		if availability < 0 {
			availability = 0
		}
		if availability > 100 {
			availability = 100
		}
	}
	return c.JSON(fiber.Map{"downtime": hours, "availability": availability, "downtimeEvents": events})
}

func (h *Handler) assetDetailsOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	events, hours := h.assetDowntimeAgg(ctx, companyID, start, end, &id)
	mtbf, mttr := 0.0, 0.0
	if events > 0 {
		rangeHours := end.Sub(start).Hours()
		mtbf = (rangeHours - hours) / float64(events)
		mttr = hours / float64(events)
		if mtbf < 0 {
			mtbf = 0
		}
	}
	rangeHours := end.Sub(start).Hours()
	uptime := rangeHours - hours
	if uptime < 0 {
		uptime = 0
	}
	args := []interface{}{id}
	w := `WHERE wo.asset_id=$1` + companyCond("wo.company_id", companyID, &args) + rangeCondCol("wo.created_at", start, end, &args)
	var totalCost float64
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM((SELECT COALESCE(SUM(ac.cost),0) FROM additional_cost ac WHERE ac.work_order_id=wo.id)),0)
		 FROM work_order wo `+w, args...).Scan(&totalCost)
	return c.JSON(fiber.Map{"mtbf": mtbf, "mttr": mttr, "downtime": hours,
		"uptime": uptime, "totalCost": totalCost})
}

func (h *Handler) assetsCosts(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	var rav float64
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(acquisition_cost),0) FROM asset WHERE 1=1`+companyCond("company_id", companyID, &args), args...).Scan(&rav)
	args2 := []interface{}{}
	w2 := `WHERE archived=false` + companyCond("company_id", companyID, &args2) + rangeCond(start, end, &args2)
	var woCosts float64
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM((SELECT COALESCE(SUM(ac.cost),0) FROM additional_cost ac WHERE ac.work_order_id=work_order.id)),0)
		 FROM work_order `+w2, args2...).Scan(&woCosts)
	return c.JSON(fiber.Map{"rav": rav, "totalWOCosts": woCosts, "totalAcquisitionCost": rav})
}

func (h *Handler) assetMeantimes(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	args := []interface{}{}
	q := `SELECT starts_on FROM asset_downtime WHERE starts_on IS NOT NULL` +
		companyCond("company_id", companyID, &args) + ` ORDER BY starts_on`
	rows, err := h.db.Query(ctx, q, args...)
	betweenDowntimes := 0.0
	if err == nil {
		defer rows.Close()
		var prev *time.Time
		var gaps []float64
		for rows.Next() {
			var t time.Time
			if err := rows.Scan(&t); err == nil {
				if prev != nil {
					gaps = append(gaps, t.Sub(*prev).Hours()/24)
				}
				cp := t
				prev = &cp
			}
		}
		if len(gaps) > 0 {
			sum := 0.0
			for _, g := range gaps {
				sum += g
			}
			betweenDowntimes = sum / float64(len(gaps))
		}
	}
	args2 := []interface{}{}
	q2 := `SELECT created_at FROM work_order WHERE 1=1` +
		companyCond("company_id", companyID, &args2) + ` ORDER BY created_at`
	rows2, err := h.db.Query(ctx, q2, args2...)
	betweenMaintenances := 0.0
	if err == nil {
		defer rows2.Close()
		var prev *time.Time
		var gaps []float64
		for rows2.Next() {
			var t time.Time
			if err := rows2.Scan(&t); err == nil {
				if prev != nil {
					gaps = append(gaps, t.Sub(*prev).Hours()/24)
				}
				cp := t
				prev = &cp
			}
		}
		if len(gaps) > 0 {
			sum := 0.0
			for _, g := range gaps {
				sum += g
			}
			betweenMaintenances = sum / float64(len(gaps))
		}
	}
	// MTTR: rata-rata lama perbaikan = rata-rata durasi downtime (menit -> jam).
	args3 := []interface{}{}
	var mttrHours float64
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(AVG(duration),0)/60.0 FROM asset_downtime WHERE duration IS NOT NULL`+
			companyCond("company_id", companyID, &args3), args3...).Scan(&mttrHours)

	args4 := []interface{}{}
	var downtimeCount int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM asset_downtime WHERE 1=1`+
			companyCond("company_id", companyID, &args4), args4...).Scan(&downtimeCount)

	return c.JSON(fiber.Map{
		"betweenDowntimes":    betweenDowntimes,
		"betweenMaintenances": betweenMaintenances,
		"mttrHours":           mttrHours,
		"downtimeCount":       downtimeCount,
	})
}

func (h *Handler) assetDowntimes(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	var total int64
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM asset_downtime `+where, args...).Scan(&total)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT asset_id, COUNT(*) FROM asset_downtime `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			continue
		}
		percent := 0.0
		if total > 0 {
			percent = float64(n) / float64(total) * 100
		}
		m := fiber.Map{"count": n, "percent": percent}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) assetMTBF(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT asset_id, COUNT(*), COALESCE(SUM(duration),0)/60.0
		 FROM asset_downtime `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	rangeHours := end.Sub(start).Hours()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var n int64
		var dh float64
		if err := rows.Scan(&id, &n, &dh); err != nil {
			continue
		}
		mtbf := 0.0
		if n > 0 {
			mtbf = (rangeHours - dh) / float64(n)
			if mtbf < 0 {
				mtbf = 0
			}
		}
		m := fiber.Map{"mtbf": mtbf}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) assetDowntimesCosts(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT asset_id, COALESCE(SUM(duration),0)/60.0,
		 COALESCE(SUM((SELECT COALESCE(SUM(ac.cost),0) FROM additional_cost ac
		   JOIN work_order wo ON wo.id=ac.work_order_id AND wo.asset_id=asset_downtime.asset_id)),0)
		 FROM asset_downtime `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var dur, cost float64
		if err := rows.Scan(&id, &dur, &cost); err != nil {
			continue
		}
		m := fiber.Map{"duration": dur, "workOrdersCosts": cost}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) assetDowntimesCostsByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	type sums struct{ dur, cost float64 }
	byDay := map[string]*sums{}
	args := []interface{}{}
	where := `WHERE starts_on IS NOT NULL` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT starts_on::date, COALESCE(SUM(duration),0)/60.0 FROM asset_downtime `+where+` GROUP BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	for rows.Next() {
		var d time.Time
		var v float64
		if err := rows.Scan(&d, &v); err == nil {
			k := dayStr(d)
			if byDay[k] == nil {
				byDay[k] = &sums{}
			}
			byDay[k].dur = v
		}
	}
	rows.Close()
	args2 := []interface{}{}
	w2 := `WHERE wo.asset_id IS NOT NULL` + companyCond("wo.company_id", companyID, &args2) + rangeCondCol("wo.created_at", start, end, &args2)
	rows2, err := h.db.Query(ctx,
		`SELECT wo.created_at::date,
		 COALESCE(SUM((SELECT COALESCE(SUM(ac.cost),0) FROM additional_cost ac WHERE ac.work_order_id=wo.id)),0)
		 FROM work_order wo `+w2+` GROUP BY 1`, args2...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows2.Close()
	for rows2.Next() {
		var d time.Time
		var v float64
		if err := rows2.Scan(&d, &v); err == nil {
			k := dayStr(d)
			if byDay[k] == nil {
				byDay[k] = &sums{}
			}
			byDay[k].cost = v
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		s := byDay[d]
		if s == nil {
			s = &sums{}
		}
		out = append(out, fiber.Map{"date": d, "duration": s.dur, "workOrdersCosts": s.cost})
	}
	return c.JSON(out)
}

func (h *Handler) assetDowntimesMeantimeByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE starts_on IS NOT NULL` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT starts_on::date, COUNT(*) FROM asset_downtime `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	type dayCount struct {
		date  string
		count int64
	}
	var days []dayCount
	for rows.Next() {
		var d time.Time
		var n int64
		if err := rows.Scan(&d, &n); err == nil {
			days = append(days, dayCount{dayStr(d), n})
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		meantime := 0.0
		for _, dc := range days {
			if dc.date == d && dc.count > 0 {
				meantime = 24.0 / float64(dc.count)
			}
		}
		out = append(out, fiber.Map{"date": d, "meantime": meantime})
	}
	return c.JSON(out)
}

func (h *Handler) assetRepairTimes(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCondCol("starts_on", start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT asset_id, COALESCE(SUM(duration),0)/60.0
		 FROM asset_downtime `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var dur float64
		if err := rows.Scan(&id, &dur); err != nil {
			continue
		}
		m := fiber.Map{"duration": dur}
		if a, ok := assets[id]; ok {
			for k, v := range assetMap(a) {
				m[k] = v
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

// ---------------------------------------------------------------------------
// parts
// ---------------------------------------------------------------------------

func (h *Handler) partConsumptionOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("part_quantity.company_id", companyID, &args) + rangeCondCol("part_quantity.created_at", start, end, &args)
	var total float64
	var count int64
	q := `SELECT COALESCE(SUM(part_quantity.quantity*p.cost),0), COALESCE(SUM(part_quantity.quantity),0)
		FROM part_quantity JOIN part p ON p.id=part_quantity.part_id ` + where
	if err := h.db.QueryRow(ctx, q, args...).Scan(&total, &count); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"totalConsumptionCost": total, "consumedCount": count})
}

func (h *Handler) partConsumptionsByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("part_quantity.company_id", companyID, &args) + rangeCondCol("part_quantity.created_at", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT part_quantity.created_at::date, COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	byDay := map[string]float64{}
	for rows.Next() {
		var d time.Time
		var v float64
		if err := rows.Scan(&d, &v); err == nil {
			byDay[dayStr(d)] = v
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		out = append(out, fiber.Map{"date": d, "cost": byDay[d]})
	}
	return c.JSON(out)
}

func (h *Handler) partConsumptionsByAsset(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE wo.asset_id IS NOT NULL` + companyCond("part_quantity.company_id", companyID, &args) +
		rangeCondCol("part_quantity.created_at", start, end, &args)
	assets := h.assetMinis(ctx, companyID)
	rows, err := h.db.Query(ctx,
		`SELECT wo.asset_id, COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id
		 JOIN work_order wo ON wo.id=part_quantity.work_order_id `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var v float64
		if err := rows.Scan(&id, &v); err != nil {
			continue
		}
		m := fiber.Map{"cost": v}
		if a, ok := assets[id]; ok {
			for k, v2 := range assetMap(a) {
				m[k] = v2
			}
		} else {
			m["id"] = id
		}
		out = append(out, m)
	}
	return c.JSON(out)
}

func (h *Handler) partConsumptionsByPart(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("part_quantity.company_id", companyID, &args) + rangeCondCol("part_quantity.created_at", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT p.id, p.name, p.unit, p.cost, p.description,
		 COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id `+where+` GROUP BY 1,2,3,4,5 ORDER BY 6 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, unit, desc *string
		var cost int64
		var total float64
		if err := rows.Scan(&id, &name, &unit, &cost, &desc, &total); err != nil {
			continue
		}
		m := fiber.Map{"id": id, "unit": strVal(unit), "name": strVal(name),
			"cost": cost, "description": strVal(desc), "cost2": nil, "total": total}
		m["cost"] = total // biaya konsumsi dominan untuk pareto
		_ = cost
		out = append(out, m)
	}
	// samakan: cost = total konsumsi (dipakai chart pareto)
	for _, m := range out {
		m["cost"] = m["total"]
		delete(m, "total")
		delete(m, "cost2")
	}
	return c.JSON(out)
}

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) partConsumptionsByPartCategory(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("part_quantity.company_id", companyID, &args) + rangeCondCol("part_quantity.created_at", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT COALESCE(p.category,'Uncategorized'), COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	idx := int64(1)
	for rows.Next() {
		var name string
		var v float64
		if err := rows.Scan(&name, &v); err != nil {
			continue
		}
		out = append(out, fiber.Map{"id": idx, "name": name, "cost": v})
		idx++
	}
	return c.JSON(out)
}

func (h *Handler) partConsumptionsByWOCategory(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("part_quantity.company_id", companyID, &args) + rangeCondCol("part_quantity.created_at", start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT wc.id, wc.name, COALESCE(SUM(part_quantity.quantity*p.cost),0)
		 FROM part_quantity JOIN part p ON p.id=part_quantity.part_id
		 LEFT JOIN work_order wo ON wo.id=part_quantity.work_order_id
		 LEFT JOIN work_order_category wc ON wc.id=wo.category_id `+where+` GROUP BY 1,2 ORDER BY 3 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id *int64
		var name *string
		var v float64
		if err := rows.Scan(&id, &name, &v); err != nil {
			continue
		}
		if id == nil {
			out = append(out, fiber.Map{"id": 0, "name": "Uncategorized", "cost": v})
		} else {
			out = append(out, fiber.Map{"id": *id, "name": strVal(name), "cost": v})
		}
	}
	return c.JSON(out)
}

// ---------------------------------------------------------------------------
// requests
// ---------------------------------------------------------------------------

func (h *Handler) requestOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	var approved, pending, cancelled int64
	var cycle float64
	// Pengajuan kini memakai tabel public_request (sistem request internal
	// digantikan oleh alur pengajuan terpadu).
	q := `SELECT COUNT(*) FILTER (WHERE work_order_id IS NOT NULL),
		COUNT(*) FILTER (WHERE work_order_id IS NULL AND status NOT IN ('DITOLAK','DIBATALKAN','DITUTUP')),
		COUNT(*) FILTER (WHERE status IN ('DITOLAK','DIBATALKAN','DITUTUP')),
		COALESCE(AVG(EXTRACT(EPOCH FROM (updated_at-created_at))/3600) FILTER (WHERE work_order_id IS NOT NULL),0)
		FROM public_request ` + where
	if err := h.db.QueryRow(ctx, q, args...).Scan(&approved, &pending, &cancelled, &cycle); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	return c.JSON(fiber.Map{"approved": approved, "pending": pending,
		"cancelled": cancelled, "cycleTime": cycle})
}

func (h *Handler) requestByPriority(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	counts := map[int]int64{}
	// Urgensi pengajuan: NORMAL=0, MENDESAK=1, KRITIS=2
	rows, err := h.db.Query(ctx,
		`SELECT COALESCE(CASE urgency WHEN 'NORMAL' THEN 0 WHEN 'MENDESAK' THEN 1 WHEN 'KRITIS' THEN 2 ELSE 0 END,0),
			COUNT(*) FROM public_request `+where+` GROUP BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	for rows.Next() {
		var p int
		var n int64
		if err := rows.Scan(&p, &n); err == nil {
			counts[p] = n
		}
	}
	mk := func(p int) fiber.Map { return fiber.Map{"count": counts[p]} }
	// Pemetaan ke label prioritas FE: none/low/medium/high
	return c.JSON(fiber.Map{"none": mk(0), "low": mk(1), "medium": mk(2), "high": mk(2)})
}

func (h *Handler) requestCycleTimeByDate(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT created_at::date, COALESCE(AVG(EXTRACT(EPOCH FROM (updated_at-created_at))/3600),0)
		 FROM public_request `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	byDay := map[string]float64{}
	for rows.Next() {
		var d time.Time
		var v float64
		if err := rows.Scan(&d, &v); err == nil {
			byDay[dayStr(d)] = v
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		out = append(out, fiber.Map{"date": d, "cycleTime": byDay[d]})
	}
	return c.JSON(out)
}

func (h *Handler) requestReceivedResolved(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("company_id", companyID, &args) + rangeCond(start, end, &args)
	rows, err := h.db.Query(ctx,
		`SELECT created_at::date, COUNT(*), COUNT(*) FILTER (WHERE work_order_id IS NOT NULL)
		 FROM public_request `+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	type rr struct{ received, resolved int64 }
	byDay := map[string]*rr{}
	for rows.Next() {
		var d time.Time
		var a, b int64
		if err := rows.Scan(&d, &a, &b); err == nil {
			byDay[dayStr(d)] = &rr{a, b}
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		v := byDay[d]
		if v == nil {
			v = &rr{}
		}
		out = append(out, fiber.Map{"date": d, "received": v.received, "resolved": v.resolved})
	}
	return c.JSON(out)
}

// pillarName mengembalikan nama pilar kanonik dari kode (atau "Uncategorized").
func pillarName(code string) string {
	if p, ok := pillars.Get(code); ok {
		return p.Name
	}
	return code
}

func (h *Handler) requestCountsByCategory(c *fiber.Ctx) error {
	ctx := context.Background()
	companyID := h.reqCompanyID(c)
	start, end := bodyRange(c)
	args := []interface{}{}
	where := `WHERE 1=1` + companyCond("public_request.company_id", companyID, &args) + rangeCondCol("public_request.created_at", start, end, &args)
	// Pengajuan dikelompokkan per jenis pekerjaan (6 Pilar CMMS).
	rows, err := h.db.Query(ctx,
		`SELECT UPPER(type), COUNT(*) FROM public_request `+where+` GROUP BY 1 ORDER BY 2 DESC LIMIT 50`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id *int64
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			continue
		}
		if id == nil || *id == 0 {
			out = append(out, fiber.Map{"id": 0, "name": "Uncategorized", "count": n})
		} else {
			out = append(out, fiber.Map{"id": *id,
				"name": pillarName(strconv.FormatInt(*id, 10)), "count": n})
		}
	}
	return c.JSON(out)
}

// ---------------------------------------------------------------------------
// users
// ---------------------------------------------------------------------------

func (h *Handler) userWOOverview(c *fiber.Ctx) error {
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	var created, completed int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM work_order WHERE created_by=$1 AND archived=false`, uid).Scan(&created)
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM work_order WHERE completed_by_id=$1 AND status=3 AND archived=false`, uid).Scan(&completed)
	return c.JSON(fiber.Map{"created": created, "completed": completed})
}

func (h *Handler) userTwoWeeksWorkOrders(c *fiber.Ctx) error {
	ctx := context.Background()
	uid, err := strconv.ParseInt(c.Params("userId"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid user"})
	}
	end := time.Now()
	start := end.AddDate(0, 0, -13)
	type cc struct{ created, completed int64 }
	byDay := map[string]*cc{}
	rows, err := h.db.Query(ctx,
		`SELECT created_at::date, COUNT(*) FROM work_order
		 WHERE primary_user_id=$1 AND archived=false AND created_at >= $2 GROUP BY 1`, uid, start)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	for rows.Next() {
		var d time.Time
		var n int64
		if err := rows.Scan(&d, &n); err == nil {
			k := dayStr(d)
			if byDay[k] == nil {
				byDay[k] = &cc{}
			}
			byDay[k].created = n
		}
	}
	rows.Close()
	rows2, err := h.db.Query(ctx,
		`SELECT completed_on::date, COUNT(*) FROM work_order
		 WHERE completed_by_id=$1 AND status=3 AND archived=false AND completed_on >= $2 GROUP BY 1`, uid, start)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows2.Close()
	for rows2.Next() {
		var d time.Time
		var n int64
		if err := rows2.Scan(&d, &n); err == nil {
			k := dayStr(d)
			if byDay[k] == nil {
				byDay[k] = &cc{}
			}
			byDay[k].completed = n
		}
	}
	out := []fiber.Map{}
	for _, d := range fillDays(start, end) {
		v := byDay[d]
		if v == nil {
			v = &cc{}
		}
		out = append(out, fiber.Map{"date": d, "created": v.created, "completed": v.completed})
	}
	return c.JSON(out)
}

// countBy dipertahankan untuk kompatibilitas internal.
func (h *Handler) countBy(c *fiber.Ctx, table, groupCol, statusFilter string) error {
	var req DateRange
	_ = c.BodyParser(&req)
	args := []interface{}{}
	where := "WHERE archived=false" + companyCond("company_id", h.reqCompanyID(c), &args)
	if statusFilter != "" {
		where += " AND " + statusFilter
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT `+groupCol+`, COUNT(*) FROM `+table+` `+where+` GROUP BY `+groupCol, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	result := []fiber.Map{}
	for rows.Next() {
		var label string
		var n int64
		if err := rows.Scan(&label, &n); err != nil {
			continue
		}
		result = append(result, fiber.Map{"label": label, "count": n})
	}
	return c.JSON(result)
}
