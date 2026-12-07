package maintenance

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

func New(db *pgxpool.Pool, cfg *config.Config) *Handler { return &Handler{db: db, cfg: cfg} }

func (h *Handler) Routes(app fiber.Router) {
	jwt := middleware.JWTProtected(h.cfg)
	g := app.Group("/maintenance")
	g.Post("/issues/search", jwt, h.searchIssues)
	g.Post("/issues", jwt, h.createIssue)
	g.Get("/issues/:id", jwt, h.getIssue)
	g.Patch("/issues/:id", jwt, h.patchIssue)
	g.Post("/issues/:id/to-workorder", jwt, h.issueToWorkOrder)

	// Publik: teknisi mengisi laporan via tautan /request/daily-report
	// tanpa login (miring ke link publik seperti /request/wo).
	app.Post("/public/daily-reports", h.createReportPublic)

	g.Post("/daily-reports/search", jwt, h.searchReports)
	g.Post("/daily-reports", jwt, h.createReport)
	g.Patch("/daily-reports/:id", jwt, h.patchReport)
	g.Delete("/daily-reports/:id", jwt, h.deleteReport)

	g.Post("/todos/search", jwt, h.searchTodos)
	g.Post("/todos", jwt, h.createTodo)
	g.Patch("/todos/:id", jwt, h.patchTodo)
	g.Delete("/todos/:id", jwt, h.deleteTodo)

	g.Get("/machinery-status", jwt, h.machineryStatus)
}

// ---------- helpers ----------

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func page(c *fiber.Ctx) (int, int) {
	var req struct {
		Page     int `json:"page"`
		PageSize int `json:"pageSize"`
	}
	_ = c.BodyParser(&req)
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
	return req.Page, req.PageSize
}

func springPage(items interface{}, total int64, p, ps int) fiber.Map {
	return fiber.Map{
		"content":          items,
		"totalElements":    total,
		"totalPages":       (total + int64(ps) - 1) / int64(ps),
		"number":           p - 1,
		"size":             ps,
		"first":            p == 1,
		"last":             int64(p*ps) >= total,
		"empty":            total == 0,
		"numberOfElements": total,
	}
}

func countTotal(ctx context.Context, db *pgxpool.Pool, table, whereStr string, args []interface{}) int64 {
	var total int64
	_ = db.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+whereStr, args...).Scan(&total)
	return total
}

// ---------- ISSUES ----------

const issueCols = `id, tanggal, asset_id, mesin, issue, root_cause, action_plan,
	current_step, realisasi, kebutuhan_sparepart, dokumen_url, pic, status,
	work_order_id, company_id, created_by, created_at, updated_at`

