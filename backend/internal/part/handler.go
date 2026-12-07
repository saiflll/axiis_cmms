// Package part menangani endpoint di bawah /parts,
// meniru PartController pada backend Spring Boot asli.
package part

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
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
	g := r.Group("/parts", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Get("/mini", h.mini)
	g.Get("/:id", h.getByID)
	g.Post("/", h.create)
	g.Post("/:id/restock", h.restock)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
	// Relasi part <-> mesin (many-to-many): "part ini dipakai di mana"
	g.Post("/:id/assets", h.linkAsset)
	g.Delete("/:id/assets/:assetId", h.unlinkAsset)
}

const partColumns = `id, name, cost, barcode, description, quantity, area,
	additional_infos, non_stock, min_quantity, category, company_id,
	created_by, created_at, updated_at, needs_per_machine, max_quantity,
	photo_url, doc_url, unit, image_id`

func scanPart(s interface{ Scan(...interface{}) error }) (models.Part, error) {
	var p models.Part
	var cost, qty, minQty *int64
	var needsPerMachine *float64
	var maxQty *int32
	var barcode, desc, area, addInfo, category, photoURL, docURL, unit *string
	err := s.Scan(&p.ID, &p.Name, &cost, &barcode, &desc,
		&qty, &area, &addInfo, &p.NonStock, &minQty,
		&category, &p.CompanyID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
		&needsPerMachine, &maxQty, &photoURL, &docURL, &unit, &p.ImageID)
	if err == nil {
		if cost != nil {
			p.Cost = float64(*cost)
		}
		if qty != nil {
			p.Quantity = float64(*qty)
		}
		if minQty != nil {
			p.MinQuantity = float64(*minQty)
		}
		if needsPerMachine != nil {
			p.NeedsPerMachine = needsPerMachine
		}
		if maxQty != nil {
			v := float64(*maxQty)
			p.MaxQuantity = &v
		}
		if needsPerMachine == nil {
			p.NeedsPerMachine = nil
		}
		p.Category = category
		if barcode != nil {
			p.BarCode = *barcode
		}
		if desc != nil {
			p.Description = *desc
		}
		if area != nil {
			p.Area = *area
		}
		if addInfo != nil {
			p.AdditionalInfo = *addInfo
		}
		if photoURL != nil {
			p.PhotoURL = photoURL
		}
		if docURL != nil {
			p.DocURL = docURL
		}
		p.Unit = unit
	}
	return p, err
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
			" OR barcode ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	query := `SELECT ` + partColumns + ` FROM part` + whereStr +
		` ORDER BY name ASC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.Part{}
	for rows.Next() {
		p, err := scanPart(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, p)
	}
	enriched := h.enrichParts(context.Background(), list)
	items := make([]interface{}, len(enriched))
	for i, v := range enriched {
		items[i] = v
	}
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM part`+whereStr, args[:len(args)-2]...).Scan(&total)
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) mini(c *fiber.Ctx) error {
	where := []string{}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT id, name, quantity FROM part`+whereStr+` ORDER BY name ASC LIMIT 500`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name string
		var qty float64
		if err := rows.Scan(&id, &name, &qty); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "name": name, "quantity": qty})
	}
	return c.JSON(list)
}

// partCustomFieldValue adalah satu nilai custom field pada payload part.
type partCustomFieldValue struct {
	ID    int64       `json:"id"`
	Value interface{} `json:"value"`
}

func (v partCustomFieldValue) stringValue() *string {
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

// partRefIDs menormalkan payload relasi (array of {id}, {id}, atau angka)
// menjadi daftar id unik.
func partRefIDs(raw interface{}) []int64 {
	out := []int64{}
	seen := map[int64]bool{}
	appendID := func(id int64) {
		if id != 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	switch v := raw.(type) {
	case []interface{}:
		for _, item := range v {
			switch t := item.(type) {
			case map[string]interface{}:
				if f, ok := t["id"].(float64); ok {
					appendID(int64(f))
				}
			case float64:
				appendID(int64(t))
			}
		}
	case map[string]interface{}:
		if f, ok := v["id"].(float64); ok {
			appendID(int64(f))
		}
	case float64:
		appendID(int64(v))
	}
	return out
}

func partRefID(raw interface{}) *int64 {
	ids := partRefIDs(raw)
	if len(ids) == 0 {
		return nil
	}
	return &ids[0]
}

func nonNilPartMaps(v []fiber.Map) []fiber.Map {
	if v == nil {
		return []fiber.Map{}
	}
	return v
}

func partStrOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// enrichParts menambahkan relasi nested (category, image, files, assignedTo,
// teams, customers, vendors, customFieldValues) ke respons part agar frontend
// tidak menerima array null dan bisa langsung memakainya.
func (h *Handler) enrichParts(ctx context.Context, list []models.Part) []fiber.Map {
	out := make([]fiber.Map, 0, len(list))
	if len(list) == 0 {
		return out
	}
	ids := make([]int64, 0, len(list))
	imageIDs := []int64{}
	catNames := []string{}
	for _, p := range list {
		ids = append(ids, p.ID)
		if p.ImageID != nil {
			imageIDs = append(imageIDs, *p.ImageID)
		}
		if p.Category != nil && *p.Category != "" {
			catNames = append(catNames, *p.Category)
		}
	}

	assignedM := map[int64][]fiber.Map{}
	filesM := map[int64][]fiber.Map{}
	teamsM := map[int64][]fiber.Map{}
	customersM := map[int64][]fiber.Map{}
	vendorsM := map[int64][]fiber.Map{}
	cfM := map[int64][]fiber.Map{}
	imageM := map[int64]fiber.Map{}
	catIDM := map[string]int64{}

	if rows, err := h.db.Query(ctx,
		`SELECT j.id_part, u.id, u.first_name, u.last_name
		 FROM t_part_user_associations j JOIN own_user u ON u.id=j.id_user
		 WHERE j.id_part = ANY($1) ORDER BY u.first_name`, ids); err == nil {
		for rows.Next() {
			var pid, uid int64
			var fn, ln *string
			if err := rows.Scan(&pid, &uid, &fn, &ln); err == nil {
				assignedM[pid] = append(assignedM[pid], fiber.Map{
					"id": uid, "firstName": partStrOrEmpty(fn), "lastName": partStrOrEmpty(ln),
				})
			}
		}
		rows.Close()
	}
	if rows, err := h.db.Query(ctx,
		`SELECT j.id_part, f.id, f.name, f.type, f.created_at
		 FROM t_part_file_associations j JOIN file f ON f.id=j.id_file
		 WHERE j.id_part = ANY($1) ORDER BY f.id`, ids); err == nil {
		for rows.Next() {
			var pid, fid int64
			var name *string
			var ftype *int
			var createdAt *time.Time
			if err := rows.Scan(&pid, &fid, &name, &ftype, &createdAt); err == nil {
				url := "/files/" + strconv.FormatInt(fid, 10) + "/download"
				ft := "OTHER"
				if ftype != nil && *ftype == 0 {
					ft = "IMAGE"
				}
				m := fiber.Map{
					"id": fid, "name": partStrOrEmpty(name), "type": ft,
					"url": url, "thumbnailUrl": url, "hidden": false,
				}
				if createdAt != nil {
					m["createdAt"] = *createdAt
				}
				filesM[pid] = append(filesM[pid], m)
			}
		}
		rows.Close()
	}
	if rows, err := h.db.Query(ctx,
		`SELECT j.id_part, t.id, t.name
		 FROM t_part_team_associations j JOIN team t ON t.id=j.id_team
		 WHERE j.id_part = ANY($1) ORDER BY t.name`, ids); err == nil {
		for rows.Next() {
			var pid, tid int64
			var name *string
			if err := rows.Scan(&pid, &tid, &name); err == nil {
				teamsM[pid] = append(teamsM[pid], fiber.Map{
					"id": tid, "name": partStrOrEmpty(name), "userIds": []int64{},
				})
			}
		}
		rows.Close()
	}
	if rows, err := h.db.Query(ctx,
		`SELECT j.id_part, c.id, c.name
		 FROM t_part_customer_associations j JOIN customer c ON c.id=j.id_customer
		 WHERE j.id_part = ANY($1) ORDER BY c.name`, ids); err == nil {
		for rows.Next() {
			var pid, cid int64
			var name *string
			if err := rows.Scan(&pid, &cid, &name); err == nil {
				customersM[pid] = append(customersM[pid], fiber.Map{
					"id": cid, "name": partStrOrEmpty(name),
				})
			}
		}
		rows.Close()
	}
	if rows, err := h.db.Query(ctx,
		`SELECT j.id_part, v.id, v.company_name
		 FROM t_part_vendor_associations j JOIN vendor v ON v.id=j.id_vendor
		 WHERE j.id_part = ANY($1) ORDER BY v.company_name`, ids); err == nil {
		for rows.Next() {
			var pid, vid int64
			var name *string
			if err := rows.Scan(&pid, &vid, &name); err == nil {
				vendorsM[pid] = append(vendorsM[pid], fiber.Map{
					"id": vid, "companyName": partStrOrEmpty(name), "name": partStrOrEmpty(name),
				})
			}
		}
		rows.Close()
	}
	if rows, err := h.db.Query(ctx,
		`SELECT v.part_id, f.id, f.label, f.field_type, f.entity_type,
		 f.required, f.copy_on_repeat, f."order", v.value
		 FROM custom_field_value v
		 JOIN company_custom_field f ON f.id=v.custom_field_id
		 WHERE v.part_id = ANY($1) ORDER BY f."order"`, ids); err == nil {
		for rows.Next() {
			var pid, fid int64
			var label, ftype, etype string
			var req, cor bool
			var order *int
			var val *string
			if err := rows.Scan(&pid, &fid, &label, &ftype, &etype,
				&req, &cor, &order, &val); err == nil {
				ord := 0
				if order != nil {
					ord = *order
				}
				cfM[pid] = append(cfM[pid], fiber.Map{
					"customField": fiber.Map{
						"id": fid, "label": label, "fieldType": ftype,
						"entityType": etype, "required": req,
						"copyOnRepeat": cor, "order": ord,
					},
					"value": partStrOrEmpty(val),
				})
			}
		}
		rows.Close()
	}
	if len(imageIDs) > 0 {
		if rows, err := h.db.Query(ctx,
			`SELECT id, name FROM file WHERE id = ANY($1)`, imageIDs); err == nil {
			for rows.Next() {
				var id int64
				var name *string
				if err := rows.Scan(&id, &name); err == nil {
					url := "/files/" + strconv.FormatInt(id, 10) + "/download"
					imageM[id] = fiber.Map{
						"id": id, "name": partStrOrEmpty(name),
						"url": url, "thumbnailUrl": url,
					}
				}
			}
			rows.Close()
		}
	}
	if len(catNames) > 0 {
		if rows, err := h.db.Query(ctx,
			`SELECT id, name FROM part_category WHERE name = ANY($1)`, catNames); err == nil {
			for rows.Next() {
				var id int64
				var name string
				if err := rows.Scan(&id, &name); err == nil {
					if _, exists := catIDM[name]; !exists {
						catIDM[name] = id
					}
				}
			}
			rows.Close()
		}
	}

	for _, p := range list {
		b, _ := json.Marshal(p)
		m := fiber.Map{}
		_ = json.Unmarshal(b, &m)
		if p.Category != nil && *p.Category != "" {
			m["category"] = fiber.Map{"id": catIDM[*p.Category], "name": *p.Category}
		}
		if p.ImageID != nil {
			if img, ok := imageM[*p.ImageID]; ok {
				m["image"] = img
			} else {
				m["image"] = nil
			}
		} else {
			m["image"] = nil
		}
		m["assignedTo"] = nonNilPartMaps(assignedM[p.ID])
		m["files"] = nonNilPartMaps(filesM[p.ID])
		m["teams"] = nonNilPartMaps(teamsM[p.ID])
		m["customers"] = nonNilPartMaps(customersM[p.ID])
		m["vendors"] = nonNilPartMaps(vendorsM[p.ID])
		m["customFieldValues"] = nonNilPartMaps(cfM[p.ID])
		out = append(out, m)
	}
	return out
}

// resolvePartCategory mengubah payload category (string nama atau {id}/{name})
// menjadi nama kategori. Nil berarti jangan ubah.
func (h *Handler) resolvePartCategory(ctx context.Context, raw interface{}) *string {
	switch v := raw.(type) {
	case string:
		name := strings.TrimSpace(v)
		if name == "" {
			return nil
		}
		return &name
	case map[string]interface{}:
		if name, ok := v["name"].(string); ok && strings.TrimSpace(name) != "" {
			name = strings.TrimSpace(name)
			return &name
		}
		if f, ok := v["id"].(float64); ok && f > 0 {
			var name string
			if err := h.db.QueryRow(ctx,
				`SELECT name FROM part_category WHERE id=$1`, int64(f)).Scan(&name); err == nil {
				return &name
			}
		}
	}
	return nil
}

// syncPartRelations menyinkronkan tabel relasi part. Key yang tidak dikirim
// tidak diubah; array kosong menghapus semua relasi.
func (h *Handler) syncPartRelations(ctx context.Context, partID, uid int64, raw map[string]interface{}) {
	if raw == nil {
		return
	}
	replace := func(key, table, idCol, partCol string) {
		v, ok := raw[key]
		if !ok {
			return
		}
		_, _ = h.db.Exec(ctx,
			`DELETE FROM `+table+` WHERE `+partCol+`=$1`, partID)
		for _, id := range partRefIDs(v) {
			_, _ = h.db.Exec(ctx,
				`INSERT INTO `+table+` (`+partCol+`,`+idCol+`) VALUES ($1,$2)
				 ON CONFLICT DO NOTHING`, partID, id)
		}
	}
	replace("assignedTo", "t_part_user_associations", "id_user", "id_part")
	replace("files", "t_part_file_associations", "id_file", "id_part")
	replace("teams", "t_part_team_associations", "id_team", "id_part")
	replace("customers", "t_part_customer_associations", "id_customer", "id_part")
	replace("vendors", "t_part_vendor_associations", "id_vendor", "id_part")

	if v, ok := raw["image"]; ok {
		_, _ = h.db.Exec(ctx, `UPDATE part SET image_id=$1 WHERE id=$2`,
			partRefID(v), partID)
	}
	if v, ok := raw["customFields"]; ok {
		_, _ = h.db.Exec(ctx, `DELETE FROM custom_field_value WHERE part_id=$1`, partID)
		arr, _ := v.([]interface{})
		now := time.Now()
		for _, item := range arr {
			m, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			f, ok := m["id"].(float64)
			if !ok || f == 0 {
				continue
			}
			cf := partCustomFieldValue{ID: int64(f), Value: m["value"]}
			_, _ = h.db.Exec(ctx,
				`INSERT INTO custom_field_value
				 (custom_field_id, value, part_id, created_by, updated_by, created_at, updated_at)
				 VALUES ($1,$2,$3,$4,$4,$5,$5)`,
				cf.ID, cf.stringValue(), partID, uid, now)
		}
	}
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	p, err := scanPart(h.db.QueryRow(context.Background(),
		`SELECT `+partColumns+` FROM part WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part not found"})
	}
	return c.JSON(h.enrichParts(context.Background(), []models.Part{p})[0])
}

