// Package asset menangani endpoint di bawah /assets,
// meniru AssetController pada backend Spring Boot asli.
package asset

import (
	"context"
	"encoding/json"
	"fmt"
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
	r.Get("/assets/public/mini/:uuid", h.publicMini)
	r.Get("/assets/public/list", h.publicList)
	g := r.Group("/assets", middleware.JWTProtected(h.cfg))
	// Daftarkan path statis SEBELUM /:id agar tidak tertelan parameter.
	g.Post("/search", h.search)
	g.Get("/nfc", h.byNFC)
	g.Get("/barcode", h.byBarcode)
	g.Get("/mini", h.mini)
	g.Get("/location/:id", h.byLocation)
	g.Get("/part/:id", h.byPart)
	g.Get("/children/:id", h.children)
	g.Get("/children/:id/paginated", h.childrenPaginated)
	g.Get("/:id", h.getByID)
	g.Get("/:id/parts", h.listParts) // sparepart yang dipakai mesin ini
	g.Post("/", h.create)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const assetColumns = `id, custom_id, name, description, bar_code, COALESCE(kode_bm,'') AS kode_bm, nfc_id, area,
	archived, serial_number, model, status, power, manufacturer,
	acquisition_cost, additional_infos, in_service_date, warranty_expiration_date,
	location_id, parent_asset_id, category_id, primary_user_id, company_id,
	created_by, created_at, updated_at, asset_type, image_id`

func scanAsset(s interface {
	Scan(...interface{}) error
}) (models.Asset, error) {
	var a models.Asset
	var statusInt *int
	var customID, desc, barCode, nfcID, area, serial, model, power, mfr, addInfos, kodeBM *string
	err := s.Scan(
		&a.ID, &customID, &a.Name, &desc, &barCode, &kodeBM, &nfcID,
		&area, &a.Archived, &serial, &model, &statusInt, &power,
		&mfr, &a.AcquisitionCost, &addInfos, &a.InServiceDate,
		&a.WarrantyExpDate, &a.LocationID, &a.ParentAssetID, &a.CategoryID,
		&a.PrimaryUserID, &a.CompanyID, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
		&a.AssetType, &a.ImageID)
	if err == nil {
		a.Status = enums.StringOrInt(enums.AssetStatusToString, statusInt, "OPERATIONAL")
		if a.AssetType == "" {
			a.AssetType = "MACHINE"
		}
		if customID != nil {
			a.CustomID = *customID
		}
		if desc != nil {
			a.Description = *desc
		}
		if barCode != nil {
			a.BarCode = *barCode
		}
		if nfcID != nil {
			a.NFCID = *nfcID
		}
		if area != nil {
			a.Area = *area
		}
		if serial != nil {
			a.SerialNumber = *serial
		}
		if model != nil {
			a.Model = *model
		}
		if power != nil {
			a.Power = *power
		}
		if mfr != nil {
			a.Manufacturer = *mfr
		}
		if addInfos != nil {
			a.AdditionalInfos = *addInfos
		}
		if kodeBM != nil {
			a.KodeBM = *kodeBM
		}
	}
	return a, err
}

// companyScope menambahkan filter company_id milik user saat ini
// (multi-company seperti CompanyAudit pada backend asli).
func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func buildWhere(where []string) string {
	if len(where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(where, " AND ")
}

// SearchRequest meniru body POST /assets/search (disederhanakan dari
// SearchCriteria asli: filter utama yang dipakai frontend).
type SearchRequest struct {
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
	Query      string `json:"query"`
	Status     string `json:"status"`
	CategoryID *int64 `json:"categoryId"`
	LocationID *int64 `json:"locationId"`
	// AssetType: MACHINE (tab Machine) atau TOOL (tab Tool).
	AssetType string `json:"assetType"`
	// FilterFields dipakai frontend (dapat berisi assetType).
	FilterFields []struct {
		Field     string        `json:"field"`
		Operation string        `json:"operation"`
		Value     interface{}   `json:"value"`
		Values    []interface{} `json:"values"`
		EnumName  string        `json:"enumName"`
		JoinType  string        `json:"joinType"`
	} `json:"filterFields"`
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

	where := []string{"archived = false"}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	if req.Status != "" {
		where = append(where, "status=$"+itoa(len(args)+1))
		args = append(args, enums.IntOrString(enums.AssetStatusToInt, req.Status, 0))
	}
	if req.CategoryID != nil {
		where = append(where, "category_id=$"+itoa(len(args)+1))
		args = append(args, *req.CategoryID)
	}
	if req.LocationID != nil {
		where = append(where, "location_id=$"+itoa(len(args)+1))
		args = append(args, *req.LocationID)
	}
	// Filter jenis aset: MACHINE (tab Machine) atau TOOL (tab Tool).
	// Bisa dari top-level assetType atau dari filterFields.
	assetType := strings.ToUpper(strings.TrimSpace(req.AssetType))
	if assetType == "" {
		for _, ff := range req.FilterFields {
			if ff.Field != "assetType" {
				continue
			}
			if s, ok := ff.Value.(string); ok && s != "" {
				assetType = strings.ToUpper(strings.TrimSpace(s))
			}
		}
	}
	if assetType != "" {
		where = append(where, "asset_type=$"+itoa(len(args)+1))
		args = append(args, assetType)
	}
	if req.Query != "" {
		q := "%" + req.Query + "%"
		where = append(where, "(name ILIKE $"+itoa(len(args)+1)+
			" OR custom_id ILIKE $"+itoa(len(args)+1)+
			" OR bar_code ILIKE $"+itoa(len(args)+1)+
			" OR nfc_id ILIKE $"+itoa(len(args)+1)+")")
		args = append(args, q)
	}

	// Filter date fields dari filterFields (createdAt, updatedAt)
	dateFields := []string{"createdAt", "updatedAt"}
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
			"createdAt": "created_at",
			"updatedAt": "updated_at",
		}
		col := colMap[field]
		if geVal != nil {
			where = append(where, col+" >= $"+itoa(len(args)+1))
			args = append(args, *geVal)
		}
		if leVal != nil {
			where = append(where, col+" < $"+itoa(len(args)+1))
			args = append(args, *leVal)
		}
	}

	query := `SELECT ` + assetColumns + ` FROM asset` + buildWhere(where) +
		` ORDER BY created_at DESC LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM asset`+buildWhere(where), args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()

	list := []models.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, a)
	}
	enriched := h.enrichAssets(context.Background(), list)
	items := make([]interface{}, len(enriched))
	for i, v := range enriched {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	a, err := h.findByID(c, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "asset not found"})
	}
	return c.JSON(h.enrichAssets(context.Background(), []models.Asset{a})[0])
}

