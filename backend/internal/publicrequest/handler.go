// Package publicrequest menangani pengajuan eksternal tanpa akun
// (client/supplier) beserta workflow tahapannya:
// DIAJUKAN -> DIVERIFIKASI -> DIRENCANAKAN -> DIKONVERSI -> SELESAI -> DITUTUP
// (DITOLAK/DIBATALKAN terminal dari tahap awal; eksekusi di Work Order)
// (auto-create work order terjadi saat DIKONVERSI, bukan saat verifikasi)
package publicrequest

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	pagefmt "cmms-go/internal/page"
	"cmms-go/internal/pillars"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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
	// Publik: tanpa auth
	pub := r.Group("/public/requests")
	pub.Post("/", h.submit)
	pub.Get("/:uuid", h.track)
	pub.Post("/:uuid/cancel", h.cancelPublic) // pemohon batalkan via kode tracking
	pub.Post("/:uuid/upload-signed", h.uploadSignedDoc) // pemohon upload dokumen ttd atasan

	// Dokumen Work Order publik (read-only, cetak A4).
	// Token = work_order.public_token atau public_request.uuid.
	r.Get("/public/work-orders/:token", h.publicWorkOrderDocument)

	// Internal: butuh login
	g := r.Group("/public-requests", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/:id", h.getByID)
	g.Patch("/:id", h.update)
	g.Get("/:id/history", h.history)
}

const columns = `id, uuid, type, requester_name, requester_position, requester_dept,
	requester_contact, description, symptoms, urgency, asset_id, asset_name, location, material_needs,
	status, estimate_date, estimate_notes, assigned_to, progress_notes, started_at,
	completed_at, completion_notes, requester_boss_name, requester_boss_sign,
	executor_boss_name, executor_boss_sign, work_order_id, company_id, created_at, updated_at,
	requester_sign, action_plan, estimate_duration, reduce_stock, completion_photos,
	COALESCE(NULLIF(custom_id,''), 'REQ-'||id) AS custom_id,
	product, line_name, machine_no, requester_boss_position,
	executor_name, executor_position, executor_sign,
	issue, root_cause, action_taken, work_time_minutes, closed_at,
	suggested_action, plan_time, executor_boss_position,
	COALESCE(preventive_status,'DIPROSES') AS preventive_status,
	signed_doc_url`

