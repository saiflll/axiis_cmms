// Package workorder menangani endpoint di bawah /work-orders,
// meniru WorkOrderController pada backend Spring Boot asli.
package workorder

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

func (h *Handler) Routes(r fiber.Router) {
	g := r.Group("/work-orders", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Post("/search/mini", h.searchMini)
	g.Post("/events", h.events)
	g.Get("/asset/:id", h.byAsset)
	g.Get("/location/:id", h.byLocation)
	g.Get("/part/:id", h.byPart)
	g.Get("/urgent", h.urgent)
	g.Patch("/files/:id/add", h.addFiles)
	g.Delete("/files/:woId/:fileId/remove", h.removeFile)
	g.Post("/report/:id/stream", h.reportStream)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Patch("/:id/change-status", h.changeStatus)
	g.Post("/:id/report/send", h.reportSend)
	g.Delete("/:id", h.delete)
}

const woColumns = `id, COALESCE(NULLIF(custom_id,''), 'WO-'||id) AS custom_id, title, COALESCE(description,'') AS description, status, priority, archived,
	due_date, completed_on, completed_by_id, asset_id, location_id, primary_user_id,
	created_by, created_at, updated_at,
	wo_type, wo_source, request_id, pm_id, parent_wo_id,
	estimated_start_date, estimated_duration, required_signature, public_token`

func scanWO(s interface {
	Scan(...interface{}) error
}) (models.WorkOrder, error) {
	var w models.WorkOrder
	var statusInt, priorityInt *int
	err := s.Scan(
		&w.ID, &w.CustomID, &w.Title, &w.Description, &statusInt, &priorityInt,
		&w.Archived, &w.DueDate, &w.CompletedOn, &w.CompletedBy, &w.AssetID,
		&w.LocationID, &w.PrimaryUserID, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt,
		&w.WOType, &w.WOSource, &w.RequestID, &w.PMID, &w.ParentWOID,
		&w.EstimatedStartDate, &w.EstimatedDuration, &w.RequiredSignature,
		&w.PublicToken)
	if err == nil {
		w.Status = models.WorkOrderStatus(enums.StringOrInt(enums.WorkOrderStatusToString, statusInt, "OPEN"))
		w.Priority = enums.StringOrInt(enums.PriorityToString, priorityInt, "NONE")
	}
	return w, err
}

type FilterField struct {
	Field     string        `json:"field"`
	Operation string        `json:"operation"`
	Value     interface{}   `json:"value"`
	Values    []interface{} `json:"values"`
	EnumName  string        `json:"enumName"`
	JoinType  string        `json:"joinType"`
}

// SearchRequest meniru body POST /work-orders/search dengan filter & sort lengkap.
type SearchRequest struct {
	Page         int           `json:"page"`
	PageNum      *int          `json:"pageNum"`
	PageSize     int           `json:"pageSize"`
	Status       string        `json:"status"`
	Priority     string        `json:"priority"`
	Query        string        `json:"query"`
	WOType       string        `json:"woType"`
	SortField    string        `json:"sortField"`
	Direction    string        `json:"direction"`
	FilterFields []FilterField `json:"filterFields"`
	// WOSource menyaring asal Work Order (MANUAL/PM/PUBLIC_REQUEST/REQUEST/FINDING).
	WOSource string `json:"woSource"`
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req SearchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}

	page := 1
	if req.PageNum != nil {
		page = *req.PageNum + 1
	} else if req.Page >= 1 {
		page = req.Page
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	} else if req.PageSize > 500 {
		// Jangan diam-diam reset ke 20: clamp di batas atas agar
		// permintaan besar (mis. ekspor / dropdown) tetap terpakai.
		req.PageSize = 500
	}
	offset := (page - 1) * req.PageSize

	// Security: filter by user's company
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)

	query := `SELECT ` + woColumns + ` FROM work_order WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM work_order WHERE 1=1`
	args := []interface{}{}
	n := 1

	if companyID != nil {
		query += ` AND company_id = $` + itoa(n)
		countQuery += ` AND company_id = $` + itoa(n)
		args = append(args, *companyID)
		n++
	}

	// Filter archived
	archivedSpecified := false
	for _, ff := range req.FilterFields {
		if ff.Field == "archived" {
			archivedSpecified = true
			if b, ok := ff.Value.(bool); ok && b {
				query += ` AND archived = true`
				countQuery += ` AND archived = true`
			} else {
				query += ` AND archived = false`
				countQuery += ` AND archived = false`
			}
			break
		}
	}
	if !archivedSpecified {
		query += ` AND archived = false`
		countQuery += ` AND archived = false`
	}

	// Filter status dari filterFields atau top-level
	statusInts := []int{}
	for _, ff := range req.FilterFields {
		if ff.Field == "status" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					if code, ok := enums.WorkOrderStatusToInt[s]; ok {
						statusInts = append(statusInts, code)
					}
				}
			}
		}
	}
	if len(statusInts) == 0 && req.Status != "" {
		if code, ok := enums.WorkOrderStatusToInt[req.Status]; ok {
			statusInts = append(statusInts, code)
		}
	}
	if len(statusInts) > 0 {
		ph := []string{}
		for _, sInt := range statusInts {
			ph = append(ph, "$"+itoa(n))
			args = append(args, sInt)
			n++
		}
		query += ` AND status IN (` + strings.Join(ph, ",") + `)`
		countQuery += ` AND status IN (` + strings.Join(ph, ",") + `)`
	} else {
		// Tanpa filter status eksplisit: hanya Work Order yang sudah ada
		// keputusannya (disetujui / ditolak / dibatalkan). Work Order berstatus
		// DRAFT (belum disetujui) dan OPEN (belum ada keputusan) disembunyikan
		// dari daftar utama.
		query += ` AND status NOT IN (4, 0)`
		countQuery += ` AND status NOT IN (4, 0)`
	}

	// Filter woSource (asal WO: MANUAL / PUBLIC_REQUEST / REQUEST / PM / FINDING).
	woSource := ""
	for _, ff := range req.FilterFields {
		if ff.Field == "woSource" {
			if s, ok := ff.Value.(string); ok && s != "" {
				woSource = strings.ToUpper(s)
			}
		}
	}
	if woSource == "" {
		woSource = strings.ToUpper(strings.TrimSpace(req.WOSource))
	}
	if woSource != "" {
		query += ` AND UPPER(wo_source) = $` + itoa(n)
		countQuery += ` AND UPPER(wo_source) = $` + itoa(n)
		args = append(args, woSource)
		n++
	}

	// Filter priority dari filterFields atau top-level
	priorityInts := []int{}
	for _, ff := range req.FilterFields {
		if ff.Field == "priority" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					if code, ok := enums.PriorityToInt[strings.ToUpper(s)]; ok {
						priorityInts = append(priorityInts, code)
					}
				}
			}
		}
	}
	if len(priorityInts) == 0 && req.Priority != "" {
		if code, ok := enums.PriorityToInt[strings.ToUpper(req.Priority)]; ok {
			priorityInts = append(priorityInts, code)
		}
	}
	if len(priorityInts) > 0 {
		ph := []string{}
		for _, pInt := range priorityInts {
			ph = append(ph, "$"+itoa(n))
			args = append(args, pInt)
			n++
		}
		query += ` AND priority IN (` + strings.Join(ph, ",") + `)`
		countQuery += ` AND priority IN (` + strings.Join(ph, ",") + `)`
	}

	// Filter woType dari filterFields atau top-level
	woTypes := []string{}
	for _, ff := range req.FilterFields {
		if ff.Field == "woType" || ff.Field == "type" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					woTypes = append(woTypes, strings.ToUpper(s))
				}
			}
		}
	}
	if len(woTypes) == 0 && req.WOType != "" {
		woTypes = append(woTypes, strings.ToUpper(req.WOType))
	}
	if len(woTypes) > 0 {
		ph := []string{}
		for _, wt := range woTypes {
			ph = append(ph, "$"+itoa(n))
			args = append(args, wt)
			n++
		}
		query += ` AND UPPER(wo_type) IN (` + strings.Join(ph, ",") + `)`
		countQuery += ` AND UPPER(wo_type) IN (` + strings.Join(ph, ",") + `)`
	}

	// Filter pencarian teks (query)
	qStr := req.Query
	if qStr == "" {
		for _, ff := range req.FilterFields {
			if (ff.Field == "query" || ff.Field == "title" || ff.Field == "description") && ff.Value != nil {
				if s, ok := ff.Value.(string); ok && s != "" {
					qStr = s
					break
				}
			}
		}
	}
	if qStr != "" {
		clause := ` AND (title ILIKE $` + itoa(n) + ` OR custom_id ILIKE $` + itoa(n) + ` OR ('WO-'||id) ILIKE $` + itoa(n) + ` OR description ILIKE $` + itoa(n) + `)`
		query += clause
		countQuery += clause
		args = append(args, "%"+qStr+"%")
		n++
	}

	// Filter date fields dari filterFields (createdAt, updatedAt, dueDate, completedOn)
	dateFields := []string{"createdAt", "updatedAt", "dueDate", "completedOn"}
	for _, field := range dateFields {
		var geVal, leVal *time.Time
		for _, ff := range req.FilterFields {
			if ff.Field == field && ff.EnumName == "JS_DATE" {
				if ff.Operation == "ge" && ff.Value != nil {
					if t, ok := ff.Value.(string); ok {
						if parsed, err := time.Parse(time.RFC3339, t); err == nil {
							geVal = &parsed
						} else if parsed, err := time.Parse("2006-01-02", t); err == nil {
							geVal = &parsed
						}
					} else if t, ok := ff.Value.(time.Time); ok {
						geVal = &t
					}
				}
				if ff.Operation == "le" && ff.Value != nil {
					if t, ok := ff.Value.(string); ok {
						if parsed, err := time.Parse(time.RFC3339, t); err == nil {
							leVal = &parsed
						} else if parsed, err := time.Parse("2006-01-02", t); err == nil {
							// Add 1 day to include the end date
							endOfDay := parsed.Add(24 * time.Hour)
							leVal = &endOfDay
						}
					} else if t, ok := ff.Value.(time.Time); ok {
						endOfDay := t.Add(24 * time.Hour)
						leVal = &endOfDay
					}
				}
			}
		}
		colMap := map[string]string{
			"createdAt":   "created_at",
			"updatedAt":   "updated_at",
			"dueDate":     "due_date",
			"completedOn": "completed_on",
		}
		col := colMap[field]
		if geVal != nil {
			query += ` AND ` + col + ` >= $` + itoa(n)
			countQuery += ` AND ` + col + ` >= $` + itoa(n)
			args = append(args, *geVal)
			n++
		}
		if leVal != nil {
			query += ` AND ` + col + ` < $` + itoa(n)
			countQuery += ` AND ` + col + ` < $` + itoa(n)
			args = append(args, *leVal)
			n++
		}
	}

	// Hitung total untuk paginasi (menggunakan copy args sebelum LIMIT/OFFSET)
	var total int64
	_ = h.db.QueryRow(context.Background(), countQuery, args...).Scan(&total)

	// Sorting
	sortCol := "created_at"
	switch req.SortField {
	case "customId":
		sortCol = "COALESCE(NULLIF(custom_id,''), 'WO-'||id)"
	case "id":
		sortCol = "id"
	case "title":
		sortCol = "title"
	case "status":
		sortCol = "status"
	case "priority":
		sortCol = "priority"
	case "dueDate":
		sortCol = "due_date"
	case "woType", "type":
		sortCol = "wo_type"
	case "updatedAt":
		sortCol = "updated_at"
	case "createdAt":
		sortCol = "created_at"
	case "asset", "asset.name":
		sortCol = "(SELECT name FROM asset WHERE id = work_order.asset_id)"
	case "assignedTo", "primaryUser.firstName":
		sortCol = "(SELECT first_name FROM users WHERE id = work_order.primary_user_id)"
	}

	dir := "DESC"
	if strings.ToUpper(req.Direction) == "ASC" {
		dir = "ASC"
	}
	query += ` ORDER BY ` + sortCol + ` ` + dir + ` NULLS LAST LIMIT $` + itoa(n) + ` OFFSET $` + itoa(n+1)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed: " + err.Error()})
	}
	defer rows.Close()

	list := []models.WorkOrder{}
	for rows.Next() {
		w, err := scanWO(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed: " + err.Error()})
		}
		list = append(list, w)
	}

	enriched := h.enrichWOs(context.Background(), list)
	items := make([]interface{}, len(enriched))
	for i, w := range enriched {
		items[i] = w
	}
	return c.JSON(pagefmt.Response(items, total, page, req.PageSize))
}