func (h *Handler) findByID(c *fiber.Ctx, id string) (models.Asset, error) {
	where := []string{"id=$1"}
	args := []interface{}{id}
	h.companyScope(c, &where, &args)
	// arg company menjadi $2 bila ada
	query := `SELECT ` + assetColumns + ` FROM asset` + buildWhere(where)
	row := h.db.QueryRow(context.Background(), query, args...)
	return scanAsset(row)
}

func (h *Handler) byNFC(c *fiber.Ctx) error {
	nfcID := c.Query("nfcId")
	if nfcID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nfcId is required"})
	}
	where := []string{"nfc_id=$1", "archived=false"}
	args := []interface{}{nfcID}
	h.companyScope(c, &where, &args)
	a, err := scanAsset(h.db.QueryRow(context.Background(),
		`SELECT `+assetColumns+` FROM asset`+buildWhere(where), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "asset not found"})
	}
	return c.JSON(h.enrichAssets(context.Background(), []models.Asset{a})[0])
}

func (h *Handler) byBarcode(c *fiber.Ctx) error {
	data := c.Query("data")
	if data == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "data is required"})
	}
	where := []string{"bar_code=$1", "archived=false"}
	args := []interface{}{data}
	h.companyScope(c, &where, &args)
	a, err := scanAsset(h.db.QueryRow(context.Background(),
		`SELECT `+assetColumns+` FROM asset`+buildWhere(where), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "asset not found"})
	}
	return c.JSON(h.enrichAssets(context.Background(), []models.Asset{a})[0])
}