type PublicRequest struct {
	ID               int64          `json:"id"`
	UUID             string         `json:"uuid"`
	Type             string         `json:"type"`
	RequesterName    string         `json:"requesterName"`
	RequesterPos     *string        `json:"requesterPosition"`
	RequesterDept    *string        `json:"requesterDept"`
	RequesterContact *string        `json:"requesterContact"`
	Description      string         `json:"description"`
	Symptoms         *string        `json:"symptoms"`
	Urgency          string         `json:"urgency"`
	AssetID          *int64         `json:"assetId"`
	AssetName        *string        `json:"assetName"`
	Location         *string        `json:"location"`
	MaterialNeeds    *string        `json:"materialNeeds"`
	Status           string         `json:"status"`
	EstimateDate     *time.Time     `json:"estimateDate"`
	EstimateNotes    *string        `json:"estimateNotes"`
	AssignedTo       *int64         `json:"assignedTo"`
	ProgressNotes    *string        `json:"progressNotes"`
	StartedAt        *time.Time     `json:"startedAt"`
	CompletedAt      *time.Time     `json:"completedAt"`
	CompletionNotes  *string        `json:"completionNotes"`
	CompletionPhotos *string        `json:"completionPhotos"`
	ReqBossName      *string        `json:"requesterBossName"`
	ReqBossSign      *string        `json:"requesterBossSign"`
	ExecBossName     *string        `json:"executorBossName"`
	ExecBossSign     *string        `json:"executorBossSign"`
	WorkOrderID      *int64         `json:"workOrderId"`
	RequesterSign    *string        `json:"requesterSign"`
	ActionPlan       *string        `json:"actionPlan"`
	EstimateDuration *int           `json:"estimateDuration"`
	ReduceStock      bool           `json:"reduceStock"`
	MaterialParts    []MaterialPart `json:"materialParts"`
	CompanyID        int64          `json:"companyId"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	CustomID         string         `json:"customId"`

	// Field dokumen kertas FRM/ENG/005 & 006
	Product          *string    `json:"product"`
	LineName         *string    `json:"lineName"`
	MachineNo        *string    `json:"machineNo"`
	ReqBossPosition  *string    `json:"requesterBossPosition"`
	ExecutorName     *string    `json:"executorName"`
	ExecutorPosition *string    `json:"executorPosition"`
	ExecutorSign     *string    `json:"executorSign"`
	Issue            *string    `json:"issue"`
	RootCause        *string    `json:"rootCause"`
	ActionTaken      *string    `json:"actionTaken"`
	WorkTimeMinutes  *int       `json:"workTimeMinutes"`
	ClosedAt         *time.Time `json:"closedAt"`

	// FRM/ENG07/00 (Request Preventive Activity)
	SuggestedAction   *string `json:"suggestedAction"`
	PlanTime          *string `json:"planTime"`
	ExecBossPosition  *string `json:"executorBossPosition"`
	PreventiveStatus  string  `json:"preventiveStatus"`
	SignedDocURL      *string `json:"signedDocUrl"`

	// Metadata Work Order (diisi saat dibaca, bukan kolom public_request)
	WorkOrderNo *string `json:"workOrderNo"`
	PublicToken *string `json:"publicToken"`
}

// MaterialPart adalah sparepart terpilih dari stok pada tahap perencanaan.
// Stock adalah sisa stok saat data dibaca (untuk ditampilkan di UI).
// Spec/PartNumber/Note mengikuti kolom tabel kertas "Sparepart & Material".
type MaterialPart struct {
	PartID     int64   `json:"partId"`
	Quantity   int     `json:"quantity"`
	Name       string  `json:"name"`
	Unit       *string `json:"unit"`
	Cost       float64 `json:"cost"`
	Stock      float64 `json:"stock"`
	Spec       string  `json:"spec"`
	PartNumber string  `json:"partNumber"`
	Note       string  `json:"note"`
}

func scanPR(s interface{ Scan(...interface{}) error }) (PublicRequest, error) {
	var p PublicRequest
	err := s.Scan(&p.ID, &p.UUID, &p.Type, &p.RequesterName, &p.RequesterPos,
		&p.RequesterDept, &p.RequesterContact, &p.Description, &p.Symptoms, &p.Urgency,
		&p.AssetID, &p.AssetName,
		&p.Location, &p.MaterialNeeds, &p.Status, &p.EstimateDate, &p.EstimateNotes,
		&p.AssignedTo, &p.ProgressNotes, &p.StartedAt, &p.CompletedAt, &p.CompletionNotes,
		&p.ReqBossName, &p.ReqBossSign, &p.ExecBossName, &p.ExecBossSign,
		&p.WorkOrderID, &p.CompanyID, &p.CreatedAt, &p.UpdatedAt, &p.RequesterSign, &p.ActionPlan,
		&p.EstimateDuration, &p.ReduceStock, &p.CompletionPhotos, &p.CustomID,
		&p.Product, &p.LineName, &p.MachineNo, &p.ReqBossPosition,
		&p.ExecutorName, &p.ExecutorPosition, &p.ExecutorSign,
		&p.Issue, &p.RootCause, &p.ActionTaken, &p.WorkTimeMinutes, &p.ClosedAt,
		&p.SuggestedAction, &p.PlanTime, &p.ExecBossPosition, &p.PreventiveStatus,
		&p.SignedDocURL)
	p.MaterialParts = []MaterialPart{}
	return p, err
}

// attachParts memuat sparepart terpilih untuk sekumpulan pengajuan (hindari N+1).
func (h *Handler) attachParts(ctx context.Context, list []*PublicRequest) {
	if len(list) == 0 {
		return
	}
	ids := make([]int64, 0, len(list))
	byID := make(map[int64]*PublicRequest, len(list))
	for _, p := range list {
		if p.MaterialParts == nil {
			p.MaterialParts = []MaterialPart{}
		}
		ids = append(ids, p.ID)
		byID[p.ID] = p
	}
	rows, err := h.db.Query(ctx,
		`SELECT pp.request_id, pp.part_id, pp.quantity, COALESCE(pt.name,''),
			pt.unit, COALESCE(pt.cost,0)::float8, COALESCE(pt.quantity,0)::float8,
			COALESCE(NULLIF(COALESCE(pp.spec,''),''), COALESCE(NULLIF(pt.description,''),''), ''),
			COALESCE(NULLIF(COALESCE(pp.part_number,''),''), COALESCE(NULLIF(pt.barcode,''),''), ''),
			COALESCE(pp.note,'')
		 FROM public_request_part pp LEFT JOIN part pt ON pt.id = pp.part_id
		 WHERE pp.request_id = ANY($1) ORDER BY pp.id`, ids)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var reqID int64
		var m MaterialPart
		if err := rows.Scan(&reqID, &m.PartID, &m.Quantity, &m.Name, &m.Unit, &m.Cost, &m.Stock,
			&m.Spec, &m.PartNumber, &m.Note); err != nil {
			continue
		}
		if p := byID[reqID]; p != nil {
			p.MaterialParts = append(p.MaterialParts, m)
		}
	}
}

// syncParts mengganti daftar sparepart terpilih milik satu pengajuan.
func (h *Handler) syncParts(ctx context.Context, reqID int64, parts []partInput) error {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM public_request_part WHERE request_id=$1`, reqID); err != nil {
		return err
	}
	for _, part := range parts {
		if part.PartID <= 0 {
			continue
		}
		q := part.Quantity
		if q <= 0 {
			q = 1
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO public_request_part (request_id, part_id, quantity, spec, part_number, note, created_at)
			 VALUES ($1,$2,$3,NULLIF($4,''),NULLIF($5,''),NULLIF($6,''),NOW())`,
			reqID, part.PartID, q, part.Spec, part.PartNumber, part.Note); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// syncLinkedWOParts: bila pengajuan sudah punya Work Order dan WO belum
// dikerjakan (masih draft/approved/planned/scheduled), samakan daftar
// sparepart + durasi + jatuh tempo WO dengan rencana pengajuan terbaru.
// Tanpa memotong stok — pemotongan hanya sekali, saat WO dibuat.
func (h *Handler) syncLinkedWOParts(ctx context.Context, woID, companyID int64, parts []partInput) {
	var status int
	if err := h.db.QueryRow(ctx, `SELECT status FROM work_order WHERE id=$1`, woID).Scan(&status); err != nil {
		return
	}
	if status != 4 && status != 5 && status != 6 && status != 7 {
		return
	}
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM part_quantity WHERE work_order_id=$1`, woID); err != nil {
		return
	}
	for _, p := range parts {
		if p.PartID <= 0 {
			continue
		}
		q := p.Quantity
		if q <= 0 {
			q = 1
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO part_quantity (created_at, updated_at, quantity, company_id, part_id, work_order_id, is_demo)
			 VALUES (NOW(), NOW(), $1, $2, $3, $4, false)`,
			q, companyID, p.PartID, woID); err != nil {
			return
		}
	}
	_ = tx.Commit(ctx)
}

// partInput adalah payload sparepart terpilih dari frontend.
type partInput struct {
	PartID     int64  `json:"partId"`
	Quantity   int    `json:"quantity"`
	Spec       string `json:"spec"`
	PartNumber string `json:"partNumber"`
	Note       string `json:"note"`
}

// validTypes: jenis pengajuan publik yang didukung.
//
// 6 pilar CMMS dilebur menjadi 3 dokumen:
// CORRECTIVE (005), SUPPORT (006), PREVENTIVE (007).
// Alias lama tetap diterima supaya link/QR yang sudah beredar tidak rusak.
var validTypes = map[string]bool{
	"WO": true, "CORRECTIVE": true, "SUPPORT": true,
	"PREVENTIVE": true, "MAINTENANCE": true, "PM": true,
	"FABRICATION": true, "FABRIKASI": true, "IMPROVISASI": true,
	"INSPECTION": true, "INSPEKSI": true,
}

// canonicalType melebur 6 pilar + alias lama menjadi 3 dokumen.
func canonicalType(t string) string {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "PREVENTIVE", "MAINTENANCE", "PM", "INSPECTION", "INSPEKSI":
		return "PREVENTIVE"
	case "SUPPORT", "FABRICATION", "FABRIKASI", "TECHSUPPORT":
		return "SUPPORT"
	default:
		return "CORRECTIVE"
	}
}

// typeAliasesFor mengembalikan semua kode tipe lama yang kini dilebur ke
// satu dokumen, supaya filter daftar tetap menampilkan data historis.
func typeAliasesFor(t string) []string {
	switch canonicalType(t) {
	case "PREVENTIVE":
		return []string{"PREVENTIVE", "MAINTENANCE", "PM", "INSPECTION", "INSPEKSI"}
	case "SUPPORT":
		return []string{"SUPPORT", "FABRICATION", "FABRIKASI", "TECHSUPPORT"}
	default:
		return []string{"CORRECTIVE", "WO", "IMPROVISASI", "IMPROVEMENT"}
	}
}

// validTransition mengatur alur tahapan yang diizinkan:
// DIAJUKAN (pemohon) -> DIVERIFIKASI (SPV: valid/tidak) ->
// DIRENCANAKAN (SPV: jadwal + PIC + part) -> DIKERJAKAN ->
// SELESAI -> DITUTUP. Setiap tahap bisa DITUTUP (ditolak/dibatalkan).
// Alur pengajuan publik:
// DIAJUKAN -> DIVERIFIKASI -> DIRENCANAKAN -> DIKONVERSI -> SELESAI -> DITUTUP
// DITOLAK / DIBATALKAN bisa dari tahap awal; DITUTUP menutup manual.
// Eksekusi terjadi di Work Order (auto-create saat DIKONVERSI), bukan di pengajuan.
var validTransition = map[string][]string{
	"DIAJUKAN":     {"DIVERIFIKASI", "DITOLAK", "DIBATALKAN"},
	"DIVERIFIKASI": {"DIRENCANAKAN", "DITOLAK", "DIBATALKAN", "DITUTUP"},
	"DIRENCANAKAN": {"DIKONVERSI", "DITOLAK", "DIBATALKAN", "DITUTUP"},
	"DIKONVERSI":   {"SELESAI", "DITUTUP"},
	"SELESAI":      {"DITUTUP"},
	"DITOLAK":      {},
	"DIBATALKAN":   {},
	"DITUTUP":      {},
}

func allowedTransition(from, to string) bool {
	for _, s := range validTransition[from] {
		if s == to {
			return true
		}
	}
	return false
}

// submit: pengajuan publik tanpa auth.
func (h *Handler) submit(c *fiber.Ctx) error {
	var req struct {
		Type             string `json:"type"`
		RequesterName    string `json:"requesterName"`
		RequesterPos     string `json:"requesterPosition"`
		RequesterDept    string `json:"requesterDept"`
		RequesterContact string `json:"requesterContact"`
		Description      string `json:"description"`
		Symptoms         string `json:"symptoms"`
		Urgency          string `json:"urgency"`
		AssetID          *int64 `json:"assetId"`
		AssetName        string `json:"assetName"`
		Location         string `json:"location"`
		CompanyID        *int64 `json:"companyId"`
		RequesterSign    string `json:"requesterSign"`
		// Field dokumen kertas (opsional, boleh kosong)
		Product               string `json:"product"`
		LineName              string `json:"lineName"`
		MachineNo             string `json:"machineNo"`
		RequesterBossName     string `json:"requesterBossName"`
		RequesterBossPosition string `json:"requesterBossPosition"`
		SuggestedAction       string `json:"suggestedAction"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	if !validTypes[req.Type] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "type tidak valid"})
	}
	req.Type = canonicalType(req.Type)
	if req.RequesterName == "" || req.Description == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nama pemohon dan uraian wajib diisi"})
	}
	if req.RequesterSign == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "tanda tangan pemohon wajib diisi"})
	}
	urgency := req.Urgency
	if urgency != "MENDESAK" && urgency != "KRITIS" {
		urgency = "NORMAL"
	}
	ctx := context.Background()
	companyID := req.CompanyID
	if companyID == nil {
		var first int64
		if err := h.db.QueryRow(ctx, `SELECT id FROM company ORDER BY id ASC LIMIT 1`).Scan(&first); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "company belum ada"})
		}
		companyID = &first
	}
	uid := uuid.NewString()
	now := time.Now()

	// Snapshot data mesin (Line & Nomor Mesin) dari master asset, supaya
	// dokumen cetak tidak berubah saat data asset diedit kemudian.
	assetName := req.AssetName
	lineName := req.LineName
	machineNo := req.MachineNo
	if req.AssetID != nil {
		var name, line, serial, kodeBM *string
		if err := h.db.QueryRow(ctx,
			`SELECT name, line, serial_number, kode_bm FROM asset WHERE id=$1`,
			*req.AssetID).Scan(&name, &line, &serial, &kodeBM); err == nil {
			if strings.TrimSpace(assetName) == "" && name != nil {
				assetName = *name
			}
			if strings.TrimSpace(lineName) == "" && line != nil {
				lineName = *line
			}
			if strings.TrimSpace(machineNo) == "" {
				if serial != nil && *serial != "" {
					machineNo = *serial
				} else if kodeBM != nil {
					machineNo = *kodeBM
				}
			}
		}
	}

	var p PublicRequest
	p, err := scanPR(h.db.QueryRow(ctx,
		`INSERT INTO public_request (uuid, type, requester_name, requester_position, requester_dept,
			requester_contact, description, symptoms, urgency, asset_id, asset_name, location,
			status, company_id, created_at, updated_at, requester_sign,
			product, line_name, machine_no, requester_boss_name, requester_boss_position,
			suggested_action)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'DIAJUKAN',$13,$14,$14,NULLIF($15,''),
			NULLIF($16,''),NULLIF($17,''),NULLIF($18,''),NULLIF($19,''),NULLIF($20,''),NULLIF($21,''))
		 RETURNING `+columns,
		uid, req.Type, req.RequesterName, nullStr(req.RequesterPos), nullStr(req.RequesterDept),
		nullStr(req.RequesterContact), req.Description, nullStr(req.Symptoms), urgency,
		req.AssetID, nullStr(assetName),
		nullStr(req.Location), *companyID, now, req.RequesterSign,
		req.Product, lineName, machineNo, req.RequesterBossName, req.RequesterBossPosition,
		req.SuggestedAction))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "submit failed: " + err.Error()})
	}
	h.addHistory(ctx, p.ID, "", "DIAJUKAN", nil, "Pengajuan diterima")
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"uuid":    p.UUID,
		"message": "Pengajuan diterima. Simpan kode tracking: " + p.UUID,
	})
}

