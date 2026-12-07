// Package apidocs menyediakan dokumentasi OpenAPI 3.0 + Swagger UI yang
// dibangun otomatis dari daftar route Fiber yang aktif.
//
// Tujuannya: alur integrasi (Work Order, Request, Public Request, dst.)
// bisa dibaca, diuji, dan ditelusuri lewat satu halaman.
//
//	GET /api-docs.json  -> spesifikasi OpenAPI 3.0
//	GET /api-docs.html  -> Swagger UI (memakai /api-docs.json)
package apidocs

import (
	"regexp"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// tagByPrefix memetakan prefix path ke tag (grup fitur) di OpenAPI.
var tagByPrefix = []struct {
	Prefix string
	Tag    string
}{
	{"/work-orders", "Work Orders"},
	{"/work-order-histories", "Work Orders"},
	{"/work-order-configurations", "Work Orders"},
	{"/work-order-request-configurations", "Work Orders"},
	{"/work-order-meter-triggers", "Meters"},
	{"/requests", "Requests"},
	{"/public-requests", "Public Requests"},
	{"/public/requests", "Public Requests"},
	{"/preventive-maintenances", "Preventive Maintenance"},
	{"/schedules", "Preventive Maintenance"},
	{"/maintenance", "Maintenance (Issues, Todo, Daily Report)"},
	{"/parts", "Inventory & Parts"},
	{"/part-quantities", "Inventory & Parts"},
	{"/part-transactions", "Inventory & Parts"},
	{"/multi-parts", "Inventory & Parts"},
	{"/assets", "Assets"},
	{"/locations", "Locations"},
	{"/categories", "Categories"},
	{"/users", "People & Teams"},
	{"/teams", "People & Teams"},
	{"/roles", "People & Teams"},
	{"/companies", "Company"},
	{"/company", "Company"},
	{"/purchase-orders", "Purchase Orders"},
	{"/vendors", "Vendors & Customers"},
	{"/customers", "Vendors & Customers"},
	{"/meters", "Meters"},
	{"/readings", "Meters"},
	{"/comments", "Work Orders"},
	{"/relations", "Work Orders"},
	{"/tasks", "Work Orders"},
	{"/labors", "Work Orders"},
	{"/additional-costs", "Work Orders"},
	{"/checklists", "Work Orders"},
	{"/files", "Files"},
	{"/notifications", "Notifications"},
	{"/import", "Import / Export"},
	{"/export", "Import / Export"},
	{"/auth", "Authentication"},
	{"/paddle", "Subscription"},
	{"/settings", "Settings"},
	{"/webhooks", "Webhooks"},
	{"/analytics", "Analytics"},
	{"/custom-fields", "Settings"},
	{"/currencies", "Settings"},
	{"/floor-plans", "Settings"},
	{"/workflows", "Settings"},
	{"/field-configurations", "Settings"},
	{"/general-preferences", "Settings"},
	{"/shift-configurations", "Settings"},
	{"/deprecations", "Misc"},
	{"/zapier", "Misc"},
	{"/reviews", "Misc"},
	{"/license", "Misc"},
	{"/instance-config", "Misc"},
	{"/demo", "Misc"},
	{"/ws", "Realtime (WebSocket)"},
}

// descByTag memberi keterangan singkat per grup fitur.
var descByTag = map[string]string{
	"Work Orders":            "Alur utama pekerjaan: buat, edit, ubah status, timer, part, biaya, komentar, relasi, dan laporan.",
	"Requests":               "Request internal (service request). Approve mengonversi request menjadi Work Order.",
	"Public Requests":        "Pengajuan eksternal tanpa akun: submit publik, verifikasi, rencana, konversi jadi Work Order, progres, selesai, tutup.",
	"Preventive Maintenance": "Penjadwalan PM dan pembuatan Work Order otomatis dari trigger.",
	"Maintenance (Issues, Todo, Daily Report)": "Finding harian, daftar To Do (dengan rentang tanggal), dan laporan harian.",
	"Inventory & Parts":                        "Sparepart, stok, transaksi keluar-masuk, dan pemakaian part pada Work Order.",
	"Assets":                                   "Aset/mesin beserta status, barcode, NFC, dan relasi ke lokasi/vendor.",
	"Locations":                                "Lokasi mesin dan hierarkinya.",
	"People & Teams":                           "User, tim, dan peran (role).",
	"Purchase Orders":                          "Purchase order ke vendor beserta respons.",
	"Meters":                                   "Meter, pembacaan, dan trigger pembacaan pada Work Order.",
	"Import / Export":                          "Ekspor CSV dan impor data massal. Mendukung jalur langsung (HTTP) maupun push WebSocket.",
	"Authentication":                           "Masuk, refresh token, dan profil user.",
	"Subscription":                             "Paket langganan (Paddle).",
	"Realtime (WebSocket)":                     "Endpoint WebSocket/STOMP. Opsional — fitur tetap jalan tanpa WS.",
}

// paramRe mendeteksi parameter path seperti :id atau :woId<int>.
var paramRe = regexp.MustCompile(`:([A-Za-z0-9_]+)(<[^>]*>)?`)

func tagFor(path string) string {
	for _, t := range tagByPrefix {
		if strings.HasPrefix(path, t.Prefix) {
			return t.Tag
		}
	}
	return "Other"
}

func operationId(method, path string) string {
	op := strings.ToLower(method) + strings.ReplaceAll(path, "/", "_")
	op = strings.Trim(op, "_")
	op = strings.ReplaceAll(op, ":", "")
	op = strings.ReplaceAll(op, "<", "")
	op = strings.ReplaceAll(op, ">", "")
	op = strings.ReplaceAll(op, "int", "")
	return op
}

// openAPIPath mengubah path Fiber (:id, :woId<int>) menjadi bentuk OpenAPI
// ({id}, {woId}) dan merapikan slash ganda / trailing slash.
func openAPIPath(p string) string {
	p = paramRe.ReplaceAllString(p, "{$1}")
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

// BuildSpec menyusun spesifikasi OpenAPI 3.0 dari daftar route.
func BuildSpec(routes []fiber.Route, baseURL string) map[string]interface{} {
	paths := map[string]interface{}{}
	seen := map[string]bool{}

	for _, r := range routes {
		method := strings.ToLower(r.Method)
		switch method {
		case "get", "post", "put", "patch", "delete":
		default:
			continue
		}
		// Route middleware/internal (prefix "USE" atau tanpa path) dilewati.
		if r.Path == "" || r.Path == "*" {
			continue
		}
		specPath := openAPIPath(r.Path)
		key := method + " " + specPath
		if seen[key] {
			continue
		}
		seen[key] = true

		tag := tagFor(specPath)
		params := []map[string]interface{}{}
		for _, m := range paramRe.FindAllStringSubmatch(r.Path, -1) {
			name := m[1]
			params = append(params, map[string]interface{}{
				"name":     name,
				"in":       "path",
				"required": true,
				"schema": map[string]interface{}{
					"type": "string",
				},
			})
		}

		op := map[string]interface{}{
			"tags":        []string{tag},
			"summary":     summaryFor(method, specPath),
			"operationId": operationId(method, specPath),
			"responses": map[string]interface{}{
				"200": map[string]interface{}{
					"description": "Berhasil",
				},
				"400": map[string]interface{}{
					"description": "Permintaan tidak valid",
				},
				"401": map[string]interface{}{
					"description": "Belum terautentikasi",
				},
				"404": map[string]interface{}{
					"description": "Data tidak ditemukan",
				},
			},
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if method == "post" || method == "put" || method == "patch" {
			op["requestBody"] = map[string]interface{}{
				"required": false,
				"content": map[string]interface{}{
					"application/json": map[string]interface{}{
						"schema": map[string]interface{}{
							"type": "object",
						},
					},
				},
			}
		}

		p, ok := paths[specPath].(map[string]interface{})
		if !ok {
			p = map[string]interface{}{}
			paths[specPath] = p
		}
		p[method] = op
	}

	// Tag dengan deskripsi.
	tagNames := map[string]bool{}
	for _, v := range paths {
		for _, opv := range v.(map[string]interface{}) {
			op := opv.(map[string]interface{})
			for _, t := range op["tags"].([]string) {
				tagNames[t] = true
			}
		}
	}
	tags := []map[string]interface{}{}
	names := make([]string, 0, len(tagNames))
	for n := range tagNames {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := map[string]interface{}{"name": n}
		if d, ok := descByTag[n]; ok {
			t["description"] = d
		}
		tags = append(tags, t)
	}

	return map[string]interface{}{
		"openapi": "3.0.3",
		"info": map[string]interface{}{
			"title":       "AXIIS CMMS API",
			"version":     "1.0.0",
			"description": "API untuk seluruh fitur AXIIS CMMS. Alur kunci: Request -> Approve -> Work Order; Public Request -> Dikonversi -> Work Order; To Do -> rencana (tidak menjadi Work Order).",
		},
		"servers": []map[string]interface{}{
			{"url": baseURL, "description": "Server ini"},
		},
		"tags":  tags,
		"paths": paths,
		"components": map[string]interface{}{
			"securitySchemes": map[string]interface{}{
				"bearerAuth": map[string]interface{}{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
				},
			},
		},
		"security": []map[string]interface{}{
			{"bearerAuth": []string{}},
		},
	}
}

// summaryFor membuat ringkasan endpoint yang mudah dibaca.
func summaryFor(method, path string) string {
	res := path
	switch method {
	case "get":
		return "Ambil " + res
	case "post":
		return "Buat " + res
	case "put":
		return "Ganti " + res
	case "patch":
		return "Ubah sebagian " + res
	case "delete":
		return "Hapus " + res
	}
	return strings.ToUpper(method) + " " + res
}

// SwaggerHTML adalah halaman Swagger UI yang memuat /api-docs.json.
const SwaggerHTML = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>AXIIS CMMS API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <style>body{margin:0;background:#fafafa} .topbar{display:none}</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: 'api-docs.json',
        dom_id: '#swagger-ui',
        deepLinking: true,
        docExpansion: 'none',
        defaultModelsExpandDepth: 1,
        persistAuthorization: true,
        tryItOutEnabled: true,
        presets: [SwaggerUIBundle.presets.apis],
        layout: 'BaseLayout'
      });
    };
  </script>
</body>
</html>
`

// Handler menyajikan /api-docs.json dan /api-docs.html.
func Handler(app *fiber.App) fiber.Handler {
	return func(c *fiber.Ctx) error {
		switch c.Path() {
		case "/api-docs.json":
			return c.JSON(BuildSpec(app.GetRoutes(), c.BaseURL()))
		default:
			c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
			return c.SendString(SwaggerHTML)
		}
	}
}