func (h *Handler) listBy(c *fiber.Ctx, whereClause string, args ...interface{}) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT `+assetColumns+` FROM asset WHERE `+whereClause+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			continue
		}
		list = append(list, a)
	}
	return c.JSON(h.enrichAssets(context.Background(), list))
}

func (h *Handler) byLocation(c *fiber.Ctx) error {
	id := c.Params("id")
	where := []string{"location_id=$1", "archived=false"}
	args := []interface{}{id}
	h.companyScope(c, &where, &args)
	return h.listBy(c, strings.Join(where, " AND "), args...)
}

// byPart: aset yang terhubung ke sebuah part lewat tabel part_asset
// (part_id, asset_id) yang menjadi sumber utama relasi sparepart-mesin.
func (h *Handler) byPart(c *fiber.Ctx) error {
	id := c.Params("id")
	rows, err := h.db.Query(context.Background(),
		`SELECT `+assetColumns+` FROM asset
		 WHERE id IN (SELECT asset_id FROM part_asset WHERE part_id=$1)
		 AND archived=false ORDER BY name ASC`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			continue
		}
		list = append(list, a)
	}
	return c.JSON(h.enrichAssets(context.Background(), list))
}

// children meniru GET /assets/children/{id} (deprecated di asli, tetap
// dipertahankan agar frontend lama jalan). id=0 berarti aset root.
func (h *Handler) children(c *fiber.Ctx) error {
	return h.childrenQuery(c, 0, 0)
}

func (h *Handler) childrenPaginated(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "0"))
	size, _ := strconv.Atoi(c.Query("size", "20"))
	if size < 1 || size > 100 {
		size = 20
	}
	return h.childrenQuery(c, page, size)
}

func (h *Handler) childrenQuery(c *fiber.Ctx, page, size int) error {
	id := c.Params("id")
	where := []string{"archived=false"}
	args := []interface{}{}
	if id == "0" {
		where = append(where, "parent_asset_id IS NULL")
	} else {
		where = append(where, "parent_asset_id=$"+itoa(len(args)+1))
		args = append(args, id)
	}
	h.companyScope(c, &where, &args)

	query := `SELECT ` + assetColumns + ` FROM asset` + buildWhere(where) + ` ORDER BY name ASC`
	if size > 0 {
		query += ` LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
		args = append(args, size, page*size)
	}
	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			continue
		}
		list = append(list, a)
	}
	enriched := h.enrichAssets(context.Background(), list)
	if size > 0 {
		items := make([]interface{}, len(enriched))
		for i, v := range enriched {
			items[i] = v
		}
		return c.JSON(pagefmt.Response(items, int64(len(enriched)), 1, 50))
	}
	return c.JSON(enriched)
}