type EventsRequest struct {
	Start        *time.Time    `json:"start"`
	End          *time.Time    `json:"end"`
	FilterFields []FilterField `json:"filterFields"`
}

// events mengembalikan list work order untuk kalender FullCalendar dengan filter status, urgensi, jenis, dan query.
func (h *Handler) events(c *fiber.Ctx) error {
	var req EventsRequest
	_ = c.BodyParser(&req)

	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)

	query := `SELECT ` + woColumns + ` FROM work_order WHERE 1=1`
	args := []interface{}{}
	n := 1
	if companyID != nil {
		query += ` AND company_id = $` + itoa(n)
		args = append(args, *companyID)
		n++
	}

	// Filter archived
	archivedSpecified := false
	for _, ff := range req.FilterFields {
		if ff.Field == "archived" {
			archivedSpecified = true
			if b, ok := ff.Value.(bool); ok && b {
				query += ` AND archived = true`
			} else {
				query += ` AND archived = false`
			}
			break
		}
	}
	if !archivedSpecified {
		query += ` AND archived = false`
	}

	// Filter status dari filterFields
	statusInts := []int{}
	for _, ff := range req.FilterFields {
		if ff.Field == "status" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					if code, ok := enums.WorkOrderStatusToInt[s]; ok {
						statusInts = append(statusInts, code)
					}
				}
			}
		}
	}
	if len(statusInts) > 0 {
		ph := []string{}
		for _, sInt := range statusInts {
			ph = append(ph, "$"+itoa(n))
			args = append(args, sInt)
			n++
		}
		query += ` AND status IN (` + strings.Join(ph, ",") + `)`
	}

	// Filter priority dari filterFields
	priorityInts := []int{}
	for _, ff := range req.FilterFields {
		if ff.Field == "priority" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					if code, ok := enums.PriorityToInt[strings.ToUpper(s)]; ok {
						priorityInts = append(priorityInts, code)
					}
				}
			}
		}
	}
	if len(priorityInts) > 0 {
		ph := []string{}
		for _, pInt := range priorityInts {
			ph = append(ph, "$"+itoa(n))
			args = append(args, pInt)
			n++
		}
		query += ` AND priority IN (` + strings.Join(ph, ",") + `)`
	}

	// Filter woType dari filterFields
	woTypes := []string{}
	for _, ff := range req.FilterFields {
		if ff.Field == "woType" || ff.Field == "type" {
			vals := ff.Values
			if len(vals) == 0 && ff.Value != nil {
				vals = []interface{}{ff.Value}
			}
			for _, v := range vals {
				if s, ok := v.(string); ok && s != "" {
					woTypes = append(woTypes, strings.ToUpper(s))
				}
			}
		}
	}
	if len(woTypes) > 0 {
		ph := []string{}
		for _, wt := range woTypes {
			ph = append(ph, "$"+itoa(n))
			args = append(args, wt)
			n++
		}
		query += ` AND UPPER(wo_type) IN (` + strings.Join(ph, ",") + `)`
	}

	// Filter pencarian teks (query)
	qStr := ""
	for _, ff := range req.FilterFields {
		if (ff.Field == "query" || ff.Field == "title" || ff.Field == "description") && ff.Value != nil {
			if s, ok := ff.Value.(string); ok && s != "" {
				qStr = s
				break
			}
		}
	}
	if qStr != "" {
		clause := ` AND (title ILIKE $` + itoa(n) + ` OR custom_id ILIKE $` + itoa(n) + ` OR ('WO-'||id) ILIKE $` + itoa(n) + ` OR description ILIKE $` + itoa(n) + `)`
		query += clause
		args = append(args, "%"+qStr+"%")
		n++
	}

	// Filter date fields dari filterFields (createdAt, updatedAt, dueDate, completedOn)
	dateFields := []string{"createdAt", "updatedAt", "dueDate", "completedOn"}
	for _, field := range dateFields {
		var geVal, leVal *time.Time
		for _, ff := range req.FilterFields {
			if ff.Field == field && ff.EnumName == "JS_DATE" {
				if ff.Operation == "ge" && ff.Value != nil {
					if t, ok := ff.Value.(string); ok {
						if parsed, err := time.Parse(time.RFC3339, t); err == nil {
							geVal = &parsed
						} else if parsed, err := time.Parse("2006-01-02", t); err == nil {
							geVal = &parsed
						}
					} else if t, ok := ff.Value.(time.Time); ok {
						geVal = &t
					}
				}
				if ff.Operation == "le" && ff.Value != nil {
					if t, ok := ff.Value.(string); ok {
						if parsed, err := time.Parse(time.RFC3339, t); err == nil {
							leVal = &parsed
						} else if parsed, err := time.Parse("2006-01-02", t); err == nil {
							endOfDay := parsed.Add(24 * time.Hour)
							leVal = &endOfDay
						}
					} else if t, ok := ff.Value.(time.Time); ok {
						endOfDay := t.Add(24 * time.Hour)
						leVal = &endOfDay
					}
				}
			}
		}
		colMap := map[string]string{
			"createdAt":   "created_at",
			"updatedAt":   "updated_at",
			"dueDate":     "due_date",
			"completedOn": "completed_on",
		}
		col := colMap[field]
		if geVal != nil {
			query += ` AND ` + col + ` >= $` + itoa(n)
			args = append(args, *geVal)
			n++
		}
		if leVal != nil {
			query += ` AND ` + col + ` < $` + itoa(n)
			args = append(args, *leVal)
			n++
		}
	}

	query += ` ORDER BY COALESCE(due_date, estimated_start_date, created_at) ASC LIMIT 250`

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.JSON([]interface{}{})
	}
	defer rows.Close()

	list := []models.WorkOrder{}
	for rows.Next() {
		w, err := scanWO(rows)
		if err == nil {
			list = append(list, w)
		}
	}
	enriched := h.enrichWOs(context.Background(), list)

	type CalEvent struct {
		Type    string    `json:"type"`
		Date    string    `json:"date"`
		EndDate string    `json:"endDate"`
		Event   fiber.Map `json:"event"`
	}

	out := make([]CalEvent, 0, len(enriched))
	for i, w := range list {
		e := enriched[i]
		t := w.CreatedAt
		if w.DueDate != nil {
			t = *w.DueDate
		} else if w.EstimatedStartDate != nil {
			t = *w.EstimatedStartDate
		}
		end := t.Add(time.Hour)
		if w.EstimatedDuration > 0 {
			end = t.Add(time.Duration(w.EstimatedDuration) * time.Hour)
		}
		out = append(out, CalEvent{
			Type:    "WORK_ORDER",
			Date:    t.Format(time.RFC3339),
			EndDate: end.Format(time.RFC3339),
			Event:   e,
		})
	}

	// Preventive Maintenance plan (pilar PREVENTIVE) juga ditampilkan di
	// kalender Work Order, sehingga rencana PM manual langsung terlihat.
	pmQuery := `SELECT p.id, COALESCE(p.name,''), p.due_date, p.frequency_days,
		p.asset_id, COALESCE(a.name,''), p.priority
		FROM preventive_maintenance p
		LEFT JOIN asset a ON a.id = p.asset_id
		WHERE p.company_id = $1 AND p.due_date IS NOT NULL
		  AND p.due_date >= $2 AND p.due_date < $3
		ORDER BY p.due_date ASC LIMIT 250`
	pmArgs := []interface{}{}
	if companyID != nil {
		pmArgs = append(pmArgs, *companyID)
	} else {
		pmArgs = append(pmArgs, nil)
	}
	pmRangeStart := time.Now().AddDate(-1, 0, 0)
	pmRangeEnd := time.Now().AddDate(2, 0, 0)
	if req.Start != nil {
		pmRangeStart = *req.Start
	}
	if req.End != nil {
		pmRangeEnd = *req.End
	}
	pmArgs = append(pmArgs, pmRangeStart, pmRangeEnd)

	if pmRows, err := h.db.Query(context.Background(), pmQuery, pmArgs...); err == nil {
		defer pmRows.Close()
		for pmRows.Next() {
			var id int64
			var name, assetName string
			var due time.Time
			var freq *int
			var assetID *int64
			var priority *int
			if err := pmRows.Scan(&id, &name, &due, &freq, &assetID, &assetName, &priority); err != nil {
				continue
			}
			// Bar PM hanya 1 hari (tanggal jatuh tempo). Frekuensi
			// menunjukkan pola perulangan, bukan durasi bar.
			end := due.Add(time.Hour)
			_ = freq
			prio := "MEDIUM"
			if priority != nil {
				prio = enums.StringOrInt(enums.PriorityToString, priority, "MEDIUM")
			}
			out = append(out, CalEvent{
				Type:    "PREVENTIVE_MAINTENANCE",
				Date:    due.Format(time.RFC3339),
				EndDate: end.Format(time.RFC3339),
				Event: fiber.Map{
					"id":                 id,
					"title":              name,
					"description":        "Preventive Maintenance",
					"status":             "APPROVED",
					"priority":           prio,
					"woType":             "PREVENTIVE",
					"dueDate":            due.Format(time.RFC3339),
					"estimatedStartDate": due.Format(time.RFC3339),
					"frequencyDays":      freq,
					"assetId":            assetID,
					"asset":              fiber.Map{"id": assetID, "name": assetName},
					"isPreventive":       true,
				},
			})
		}
	}

	return c.JSON(out)
}