type Issue struct {
	ID                 int64   `json:"id"`
	Tanggal            string  `json:"tanggal"`
	AssetID            *int64  `json:"assetId"`
	Mesin              *string `json:"mesin"`
	Issue              string  `json:"issue"`
	RootCause          *string `json:"rootCause"`
	ActionPlan         *string `json:"actionPlan"`
	CurrentStep        string  `json:"currentStep"`
	Realisasi          *string `json:"realisasi"`
	KebutuhanSparepart *string `json:"kebutuhanSparepart"`
	DokumenURL         *string `json:"dokumenUrl"`
	PIC                *string `json:"pic"`
	Status             string  `json:"status"`
	WorkOrderID        *int64  `json:"workOrderId"`
	CompanyID          int64   `json:"companyId"`
	CreatedBy          *int64  `json:"createdBy"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}

func scanIssue(s interface{ Scan(...interface{}) error }) (Issue, error) {
	var v Issue
	var tanggal time.Time
	var createdAt, updatedAt time.Time
	err := s.Scan(&v.ID, &tanggal, &v.AssetID, &v.Mesin, &v.Issue, &v.RootCause,
		&v.ActionPlan, &v.CurrentStep, &v.Realisasi, &v.KebutuhanSparepart,
		&v.DokumenURL, &v.PIC, &v.Status, &v.WorkOrderID, &v.CompanyID,
		&v.CreatedBy, &createdAt, &updatedAt)
	if err == nil {
		v.Tanggal = tanggal.Format("2006-01-02")
		v.CreatedAt = createdAt.Format(time.RFC3339)
		v.UpdatedAt = updatedAt.Format(time.RFC3339)
	}
	return v, err
}

var issueTransitions = map[string][]string{
	"TERBUKA":    {"DIKERJAKAN"},
	"DIKERJAKAN": {"SELESAI", "TERBUKA"},
	"SELESAI":    {"TERTUTUP", "DIKERJAKAN"},
	"TERTUTUP":   {},
}

func (h *Handler) searchIssues(c *fiber.Ctx) error {
	p, ps := page(c)
	var f struct {
		Query  string `json:"query"`
		Status string `json:"status"`
	}
	_ = c.BodyParser(&f)
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if f.Status != "" {
		where = append(where, "status=$"+strconv.Itoa(len(args)+1))
		args = append(args, f.Status)
	}
	if f.Query != "" {
		where = append(where, "(mesin ILIKE $"+strconv.Itoa(len(args)+1)+" OR issue ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+f.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	total := countTotal(context.Background(), h.db, "maintenance_issue", whereStr, args)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+issueCols+` FROM maintenance_issue`+whereStr+
			` ORDER BY tanggal DESC, id DESC LIMIT $`+strconv.Itoa(len(args)+1)+
			` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, ps, (p-1)*ps)...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []Issue{}
	for rows.Next() {
		v, err := scanIssue(rows)
		if err != nil {
			continue
		}
		list = append(list, v)
	}
	return c.JSON(springPage(list, total, p, ps))
}