// mini meniru GET /assets/mini: daftar ringkas (id, customId, name)
// untuk dropdown, opsional difilter per lokasi.
func (h *Handler) mini(c *fiber.Ctx) error {
	where := []string{"archived=false"}
	args := []interface{}{}
	if loc := c.Query("locationId"); loc != "" {
		where = append(where, "location_id=$"+itoa(len(args)+1))
		args = append(args, loc)
	}
	h.companyScope(c, &where, &args)
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, name FROM asset`+buildWhere(where)+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var customID, name *string
		if err := rows.Scan(&id, &customID, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "customId": strOrEmpty(customID), "name": strOrEmpty(name)})
	}
	return c.JSON(list)
}

// assetRef adalah representasi ringkas {id} untuk field relasi dari frontend.
type assetRef struct {
	ID int64 `json:"id"`
}

// assetCustomFieldValue adalah satu nilai custom field pada payload asset.
type assetCustomFieldValue struct {
	ID    int64       `json:"id"`
	Value interface{} `json:"value"`
}

func (v assetCustomFieldValue) stringValue() *string {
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

func idOfAssetRef(ref *assetRef) *int64 {
	if ref == nil || ref.ID == 0 {
		return nil
	}
	id := ref.ID
	return &id
}

func firstAssetID(ids ...*int64) *int64 {
	for _, id := range ids {
		if id != nil {
			return id
		}
	}
	return nil
}

// CreateRequest untuk POST /assets. Menampung gaya Atlas (relasi berupa
// {id} / array of {id}) maupun gaya ringkas (locationId, location_id, ...).
type CreateRequest struct {
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	BarCode         string     `json:"barCode"`
	NFCID           string     `json:"nfcId"`
	Area            string     `json:"area"`
	SerialNumber    string     `json:"serialNumber"`
	Model           string     `json:"model"`
	Status          string     `json:"status"`
	Power           string     `json:"power"`
	Manufacturer    string     `json:"manufacturer"`
	AcquisitionCost *float64   `json:"acquisitionCost"`
	AdditionalInfos string     `json:"additionalInfos"`
	InServiceDate   *time.Time `json:"inServiceDate"`
	WarrantyExpDate *time.Time `json:"warrantyExpirationDate"`
	LocationID      *int64     `json:"locationId"`
	ParentAssetID   *int64     `json:"parentAssetId"`
	CategoryID      *int64     `json:"categoryId"`
	PrimaryUserID   *int64     `json:"primaryUserId"`
	KodeBM          string     `json:"kodeBm"`
	// AssetType: MACHINE (mesin) atau TOOL (alat). Default MACHINE.
	AssetType string `json:"assetType"`

	Location    *assetRef `json:"location"`
	ParentAsset *assetRef `json:"parentAsset"`
	Category    *assetRef `json:"category"`
	PrimaryUser *assetRef `json:"primaryUser"`
	Image       *assetRef `json:"image"`

	AssignedTo   []assetRef              `json:"assignedTo"`
	Teams        []assetRef              `json:"teams"`
	Customers    []assetRef              `json:"customers"`
	Vendors      []assetRef              `json:"vendors"`
	Parts        []assetRef              `json:"parts"`
	Files        []assetRef              `json:"files"`
	CustomFields []assetCustomFieldValue `json:"customFields"`
}

func (r *CreateRequest) resolvedLocationID() *int64 {
	return firstAssetID(idOfAssetRef(r.Location), r.LocationID)
}
func (r *CreateRequest) resolvedParentAssetID() *int64 {
	return firstAssetID(idOfAssetRef(r.ParentAsset), r.ParentAssetID)
}
func (r *CreateRequest) resolvedCategoryID() *int64 {
	return firstAssetID(idOfAssetRef(r.Category), r.CategoryID)
}
func (r *CreateRequest) resolvedPrimaryUserID() *int64 {
	return firstAssetID(idOfAssetRef(r.PrimaryUser), r.PrimaryUserID)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	if strings.TrimSpace(req.KodeBM) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "kode BM wajib diisi"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	status := req.Status
	if status == "" {
		status = "OPERATIONAL"
	}
	statusInt := enums.IntOrString(enums.AssetStatusToInt, status, 0)
	// Jenis aset: MACHINE (mesin) atau TOOL (alat).
	assetType := strings.ToUpper(strings.TrimSpace(req.AssetType))
	if assetType != "TOOL" {
		assetType = "MACHINE"
	}

	ctx := context.Background()
	a, err := scanAsset(h.db.QueryRow(ctx,
		`INSERT INTO asset
		 (name, description, bar_code, nfc_id, area, archived, serial_number, model,
		  status, power, manufacturer, acquisition_cost, additional_infos,
		  in_service_date, warranty_expiration_date, location_id, parent_asset_id,
		  category_id, primary_user_id, company_id, created_by, created_at, updated_at,
		  kode_bm, asset_type, image_id)
		 VALUES ($1,$2,$3,$4,$5,false,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$21,$22,$23,$24)
		 RETURNING `+assetColumns,
		req.Name, req.Description, req.BarCode, req.NFCID, req.Area,
		req.SerialNumber, req.Model, statusInt, req.Power, req.Manufacturer,
		req.AcquisitionCost, req.AdditionalInfos, req.InServiceDate, req.WarrantyExpDate,
		req.resolvedLocationID(), req.resolvedParentAssetID(), req.resolvedCategoryID(),
		req.resolvedPrimaryUserID(), companyID, uid, now, req.KodeBM, assetType,
		idOfAssetRef(req.Image)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	h.syncAssetRelations(ctx, a.ID, uid, &req)
	return c.Status(fiber.StatusCreated).JSON(h.enrichAssets(ctx, []models.Asset{a})[0])
}

// PatchRequest untuk PATCH /assets/{id} (partial update). Memakai CreateRequest
// agar field relasi (location/category/parts/files/...) ikut terbaca.
type PatchRequest = CreateRequest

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
	add := func(col string, v interface{}) {
		setParts = append(setParts, col+"=$"+itoa(len(args)+1))
		args = append(args, v)
	}
	// Field skalar. Gunakan presence check agar nilai kosong/null tetap bisa
	// dikirim untuk mengosongkan kolom.
	if present("name") {
		add("name", req.Name)
	}
	if present("description") {
		add("description", req.Description)
	}
	if present("barCode") {
		add("bar_code", req.BarCode)
	}
	if present("nfcId") {
		add("nfc_id", req.NFCID)
	}
	if present("area") {
		add("area", req.Area)
	}
	if present("serialNumber") {
		add("serial_number", req.SerialNumber)
	}
	if present("model") {
		add("model", req.Model)
	}
	if present("status") {
		add("status", enums.IntOrString(enums.AssetStatusToInt, req.Status, 0))
	}
	if present("power") {
		add("power", req.Power)
	}
	if present("manufacturer") {
		add("manufacturer", req.Manufacturer)
	}
	if present("acquisitionCost") {
		add("acquisition_cost", req.AcquisitionCost)
	}
	if present("additionalInfos") {
		add("additional_infos", req.AdditionalInfos)
	}
	if present("inServiceDate") {
		add("in_service_date", req.InServiceDate)
	}
	if present("warrantyExpirationDate") {
		add("warranty_expiration_date", req.WarrantyExpDate)
	}
	if present("kodeBm") {
		add("kode_bm", req.KodeBM)
	}
	if present("assetType") {
		at := strings.ToUpper(strings.TrimSpace(req.AssetType))
		if at != "TOOL" {
			at = "MACHINE"
		}
		add("asset_type", at)
	}
	// Relasi tunggal (bisa null untuk melepas relasi).
	if present("location", "locationId") {
		add("location_id", req.resolvedLocationID())
	}
	if present("parentAsset", "parentAssetId") {
		add("parent_asset_id", req.resolvedParentAssetID())
	}
	if present("category", "categoryId") {
		add("category_id", req.resolvedCategoryID())
	}
	if present("primaryUser", "primaryUserId") {
		add("primary_user_id", req.resolvedPrimaryUserID())
	}
	if present("image") {
		add("image_id", idOfAssetRef(req.Image))
	}

	hasRelations := present("assignedTo", "teams", "customers", "vendors", "parts", "files", "customFields")
	if len(setParts) == 0 && !hasRelations {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	add("updated_at", time.Now())

	where := []string{"id=$" + itoa(len(args)+1)}
	args = append(args, id)
	companyWhere := []string{}
	h.companyScope(c, &companyWhere, &args)
	where = append(where, companyWhere...)

	ctx := context.Background()
	a, err := scanAsset(h.db.QueryRow(ctx,
		`UPDATE asset SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+assetColumns, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "asset not found"})
	}
	h.syncAssetRelations(ctx, a.ID, middleware.CurrentUserID(c), &req)
	return c.JSON(h.enrichAssets(ctx, []models.Asset{a})[0])
}