// searchMini meniru POST /work-orders/search/mini -> Page mini {id,title,status}.
// Dipakai halaman detail WO untuk dropdown relasi. Dibuat ringan tanpa enrich.
func (h *Handler) searchMini(c *fiber.Ctx) error {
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
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	query := `SELECT id, title, status FROM work_order WHERE archived = false`
	args := []interface{}{}
	n := 1
	if companyID != nil {
		query += ` AND company_id = $` + itoa(n)
		args = append(args, *companyID)
		n++
	}
	if req.Status != "" {
		query += ` AND status = $` + itoa(n)
		args = append(args, enums.IntOrString(enums.WorkOrderStatusToInt, req.Status, 0))
		n++
	}
	if req.Query != "" {
		query += ` AND (title ILIKE $` + itoa(n) + ` OR custom_id ILIKE $` + itoa(n) + ` OR ('WO-'||id) ILIKE $` + itoa(n) + `)`
		args = append(args, "%"+req.Query+"%")
		n++
	}
	query += ` ORDER BY created_at DESC LIMIT $` + itoa(n) + ` OFFSET $` + itoa(n+1)
	args = append(args, req.PageSize, offset)
	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var title *string
		var statusInt *int
		if err := rows.Scan(&id, &title, &statusInt); err != nil {
			continue
		}
		t := ""
		if title != nil {
			t = *title
		}
		list = append(list, fiber.Map{"id": id, "title": t,
			"status": enums.StringOrInt(enums.WorkOrderStatusToString, statusInt, "OPEN")})
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	var total int64
	h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM work_order WHERE archived = false`).Scan(&total)
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	w, err := h.findByID(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	return c.JSON(h.enrichWOs(context.Background(), []models.WorkOrder{w})[0])
}

func (h *Handler) findByID(id string) (models.WorkOrder, error) {
	row := h.db.QueryRow(context.Background(),
		`SELECT `+woColumns+` FROM work_order WHERE id=$1`, id)
	return scanWO(row)
}

func (h *Handler) byAsset(c *fiber.Ctx) error {
	return h.byField(c, "asset_id", c.Params("id"))
}

func (h *Handler) byLocation(c *fiber.Ctx) error {
	return h.byField(c, "location_id", c.Params("id"))
}

func (h *Handler) byField(c *fiber.Ctx, field, id string) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+woColumns+` FROM work_order WHERE `+field+`=$1 AND archived=false ORDER BY created_at DESC`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.WorkOrder{}
	for rows.Next() {
		w, err := scanWO(rows)
		if err != nil {
			continue
		}
		list = append(list, w)
	}
	return c.JSON(h.enrichWOs(context.Background(), list))
}

func (h *Handler) urgent(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+woColumns+` FROM work_order
		 WHERE archived=false AND status != $1
		 AND priority IN ($2,$3)
		 ORDER BY due_date ASC NULLS LAST LIMIT 50`,
		enums.IntOrString(enums.WorkOrderStatusToInt, "COMPLETE", 3),
		enums.IntOrString(enums.PriorityToInt, "HIGH", 3),
		enums.IntOrString(enums.PriorityToInt, "HIGH", 3))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.WorkOrder{}
	for rows.Next() {
		w, err := scanWO(rows)
		if err != nil {
			continue
		}
		list = append(list, w)
	}
	return c.JSON(list)
}

// woRef adalah representasi ringkas {id} untuk field relasi dari frontend.
type woRef struct {
	ID int64 `json:"id"`
}

// woCustomFieldValue adalah satu nilai custom field pada payload Work Order.
type woCustomFieldValue struct {
	ID    int64       `json:"id"`
	Value interface{} `json:"value"`
}

func (v woCustomFieldValue) stringValue() *string {
	if v.Value == nil {
		return nil
	}
	switch t := v.Value.(type) {
	case string:
		if t == "" {
			return nil
		}
		return &t
	case bool:
		s := "false"
		if t {
			s = "true"
		}
		return &s
	case float64:
		s := strconv.FormatFloat(t, 'f', -1, 64)
		return &s
	default:
		raw, err := json.Marshal(t)
		if err != nil {
			return nil
		}
		s := string(raw)
		return &s
	}
}

// CreateRequest untuk POST /work-orders. Menampung gaya Atlas
// (asset/location/primaryUser berupa {id}) maupun gaya ringkas (assetId, ...).
type CreateRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    *string    `json:"priority"`
	DueDate     *time.Time `json:"dueDate"`
	WOType      string     `json:"woType"`

	AssetID    *int64 `json:"assetId"`
	LocationID *int64 `json:"locationId"`
	AssigneeID *int64 `json:"assigneeId"`
	CategoryID *int64 `json:"categoryId"`
	TeamID     *int64 `json:"teamId"`

	Asset       *woRef `json:"asset"`
	Location    *woRef `json:"location"`
	PrimaryUser *woRef `json:"primaryUser"`
	Category    *woRef `json:"category"`
	Team        *woRef `json:"team"`
	Image       *woRef `json:"image"`

	EstimatedStartDate *time.Time      `json:"estimatedStartDate"`
	EstimatedDuration  json.RawMessage `json:"estimatedDuration"`
	RequiredSignature  *bool           `json:"requiredSignature"`

	AssignedTo   []woRef              `json:"assignedTo"`
	Customers    []woRef              `json:"customers"`
	Files        []woRef              `json:"files"`
	CustomFields []woCustomFieldValue `json:"customFields"`
}

func idOfRef(ref *woRef) *int64 {
	if ref == nil || ref.ID == 0 {
		return nil
	}
	id := ref.ID
	return &id
}

func firstID(ids ...*int64) *int64 {
	for _, id := range ids {
		if id != nil {
			return id
		}
	}
	return nil
}

func (r *CreateRequest) resolvedAssetID() *int64 { return firstID(idOfRef(r.Asset), r.AssetID) }
func (r *CreateRequest) resolvedLocationID() *int64 {
	return firstID(idOfRef(r.Location), r.LocationID)
}
func (r *CreateRequest) resolvedPrimaryUserID() *int64 {
	return firstID(idOfRef(r.PrimaryUser), r.AssigneeID)
}
func (r *CreateRequest) resolvedCategoryID() *int64 {
	return firstID(idOfRef(r.Category), r.CategoryID)
}
func (r *CreateRequest) resolvedTeamID() *int64 { return firstID(idOfRef(r.Team), r.TeamID) }

// resolvedDuration menerima angka maupun string (input form bisa mengirim string).
func (r *CreateRequest) resolvedDuration() *int {
	if len(r.EstimatedDuration) == 0 || string(r.EstimatedDuration) == "null" {
		return nil
	}
	var n int
	if err := json.Unmarshal(r.EstimatedDuration, &n); err == nil {
		return &n
	}
	var s string
	if err := json.Unmarshal(r.EstimatedDuration, &s); err == nil {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			n = int(f)
			return &n
		}
	}
	return nil
}

// syncWORelations menyinkronkan tabel relasi WO: additional workers, customers,
// lampiran, dan nilai custom field.
func (h *Handler) syncWORelations(ctx context.Context, woID, uid int64, req *CreateRequest) {
	dedupe := func(refs []woRef) []int64 {
		seen := map[int64]bool{}
		out := []int64{}
		for _, r := range refs {
			if r.ID == 0 || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			out = append(out, r.ID)
		}
		return out
	}
	if req.AssignedTo != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM own_user_work_orders WHERE work_orders_id=$1`, woID)
		for _, id := range dedupe(req.AssignedTo) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO own_user_work_orders (work_orders_id, own_user_id) VALUES ($1,$2)`, woID, id)
		}
	}
	if req.Customers != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM work_order_customers WHERE work_order_id=$1`, woID)
		for _, id := range dedupe(req.Customers) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO work_order_customers (work_order_id, customers_id) VALUES ($1,$2)`, woID, id)
		}
	}
	if req.Files != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_work_order_file_associations WHERE id_work_order=$1`, woID)
		for _, id := range dedupe(req.Files) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_work_order_file_associations (id_work_order, id_file) VALUES ($1,$2)`, woID, id)
		}
	}
	if req.CustomFields != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM custom_field_value WHERE work_order_id=$1`, woID)
		now := time.Now()
		for _, cf := range req.CustomFields {
			if cf.ID == 0 {
				continue
			}
			_, _ = h.db.Exec(ctx,
				`INSERT INTO custom_field_value
				 (custom_field_id, value, work_order_id, created_by, updated_by, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$4,$5,$5)`,
				cf.ID, cf.stringValue(), woID, uid, now)
		}
	}
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "title is required"})
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	now := time.Now()
	priority := "MEDIUM"
	if req.Priority != nil && *req.Priority != "" {
		priority = *req.Priority
	}
	priorityInt := enums.IntOrString(enums.PriorityToInt, priority, 2)
	// WO manual dibuat sebagai DRAFT (harus lewat alur persetujuan)
	statusInt := enums.WorkOrderStatusToInt["DRAFT"]
	woType := strings.ToUpper(req.WOType)
	if woType == "" {
		woType = "CORRECTIVE"
	}
	if !validWOType(woType) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "woType tidak valid: " + req.WOType})
	}
	woType = normalizeWOType(woType)
	estimatedDuration := 0
	if d := req.resolvedDuration(); d != nil {
		estimatedDuration = *d
	}
	requiredSignature := false
	if req.RequiredSignature != nil {
		requiredSignature = *req.RequiredSignature
	}

	var w models.WorkOrder
	var statusOut, priorityOut *int
	companyID := middleware.UserCompanyID(ctx, h.db, uid)
	err := h.db.QueryRow(ctx,
		`INSERT INTO work_order
		 (title, description, status, priority, archived, due_date, asset_id, location_id, primary_user_id,
		  category_id, team_id, estimated_start_date, estimated_duration, required_signature, image_id,
		  created_by, created_at, updated_at, company_id, wo_type, wo_source)
		 VALUES ($1,$2,$3,$4,false,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$16,$17,$18,'MANUAL')
		 RETURNING `+woColumns,
		req.Title, req.Description, statusInt, priorityInt, req.DueDate,
		req.resolvedAssetID(), req.resolvedLocationID(), req.resolvedPrimaryUserID(),
		req.resolvedCategoryID(), req.resolvedTeamID(), req.EstimatedStartDate,
		estimatedDuration, requiredSignature, idOfRef(req.Image),
		uid, now, companyID, woType).Scan(
		&w.ID, &w.CustomID, &w.Title, &w.Description, &statusOut, &priorityOut,
		&w.Archived, &w.DueDate, &w.CompletedOn, &w.CompletedBy, &w.AssetID,
		&w.LocationID, &w.PrimaryUserID, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt,
		&w.WOType, &w.WOSource, &w.RequestID, &w.PMID, &w.ParentWOID,
		&w.EstimatedStartDate, &w.EstimatedDuration, &w.RequiredSignature,
		&w.PublicToken)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	w.Status = models.WorkOrderStatus(enums.StringOrInt(enums.WorkOrderStatusToString, statusOut, "DRAFT"))
	w.Priority = enums.StringOrInt(enums.PriorityToString, priorityOut, "MEDIUM")

	h.syncWORelations(ctx, w.ID, uid, &req)

	_, _ = h.db.Exec(ctx,
		`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
		 VALUES ($1, NULL, 4, $2, 'WO dibuat manual', NOW())`, w.ID, uid)
	return c.Status(fiber.StatusCreated).JSON(h.enrichWOs(ctx, []models.WorkOrder{w})[0])
}

