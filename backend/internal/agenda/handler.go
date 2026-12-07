// Package agenda menyediakan endpoint agenda terjadwal (Preventive Maintenance)
// dan kartu laporan (report card) untuk halaman To Do / Agenda.
//
// Konsep:
//   - Agenda PM  : plan Preventive Maintenance yang punya jadwal (due_date +
//     frequency_days). Ditampilkan di kalender sebagai event
//     oranye (warna signature pilar PREVENTIVE).
//   - Agenda Internal : To Do (todo_list) — agenda internal berulang, hijau muda.
//   - Work Order Todo : To Do dengan kategori 'WORK_ORDER' — agenda yang
//     terkait Work Order, warna berbeda dari agenda internal.
//
// Report card merangkum KPI per bulan: jumlah agenda per jenis, WO per pilar,
// tingkat penyelesaian, dan jam kerja tercatat.
package agenda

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
	g := r.Group("/agenda", middleware.JWTProtected(h.cfg))
	// Agenda bulan ini: PM terjadwal + to do.
	g.Get("/month", h.month)
	// Kartu laporan bulanan.
	g.Get("/report-card", h.reportCard)
}

type agendaItem struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"` // PM | TODO | WO | REQUEST
	Title     string  `json:"title"`
	Notes     string  `json:"notes"`
	PIC       *string `json:"pic"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	DueDate   *string `json:"dueDate"`
	AssetID   *int64  `json:"assetId"`
	AssetName *string `json:"assetName"`
	PMID      *int64  `json:"pmId"`
	Frequency *int    `json:"frequencyDays"`
	Priority  *int    `json:"priority"`
	CreatedBy *int64  `json:"createdBy"`
	Status    *string `json:"status,omitempty"`
	Type      *string `json:"type,omitempty"`
}

// month mengembalikan agenda bulan yang diminta.
// Query: ?year=2026&month=10
func (h *Handler) month(c *fiber.Ctx) error {
	ctx := context.Background()
	year := c.QueryInt("year", time.Now().Year())
	month := c.QueryInt("month", int(time.Now().Month())+1)
	if month < 1 || month > 12 {
		month = int(time.Now().Month()) + 1
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)

	items := []agendaItem{}

	// 1. Agenda PM: plan yang jatuh tempo di bulan ini.
	rows, err := h.db.Query(ctx,
		`SELECT p.id, COALESCE(p.name,''), COALESCE(p.description,''), p.due_date,
			p.frequency_days, p.priority, p.asset_id, a.name, p.created_by
		 FROM preventive_maintenance p
		 LEFT JOIN asset a ON a.id = p.asset_id
		 WHERE p.company_id = $1 AND p.due_date >= $2 AND p.due_date < $3
		 ORDER BY p.due_date ASC`, companyID, start, end)
	if err == nil {
		for rows.Next() {
			var it agendaItem
			var due *time.Time
			var assetName *string
			if err := rows.Scan(&it.ID, &it.Title, &it.Notes, &due, &it.Frequency,
				&it.Priority, &it.AssetID, &assetName, &it.CreatedBy); err != nil {
				continue
			}
			it.Kind = "PM"
			it.AssetName = assetName
			if due != nil {
				d := due.Format("2006-01-02")
				it.DueDate = &d
				it.StartDate = d
				it.EndDate = d
			}
			items = append(items, it)
		}
		rows.Close()
	}

	// 2. Agenda To Do: rentang hari yang beririsan dengan bulan ini.
	rows, err = h.db.Query(ctx,
		`SELECT t.id, COALESCE(t.uraian,''), COALESCE(t.note,''), t.pic,
			COALESCE(t.start_date, t.due_date), COALESCE(t.end_date, t.due_date, t.start_date),
			t.due_date
		 FROM todo_list t
		 WHERE t.company_id = $1
		   AND COALESCE(t.start_date, t.due_date) < $3
		   AND COALESCE(t.end_date, t.due_date, t.start_date) >= $2
		 ORDER BY 1`, companyID, start, end)
	if err == nil {
		for rows.Next() {
			var it agendaItem
			var s, e *time.Time
			if err := rows.Scan(&it.ID, &it.Title, &it.Notes, &it.PIC, &s, &e, &it.DueDate); err != nil {
				continue
			}
			it.Kind = "TODO"
			if s != nil {
				it.StartDate = s.Format("2006-01-02")
			}
			if e != nil {
				it.EndDate = e.Format("2006-01-02")
			}
			items = append(items, it)
		}
		rows.Close()
	}

	// 3. Work Order terjadwal di bulan ini:
	rows, err = h.db.Query(ctx,
		`SELECT w.id, COALESCE(w.title,''), COALESCE(w.description,''),
			(SELECT COALESCE(NULLIF(TRIM(COALESCE(u.first_name,'')||' '||COALESCE(u.last_name,'')),''), u.email)
			 FROM own_user u WHERE u.id = w.primary_user_id),
			COALESCE(w.estimated_start_date, w.due_date, w.created_at),
			COALESCE(w.due_date, w.estimated_start_date, w.created_at),
			w.asset_id, a.name, w.priority
		 FROM work_order w
		 LEFT JOIN asset a ON a.id = w.asset_id
		 WHERE w.company_id = $1 AND w.archived = false AND w.status != 11
		   AND COALESCE(w.estimated_start_date, w.due_date, w.created_at) >= $2
		   AND COALESCE(w.estimated_start_date, w.due_date, w.created_at) < $3
		 ORDER BY 5 ASC`, companyID, start, end)
	if err == nil {
		for rows.Next() {
			var it agendaItem
			var s, e *time.Time
			var assetName *string
			if err := rows.Scan(&it.ID, &it.Title, &it.Notes, &it.PIC, &s, &e, &it.AssetID, &assetName, &it.Priority); err == nil {
				it.Kind = "WO"
				it.AssetName = assetName
				if s != nil {
					it.StartDate = s.Format("2006-01-02")
				}
				if e != nil {
					it.EndDate = e.Format("2006-01-02")
					d := e.Format("2006-01-02")
					it.DueDate = &d
				}
				items = append(items, it)
			}
		}
		rows.Close()
	}

	// 4. Public Request (Preventive, Corrective, Support) terjadwal/dimulai di bulan ini:
	rows, err = h.db.Query(ctx,
		`SELECT r.id, COALESCE(NULLIF(r.custom_id,''), 'REQ-'||r.id) || ': ' || COALESCE(r.description,''),
			COALESCE(r.action_plan, r.symptoms, ''),
			COALESCE(r.executor_name, r.requester_name, ''),
			COALESCE(r.started_at, r.estimate_date, r.created_at),
			COALESCE(r.completed_at, r.estimate_date, r.started_at, r.created_at),
			r.asset_id, r.asset_name, r.type, r.status
		 FROM public_request r
		 WHERE r.company_id = $1 AND r.status NOT IN ('DITOLAK', 'DIBATALKAN')
		   AND COALESCE(r.started_at, r.estimate_date, r.created_at) >= $2
		   AND COALESCE(r.started_at, r.estimate_date, r.created_at) < $3
		 ORDER BY 5 ASC`, companyID, start, end)
	if err == nil {
		for rows.Next() {
			var it agendaItem
			var s, e *time.Time
			var assetName, reqType, reqStatus *string
			if err := rows.Scan(&it.ID, &it.Title, &it.Notes, &it.PIC, &s, &e, &it.AssetID, &assetName, &reqType, &reqStatus); err == nil {
				it.Kind = "REQUEST"
				it.AssetName = assetName
				it.Type = reqType
				it.Status = reqStatus
				if s != nil {
					it.StartDate = s.Format("2006-01-02")
				}
				if e != nil {
					it.EndDate = e.Format("2006-01-02")
					d := e.Format("2006-01-02")
					it.DueDate = &d
				}
				items = append(items, it)
			}
		}
		rows.Close()
	}

	return c.JSON(fiber.Map{
		"items": items,
		"year":  year,
		"month": month,
		"start": start.Format("2006-01-02"),
		"end":   end.Format("2006-01-02"),
	})
}

// reportCard merangkum KPI bulanan: agenda, Work Order per pilar, dan
// tingkat penyelesaian.
func (h *Handler) reportCard(c *fiber.Ctx) error {
	ctx := context.Background()
	year := c.QueryInt("year", time.Now().Year())
	month := c.QueryInt("month", int(time.Now().Month())+1)
	if month < 1 || month > 12 {
		month = int(time.Now().Month()) + 1
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)

	card := fiber.Map{}

	// Agenda per jenis.
	var pmCount, todoCount int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM preventive_maintenance
		 WHERE company_id=$1 AND due_date >= $2 AND due_date < $3`,
		companyID, start, end).Scan(&pmCount)
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM todo_list
		 WHERE company_id=$1
		   AND COALESCE(start_date, due_date) < $3
		   AND COALESCE(end_date, due_date, start_date) >= $2`,
		companyID, start, end).Scan(&todoCount)
	card["agendaPreventive"] = pmCount
	card["agendaInternal"] = todoCount

	// To Do selesai.
	var todoDone int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM todo_list
		 WHERE company_id=$1 AND UPPER(status)='DONE'
		   AND COALESCE(start_date, due_date) < $3
		   AND COALESCE(end_date, due_date, start_date) >= $2`,
		companyID, start, end).Scan(&todoDone)
	card["agendaInternalDone"] = todoDone
	if todoCount > 0 {
		card["agendaInternalCompletion"] = float64(todoDone) / float64(todoCount) * 100
	} else {
		card["agendaInternalCompletion"] = 0.0
	}

	// Work Order per pilar (6 Pilar CMMS) pada bulan ini.
	byPillar := []fiber.Map{}
	rows, err := h.db.Query(ctx,
		`SELECT UPPER(COALESCE(wo_type,'CORRECTIVE')) AS t, COUNT(*),
			COUNT(*) FILTER (WHERE status=3) AS done
		 FROM work_order
		 WHERE company_id=$1 AND archived=false
		   AND COALESCE(due_date, estimated_start_date, created_at) >= $2
		   AND COALESCE(due_date, estimated_start_date, created_at) < $3
		 GROUP BY 1 ORDER BY 2 DESC`, companyID, start, end)
	if err == nil {
		for rows.Next() {
			var code string
			var total, done int64
			if err := rows.Scan(&code, &total, &done); err == nil {
				byPillar = append(byPillar, fiber.Map{
					"code":  code,
					"total": total,
					"done":  done,
				})
			}
		}
		rows.Close()
	}
	card["workOrdersByPillar"] = byPillar

	// Total Work Order & selesai.
	var woTotal, woDone int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*), COUNT(*) FILTER (WHERE status=3) FROM work_order
		 WHERE company_id=$1 AND archived=false
		   AND COALESCE(due_date, estimated_start_date, created_at) >= $2
		   AND COALESCE(due_date, estimated_start_date, created_at) < $3`,
		companyID, start, end).Scan(&woTotal, &woDone)
	card["workOrdersTotal"] = woTotal
	card["workOrdersDone"] = woDone
	if woTotal > 0 {
		card["workOrdersCompletion"] = float64(woDone) / float64(woTotal) * 100
	} else {
		card["workOrdersCompletion"] = 0.0
	}

	// Jam kerja tercatat.
	var hours float64
	_ = h.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(l.duration),0) FROM labor l
		 JOIN work_order w ON w.id = l.work_order_id
		 WHERE w.company_id=$1 AND l.created_at >= $2 AND l.created_at < $3`,
		companyID, start, end).Scan(&hours)
	card["laborHours"] = hours

	// Preventive PM selesai (WO dari PM yang sudah COMPLETE).
	var pmWoTotal, pmWoDone int64
	_ = h.db.QueryRow(ctx,
		`SELECT COUNT(*), COUNT(*) FILTER (WHERE w.status=3) FROM work_order w
		 WHERE w.company_id=$1 AND w.wo_source='PM'
		   AND COALESCE(w.due_date, w.created_at) >= $2 AND COALESCE(w.due_date, w.created_at) < $3`,
		companyID, start, end).Scan(&pmWoTotal, &pmWoDone)
	card["pmWorkOrders"] = pmWoTotal
	card["pmWorkOrdersDone"] = pmWoDone

	return c.JSON(card)
}