// syncAssetRelations menyinkronkan tabel relasi asset. Array nil berarti
// "tidak dikirim" (jangan diubah); array kosong berarti hapus semua relasi.
func (h *Handler) syncAssetRelations(ctx context.Context, assetID, uid int64, req *CreateRequest) {
	dedupe := func(refs []assetRef) []int64 {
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
	if req.Files != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_file_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.Files) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_file_associations (id_asset, id_file) VALUES ($1,$2)`, assetID, id)
		}
	}
	if req.AssignedTo != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_user_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.AssignedTo) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_user_associations (id_user, id_asset) VALUES ($1,$2)`, id, assetID)
		}
	}
	if req.Teams != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_team_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.Teams) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_team_associations (id_asset, id_team) VALUES ($1,$2)`, assetID, id)
		}
	}
	if req.Customers != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_customer_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.Customers) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_customer_associations (id_customer, id_asset) VALUES ($1,$2)`, id, assetID)
		}
	}
	if req.Vendors != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_vendor_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.Vendors) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_vendor_associations (id_vendor, id_asset) VALUES ($1,$2)`, id, assetID)
		}
	}
	if req.Parts != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM part_asset WHERE asset_id=$1`, assetID)
		_, _ = h.db.Exec(ctx, `DELETE FROM t_asset_part_associations WHERE id_asset=$1`, assetID)
		for _, id := range dedupe(req.Parts) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO part_asset (part_id, asset_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, assetID)
			_, _ = h.db.Exec(ctx,
				`INSERT INTO t_asset_part_associations (id_part, id_asset) VALUES ($1,$2)`, id, assetID)
		}
	}
	if req.CustomFields != nil {
		_, _ = h.db.Exec(ctx, `DELETE FROM custom_field_value WHERE asset_id=$1`, assetID)
		now := time.Now()
		for _, cf := range req.CustomFields {
			if cf.ID == 0 {
				continue
			}
			_, _ = h.db.Exec(ctx,
				`INSERT INTO custom_field_value
				 (custom_field_id, value, asset_id, created_by, updated_by, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$4,$5,$5)`,
				cf.ID, cf.stringValue(), assetID, uid, now)
		}
	}
}

func assetFileType(v *int) string {
	if v != nil && *v == 0 {
		return "IMAGE"
	}
	return "OTHER"
}

func nonNilMapSlice(v []fiber.Map) []fiber.Map {
	if v == nil {
		return []fiber.Map{}
	}
	return v
}