// normalizeWOType mengembalikan kode kanonik 6 Pilar CMMS dari berbagai
// penamaan (Indonesia/legacy). Lihat internal/pillars.
func normalizeWOType(t string) string {
	return pillars.Normalize(t)
}

// validWOType: apakah nilai tersebut dikenal (setelah normalisasi).
func validWOType(t string) bool {
	return pillars.Normalize(t) != ""
}

func (h *Handler) patch(c *fiber.Ctx) error {
	body := c.Body()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	var req CreateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	id := c.Params("id")
	present := func(keys ...string) bool {
		for _, k := range keys {
			if _, ok := raw[k]; ok {
				return true
			}
		}
		return false
	}

	setParts := []string{}
	args := []interface{}{}
	n := 1
	add := func(col string, v interface{}) {
		setParts = append(setParts, col+"=$"+itoa(n))
		args = append(args, v)
		n++
	}

	if _, ok := raw["title"]; ok && req.Title != "" {
		add("title", req.Title)
	}
	if _, ok := raw["description"]; ok {
		add("description", req.Description)
	}
	if present("priority") && req.Priority != nil {
		add("priority", enums.IntOrString(enums.PriorityToInt, *req.Priority, 2))
	}
	if present("dueDate") {
		add("due_date", req.DueDate)
	}
	if present("estimatedStartDate") {
		add("estimated_start_date", req.EstimatedStartDate)
	}
	if present("estimatedDuration") {
		if d := req.resolvedDuration(); d != nil {
			add("estimated_duration", *d)
		}
	}
	if present("requiredSignature") && req.RequiredSignature != nil {
		add("required_signature", *req.RequiredSignature)
	}
	if present("woType") && req.WOType != "" {
		wt := strings.ToUpper(req.WOType)
		if !validWOType(wt) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "woType tidak valid: " + req.WOType})
		}
		add("wo_type", normalizeWOType(wt))
	}
	if present("asset", "assetId") {
		add("asset_id", req.resolvedAssetID())
	}
	if present("location", "locationId") {
		add("location_id", req.resolvedLocationID())
	}
	if present("primaryUser", "assigneeId") {
		add("primary_user_id", req.resolvedPrimaryUserID())
	}
	if present("category", "categoryId") {
		add("category_id", req.resolvedCategoryID())
	}
	if present("team", "teamId") {
		add("team_id", req.resolvedTeamID())
	}
	if present("image") {
		add("image_id", idOfRef(req.Image))
	}

	hasRelations := present("assignedTo") || present("customers") ||
		present("files") || present("customFields")
	if len(setParts) == 0 && !hasRelations {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	add("updated_at", time.Now())

	query := `UPDATE work_order SET ` + joinComma(setParts) + ` WHERE id=$` + itoa(n) + ` RETURNING ` + woColumns
	args = append(args, id)

	var w models.WorkOrder
	var statusOut, priorityOut *int
	err := h.db.QueryRow(context.Background(), query, args...).Scan(
		&w.ID, &w.CustomID, &w.Title, &w.Description, &statusOut, &priorityOut,
		&w.Archived, &w.DueDate, &w.CompletedOn, &w.CompletedBy, &w.AssetID,
		&w.LocationID, &w.PrimaryUserID, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt,
		&w.WOType, &w.WOSource, &w.RequestID, &w.PMID, &w.ParentWOID,
		&w.EstimatedStartDate, &w.EstimatedDuration, &w.RequiredSignature,
		&w.PublicToken)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	w.Status = models.WorkOrderStatus(enums.StringOrInt(enums.WorkOrderStatusToString, statusOut, "OPEN"))
	w.Priority = enums.StringOrInt(enums.PriorityToString, priorityOut, "NONE")

	uid := middleware.CurrentUserID(c)
	h.syncWORelations(context.Background(), w.ID, uid, &req)
	return c.JSON(h.enrichWOs(context.Background(), []models.WorkOrder{w})[0])
}