type CreateRequest struct {
	Name            string      `json:"name"`
	Description     string      `json:"description"`
	BarCode         string      `json:"barcode"`
	Cost            float64     `json:"cost"`
	Quantity        float64     `json:"quantity"`
	MinQuantity     float64     `json:"minQuantity"`
	MaxQuantity     *float64    `json:"maxQuantity"`
	NeedsPerMachine *float64    `json:"needsPerMachine"`
	PhotoURL        string      `json:"photoUrl"`
	DocURL          string      `json:"docUrl"`
	Unit            string      `json:"unit"`
	NonStock        bool        `json:"nonStock"`
	Area            string      `json:"area"`
	AdditionalInfo  string      `json:"additionalInfos"`
	Category        interface{} `json:"category"`
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req CreateRequest
	var raw map[string]interface{}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name is required"})
	}
	_ = c.BodyParser(&raw)
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()

	ctx := context.Background()
	p, err := scanPart(h.db.QueryRow(ctx,
		`INSERT INTO part
		 (name, description, barcode, cost, quantity, min_quantity, max_quantity,
		  needs_per_machine, photo_url, doc_url, unit, non_stock,
		  area, additional_infos, category, company_id, created_by, created_at, updated_at,
		  image_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$18,$19)
		 RETURNING `+partColumns,
		req.Name, req.Description, req.BarCode, req.Cost, req.Quantity,
		req.MinQuantity, req.MaxQuantity, req.NeedsPerMachine,
		nullStr(req.PhotoURL), nullStr(req.DocURL), nullStr(req.Unit),
		req.NonStock, req.Area, req.AdditionalInfo,
		h.resolvePartCategory(ctx, req.Category), companyID, uid, now,
		partRefID(raw["image"])))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	h.syncPartRelations(ctx, p.ID, uid, raw)
	return c.Status(fiber.StatusCreated).JSON(h.enrichParts(ctx, []models.Part{p})[0])
}