// track: cek status pengajuan via uuid (publik).
// Semua tanda tangan ditampilkan di halaman lacak (sesuai permintaan):
// pemohon, atasan pemohon, pelaksana, dan atasan pelaksana.
func (h *Handler) track(c *fiber.Ctx) error {
	ctx := context.Background()
	p, err := scanPR(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM public_request WHERE uuid=$1`, c.Params("uuid")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "pengajuan tidak ditemukan"})
	}
	h.attachParts(ctx, []*PublicRequest{&p})
	h.fillWorkOrderMeta(ctx, &p)
	return c.JSON(p)
}

// fillWorkOrderMeta melengkapi data Work Order tertaut untuk dokumen publik:
// nomor WO, token publik, nama/posisi pelaksana, dan tanda tangan pelaksana.
// Data ini tidak disimpan di public_request.
func (h *Handler) fillWorkOrderMeta(ctx context.Context, p *PublicRequest) {
	if p.WorkOrderID != nil {
		var woNo, token, signature, execName, execPos *string
		var completedOn *time.Time
		var completedBy *int64
		err := h.db.QueryRow(ctx,
			`SELECT COALESCE(NULLIF(custom_id,''), 'WO-'||id), public_token::text,
				signature, completed_on, completed_by_id,
				(SELECT COALESCE(NULLIF(TRIM(COALESCE(u.first_name,'')||' '||COALESCE(u.last_name,'')),''), u.email)
				   FROM own_user u WHERE u.id = COALESCE(work_order.completed_by_id, work_order.primary_user_id)),
				(SELECT u.job_title FROM own_user u WHERE u.id = COALESCE(work_order.completed_by_id, work_order.primary_user_id))
			 FROM work_order WHERE id=$1`, *p.WorkOrderID).
			Scan(&woNo, &token, &signature, &completedOn, &completedBy, &execName, &execPos)
		if err == nil {
			p.WorkOrderNo = woNo
			p.PublicToken = token
			if signature != nil && *signature != "" && (p.ExecutorSign == nil || *p.ExecutorSign == "") {
				p.ExecutorSign = signature
			}
			if execName != nil && *execName != "" && (p.ExecutorName == nil || *p.ExecutorName == "") {
				p.ExecutorName = execName
			}
			if execPos != nil && *execPos != "" && (p.ExecutorPosition == nil || *p.ExecutorPosition == "") {
				p.ExecutorPosition = execPos
			}
			if completedOn != nil && p.ClosedAt == nil {
				p.ClosedAt = completedOn
			}
		}
	}

	// Jika nama pelaksana masih kosong tapi pengajuan sudah ditugaskan ke PIC (AssignedTo),
	// otomatis ambil nama dan posisi PIC tersebut sebagai Pelaksana.
	if (p.ExecutorName == nil || *p.ExecutorName == "") && p.AssignedTo != nil {
		var name, jobTitle *string
		_ = h.db.QueryRow(ctx,
			`SELECT COALESCE(NULLIF(TRIM(COALESCE(first_name,'')||' '||COALESCE(last_name,'')),''), email), job_title
			 FROM own_user WHERE id=$1`, *p.AssignedTo).Scan(&name, &jobTitle)
		if name != nil {
			p.ExecutorName = name
		}
		if jobTitle != nil && (p.ExecutorPosition == nil || *p.ExecutorPosition == "") {
			p.ExecutorPosition = jobTitle
		}
	}
}

// PublicDoc adalah dokumen Work Order yang boleh dibuka tanpa login.
// Isinya sengaja dibatasi: tanpa biaya, stok, kontak pribadi, atau catatan
// internal. Data pengajuan (bila ada) disertakan apa adanya untuk dicetak.
type PublicDoc struct {
	Type             string         `json:"type"`
	WONo             string         `json:"woNo"`
	Title            string         `json:"title"`
	Description      string         `json:"description"`
	WOStatus         *int           `json:"woStatus"`
	Priority         *int           `json:"priority"`
	WOCompletedOn    *time.Time     `json:"woCompletedOn"`
	PublicToken      string         `json:"publicToken"`
	WOSignature      *string        `json:"woSignature"`
	AssetID          *int64         `json:"assetId"`
	ExecutorName     *string        `json:"executorName"`
	ExecutorPosition *string        `json:"executorPosition"`
	Request          *PublicRequest `json:"request,omitempty"`
}

// publicWorkOrderDocument: GET /public/work-orders/:token
// Menampilkan dokumen FRM/ENG/005 (CORRECTIVE) atau FRM/ENG/006 (SUPPORT
// dan pilar lain) dalam bentuk read-only untuk dicetak.
func (h *Handler) publicWorkOrderDocument(c *fiber.Ctx) error {
	ctx := context.Background()
	token := strings.TrimSpace(c.Params("token"))
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "token kosong"})
	}

	var woID int64
	if err := h.db.QueryRow(ctx,
		`SELECT id FROM work_order WHERE public_token::text=$1`, token).Scan(&woID); err != nil {
		// Kompatibel dengan kode tracking pengajuan yang sudah beredar.
		var reqID int64
		if e2 := h.db.QueryRow(ctx,
			`SELECT id FROM public_request WHERE uuid=$1`, token).Scan(&reqID); e2 != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "dokumen tidak ditemukan"})
		}
		var linked *int64
		_ = h.db.QueryRow(ctx, `SELECT work_order_id FROM public_request WHERE id=$1`, reqID).Scan(&linked)
		if linked == nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "Work Order belum dibuat untuk pengajuan ini"})
		}
		woID = *linked
	}

	var doc PublicDoc
	var reqID *int64
	if err := h.db.QueryRow(ctx,
		`SELECT COALESCE(NULLIF(custom_id,''), 'WO-'||id), title, COALESCE(description,''),
			status, priority, completed_on, public_token::text, signature, request_id,
			asset_id,
			(SELECT COALESCE(NULLIF(TRIM(COALESCE(u.first_name,'')||' '||COALESCE(u.last_name,'')),''), u.email)
			   FROM own_user u WHERE u.id = work_order.completed_by_id),
			(SELECT u.job_title FROM own_user u WHERE u.id = work_order.completed_by_id)
		 FROM work_order WHERE id=$1`, woID).
		Scan(&doc.WONo, &doc.Title, &doc.Description, &doc.WOStatus, &doc.Priority,
			&doc.WOCompletedOn, &doc.PublicToken, &doc.WOSignature, &reqID,
			&doc.AssetID, &doc.ExecutorName, &doc.ExecutorPosition); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "dokumen tidak ditemukan"})
	}

	doc.Type = "WO"
	if reqID != nil {
		req, err := scanPR(h.db.QueryRow(ctx,
			`SELECT `+columns+` FROM public_request WHERE id=$1`, *reqID))
		if err == nil {
			h.attachParts(ctx, []*PublicRequest{&req})
			doc.Request = &req
			doc.Type = req.Type
		}
	}
	return c.JSON(doc)
}

// cancelPublic: pemohon membatalkan pengajuannya sendiri via kode tracking (UUID).
// Hanya bisa jika status masih DIAJUKAN / DIVERIFIKASI / DIRENCANAKAN.
func (h *Handler) cancelPublic(c *fiber.Ctx) error {
	ctx := context.Background()
	p, err := scanPR(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM public_request WHERE uuid=$1`, c.Params("uuid")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "pengajuan tidak ditemukan"})
	}
	if !allowedTransition(p.Status, "DIBATALKAN") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "pengajuan dengan status " + p.Status + " tidak bisa dibatalkan"})
	}
	np, err := scanPR(h.db.QueryRow(ctx,
		`UPDATE public_request SET status='DIBATALKAN', updated_at=NOW() WHERE id=$1 RETURNING `+columns,
		p.ID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal membatalkan"})
	}
	_ = np
	h.addHistory(ctx, p.ID, p.Status, "DIBATALKAN", nil, "Dibatalkan oleh pemohon")
	return c.JSON(fiber.Map{"success": true, "status": "DIBATALKAN"})
}

