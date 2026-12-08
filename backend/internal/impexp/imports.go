// Package impexp menangani endpoint /import dan /export,
// meniru ImportController dan ExportController pada backend Spring Boot asli.
//
// Import menerima CSV (multipart field "file") atau JSON (array objek) dan
// memasukkan baris-barisnya ke tabel terkait. Export mengembalikan CSV.
package impexp

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"cmms-go/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

// importTarget mendefinisikan tabel tujuan beserta kolom yang benar-benar ada
// di skema. Menulis kolom yang tidak ada (mis. "description" pada tabel
// location) membuat seluruh import gagal tanpa pesan yang jelas.
//
// Required berisi kolom NOT NULL tanpa default yang harus diisi nilai baku
// supaya INSERT tidak gagal.
type importTarget struct {
	Table    string
	NameCol  string // kolom nama: "name" atau "title"
	HasDesc  bool
	HasUnit  bool
	HasCost  bool
	HasQty   bool
	Required map[string]interface{}
}

var importTargets = map[string]importTarget{
	"location": {Table: "location", NameCol: "name"},
	"asset": {
		Table: "asset", NameCol: "name", HasDesc: true,
		Required: map[string]interface{}{"archived": false},
	},
	"meter": {
		Table: "meter", NameCol: "name", HasUnit: true,
		Required: map[string]interface{}{"update_frequency": 0, "asset_id": 0},
	},
	"part": {
		Table: "part", NameCol: "name", HasDesc: true, HasUnit: true, HasCost: true, HasQty: true,
		Required: map[string]interface{}{"min_quantity": 0, "non_stock": false},
	},
	"work_order": {
		Table: "work_order", NameCol: "title", HasDesc: true,
		Required: map[string]interface{}{
			"estimated_duration": 0, "required_signature": false, "archived": false,
		},
	},
	"preventive_maintenance": {
		Table: "preventive_maintenance", NameCol: "name", HasDesc: true,
	},
}

// rowData adalah satu baris data yang akan disisipkan.
type rowData struct {
	Name string
	Desc string
	Unit string
	Cost float64
	Qty  float64
}

// readCSV membaca file CSV dari multipart form.
func readCSV(c *fiber.Ctx) ([][]string, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		return nil, fmt.Errorf("file is required")
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return csv.NewReader(f).ReadAll()
}

// insertRow menyisipkan satu baris sesuai skema target. Error SQL dikembalikan
// (tidak ditelan) supaya user tahu baris mana yang gagal.
func (h *Handler) insertRow(ctx context.Context, t importTarget, d rowData, companyID *int64, now time.Time) error {
	cols := []string{t.NameCol}
	vals := []interface{}{d.Name}

	add := func(col string, v interface{}) {
		cols = append(cols, col)
		vals = append(vals, v)
	}
	if t.HasDesc {
		add("description", d.Desc)
	}
	if t.HasUnit {
		add("unit", d.Unit)
	}
	if t.HasCost {
		add("cost", d.Cost)
	}
	if t.HasQty {
		add("quantity", d.Qty)
	}
	// Kolom wajib tanpa default.
	for col, v := range t.Required {
		add(col, v)
	}
	add("company_id", companyID)
	add("created_at", now)
	add("updated_at", now)

	placeholders := make([]string, len(vals))
	for i := range vals {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`,
		t.Table, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
	_, err := h.db.Exec(ctx, q, vals...)
	return err
}

// importRows menyisipkan sekumpulan baris dan melaporkan baris yang gagal.
func (h *Handler) importRows(c *fiber.Ctx, t importTarget, rows []rowData) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	count := 0
	errs := []string{}
	for i, r := range rows {
		if strings.TrimSpace(r.Name) == "" {
			errs = append(errs, fmt.Sprintf("baris %d: nama kosong", i+1))
			continue
		}
		if err := h.insertRow(context.Background(), t, r, companyID, now); err != nil {
			errs = append(errs, fmt.Sprintf("baris %d: %s", i+1, err.Error()))
			continue
		}
		count++
	}
	return c.JSON(fiber.Map{
		"success": true, "imported": count, "created": count, "updated": 0,
		"errors": errs,
	})
}

// importSimple membaca CSV (multipart) lalu menyisipkan kolom sesuai header CSV.
func (h *Handler) importSimple(c *fiber.Ctx, t importTarget) error {
	csvRows, err := readCSV(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	if len(csvRows) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "file csv kosong"})
	}

	// Deteksi header baris pertama
	headerMap := make(map[string]int)
	headerRow := csvRows[0]
	for idx, colName := range headerRow {
		clean := strings.ToLower(strings.TrimSpace(colName))
		headerMap[clean] = idx
	}

	getColVal := func(row []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := headerMap[strings.ToLower(k)]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
		}
		return ""
	}

	rows := []rowData{}
	for i := 1; i < len(csvRows); i++ {
		row := csvRows[i]
		if len(row) == 0 {
			continue
		}
		
		name := getColVal(row, t.NameCol, "name", "title")
		if name == "" && len(row) > 0 {
			name = strings.TrimSpace(row[0]) // fallback kolom pertama jika header tidak match
		}
		if name == "" {
			continue
		}

		d := rowData{
			Name: name,
			Desc: getColVal(row, "description", "desc", "keterangan"),
			Unit: getColVal(row, "unit", "satuan"),
		}

		if costStr := getColVal(row, "cost", "harga", "price"); costStr != "" {
			var costVal float64
			_, _ = fmt.Sscanf(costStr, "%f", &costVal)
			d.Cost = costVal
		}

		if qtyStr := getColVal(row, "quantity", "qty", "jumlah", "stok"); qtyStr != "" {
			var qtyVal float64
			_, _ = fmt.Sscanf(qtyStr, "%f", &qtyVal)
			d.Qty = qtyVal
		}

		rows = append(rows, d)
	}

	return h.importRows(c, t, rows)
}

// importJSON membaca array objek JSON lalu menyisipkannya.
func (h *Handler) importJSON(c *fiber.Ctx, t importTarget) error {
	var raw []map[string]interface{}
	if err := c.BodyParser(&raw); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid payload"})
	}
	rows := []rowData{}
	for _, row := range raw {
		d := rowData{}
		for _, k := range []string{t.NameCol, "title", "name"} {
			if v, ok := row[k].(string); ok && v != "" {
				d.Name = v
				break
			}
		}
		d.Desc, _ = row["description"].(string)
		d.Unit, _ = row["unit"].(string)
		if v, ok := row["cost"].(float64); ok {
			d.Cost = v
		}
		if v, ok := row["quantity"].(float64); ok {
			d.Qty = v
		}
		rows = append(rows, d)
	}
	return h.importRows(c, t, rows)
}

// importEntity memilih jalur JSON atau CSV sesuai Content-Type.
func (h *Handler) importEntity(c *fiber.Ctx, t importTarget) error {
	if strings.HasPrefix(c.Get("Content-Type"), "application/json") {
		return h.importJSON(c, t)
	}
	return h.importSimple(c, t)
}

func (h *Handler) importWorkOrders(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["work_order"])
}
func (h *Handler) importAssets(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["asset"])
}
func (h *Handler) importLocations(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["location"])
}
func (h *Handler) importMeters(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["meter"])
}
func (h *Handler) importParts(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["part"])
}
func (h *Handler) importPMs(c *fiber.Ctx) error {
	return h.importEntity(c, importTargets["preventive_maintenance"])
}