// enrichAssets menambahkan relasi nested (location, category, primaryUser,
// parentAsset, image, files, parts, teams, customers, vendors, assignedTo,
// customFieldValues) ke respons asset agar frontend bisa langsung memakainya.
func (h *Handler) enrichAssets(ctx context.Context, list []models.Asset) []fiber.Map {
	out := make([]fiber.Map, 0, len(list))
	if len(list) == 0 {
		return out
	}
	locIDs := map[int64]bool{}
	catIDs := map[int64]bool{}
	userIDs := map[int64]bool{}
	parentIDs := map[int64]bool{}
	imageIDs := map[int64]bool{}
	assetIDs := map[int64]bool{}
	for _, a := range list {
		assetIDs[a.ID] = true
		if a.LocationID != nil {
			locIDs[*a.LocationID] = true
		}
		if a.CategoryID != nil {
			catIDs[*a.CategoryID] = true
		}
		if a.PrimaryUserID != nil {
			userIDs[*a.PrimaryUserID] = true
		}
		if a.ParentAssetID != nil {
			parentIDs[*a.ParentAssetID] = true
		}
		if a.ImageID != nil {
			imageIDs[*a.ImageID] = true
		}
	}
	inClause := func(ids map[int64]bool) (string, []interface{}) {
		ph := []string{}
		args := []interface{}{}
		for id := range ids {
			args = append(args, id)
			ph = append(ph, "$"+itoa(len(args)))
		}
		return strings.Join(ph, ","), args
	}
	loadNames := func(table string, ids map[int64]bool) map[int64]fiber.Map {
		m := map[int64]fiber.Map{}
		if len(ids) == 0 {
			return m
		}
		ph, args := inClause(ids)
		rows, err := h.db.Query(ctx,
			`SELECT id, name FROM `+table+` WHERE id IN (`+ph+`)`, args...)
		if err != nil {
			return m
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var name *string
			if err := rows.Scan(&id, &name); err == nil {
				m[id] = fiber.Map{"id": id, "name": strOrEmpty(name)}
			}
		}
		return m
	}
	locM := loadNames("location", locIDs)
	catM := loadNames("asset_category", catIDs)

	userM := map[int64]fiber.Map{}
	if len(userIDs) > 0 {
		ph, args := inClause(userIDs)
		rows, err := h.db.Query(ctx,
			`SELECT id, first_name, last_name FROM own_user WHERE id IN (`+ph+`)`, args...)
		if err == nil {
			for rows.Next() {
				var id int64
				var fn, ln *string
				if err := rows.Scan(&id, &fn, &ln); err == nil {
					userM[id] = fiber.Map{"id": id,
						"firstName": strOrEmpty(fn), "lastName": strOrEmpty(ln)}
				}
			}
			rows.Close()
		}
	}
	parentM := map[int64]fiber.Map{}
	if len(parentIDs) > 0 {
		ph, args := inClause(parentIDs)
		rows, err := h.db.Query(ctx,
			`SELECT id, custom_id, name, location_id, parent_asset_id
			 FROM asset WHERE id IN (`+ph+`)`, args...)
		if err == nil {
			for rows.Next() {
				var id int64
				var customID, name *string
				var locationID, parentID *int64
				if err := rows.Scan(&id, &customID, &name, &locationID, &parentID); err == nil {
					parentM[id] = fiber.Map{
						"id": id, "customId": strOrEmpty(customID), "name": strOrEmpty(name),
						"locationId": locationID, "parentId": parentID,
					}
				}
			}
			rows.Close()
		}
	}
	imageM := map[int64]fiber.Map{}
	if len(imageIDs) > 0 {
		ph, args := inClause(imageIDs)
		rows, err := h.db.Query(ctx,
			`SELECT id, name FROM file WHERE id IN (`+ph+`)`, args...)
		if err == nil {
			for rows.Next() {
				var id int64
				var name *string
				if err := rows.Scan(&id, &name); err == nil {
					url := "/files/" + itoa(int(id)) + "/download"
					imageM[id] = fiber.Map{
						"id": id, "name": strOrEmpty(name), "url": url, "thumbnailUrl": url,
					}
				}
			}
			rows.Close()
		}
	}

	filesM := map[int64][]fiber.Map{}
	assignedM := map[int64][]fiber.Map{}
	partsM := map[int64][]fiber.Map{}
	teamsM := map[int64][]fiber.Map{}
	customersM := map[int64][]fiber.Map{}
	vendorsM := map[int64][]fiber.Map{}
	cfM := map[int64][]fiber.Map{}
	if len(assetIDs) > 0 {
		ph, args := inClause(assetIDs)
		// Lampiran.
		if rows, err := h.db.Query(ctx,
			`SELECT j.id_asset, f.id, f.name, f.type
			 FROM t_asset_file_associations j JOIN file f ON f.id=j.id_file
			 WHERE j.id_asset IN (`+ph+`) ORDER BY f.id`, args...); err == nil {
			for rows.Next() {
				var aid, fid int64
				var name *string
				var ftype *int
				if err := rows.Scan(&aid, &fid, &name, &ftype); err == nil {
					url := "/files/" + itoa(int(fid)) + "/download"
					filesM[aid] = append(filesM[aid], fiber.Map{
						"id": fid, "name": strOrEmpty(name), "type": assetFileType(ftype),
						"url": url, "thumbnailUrl": url,
					})
				}
			}
			rows.Close()
		}
		// Pekerja tambahan.
		if rows, err := h.db.Query(ctx,
			`SELECT j.id_asset, u.id, u.first_name, u.last_name
			 FROM t_asset_user_associations j JOIN own_user u ON u.id=j.id_user
			 WHERE j.id_asset IN (`+ph+`) ORDER BY u.first_name`, args...); err == nil {
			for rows.Next() {
				var aid, uid int64
				var fn, ln *string
				if err := rows.Scan(&aid, &uid, &fn, &ln); err == nil {
					assignedM[aid] = append(assignedM[aid], fiber.Map{
						"id": uid, "firstName": strOrEmpty(fn), "lastName": strOrEmpty(ln),
					})
				}
			}
			rows.Close()
		}
		// Sparepart yang dipakai mesin.
		if rows, err := h.db.Query(ctx,
			`SELECT pa.asset_id, p.id, p.name, p.unit, p.cost, p.description
			 FROM part_asset pa JOIN part p ON p.id=pa.part_id
			 WHERE pa.asset_id IN (`+ph+`) ORDER BY p.name`, args...); err == nil {
			for rows.Next() {
				var aid, pid int64
				var name, unit, desc *string
				var cost *int64
				if err := rows.Scan(&aid, &pid, &name, &unit, &cost, &desc); err == nil {
					var c int64
					if cost != nil {
						c = *cost
					}
					partsM[aid] = append(partsM[aid], fiber.Map{
						"id": pid, "name": strOrEmpty(name), "unit": strOrEmpty(unit),
						"cost": c, "description": strOrEmpty(desc),
					})
				}
			}
			rows.Close()
		}
		// Tim.
		if rows, err := h.db.Query(ctx,
			`SELECT j.id_asset, t.id, t.name
			 FROM t_asset_team_associations j JOIN team t ON t.id=j.id_team
			 WHERE j.id_asset IN (`+ph+`) ORDER BY t.name`, args...); err == nil {
			for rows.Next() {
				var aid, tid int64
				var name *string
				if err := rows.Scan(&aid, &tid, &name); err == nil {
					teamsM[aid] = append(teamsM[aid], fiber.Map{
						"id": tid, "name": strOrEmpty(name), "userIds": []int64{},
					})
				}
			}
			rows.Close()
		}
		// Pelanggan.
		if rows, err := h.db.Query(ctx,
			`SELECT j.id_asset, c.id, c.name
			 FROM t_asset_customer_associations j JOIN customer c ON c.id=j.id_customer
			 WHERE j.id_asset IN (`+ph+`) ORDER BY c.name`, args...); err == nil {
			for rows.Next() {
				var aid, cid int64
				var name *string
				if err := rows.Scan(&aid, &cid, &name); err == nil {
					customersM[aid] = append(customersM[aid], fiber.Map{
						"id": cid, "name": strOrEmpty(name),
					})
				}
			}
			rows.Close()
		}
		// Vendor.
		if rows, err := h.db.Query(ctx,
			`SELECT j.id_asset, v.id, v.company_name
			 FROM t_asset_vendor_associations j JOIN vendor v ON v.id=j.id_vendor
			 WHERE j.id_asset IN (`+ph+`) ORDER BY v.company_name`, args...); err == nil {
			for rows.Next() {
				var aid, vid int64
				var name *string
				if err := rows.Scan(&aid, &vid, &name); err == nil {
					vendorsM[aid] = append(vendorsM[aid], fiber.Map{
						"id": vid, "companyName": strOrEmpty(name), "name": strOrEmpty(name),
					})
				}
			}
			rows.Close()
		}
		// Nilai custom field.
		if rows, err := h.db.Query(ctx,
			`SELECT v.asset_id, f.id, f.label, f.field_type, f.entity_type,
			 f.required, f.copy_on_repeat, f."order", v.value
			 FROM custom_field_value v
			 JOIN company_custom_field f ON f.id=v.custom_field_id
			 WHERE v.asset_id IN (`+ph+`) ORDER BY f."order"`, args...); err == nil {
			for rows.Next() {
				var aid, fid int64
				var label, ftype, etype string
				var req, cor bool
				var order *int
				var val *string
				if err := rows.Scan(&aid, &fid, &label, &ftype, &etype,
					&req, &cor, &order, &val); err == nil {
					ord := 0
					if order != nil {
						ord = *order
					}
					cfM[aid] = append(cfM[aid], fiber.Map{
						"customField": fiber.Map{
							"id": fid, "label": label, "fieldType": ftype,
							"entityType": etype, "required": req,
							"copyOnRepeat": cor, "order": ord,
						},
						"value": strOrEmpty(val),
					})
				}
			}
			rows.Close()
		}
	}

	for _, a := range list {
		b, _ := json.Marshal(a)
		m := fiber.Map{}
		_ = json.Unmarshal(b, &m)
		if a.LocationID != nil {
			m["location"] = locM[*a.LocationID]
		} else {
			m["location"] = nil
		}
		if a.CategoryID != nil {
			m["category"] = catM[*a.CategoryID]
		} else {
			m["category"] = nil
		}
		if a.PrimaryUserID != nil {
			m["primaryUser"] = userM[*a.PrimaryUserID]
		} else {
			m["primaryUser"] = nil
		}
		if a.ParentAssetID != nil {
			m["parentAsset"] = parentM[*a.ParentAssetID]
		} else {
			m["parentAsset"] = nil
		}
		if a.ImageID != nil {
			m["image"] = imageM[*a.ImageID]
		} else {
			m["image"] = nil
		}
		m["files"] = nonNilMapSlice(filesM[a.ID])
		m["assignedTo"] = nonNilMapSlice(assignedM[a.ID])
		m["parts"] = nonNilMapSlice(partsM[a.ID])
		m["teams"] = nonNilMapSlice(teamsM[a.ID])
		m["customers"] = nonNilMapSlice(customersM[a.ID])
		m["vendors"] = nonNilMapSlice(vendorsM[a.ID])
		m["customFieldValues"] = nonNilMapSlice(cfM[a.ID])
		out = append(out, m)
	}
	return out
}