// RestockRequest meniru PartRestockDTO.
type RestockRequest struct {
	Quantity float64 `json:"quantity"`
	Cost     float64 `json:"cost"`
}

func (h *Handler) restock(c *fiber.Ctx) error {
	var req RestockRequest
	if err := c.BodyParser(&req); err != nil || req.Quantity <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "quantity must be positive"})
	}
	id := c.Params("id")
	now := time.Now()

	row := h.db.QueryRow(context.Background(),
		`UPDATE part SET quantity = quantity + $1, updated_at=$2
		 WHERE id=$3 RETURNING `+partColumns,
		req.Quantity, now, id)
	p, err := scanPart(row)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part not found"})
	}
	return c.JSON(fiber.Map{
		"success": true, "message": "Restocked successfully",
		"part": h.enrichParts(context.Background(), []models.Part{p})[0],
	})
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"name": "name", "description": "description", "barcode": "barcode",
		"cost": "cost", "quantity": "quantity", "minQuantity": "min_quantity",
		"maxQuantity": "max_quantity", "needsPerMachine": "needs_per_machine",
		"photoUrl": "photo_url", "docUrl": "doc_url", "unit": "unit",
		"nonStock": "non_stock", "area": "area",
		"additionalInfos": "additional_infos",
	}
	setParts, args := []string{}, []interface{}{}
	ctx := context.Background()
	for k, v := range req {
		if col, ok := allowed[k]; ok {
			setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
			args = append(args, v)
		}
	}
	if cv, ok := req["category"]; ok {
		if name := h.resolvePartCategory(ctx, cv); name != nil {
			setParts = append(setParts, "category=$"+strconv.Itoa(len(args)+1))
			args = append(args, *name)
		}
	}
	hasRelations := false
	for _, k := range []string{"assignedTo", "files", "teams", "customers", "vendors", "image", "customFields"} {
		if _, ok := req[k]; ok {
			hasRelations = true
			break
		}
	}
	if len(setParts) == 0 && !hasRelations {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	setParts = append(setParts, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now())

	where := []string{"id=$" + strconv.Itoa(len(args)+1)}
	args = append(args, c.Params("id"))
	cWhere := []string{}
	h.companyScope(c, &cWhere, &args)
	where = append(where, cWhere...)

	p, err := scanPart(h.db.QueryRow(ctx,
		`UPDATE part SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+partColumns, args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part not found"})
	}
	h.syncPartRelations(ctx, p.ID, middleware.CurrentUserID(c), req)
	// image_id diubah oleh syncPartRelations; baca ulang agar respons tidak basi.
	if fresh, err := scanPart(h.db.QueryRow(ctx,
		`SELECT `+partColumns+` FROM part WHERE id=$1`, p.ID)); err == nil {
		p = fresh
	}
	return c.JSON(h.enrichParts(ctx, []models.Part{p})[0])
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM part WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "part not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// listAssets: mesin-mesin yang memakai part ini ("dipakai di mana").
func (h *Handler) listAssets(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT a.id, a.name, pa.notes
		 FROM part_asset pa JOIN asset a ON a.id = pa.asset_id
		 WHERE pa.part_id = $1 ORDER BY a.name`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	defer rows.Close()
	out := []fiber.Map{}
	for rows.Next() {
		var id int64
		var name, notes *string
		if err := rows.Scan(&id, &name, &notes); err != nil {
			continue
		}
		out = append(out, fiber.Map{"id": id, "name": name, "notes": notes})
	}
	return c.JSON(out)
}

// linkAsset: hubungkan part ke mesin.
func (h *Handler) linkAsset(c *fiber.Ctx) error {
	var req struct {
		AssetID int64  `json:"assetId"`
		Notes   string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil || req.AssetID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "assetId wajib diisi"})
	}
	if _, err := h.db.Exec(context.Background(),
		`INSERT INTO part_asset (part_id, asset_id, notes) VALUES ($1,$2,$3)
		 ON CONFLICT (part_id, asset_id) DO UPDATE SET notes=EXCLUDED.notes`,
		c.Params("id"), req.AssetID, nullStr(req.Notes)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "gagal menautkan: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// unlinkAsset: putuskan hubungan part-mesin.
func (h *Handler) unlinkAsset(c *fiber.Ctx) error {
	if _, err := h.db.Exec(context.Background(),
		`DELETE FROM part_asset WHERE part_id=$1 AND asset_id=$2`,
		c.Params("id"), c.Params("assetId")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "db error"})
	}
	return c.JSON(fiber.Map{"success": true})
}