// uploadSignedDoc menangani upload dokumen fisik bertanda tangan basah oleh atasan pemohon.
func (h *Handler) uploadSignedDoc(c *fiber.Ctx) error {
	ctx := context.Background()
	uuidParam := c.Params("uuid")

	var prID, companyID int64
	var status string
	err := h.db.QueryRow(ctx, `SELECT id, company_id, status FROM public_request WHERE uuid=$1`, uuidParam).Scan(&prID, &companyID, &status)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "pengajuan tidak ditemukan"})
	}

	storageDir := "./storage"
	_ = os.MkdirAll(storageDir, 0755)

	var docURL string

	fh, err := c.FormFile("file")
	if err == nil {
		filename := strconv.FormatInt(time.Now().UnixNano(), 10) + "_" + filepath.Base(fh.Filename)
		dst := filepath.Join(storageDir, filename)
		if err := c.SaveFile(fh, dst); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal menyimpan file"})
		}
		var fileID int64
		now := time.Now()
		_ = h.db.QueryRow(ctx,
			`INSERT INTO file (name, url, type, hidden, company_id, created_at, updated_at)
			 VALUES ($1, $2, 0, false, $3, $4, $4) RETURNING id`,
			fh.Filename, dst, companyID, now).Scan(&fileID)
		if fileID > 0 {
			docURL = "/files/" + strconv.FormatInt(fileID, 10) + "/download"
		} else {
			docURL = "/storage/" + filename
		}
	} else {
		var body struct {
			SignedDocURL string `json:"signedDocUrl"`
		}
		if err := c.BodyParser(&body); err == nil && body.SignedDocURL != "" {
			docURL = body.SignedDocURL
		}
	}

	if docURL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "file atau signedDocUrl wajib disertakan"})
	}

	_, err = h.db.Exec(ctx, `UPDATE public_request SET signed_doc_url=$1, updated_at=NOW() WHERE id=$2`, docURL, prID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal memperbarui dokumen"})
	}

	return c.JSON(fiber.Map{
		"success":      true,
		"signedDocUrl": docURL,
		"message":      "Dokumen bertanda tangan berhasil disimpan",
	})
}