// ChangeStatusRequest untuk PATCH /work-orders/{id}/change-status.
type ChangeStatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (h *Handler) changeStatus(c *fiber.Ctx) error {
	var req ChangeStatusRequest
	if err := c.BodyParser(&req); err != nil || req.Status == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "status is required"})
	}
	// Status tidak dikenal -> 400, jangan fallback diam-diam ke OPEN
	toInt, ok := enums.WorkOrderStatusToInt[req.Status]
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "status tidak dikenal: " + req.Status})
	}
	id := c.Params("id")
	uid := middleware.CurrentUserID(c)
	now := time.Now()
	ctx := context.Background()

	// Muat WO: status saat ini + company (untuk validasi transisi & company check)
	var curStatus int
	var woCompanyID *int64
	err := h.db.QueryRow(ctx, `SELECT status, company_id FROM work_order WHERE id=$1`, id).Scan(&curStatus, &woCompanyID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	// Company check: WO harus milik company user
	userCompanyID := middleware.UserCompanyID(ctx, h.db, uid)
	if woCompanyID != nil && userCompanyID != nil && *woCompanyID != *userCompanyID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"message": "work order milik company lain"})
	}
	if curStatus == toInt {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "status sudah " + req.Status})
	}

	// Validasi transisi dari tabel work_order_transition
	var allowedRoles string
	err = h.db.QueryRow(ctx,
		`SELECT allowed_roles FROM work_order_transition WHERE from_status=$1 AND to_status=$2`,
		curStatus, toInt).Scan(&allowedRoles)
	if err != nil {
		// Admin / ownsCompany dapat mengubah status apa pun
		var roleName string
		var ownsCompany bool
		_ = h.db.QueryRow(ctx,
			`SELECT COALESCE(r.name, ''), COALESCE(u.owns_company, false) FROM own_user u LEFT JOIN role r ON u.role_id = r.id WHERE u.id=$1`, uid).Scan(&roleName, &ownsCompany)
		if !ownsCompany && !roleAllowed(roleName, "admin") {
			fromStr := enums.StringOrInt(enums.WorkOrderStatusToString, &curStatus, "?")
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "transisi " + fromStr + " -> " + req.Status + " tidak diizinkan"})
		}
		allowedRoles = "admin"
	}

	// Cek role user terhadap allowed_roles
	if allowedRoles != "all" {
		var roleName string
		var ownsCompany bool
		_ = h.db.QueryRow(ctx,
			`SELECT COALESCE(r.name, ''), COALESCE(u.owns_company, false) FROM own_user u LEFT JOIN role r ON u.role_id = r.id WHERE u.id=$1`, uid).Scan(&roleName, &ownsCompany)
		if !ownsCompany && !roleAllowed(roleName, allowedRoles) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"message": "role " + roleName + " tidak boleh mengubah status ke " + req.Status})
		}
	}

	var completedOn *time.Time
	var completedBy *int64
	if toInt == enums.WorkOrderStatusToInt["COMPLETE"] {
		completedOn = &now
		completedBy = &uid
	}
	// Rework (COMPLETE -> IN_PROGRESS): reset penanda selesai agar tidak menyesatkan
	resetCompleted := curStatus == enums.WorkOrderStatusToInt["COMPLETE"] &&
		toInt == enums.WorkOrderStatusToInt["IN_PROGRESS"]

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal mulai transaksi"})
	}
	var w models.WorkOrder
	var statusOut, priorityOut *int
	err = tx.QueryRow(ctx,
		`UPDATE work_order SET status=$1,
			completed_on=CASE WHEN $6 THEN NULL ELSE COALESCE($2, completed_on) END,
			completed_by_id=CASE WHEN $6 THEN NULL ELSE COALESCE($3, completed_by_id) END,
			updated_at=$4
		 WHERE id=$5 RETURNING `+woColumns,
		toInt, completedOn, completedBy, now, id, resetCompleted).Scan(
		&w.ID, &w.CustomID, &w.Title, &w.Description, &statusOut, &priorityOut,
		&w.Archived, &w.DueDate, &w.CompletedOn, &w.CompletedBy, &w.AssetID,
		&w.LocationID, &w.PrimaryUserID, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt,
		&w.WOType, &w.WOSource, &w.RequestID, &w.PMID, &w.ParentWOID,
		&w.EstimatedStartDate, &w.EstimatedDuration, &w.RequiredSignature,
		&w.PublicToken)
	if err != nil {
		tx.Rollback(ctx)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	// Tulis riwayat perubahan status
	_, _ = tx.Exec(ctx,
		`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())`,
		id, curStatus, toInt, uid, req.Note)
	if err := tx.Commit(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "commit failed: " + err.Error()})
	}
	w.Status = models.WorkOrderStatus(enums.StringOrInt(enums.WorkOrderStatusToString, statusOut, req.Status))
	w.Priority = enums.StringOrInt(enums.PriorityToString, priorityOut, "NONE")
	return c.JSON(h.enrichWOs(context.Background(), []models.WorkOrder{w})[0])
}