func (h *Handler) createIssue(c *fiber.Ctx) error {
	var req struct {
		Tanggal            string `json:"tanggal"`
		AssetID            *int64 `json:"assetId"`
		Mesin              string `json:"mesin"`
		Issue              string `json:"issue"`
		RootCause          string `json:"rootCause"`
		ActionPlan         string `json:"actionPlan"`
		KebutuhanSparepart string `json:"kebutuhanSparepart"`
		DokumenURL         string `json:"dokumenUrl"`
		PIC                string `json:"pic"`
		// WorkOrderID menautkan temuan ini ke Work Order (temuan dibuat
		// dari halaman detail Work Order).
		WorkOrderID *int64 `json:"workOrderId"`
	}
	if err := c.BodyParser(&req); err != nil || req.Issue == "" {
		return c.Status(400).JSON(fiber.Map{"message": "issue wajib diisi"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.Status(400).JSON(fiber.Map{"message": "company tidak ditemukan"})
	}
	tanggal := time.Now()
	if req.Tanggal != "" {
		if t, err := time.Parse("2006-01-02", req.Tanggal); err == nil {
			tanggal = t
		}
	}
	var id int64
	err := h.db.QueryRow(context.Background(), `
		INSERT INTO maintenance_issue (tanggal, asset_id, mesin, issue, root_cause, action_plan,
			kebutuhan_sparepart, dokumen_url, pic, work_order_id, company_id, created_by, created_at, updated_at)
		VALUES ($1,$2,NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), NULLIF($9,''), $10, $11, $12, NOW(), NOW())
		RETURNING id`,
		tanggal, req.AssetID, req.Mesin, req.Issue, req.RootCause, req.ActionPlan,
		req.KebutuhanSparepart, req.DokumenURL, req.PIC, req.WorkOrderID, *companyID, uid).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal menyimpan: " + err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}

func (h *Handler) getIssue(c *fiber.Ctx) error {
	id := c.Params("id")
	var v Issue
	v, err := scanIssue(h.db.QueryRow(context.Background(),
		`SELECT `+issueCols+` FROM maintenance_issue WHERE id=$1`, id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "tidak ditemukan"})
	}
	return c.JSON(v)
}

func (h *Handler) patchIssue(c *fiber.Ctx) error {
	id := c.Params("id")
	var cur Issue
	cur, err := scanIssue(h.db.QueryRow(context.Background(),
		`SELECT `+issueCols+` FROM maintenance_issue WHERE id=$1`, id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "tidak ditemukan"})
	}
	var req struct {
		Status     string `json:"status"`
		RootCause  string `json:"rootCause"`
		ActionPlan string `json:"actionPlan"`
		Realisasi  string `json:"realisasi"`
		PIC        string `json:"pic"`
		DokumenURL string `json:"dokumenUrl"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request"})
	}
	if req.Status != "" && req.Status != cur.Status {
		allowed := false
		for _, s := range issueTransitions[cur.Status] {
			if s == req.Status {
				allowed = true
				break
			}
		}
		if !allowed {
			return c.Status(400).JSON(fiber.Map{"message": "transisi " + cur.Status + " -> " + req.Status + " tidak diizinkan"})
		}
		cur.Status = req.Status
		cur.CurrentStep = req.Status
	}
	if req.RootCause != "" {
		cur.RootCause = &req.RootCause
	}
	if req.ActionPlan != "" {
		cur.ActionPlan = &req.ActionPlan
	}
	if req.Realisasi != "" {
		cur.Realisasi = &req.Realisasi
	}
	if req.PIC != "" {
		cur.PIC = &req.PIC
	}
	if req.DokumenURL != "" {
		cur.DokumenURL = &req.DokumenURL
	}
	_, err = h.db.Exec(context.Background(), `
		UPDATE maintenance_issue SET status=$1, current_step=$2, root_cause=$3,
			action_plan=$4, realisasi=$5, pic=$6, dokumen_url=$7, updated_at=NOW()
		WHERE id=$8`,
		cur.Status, cur.CurrentStep, cur.RootCause, cur.ActionPlan,
		cur.Realisasi, cur.PIC, cur.DokumenURL, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal update"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// issueToWorkOrder: buat work order native langsung dari issue (finding),
// link maintenance_issue.work_order_id ke ID work order yang asli,
// dan tandai finding_status=LINKED.
func (h *Handler) issueToWorkOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	var v Issue
	v, err := scanIssue(h.db.QueryRow(context.Background(),
		`SELECT `+issueCols+` FROM maintenance_issue WHERE id=$1`, id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "tidak ditemukan"})
	}
	if v.WorkOrderID != nil {
		return c.Status(400).JSON(fiber.Map{"message": "sudah punya work order"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.Status(400).JSON(fiber.Map{"message": "company tidak ditemukan"})
	}
	mesin := ""
	if v.Mesin != nil {
		mesin = *v.Mesin
	}
	uraian := v.Issue
	if v.RootCause != nil && *v.RootCause != "" {
		uraian += "\nRoot cause: " + *v.RootCause
	}
	if v.ActionPlan != nil && *v.ActionPlan != "" {
		uraian += "\nAction plan: " + *v.ActionPlan
	}
	title := "[CORRECTIVE] " + mesin
	if mesin == "" {
		title = "[CORRECTIVE] Temuan maintenance"
	}
	if len(title) > 200 {
		title = title[:200]
	}
	ctx := context.Background()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal mulai transaksi"})
	}
	var woID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO work_order (title, description, status, priority, company_id,
			asset_id, created_by, estimated_duration, required_signature, archived,
			created_at, updated_at, wo_type, wo_source)
		VALUES ($1,$2,4,2,$3,$4,$5,60,false,false,NOW(),NOW(),'CORRECTIVE','FINDING')
		RETURNING id`,
		title, uraian, *companyID, v.AssetID, uid).Scan(&woID)
	if err != nil {
		tx.Rollback(ctx)
		return c.Status(500).JSON(fiber.Map{"message": "gagal membuat work order: " + err.Error()})
	}
	// DRAFT -> APPROVED (dibuat dari temuan yang sudah diverifikasi), tulis history
	_, _ = tx.Exec(ctx, `UPDATE work_order SET status=5, updated_at=NOW() WHERE id=$1`, woID)
	_, _ = tx.Exec(ctx,
		`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
		 VALUES ($1, 4, 5, $2, 'Dibuat dari temuan #' || $3, NOW())`,
		woID, uid, id)
	_, _ = tx.Exec(ctx,
		`UPDATE maintenance_issue SET work_order_id=$1, finding_status='LINKED', updated_at=NOW() WHERE id=$2`,
		woID, id)
	if err := tx.Commit(ctx); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "commit failed: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "workOrderId": woID})
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---------- DAILY REPORTS ----------

type DailyReport struct {
	ID        int64   `json:"id"`
	Tanggal   string  `json:"tanggal"`
	Shift     *string `json:"shift"`
	Mesin     *string `json:"mesin"`
	AssetID   *int64  `json:"assetId"`
	Kategori  *string `json:"kategori"`
	Kendala   *string `json:"kendala"`
	Action    *string `json:"action"`
	MPP       *string `json:"mpp"`
	IssueID   *int64  `json:"issueId"`
	Isi       *string `json:"isi"` // JSON: {breakdowns, activities, spareIssues, followUps}
	CompanyID int64   `json:"companyId"`
	CreatedAt string  `json:"createdAt"`
}

const reportCols = `id, tanggal, shift, mesin, asset_id, kategori, kendala, action, mpp, issue_id, isi, company_id, created_at`

func scanReport(s interface{ Scan(...interface{}) error }) (DailyReport, error) {
	var v DailyReport
	var tanggal, createdAt time.Time
	err := s.Scan(&v.ID, &tanggal, &v.Shift, &v.Mesin, &v.AssetID, &v.Kategori,
		&v.Kendala, &v.Action, &v.MPP, &v.IssueID, &v.Isi, &v.CompanyID, &createdAt)
	if err == nil {
		v.Tanggal = tanggal.Format("2006-01-02")
		v.CreatedAt = createdAt.Format(time.RFC3339)
	}
	return v, err
}

func (h *Handler) searchReports(c *fiber.Ctx) error {
	p, ps := page(c)
	var f struct {
		Query string `json:"query"`
		Date  string `json:"date"`
	}
	_ = c.BodyParser(&f)
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if f.Date != "" {
		where = append(where, "tanggal=$"+strconv.Itoa(len(args)+1))
		args = append(args, f.Date)
	}
	if f.Query != "" {
		where = append(where, "(mesin ILIKE $"+strconv.Itoa(len(args)+1)+" OR kendala ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+f.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	total := countTotal(context.Background(), h.db, "daily_report", whereStr, args)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+reportCols+` FROM daily_report`+whereStr+
			` ORDER BY tanggal DESC, id DESC LIMIT $`+strconv.Itoa(len(args)+1)+
			` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, ps, (p-1)*ps)...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []DailyReport{}
	for rows.Next() {
		v, err := scanReport(rows)
		if err != nil {
			continue
		}
		list = append(list, v)
	}
	return c.JSON(springPage(list, total, p, ps))
}

// createReportPublic: versi tanpa auth untuk pengisian via tautan publik.
// Payload sama dengan createReport; created_by kosong dan company dipilih
// dari company pertama (pola yang sama dengan public-request).
func (h *Handler) createReportPublic(c *fiber.Ctx) error {
	var req struct {
		Tanggal  string `json:"tanggal"`
		Shift    string `json:"shift"`
		Mesin    string `json:"mesin"`
		AssetID  *int64 `json:"assetId"`
		Kategori string `json:"kategori"`
		Kendala  string `json:"kendala"`
		Action   string `json:"action"`
		MPP      string `json:"mpp"`
		Isi      string `json:"isi"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request"})
	}
	if req.MPP == "" || req.Isi == "" {
		return c.Status(400).JSON(fiber.Map{"message": "nama teknisi dan isi laporan wajib diisi"})
	}
	tanggal := time.Now()
	if req.Tanggal != "" {
		if t, err := time.Parse("2006-01-02", req.Tanggal); err == nil {
			tanggal = t
		}
	}
	var companyID int64
	if err := h.db.QueryRow(context.Background(),
		`SELECT id FROM company ORDER BY id ASC LIMIT 1`).Scan(&companyID); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "company belum ada"})
	}
	var id int64
	err := h.db.QueryRow(context.Background(), `
		INSERT INTO daily_report (tanggal, shift, mesin, asset_id, kategori, kendala, action, mpp, isi, company_id, created_at, updated_at)
		VALUES ($1, NULLIF($2,''), NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), NULLIF($9,''), $10, NOW(), NOW())
		RETURNING id`,
		tanggal, req.Shift, req.Mesin, req.AssetID, req.Kategori, req.Kendala, req.Action, req.MPP, req.Isi, companyID).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal menyimpan: " + err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}

func (h *Handler) createReport(c *fiber.Ctx) error {
	var req struct {
		Tanggal  string `json:"tanggal"`
		Shift    string `json:"shift"`
		Mesin    string `json:"mesin"`
		AssetID  *int64 `json:"assetId"`
		Kategori string `json:"kategori"`
		Kendala  string `json:"kendala"`
		Action   string `json:"action"`
		MPP      string `json:"mpp"`
		IssueID  *int64 `json:"issueId"`
		Isi      string `json:"isi"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.Status(400).JSON(fiber.Map{"message": "company tidak ditemukan"})
	}
	tanggal := time.Now()
	if req.Tanggal != "" {
		if t, err := time.Parse("2006-01-02", req.Tanggal); err == nil {
			tanggal = t
		}
	}
	var id int64
	err := h.db.QueryRow(context.Background(), `
		INSERT INTO daily_report (tanggal, shift, mesin, asset_id, kategori, kendala, action, mpp, issue_id, isi, company_id, created_by, created_at, updated_at)
		VALUES ($1, NULLIF($2,''), NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), $9, NULLIF($10,''), $11, $12, NOW(), NOW())
		RETURNING id`,
		tanggal, req.Shift, req.Mesin, req.AssetID, req.Kategori, req.Kendala, req.Action, req.MPP, req.IssueID, req.Isi, *companyID, uid).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal menyimpan: " + err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}

func (h *Handler) patchReport(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Tanggal string `json:"tanggal"`
		Shift   string `json:"shift"`
		Mesin   string `json:"mesin"`
		Kendala string `json:"kendala"`
		Action  string `json:"action"`
		MPP     string `json:"mpp"`
		Kategori string `json:"kategori"`
		Isi     string `json:"isi"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request"})
	}
	_, err := h.db.Exec(context.Background(),
		`UPDATE daily_report SET
			tanggal=COALESCE(NULLIF($1,'')::date, tanggal),
			shift=COALESCE(NULLIF($2,''),shift),
			mesin=COALESCE(NULLIF($3,''),mesin),
			kendala=COALESCE(NULLIF($4,''),kendala),
			action=COALESCE(NULLIF($5,''),action),
			mpp=COALESCE(NULLIF($6,''),mpp),
			kategori=COALESCE(NULLIF($7,''),kategori),
			isi=COALESCE(NULLIF($8,''),isi),
			updated_at=NOW()
		WHERE id=$9`,
		req.Tanggal, req.Shift, req.Mesin, req.Kendala, req.Action, req.MPP, req.Kategori, req.Isi, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal update"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) deleteReport(c *fiber.Ctx) error {
	_, err := h.db.Exec(context.Background(), `DELETE FROM daily_report WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal hapus"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ---------- TODOS ----------

type Todo struct {
	ID        int64   `json:"id"`
	Uraian    string  `json:"uraian"`
	Status    string  `json:"status"`
	PIC       *string `json:"pic"`
	DueDate   *string `json:"dueDate"`
	Note      *string `json:"note"`
	IssueID   *int64  `json:"issueId"`
	CompanyID int64   `json:"companyId"`
	CreatedAt string  `json:"createdAt"`
	// Rentang hari (bar "line" di kalender). Bila kosong dipakai dueDate.
	StartDate *string `json:"startDate"`
	EndDate   *string `json:"endDate"`
	// Kategori agenda: INTERNAL (hijau) atau WORK_ORDER (jingga).
	Category string `json:"category"`
}

const todoCols = `id, uraian, status, pic, due_date, note, issue_id, company_id, created_at, start_date, end_date, category`

func scanTodo(s interface{ Scan(...interface{}) error }) (Todo, error) {
	var v Todo
	var dueDate *time.Time
	var startDate *time.Time
	var endDate *time.Time
	var createdAt time.Time
	err := s.Scan(&v.ID, &v.Uraian, &v.Status, &v.PIC, &dueDate, &v.Note, &v.IssueID, &v.CompanyID, &createdAt, &startDate, &endDate, &v.Category)
	if err == nil {
		if dueDate != nil {
			d := dueDate.Format("2006-01-02")
			v.DueDate = &d
		}
		if startDate != nil {
			d := startDate.Format("2006-01-02")
			v.StartDate = &d
		}
		if endDate != nil {
			d := endDate.Format("2006-01-02")
			v.EndDate = &d
		}
		// Fallback: tanpa rentang eksplisit, pakai due_date sebagai 1 hari.
		if v.StartDate == nil && v.DueDate != nil {
			s := *v.DueDate
			v.StartDate = &s
			v.EndDate = &s
		}
		if v.EndDate == nil && v.StartDate != nil {
			e := *v.StartDate
			v.EndDate = &e
		}
		v.CreatedAt = createdAt.Format(time.RFC3339)
	}
	return v, err
}

func (h *Handler) searchTodos(c *fiber.Ctx) error {
	p, ps := page(c)
	var f struct {
		Query    string `json:"query"`
		Status   string `json:"status"`
		PIC      string `json:"pic"`
		DateFrom string `json:"dateFrom"`
		DateTo   string `json:"dateTo"`
	}
	_ = c.BodyParser(&f)
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if f.Status != "" {
		where = append(where, "status=$"+strconv.Itoa(len(args)+1))
		args = append(args, f.Status)
	}
	if f.PIC != "" {
		where = append(where, "pic ILIKE $"+strconv.Itoa(len(args)+1))
		args = append(args, "%"+f.PIC+"%")
	}
	if f.Query != "" {
		where = append(where, "(uraian ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR note ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+f.Query+"%")
	}
	// Filter rentang tanggal: todo yang beririsan dengan [from, to].
	// Kolom start_date/date akhir memakai due_date sebagai fallback.
	if f.DateFrom != "" {
		if t, err := time.Parse("2006-01-02", f.DateFrom); err == nil {
			where = append(where, "COALESCE(end_date, due_date) >= $"+strconv.Itoa(len(args)+1))
			args = append(args, t)
		}
	}
	if f.DateTo != "" {
		if t, err := time.Parse("2006-01-02", f.DateTo); err == nil {
			where = append(where, "COALESCE(start_date, due_date) <= $"+strconv.Itoa(len(args)+1))
			args = append(args, t)
		}
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	total := countTotal(context.Background(), h.db, "todo_list", whereStr, args)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+todoCols+` FROM todo_list`+whereStr+
			` ORDER BY COALESCE(start_date, due_date) ASC NULLS LAST, id DESC LIMIT $`+strconv.Itoa(len(args)+1)+
			` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, ps, (p-1)*ps)...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []Todo{}
	for rows.Next() {
		v, err := scanTodo(rows)
		if err != nil {
			continue
		}
		list = append(list, v)
	}
	return c.JSON(springPage(list, total, p, ps))
}

func (h *Handler) createTodo(c *fiber.Ctx) error {
	var req struct {
		Uraian    string `json:"uraian"`
		PIC       string `json:"pic"`
		DueDate   string `json:"dueDate"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		Category  string `json:"category"`
		Note      string `json:"note"`
		IssueID   *int64 `json:"issueId"`
	}
	if err := c.BodyParser(&req); err != nil || req.Uraian == "" {
		return c.Status(400).JSON(fiber.Map{"message": "uraian wajib diisi"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.Status(400).JSON(fiber.Map{"message": "company tidak ditemukan"})
	}
	parseDate := func(s string) *time.Time {
		if s == "" {
			return nil
		}
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return &t
		}
		return nil
	}
	dueDate := parseDate(req.DueDate)
	startDate := parseDate(req.StartDate)
	endDate := parseDate(req.EndDate)
	// Kategori agenda: INTERNAL (default) atau WORK_ORDER.
	category := strings.ToUpper(strings.TrimSpace(req.Category))
	if category != "WORK_ORDER" {
		category = "INTERNAL"
	}
	// Fallback: rentang kosong -> due_date sebagai satu hari.
	if startDate == nil {
		startDate = dueDate
	}
	if startDate != nil && endDate == nil {
		endDate = startDate
	}
	// Tanggal selesai tidak boleh sebelum tanggal mulai.
	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		startDate, endDate = endDate, startDate
	}
	if dueDate == nil {
		dueDate = endDate
	}
	var id int64
	err := h.db.QueryRow(context.Background(), `
		INSERT INTO todo_list (uraian, pic, due_date, note, issue_id, company_id, created_by, created_at, updated_at, start_date, end_date, category)
		VALUES ($1, NULLIF($2,''), $3, NULLIF($4,''), $5, $6, $7, NOW(), NOW(), $8, $9, $10)
		RETURNING id`,
		req.Uraian, req.PIC, dueDate, req.Note, req.IssueID, *companyID, uid, startDate, endDate, category).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal menyimpan: " + err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}

func (h *Handler) patchTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status    string `json:"status"`
		Note      string `json:"note"`
		PIC       string `json:"pic"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		DueDate   string `json:"dueDate"`
		Category  string `json:"category"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request"})
	}
	if req.Status != "" && req.Status != "OPEN" && req.Status != "DONE" {
		return c.Status(400).JSON(fiber.Map{"message": "status tidak valid"})
	}
	parseDate := func(s string) *time.Time {
		if s == "" {
			return nil
		}
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return &t
		}
		return nil
	}
	_, err := h.db.Exec(context.Background(), `
		UPDATE todo_list SET
			status=COALESCE(NULLIF($1,''),status),
			note=COALESCE(NULLIF($2,''),note),
			pic=COALESCE(NULLIF($3,''),pic),
			start_date=COALESCE($4,start_date),
			end_date=COALESCE($5,end_date),
			due_date=COALESCE($6,due_date),
			category=COALESCE(NULLIF($7,''),category),
			updated_at=NOW() WHERE id=$8`,
		req.Status, req.Note, req.PIC,
		parseDate(req.StartDate), parseDate(req.EndDate), parseDate(req.DueDate), req.Category, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal update"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) deleteTodo(c *fiber.Ctx) error {
	_, err := h.db.Exec(context.Background(), `DELETE FROM todo_list WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "gagal hapus"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ---------- MACHINERY STATUS (agregat: mesin + issue terbuka) ----------

func (h *Handler) machineryStatus(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	if companyID == nil {
		return c.JSON([]interface{}{})
	}
	rows, err := h.db.Query(context.Background(), `
		SELECT a.id, a.name, a.kode_bm, a.line,
			(SELECT string_agg(mi.issue, ' | ') FROM maintenance_issue mi
			 WHERE mi.asset_id = a.id AND mi.status IN ('TERBUKA','DIKERJAKAN')),
			(SELECT string_agg(mi.action_plan, ' | ') FROM maintenance_issue mi
			 WHERE mi.asset_id = a.id AND mi.status IN ('TERBUKA','DIKERJAKAN')),
			(SELECT count(*) FROM maintenance_issue mi
			 WHERE mi.asset_id = a.id AND mi.status IN ('TERBUKA','DIKERJAKAN'))
		FROM asset a WHERE a.company_id=$1 AND a.archived=false
		ORDER BY a.name ASC`, *companyID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name string
		var kodeBM, line, issues, plans *string
		var openCount int64
		if err := rows.Scan(&id, &name, &kodeBM, &line, &issues, &plans, &openCount); err != nil {
			continue
		}
		status := "OK"
		if openCount > 0 {
			status = "ADA ISSUE"
		}
		list = append(list, fiber.Map{
			"id": id, "mesin": name, "kodeBM": kodeBM, "line": line,
			"issue": issues, "actionPlan": plans, "status": status,
			"openCount": openCount,
		})
	}
	return c.JSON(list)
}