// search: list untuk internal (supervisor+).
// Mendukung filter (status, type, urgency, rentang tanggal), pencarian teks,
// sorting, dan paginasi agar daftar pengajuan eksternal tidak bercampur.
func (h *Handler) search(c *fiber.Ctx) error {
	var req struct {
		Status    string `json:"status"`
		Type      string `json:"type"`
		Urgency   string `json:"urgency"`
		Query     string `json:"query"`
		DateFrom  string `json:"dateFrom"`
		DateTo    string `json:"dateTo"`
		Page      int    `json:"page"`
		PageNum   *int   `json:"pageNum"`
		PageSize  int    `json:"pageSize"`
		SortField string `json:"sortField"`
		Direction string `json:"direction"`
	}
	_ = c.BodyParser(&req)
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(ctx, h.db, uid)

	page := 1
	if req.PageNum != nil {
		page = *req.PageNum + 1
	} else if req.Page >= 1 {
		page = req.Page
	}
	if req.PageSize < 1 || req.PageSize > 200 {
		req.PageSize = 20
	}
	offset := (page - 1) * req.PageSize

	where := []string{}
	args := []interface{}{}
	// Filter perusahaan: bila companyID nil (mis. super admin tanpa company),
	// jangan pakai `company_id = NULL` (selalu 0 hasil tanpa error).
	if companyID != nil {
		where = append(where, "company_id=$1")
		args = append(args, companyID)
	}
	if req.Status != "" {
		where = append(where, "status=$"+strconv.Itoa(len(args)+1))
		args = append(args, req.Status)
	}
	if req.Type != "" {
		// 6 pilar dilebur jadi 3 dokumen: filter PREVENTIVE juga menarik baris
		// lama bertipe INSPECTION/MAINTENANCE/PM, dst.
		aliases := typeAliasesFor(req.Type)
		ph := make([]string, 0, len(aliases))
		for _, a := range aliases {
			args = append(args, a)
			ph = append(ph, "$"+strconv.Itoa(len(args)))
		}
		where = append(where, "UPPER(type) IN ("+strings.Join(ph, ",")+")")
	}
	if req.Urgency != "" {
		where = append(where, "urgency=$"+strconv.Itoa(len(args)+1))
		args = append(args, req.Urgency)
	}
	if req.DateFrom != "" {
		if d, err := time.Parse("2006-01-02", req.DateFrom); err == nil {
			where = append(where, "created_at >= $"+strconv.Itoa(len(args)+1))
			args = append(args, d)
		}
	}
	if req.DateTo != "" {
		if d, err := time.Parse("2006-01-02", req.DateTo); err == nil {
			endOfDay := d.Add(24 * time.Hour)
			where = append(where, "created_at < $"+strconv.Itoa(len(args)+1))
			args = append(args, endOfDay)
		}
	}
	if q := strings.TrimSpace(req.Query); q != "" {
		where = append(where, "(requester_name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR requester_dept ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR description ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR asset_name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR custom_id ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+q+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}

	// Sorting (whitelist kolom).
	sortCol := "created_at"
	switch req.SortField {
	case "id", "customId":
		sortCol = "id"
	case "type":
		sortCol = "type"
	case "requesterName":
		sortCol = "requester_name"
	case "requesterDept":
		sortCol = "requester_dept"
	case "assetName":
		sortCol = "asset_name"
	case "urgency":
		sortCol = "urgency"
	case "status":
		sortCol = "status"
	case "estimateDate":
		sortCol = "estimate_date"
	case "updatedAt":
		sortCol = "updated_at"
	case "createdAt":
		sortCol = "created_at"
	}
	dir := "DESC"
	if strings.ToUpper(req.Direction) == "ASC" {
		dir = "ASC"
	}

	var total int64
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM public_request`+whereStr, args...).Scan(&total)

	q := `SELECT ` + columns + ` FROM public_request` + whereStr +
		` ORDER BY ` + sortCol + ` ` + dir + ` NULLS LAST LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(ctx, q, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed: " + err.Error()})
	}
	defer rows.Close()
	list := []*PublicRequest{}
	for rows.Next() {
		p, err := scanPR(rows)
		if err != nil {
			continue
		}
		pp := p
		list = append(list, &pp)
	}
	h.attachParts(ctx, list)
	items := make([]interface{}, 0, len(list))
	for _, p := range list {
		items = append(items, p)
	}
	return c.JSON(pagefmt.Response(items, total, page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	ctx := context.Background()
	p, err := scanPR(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM public_request WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
	}
	h.attachParts(ctx, []*PublicRequest{&p})
	h.fillWorkOrderMeta(ctx, &p)
	return c.JSON(p)
}

// update: ubah tahapan + data workflow (internal).
func (h *Handler) update(c *fiber.Ctx) error {
	var req struct {
		Status           *string     `json:"status"`
		EstimateDate     *string     `json:"estimateDate"`
		EstimateNotes    *string     `json:"estimateNotes"`
		AssignedTo       *int64      `json:"assignedTo"`
		ProgressNotes    *string     `json:"progressNotes"`
		CompletionNotes  *string     `json:"completionNotes"`
		CompletionPhotos *string     `json:"completionPhotos"`
		MaterialNeeds    *string     `json:"materialNeeds"`
		ActionPlan       *string     `json:"actionPlan"`
		ReqBossName      *string     `json:"requesterBossName"`
		ReqBossSign      *string     `json:"requesterBossSign"`
		ExecBossName     *string     `json:"executorBossName"`
		ExecBossSign     *string     `json:"executorBossSign"`
		WorkOrderID      *int64      `json:"workOrderId"`
		Urgency          *string     `json:"urgency"`
		EstimateDuration *int        `json:"estimateDuration"`
		ReduceStock      *bool       `json:"reduceStock"`
		MaterialParts    []partInput `json:"materialParts"`
		Notes            string      `json:"notes"`

		// Field dokumen kertas FRM/ENG/005 & 006
		Product          *string `json:"product"`
		LineName         *string `json:"lineName"`
		MachineNo        *string `json:"machineNo"`
		ReqBossPosition  *string `json:"requesterBossPosition"`
		ExecutorName     *string `json:"executorName"`
		ExecutorPosition *string `json:"executorPosition"`
		ExecutorSign     *string `json:"executorSign"`
		Issue            *string `json:"issue"`
		RootCause        *string `json:"rootCause"`
		ActionTaken      *string `json:"actionTaken"`
		WorkTimeMinutes  *int    `json:"workTimeMinutes"`
		ClosedAt         *string `json:"closedAt"`
		RequesterSign    *string `json:"requesterSign"`

		// FRM/ENG07/00 (Request Preventive Activity)
		SuggestedAction  *string `json:"suggestedAction"`
		PlanTime         *string `json:"planTime"`
		ExecBossPosition *string `json:"executorBossPosition"`
		PreventiveStatus *string `json:"preventiveStatus"`
		SignedDocURL     *string `json:"signedDocUrl"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	if req.PreventiveStatus != nil {
		st := strings.ToUpper(strings.TrimSpace(*req.PreventiveStatus))
		switch st {
		case "DIPROSES", "DITINJAU", "DISETUJUI", "DIBATALKAN":
			req.PreventiveStatus = &st
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "status preventive tidak valid"})
		}
	}
	// Kompatibilitas UI lama: DIKERJAKAN bukan bagian alur pengajuan (eksekusi
	// dilakukan di Work Order), jadi dipetakan ke DIKONVERSI.
	if req.Status != nil {
		st := strings.ToUpper(strings.TrimSpace(*req.Status))
		if st == "DIKERJAKAN" {
			st = "DIKONVERSI"
		}
		req.Status = &st
	}
	ctx := context.Background()
	cur, err := scanPR(h.db.QueryRow(ctx,
		`SELECT `+columns+` FROM public_request WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
	}
	newStatus := cur.Status
	if req.Status != nil && *req.Status != cur.Status {
		if !allowedTransition(cur.Status, *req.Status) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "transisi " + cur.Status + " -> " + *req.Status + " tidak diizinkan"})
		}
		// DITOLAK hanya oleh pemilik akun (endpoint ini butuh login)
		// DIBATALKAN bisa oleh pemilik akun (di sini) atau pemohon (via /public/requests/:uuid/cancel)
		newStatus = *req.Status
	}
	// DIRENCANAKAN wajib: PIC + action plan + estimasi tanggal
	if newStatus == "DIRENCANAKAN" {
		pic := cur.AssignedTo
		if req.AssignedTo != nil {
			pic = req.AssignedTo
		}
		plan := ""
		if cur.ActionPlan != nil {
			plan = *cur.ActionPlan
		}
		if req.ActionPlan != nil {
			plan = *req.ActionPlan
		}
		hasEst := cur.EstimateDate != nil || (req.EstimateDate != nil && *req.EstimateDate != "")
		if pic == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "PIC wajib diisi untuk DIRENCANAKAN"})
		}
		if strings.TrimSpace(plan) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "action plan wajib diisi untuk DIRENCANAKAN"})
		}
		if !hasEst {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "estimasi tanggal wajib diisi untuk DIRENCANAKAN"})
		}
	}
	// DITUTUP (Closing) wajib: Issue dan Root Cause
	if newStatus == "DITUTUP" {
		issue := ""
		if cur.Issue != nil {
			issue = *cur.Issue
		}
		if req.Issue != nil {
			issue = *req.Issue
		}
		rootCause := ""
		if cur.RootCause != nil {
			rootCause = *cur.RootCause
		}
		if req.RootCause != nil {
			rootCause = *req.RootCause
		}
		if strings.TrimSpace(issue) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Issue wajib diisi untuk melakukan closing pengajuan"})
		}
		if strings.TrimSpace(rootCause) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Root Cause wajib diisi untuk melakukan closing pengajuan"})
		}
	}
	now := time.Now()
	var startedAt, completedAt interface{}
	startedAt = cur.StartedAt
	completedAt = cur.CompletedAt
	if newStatus == "DIKONVERSI" && cur.StartedAt == nil {
		startedAt = now
	}
	if newStatus == "SELESAI" && cur.CompletedAt == nil {
		completedAt = now
	}
	var estDate interface{}
	if req.EstimateDate != nil && *req.EstimateDate != "" {
		if d, err := time.Parse("2006-01-02", *req.EstimateDate); err == nil {
			estDate = d
		}
	}
	var closedAt interface{}
	if req.ClosedAt != nil && *req.ClosedAt != "" {
		if d, err := time.Parse(time.RFC3339, *req.ClosedAt); err == nil {
			closedAt = d
		} else if d, err := time.Parse("2006-01-02", *req.ClosedAt); err == nil {
			closedAt = d
		}
	}
	if newStatus == "DITUTUP" && cur.ClosedAt == nil && closedAt == nil {
		closedAt = now
	}
	var p PublicRequest
	urgency := cur.Urgency
	if req.Urgency != nil && (*req.Urgency == "NORMAL" || *req.Urgency == "MENDESAK" || *req.Urgency == "KRITIS") {
		urgency = *req.Urgency
	}
	p, err = scanPR(h.db.QueryRow(ctx,
		`UPDATE public_request SET
			status=$1, estimate_date=COALESCE($2,estimate_date),
			estimate_notes=COALESCE($3,estimate_notes),
			assigned_to=COALESCE($4,assigned_to),
			progress_notes=COALESCE($5,progress_notes),
			started_at=COALESCE($6,started_at),
			completed_at=COALESCE($7,completed_at),
			completion_notes=COALESCE($8,completion_notes),
			requester_boss_name=COALESCE($9,requester_boss_name),
			requester_boss_sign=COALESCE($10,requester_boss_sign),
			executor_boss_name=COALESCE($11,executor_boss_name),
			executor_boss_sign=COALESCE($12,executor_boss_sign),
			work_order_id=COALESCE($13,work_order_id),
			material_needs=COALESCE($14,material_needs),
			action_plan=COALESCE($15,action_plan),
			urgency=$16,
			estimate_duration=COALESCE($17,estimate_duration),
			reduce_stock=COALESCE($18,reduce_stock),
			completion_photos=COALESCE($19,completion_photos),
			product=COALESCE($20,product),
			line_name=COALESCE($21,line_name),
			machine_no=COALESCE($22,machine_no),
			requester_boss_position=COALESCE($23,requester_boss_position),
			executor_name=COALESCE($24,executor_name),
			executor_position=COALESCE($25,executor_position),
			executor_sign=COALESCE($26,executor_sign),
			issue=COALESCE($27,issue),
			root_cause=COALESCE($28,root_cause),
			action_taken=COALESCE($29,action_taken),
			work_time_minutes=COALESCE($30,work_time_minutes),
			closed_at=COALESCE($31,closed_at),
			requester_sign=COALESCE($32,requester_sign),
			suggested_action=COALESCE($33,suggested_action),
			plan_time=COALESCE($34,plan_time),
			executor_boss_position=COALESCE($35,executor_boss_position),
			preventive_status=COALESCE($36,preventive_status),
			signed_doc_url=COALESCE($37,signed_doc_url),
			updated_at=$38
		 WHERE id=$39 RETURNING `+columns,
		newStatus, estDate, nullStrP(req.EstimateNotes), req.AssignedTo,
		nullStrP(req.ProgressNotes), startedAt, completedAt, nullStrP(req.CompletionNotes),
		nullStrP(req.ReqBossName), nullStrP(req.ReqBossSign),
		nullStrP(req.ExecBossName), nullStrP(req.ExecBossSign),
		req.WorkOrderID, nullStrP(req.MaterialNeeds), nullStrP(req.ActionPlan),
		urgency, req.EstimateDuration, req.ReduceStock, nullStrP(req.CompletionPhotos),
		nullStrP(req.Product), nullStrP(req.LineName), nullStrP(req.MachineNo),
		nullStrP(req.ReqBossPosition), nullStrP(req.ExecutorName), nullStrP(req.ExecutorPosition),
		nullStrP(req.ExecutorSign), nullStrP(req.Issue), nullStrP(req.RootCause),
		nullStrP(req.ActionTaken), req.WorkTimeMinutes, closedAt, nullStrP(req.RequesterSign),
		nullStrP(req.SuggestedAction), nullStrP(req.PlanTime),
		nullStrP(req.ExecBossPosition), nullStrP(req.PreventiveStatus),
		nullStrP(req.SignedDocURL),
		now, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update failed: " + err.Error()})
	}
	// Sparepart terpilih: ganti daftar bila field dikirim (array kosong = kosongkan)
	if req.MaterialParts != nil {
		if err := h.syncParts(ctx, p.ID, req.MaterialParts); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "gagal menyimpan sparepart: " + err.Error()})
		}
		// WO sudah terlanjur dibuat? samakan isinya selama belum dikerjakan.
		if p.WorkOrderID != nil {
			h.syncLinkedWOParts(ctx, *p.WorkOrderID, p.CompanyID, req.MaterialParts)
		}
	}
	// Durasi & jatuh tempo WO ikut menyesuaikan selama WO belum dikerjakan.
	if p.WorkOrderID != nil && (req.EstimateDuration != nil || estDate != nil) {
		_, _ = h.db.Exec(ctx,
			`UPDATE work_order SET estimated_duration=COALESCE($1,estimated_duration),
				due_date=COALESCE($2,due_date), updated_at=NOW()
			 WHERE id=$3 AND status IN (4,5,6,7)`,
			req.EstimateDuration, estDate, *p.WorkOrderID)
	}
	// Auto-create work order saat pengajuan DIKONVERSI dari DIRENCANAKAN
	// (PIC + plan + part sudah ditetapkan). WO dibuat DRAFT lalu APPROVED
	// dalam satu transaksi: gagal insert = 500, tidak dibiarkan DIKONVERSI
	// tanpa WO. wo_source='PUBLIC_REQUEST' + request_id untuk pelacakan.
	if newStatus == "DIKONVERSI" && p.WorkOrderID == nil {
		uid := middleware.CurrentUserID(c)
		woType := mapRequestTypeToWOType(p.Type)
		mesin := ""
		if p.AssetName != nil {
			mesin = *p.AssetName
		}
		title := mesin
		if title == "" {
			title = p.RequesterName
		}
		descShort := oneLine(p.Description)
		if len(descShort) > 80 {
			descShort = descShort[:80] + "..."
		}
		title = "[" + woType + "] " + title + " - " + descShort
		if len(title) > 200 {
			title = title[:200]
		}
		desc := p.Description
		if p.Symptoms != nil && *p.Symptoms != "" {
			desc = desc + "\n\nGejala:\n" + *p.Symptoms
		}
		if p.ActionPlan != nil && *p.ActionPlan != "" {
			desc = desc + "\n\nAction Plan:\n" + *p.ActionPlan
		}
		// Sparepart terpilih pada tahap perencanaan (autocomplete stok).
		parts := []reqPart{}
		if prows, perr := h.db.Query(ctx,
			`SELECT pp.part_id, pp.quantity, COALESCE(pt.name,''), COALESCE(pt.quantity,0)::float8
			 FROM public_request_part pp LEFT JOIN part pt ON pt.id = pp.part_id
			 WHERE pp.request_id=$1 ORDER BY pp.id`, p.ID); perr == nil {
			for prows.Next() {
				var rp reqPart
				if err := prows.Scan(&rp.PartID, &rp.Quantity, &rp.Name, &rp.Stock); err == nil {
					parts = append(parts, rp)
				}
			}
			prows.Close()
		}
		if len(parts) > 0 {
			lines := make([]string, 0, len(parts))
			for _, rp := range parts {
				lines = append(lines, "- "+rp.Name+" x"+strconv.Itoa(rp.Quantity))
			}
			desc = desc + "\n\nKebutuhan Sparepart:\n" + strings.Join(lines, "\n")
		}
		if p.MaterialNeeds != nil && *p.MaterialNeeds != "" {
			desc = desc + "\n\nMaterial Lain (di luar stok):\n" + *p.MaterialNeeds
		}
		// Bila stok akan dikurangi, pastikan cukup dulu supaya tidak ada WO
		// setengah jadi.
		if p.ReduceStock {
			for _, rp := range parts {
				if float64(rp.Quantity) > rp.Stock {
					return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
						"message": "stok " + rp.Name + " tidak cukup (diminta " +
							strconv.Itoa(rp.Quantity) + ", tersedia " +
							strconv.FormatFloat(rp.Stock, 'f', -1, 64) +
							"). Perbaiki kebutuhan sparepart atau matikan pengurangan stok."})
				}
			}
		}
		estDuration := 60
		if p.EstimateDuration != nil && *p.EstimateDuration > 0 {
			estDuration = *p.EstimateDuration
		}
		priority := 1
		if p.Urgency == "MENDESAK" {
			priority = 2
		} else if p.Urgency == "KRITIS" {
			priority = 3
		}
		tx, terr := h.db.Begin(ctx)
		if terr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal mulai transaksi"})
		}
		// location_id mengikuti aset terpilih (bila ada)
		var locID *int64
		if p.AssetID != nil {
			var lid int64
			if err := tx.QueryRow(ctx, `SELECT location_id FROM asset WHERE id=$1`, *p.AssetID).Scan(&lid); err == nil {
				locID = &lid
			}
		}
		var woID int64
		if err := tx.QueryRow(ctx,
			`INSERT INTO work_order (title, description, status, priority, company_id,
				asset_id, location_id, primary_user_id, created_by, due_date,
				estimated_start_date, estimated_duration, required_signature, archived,
				created_at, updated_at, wo_type, wo_source, request_id)
			 VALUES ($1,$2,4,$3,$4,$5,$6,$7,$8,$9,$10,$11,false,false,NOW(),NOW(),$12,'PUBLIC_REQUEST',$13) RETURNING id`,
			title, desc, priority, p.CompanyID, p.AssetID, locID, p.AssignedTo, uid, p.EstimateDate, p.EstimateDate, estDuration, woType, p.ID).Scan(&woID); err != nil {
			tx.Rollback(ctx)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "gagal membuat work order: " + err.Error()})
		}
		// Sparepart terpilih -> baris part_quantity WO, dan (bila diminta)
		// langsung dicatat sebagai barang keluar + stok dikurangi.
		if p.ReduceStock {
			picker := ""
			if p.AssignedTo != nil {
				_ = tx.QueryRow(ctx,
					`SELECT COALESCE(NULLIF(TRIM(COALESCE(first_name,'') || ' ' || COALESCE(last_name,'')), ''), email)
					 FROM own_user WHERE id=$1`, *p.AssignedTo).Scan(&picker)
			}
			if picker == "" {
				picker = "PIC Pengajuan"
			}
			dest := "Pengajuan #" + strconv.FormatInt(p.ID, 10)
			if mesin != "" {
				dest = dest + " - " + mesin
			}
			if len(dest) > 255 {
				dest = dest[:255]
			}
			for _, rp := range parts {
				if _, err := tx.Exec(ctx,
					`INSERT INTO part_transaction (part_id, user_id, type, quantity, notes,
						company_id, created_at, destination, work_order_id, picker_name)
					 VALUES ($1,$2,'OUT',$3,$4,$5,NOW(),$6,$7,$8)`,
					rp.PartID, uid, rp.Quantity,
					"Kebutuhan sparepart pengajuan #"+strconv.FormatInt(p.ID, 10),
					p.CompanyID, dest, woID, picker); err != nil {
					tx.Rollback(ctx)
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"message": "gagal mencatat barang keluar: " + err.Error()})
				}
				if _, err := tx.Exec(ctx,
					`UPDATE part SET quantity = quantity - $1, updated_at=NOW() WHERE id=$2`,
					rp.Quantity, rp.PartID); err != nil {
					tx.Rollback(ctx)
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"message": "gagal mengurangi stok: " + err.Error()})
				}
			}
		}
		for _, rp := range parts {
			if _, err := tx.Exec(ctx,
				`INSERT INTO part_quantity (created_at, updated_at, created_by, quantity,
					company_id, part_id, work_order_id, is_demo)
				 VALUES (NOW(), NOW(), $1, $2, $3, $4, $5, false)`,
				uid, rp.Quantity, p.CompanyID, rp.PartID, woID); err != nil {
				tx.Rollback(ctx)
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "gagal menambah sparepart WO: " + err.Error()})
			}
		}
		_, _ = tx.Exec(ctx,
			`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
			 VALUES ($1, NULL, 4, $2, 'Dibuat dari pengajuan #' || $3, NOW())`,
			woID, uid, p.ID)
		if _, err := tx.Exec(ctx,
			`UPDATE work_order SET status=5, updated_at=NOW() WHERE id=$1`, woID); err != nil {
			tx.Rollback(ctx)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal approve WO: " + err.Error()})
		}
		_, _ = tx.Exec(ctx,
			`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
			 VALUES ($1, 4, 5, $2, 'Auto-approve dari pengajuan', NOW())`,
			woID, uid)
		if _, err := tx.Exec(ctx,
			`UPDATE public_request SET work_order_id=$1, updated_at=NOW() WHERE id=$2`,
			woID, p.ID); err != nil {
			tx.Rollback(ctx)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal menautkan WO: " + err.Error()})
		}
		if err := tx.Commit(ctx); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "commit failed: " + err.Error()})
		}
		p.WorkOrderID = &woID
	}
	uid := middleware.CurrentUserID(c)
	if newStatus != cur.Status {
		h.addHistory(ctx, p.ID, cur.Status, newStatus, &uid, req.Notes)
	}
	h.attachParts(ctx, []*PublicRequest{&p})
	h.fillWorkOrderMeta(ctx, &p)
	return c.JSON(p)
}