// roleAllowed: cocokkan nama role user (case-insensitive, substring) dengan daftar allowed.
func roleAllowed(roleName, allowed string) bool {
	rn := strings.ToLower(roleName)
	for _, a := range strings.Split(strings.ToLower(allowed), ",") {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if strings.Contains(rn, a) {
			return true
		}
	}
	return false
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`UPDATE work_order SET archived=true, updated_at=$1 WHERE id=$2`, time.Now(), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "work order not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "deleted"})
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}

// byPart meniru GET /work-orders/part/{id}: WO yang memakai sebuah part.
func (h *Handler) byPart(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+woColumns+` FROM work_order WHERE id IN
		 (SELECT work_order_id FROM part_quantity WHERE part_id=$1 AND work_order_id IS NOT NULL)
		 AND archived=false ORDER BY created_at DESC`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.WorkOrder{}
	for rows.Next() {
		w, err := scanWO(rows)
		if err != nil {
			continue
		}
		list = append(list, w)
	}
	return c.JSON(h.enrichWOs(context.Background(), list))
}

func (h *Handler) woFiles(workOrderID string) []fiber.Map {
	rows, err := h.db.Query(context.Background(),
		`SELECT f.id, f.name, f.type, f.url FROM file f
		 JOIN t_work_order_file_associations a ON a.id_file=f.id
		 WHERE a.id_work_order=$1 ORDER BY f.id ASC`, workOrderID)
	if err != nil {
		return []fiber.Map{}
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, ftype, url *string
		if err := rows.Scan(&id, &name, &ftype, &url); err != nil {
			continue
		}
		fileURL := "/files/" + strconv.FormatInt(id, 10) + "/download"
		out = append(out, fiber.Map{"id": id, "name": name, "type": ftype, "url": fileURL})
	}
	return out
}