// delete meniru deleteByIdAndUser: soft delete via archived=true.
func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`UPDATE asset SET archived=true, updated_at=$`+itoa(len(args)+1)+
			` WHERE `+strings.Join(where, " AND "),
		append(args, time.Now())...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "asset not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// publicMini meniru GET /assets/public/mini/{uuid} (publik).
func (h *Handler) publicMini(c *fiber.Ctx) error {
	var companyID int64
	if err := h.db.QueryRow(context.Background(),
		`SELECT company_id FROM request_portal WHERE uuid=$1`, c.Params("uuid")).Scan(&companyID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	where := []string{"archived=false", "company_id=$1"}
	args := []interface{}{companyID}
	if loc := c.Query("locationId"); loc != "" {
		where = append(where, "location_id=$"+itoa(len(args)+1))
		args = append(args, loc)
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, name FROM asset`+buildWhere(where)+` ORDER BY name ASC`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var customID, name *string
		if err := rows.Scan(&id, &customID, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "customId": strOrEmpty(customID), "name": strOrEmpty(name)})
	}
	return c.JSON(list)
}

// publicList: daftar mesin publik untuk form pengajuan (tanpa auth).
// Company: query ?companyId atau company pertama.
func (h *Handler) publicList(c *fiber.Ctx) error {
	var companyID int64
	if q := c.Query("companyId"); q != "" {
		if _, err := fmt.Sscanf(q, "%d", &companyID); err != nil || companyID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "companyId tidak valid"})
		}
	} else {
		if err := h.db.QueryRow(context.Background(),
			`SELECT id FROM company ORDER BY id ASC LIMIT 1`).Scan(&companyID); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "company belum ada"})
		}
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT id, custom_id, name FROM asset WHERE archived=false AND company_id=$1 ORDER BY name ASC`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var customID, name *string
		if err := rows.Scan(&id, &customID, &name); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "customId": strOrEmpty(customID), "name": strOrEmpty(name)})
	}
	return c.JSON(list)
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// listParts: sparepart yang dipakai/dihubungkan ke mesin ini ("apa saja yang tercakup").
func (h *Handler) listParts(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT p.id, p.name, p.photo_url, p.description, p.quantity, p.unit, p.category, pa.notes
		 FROM part_asset pa JOIN part p ON p.id = pa.part_id
		 WHERE pa.asset_id = $1 ORDER BY p.name`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, photo, desc, unit, cat, notes *string
		var qty *float64
		if err := rows.Scan(&id, &name, &photo, &desc, &qty, &unit, &cat, &notes); err != nil {
			continue
		}
		out = append(out, fiber.Map{
			"id": id, "name": name, "photoUrl": photo, "description": desc,
			"quantity": qty, "unit": unit, "category": cat, "notes": notes,
		})
	}
	return c.JSON(out)
}