// reqPart adalah sparepart pengajuan yang dipakai saat konversi ke WO.
type reqPart struct {
	PartID   int64
	Quantity int
	Name     string
	Stock    float64
}

// oneLine merapikan judul WO: baris baru/spasi berlebih jadi satu spasi.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// mapRequestTypeToWOType: tipe pengajuan publik -> wo_type work order.
func mapRequestTypeToWOType(t string) string {
	return pillars.Normalize(t)
}

func (h *Handler) history(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT id, request_id, from_status, to_status, changed_by, notes, created_at
		 FROM public_request_history WHERE request_id=$1 ORDER BY created_at ASC`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	type H struct {
		ID         int64     `json:"id"`
		RequestID  int64     `json:"requestId"`
		FromStatus *string   `json:"fromStatus"`
		ToStatus   string    `json:"toStatus"`
		ChangedBy  *int64    `json:"changedBy"`
		Notes      *string   `json:"notes"`
		CreatedAt  time.Time `json:"createdAt"`
	}
	list := []H{}
	for rows.Next() {
		var x H
		if err := rows.Scan(&x.ID, &x.RequestID, &x.FromStatus, &x.ToStatus, &x.ChangedBy, &x.Notes, &x.CreatedAt); err != nil {
			continue
		}
		list = append(list, x)
	}
	return c.JSON(list)
}

func (h *Handler) addHistory(ctx context.Context, reqID int64, from, to string, by *int64, notes string) {
	var fromP interface{}
	if from != "" {
		fromP = from
	}
	_, _ = h.db.Exec(ctx,
		`INSERT INTO public_request_history (request_id, from_status, to_status, changed_by, notes, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`, reqID, fromP, to, by, nullStr(notes), time.Now())
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullStrP(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}