// addFiles meniru PATCH /work-orders/files/{id}/add [{id}...].
func (h *Handler) addFiles(c *fiber.Ctx) error {
	var files []map[string]interface{}
	if err := c.BodyParser(&files); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	woID := c.Params("id")
	for _, f := range files {
		var fid int64
		switch v := f["id"].(type) {
		case float64:
			fid = int64(v)
		default:
			continue
		}
		var exists int64
		if err := h.db.QueryRow(context.Background(),
			`SELECT id_file FROM t_work_order_file_associations
			 WHERE id_work_order=$1 AND id_file=$2 LIMIT 1`, woID, fid).Scan(&exists); err == nil {
			continue
		}
		_, _ = h.db.Exec(context.Background(),
			`INSERT INTO t_work_order_file_associations (id_work_order, id_file) VALUES ($1,$2)`, woID, fid)
	}
	return c.JSON(h.woFiles(woID))
}

// removeFile meniru DELETE /work-orders/files/{woId}/{fileId}/remove.
func (h *Handler) removeFile(c *fiber.Ctx) error {
	_, _ = h.db.Exec(context.Background(),
		`DELETE FROM t_work_order_file_associations WHERE id_work_order=$1 AND id_file=$2`,
		c.Params("woId"), c.Params("fileId"))
	return c.JSON(h.woFiles(c.Params("woId")))
}

// reportStream meniru POST /work-orders/report/{id}/stream (unduh PDF).
// Pembuatan PDF belum diimplementasikan.
func (h *Handler) reportStream(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"message": "report generation not implemented"})
}

// reportSend meniru POST /work-orders/{id}/report/send (kirim email).
func (h *Handler) reportSend(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"message": "report sending not implemented"})
}

// ---------------------------------------------------------------------------
// enrichment: nested objects expected by frontend (WorkOrderBase)
// ---------------------------------------------------------------------------

func toSlice(v []fiber.Map) []fiber.Map {
	if len(v) == 0 {
		return []fiber.Map{}
	}
	return v
}

func woToMap(w models.WorkOrder) fiber.Map {
	raw, _ := json.Marshal(w)
	var m fiber.Map
	_ = json.Unmarshal(raw, &m)
	if m == nil {
		m = fiber.Map{}
	}
	return m
}

func (h *Handler) enrichWOs(ctx context.Context, list []models.WorkOrder) []fiber.Map {
	out := make([]fiber.Map, 0, len(list))
	if len(list) == 0 {
		return out
	}
	userIDs := map[int64]bool{}
	woIDs := make([]int64, 0, len(list))
	for _, w := range list {
		woIDs = append(woIDs, w.ID)
		for _, id := range []*int64{w.PrimaryUserID, w.CompletedBy, w.CreatedBy} {
			if id != nil {
				userIDs[*id] = true
			}
		}
	}
	users := map[int64]fiber.Map{}
	if len(userIDs) > 0 {
		ph, args := []string{}, []interface{}{}
		for id := range userIDs {
			args = append(args, id)
			ph = append(ph, "$"+itoa(len(args)))
		}
		rows, err := h.db.Query(ctx,
			`SELECT id, first_name, last_name FROM own_user WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id int64
				var fn, ln string
				if err := rows.Scan(&id, &fn, &ln); err == nil {
					users[id] = fiber.Map{"id": id, "firstName": fn, "lastName": ln}
				}
			}
		}
	}
	assigned := map[int64][]fiber.Map{}
	if len(woIDs) > 0 {
		ph, args := []string{}, []interface{}{}
		for _, id := range woIDs {
			args = append(args, id)
			ph = append(ph, "$"+itoa(len(args)))
		}
		rows, err := h.db.Query(ctx,
			`SELECT a.work_orders_id, u.id, u.first_name, u.last_name
			 FROM own_user_work_orders a JOIN own_user u ON u.id=a.own_user_id
			 WHERE a.work_orders_id IN (`+strings.Join(ph, ",")+`)`, args...)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var woID, uid int64
				var fn, ln string
				if err := rows.Scan(&woID, &uid, &fn, &ln); err == nil {
					assigned[woID] = append(assigned[woID],
						fiber.Map{"id": uid, "firstName": fn, "lastName": ln})
				}
			}
		}
	}
	customers := map[int64][]fiber.Map{}
	files := map[int64][]fiber.Map{}
	images := map[int64]fiber.Map{}
	cfvals := map[int64][]fiber.Map{}
	if len(woIDs) > 0 {
		inList := func() (string, []interface{}) {
			ph, args := []string{}, []interface{}{}
			for _, id := range woIDs {
				args = append(args, id)
				ph = append(ph, "$"+itoa(len(args)))
			}
			return strings.Join(ph, ","), args
		}
		if ph, args := inList(); true {
			rows, err := h.db.Query(ctx,
				`SELECT wc.work_order_id, c.id, c.name FROM work_order_customers wc
				 JOIN customer c ON c.id=wc.customers_id WHERE wc.work_order_id IN (`+ph+`)`, args...)
			if err == nil {
				for rows.Next() {
					var woID, cid int64
					var name string
					if err := rows.Scan(&woID, &cid, &name); err == nil {
						customers[woID] = append(customers[woID], fiber.Map{"id": cid, "name": name})
					}
				}
				rows.Close()
			}
		}
		if ph, args := inList(); true {
			rows, err := h.db.Query(ctx,
				`SELECT f.id, f.name, f.type, f.url, a.id_work_order FROM file f
				 JOIN t_work_order_file_associations a ON a.id_file=f.id
				 WHERE a.id_work_order IN (`+ph+`)`, args...)
			if err == nil {
				for rows.Next() {
					var fid, woID int64
					var name, ftype, url *string
					if err := rows.Scan(&fid, &name, &ftype, &url, &woID); err == nil {
						fileURL := "/files/" + strconv.FormatInt(fid, 10) + "/download"
						files[woID] = append(files[woID],
							fiber.Map{"id": fid, "name": name, "type": ftype, "url": fileURL})
					}
				}
				rows.Close()
			}
		}
		if ph, args := inList(); true {
			rows, err := h.db.Query(ctx,
				`SELECT v.work_order_id, f.id, f.label, f.field_type, f.entity_type,
				 f.required, f.copy_on_repeat, v.value
				 FROM custom_field_value v
				 JOIN company_custom_field f ON f.id=v.custom_field_id
				 WHERE v.work_order_id IN (`+ph+`)`, args...)
			if err == nil {
				for rows.Next() {
					var woID int64
					var fid int64
					var label, ftype, etype string
					var req, cor bool
					var val *string
					if err := rows.Scan(&woID, &fid, &label, &ftype, &etype, &req, &cor, &val); err == nil {
						v := ""
						if val != nil {
							v = *val
						}
						cfvals[woID] = append(cfvals[woID], fiber.Map{
							"customField": fiber.Map{"id": fid, "label": label, "fieldType": ftype,
								"entityType": etype, "required": req, "copyOnRepeat": cor},
							"value": v,
						})
					}
				}
				rows.Close()
			}
		}
	}
	teamIDs := map[int64]bool{}
	catIDs := map[int64]bool{}
	assetIDs := map[int64]bool{}
	locIDs := map[int64]bool{}
	imageIDs := map[int64]bool{}
	for _, w := range list {
		_ = w
	}
	// kumpulkan FK dari query ulang ringan per WO (jumlah kecil, paginated)
	for _, w := range list {
		var teamID, catID, assetID, locID, imageID *int64
		_ = h.db.QueryRow(ctx,
			`SELECT team_id, category_id, asset_id, location_id, image_id
			 FROM work_order WHERE id=$1`, w.ID).Scan(&teamID, &catID, &assetID, &locID, &imageID)
		if teamID != nil {
			teamIDs[*teamID] = true
		}
		if catID != nil {
			catIDs[*catID] = true
		}
		if assetID != nil {
			assetIDs[*assetID] = true
		}
		if locID != nil {
			locIDs[*locID] = true
		}
		if imageID != nil {
			imageIDs[*imageID] = true
		}
	}
	loadMini := func(table string, ids map[int64]bool, extra string) map[int64]fiber.Map {
		m := map[int64]fiber.Map{}
		if len(ids) == 0 {
			return m
		}
		ph, args := []string{}, []interface{}{}
		for id := range ids {
			args = append(args, id)
			ph = append(ph, "$"+itoa(len(args)))
		}
		rows, err := h.db.Query(ctx,
			`SELECT id, name`+extra+` FROM `+table+` WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
		if err != nil {
			return m
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var name string
			var x *string
			if extra == "" {
				if err := rows.Scan(&id, &name); err == nil {
					m[id] = fiber.Map{"id": id, "name": name}
				}
			} else {
				if err := rows.Scan(&id, &name, &x); err == nil {
					mm := fiber.Map{"id": id, "name": name}
					if x != nil {
						mm["extra"] = *x
					}
					m[id] = mm
				}
			}
		}
		return m
	}
	teamM := loadMini("team", teamIDs, "")
	catM := loadMini("work_order_category", catIDs, "")
	assetM := loadMini("asset", assetIDs, "")
	locM := loadMini("location", locIDs, "")
	for id, mm := range assetM {
		var customID *string
		var locationID *int64
		_ = h.db.QueryRow(ctx, `SELECT custom_id, location_id FROM asset WHERE id=$1`,
			id).Scan(&customID, &locationID)
		if customID != nil {
			mm["customId"] = *customID
		}
		mm["locationId"] = locationID
		assetM[id] = mm
	}
	for id := range imageIDs {
		var fid int64
		var url *string
		if err := h.db.QueryRow(ctx, `SELECT id, url FROM file WHERE id=$1`,
			id).Scan(&fid, &url); err == nil {
			imageURL := "/files/" + strconv.FormatInt(fid, 10) + "/download"
			images[id] = fiber.Map{"id": fid, "url": imageURL, "thumbnailUrl": imageURL}
		}
	}
	for _, w := range list {
		m := woToMap(w)
		if w.PrimaryUserID != nil {
			if u, ok := users[*w.PrimaryUserID]; ok {
				m["primaryUser"] = u
			}
		}
		m["assignedTo"] = toSlice(assigned[w.ID])
		m["customers"] = toSlice(customers[w.ID])
		m["files"] = toSlice(files[w.ID])
		m["customFieldValues"] = toSlice(cfvals[w.ID])
		// team/category/asset/location/image diambil via query per WO di atas;
		// sederhanakan: cari dari map dengan scan ulang FK
		var teamID, catID, assetID, locID, imageID *int64
		_ = h.db.QueryRow(ctx,
			`SELECT team_id, category_id, asset_id, location_id, image_id
			 FROM work_order WHERE id=$1`, w.ID).Scan(&teamID, &catID, &assetID, &locID, &imageID)
		if teamID != nil {
			if t, ok := teamM[*teamID]; ok {
				m["team"] = t
			}
		}
		if catID != nil {
			if cc, ok := catM[*catID]; ok {
				m["category"] = cc
			}
		}
		if assetID != nil {
			if a, ok := assetM[*assetID]; ok {
				m["asset"] = a
			}
		}
		if locID != nil {
			if l, ok := locM[*locID]; ok {
				m["location"] = l
			}
		}
		if imageID != nil {
			if im, ok := images[*imageID]; ok {
				m["image"] = im
			}
		}
		out = append(out, m)
	}
	return out
}
