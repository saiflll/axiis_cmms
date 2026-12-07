// Command server adalah entry point backend CMMS Go.
// Meniru perilaku backend Spring Boot asli: listen di :8080,
// route tanpa prefix /api (prefix /api ditangani nginx).
package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"cmms-go/internal/additionalcost"
	"cmms-go/internal/agenda"
	"cmms-go/internal/analytics"
	"cmms-go/internal/apidocs"
	"cmms-go/internal/apikey"
	"cmms-go/internal/appuser"
	"cmms-go/internal/asset"
	"cmms-go/internal/assetdowntime"
	"cmms-go/internal/auth"
	"cmms-go/internal/category"
	"cmms-go/internal/checklist"
	"cmms-go/internal/comment"
	"cmms-go/internal/company"
	"cmms-go/internal/config"
	"cmms-go/internal/customer"
	"cmms-go/internal/customfield"
	"cmms-go/internal/database"
	"cmms-go/internal/filemeta"
	"cmms-go/internal/impexp"
	"cmms-go/internal/labor"
	"cmms-go/internal/location"
	"cmms-go/internal/maintenance"
	"cmms-go/internal/meter"
	"cmms-go/internal/misc"
	"cmms-go/internal/multiparts"
	"cmms-go/internal/notification"
	"cmms-go/internal/part"
	"cmms-go/internal/partquantity"
	"cmms-go/internal/parttransaction"
	"cmms-go/internal/pillarsapi"
	"cmms-go/internal/preventivemaintenance"
	"cmms-go/internal/publicrequest"
	"cmms-go/internal/purchaseorder"
	"cmms-go/internal/reading"
	"cmms-go/internal/relation"
	"cmms-go/internal/remaining"
	"cmms-go/internal/requestportal"
	"cmms-go/internal/role"
	"cmms-go/internal/schedule"
	"cmms-go/internal/scheduler"
	"cmms-go/internal/settings"
	"cmms-go/internal/task"
	"cmms-go/internal/team"
	"cmms-go/internal/vendor"
	"cmms-go/internal/workload"
	"cmms-go/internal/workorder"
	"cmms-go/internal/workorderhistory"
	"cmms-go/internal/workordermetertrigger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupApp(cfg *config.Config, db *pgxpool.Pool) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "cmms-go",
		ErrorHandler: errorHandler,
		// Default Fiber 4 MB. Samakan dengan batas upload nginx (100 MB) agar
		// foto/dokumen aset berukuran besar tidak ditolak backend.
		BodyLimit: 100 * 1024 * 1024,
	})
	app.Use(recover.New())
	app.Use(logger.New())
	// SockJS (frontend) mengirim withCredentials, jadi ACAO '*' ditolak
	// browser. Pakai origin eksplisit + credentials.
	corsOrigins := os.Getenv("CORS_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:4000,http://localhost:3000,http://127.0.0.1:3000"
	}
	allowedOrigins := make(map[string]bool)
	for _, origin := range strings.Split(corsOrigins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowedOrigins[origin] = true
		}
	}
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return allowedOrigins[origin]
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	// health check (meniru HealthCheckController)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "UP"})
	})

	// Dokumentasi API: spesifikasi OpenAPI 3.0 + Swagger UI.
	// Dipasang setelah semua route didaftarkan agar spec-nya lengkap.
	//   GET /api-docs.json -> spesifikasi
	//   GET /api-docs.html -> Swagger UI
	app.Get("/api-docs.json", apidocs.Handler(app))
	app.Get("/api-docs.html", apidocs.Handler(app))
	app.Get("/api-docs", apidocs.Handler(app))

	// OAuth2/SSO: frontend memanggil /oauth2/authorize/{provider}.
	// Fitur ini hanya ada pada edisi cloud, jadi diberi pesan yang jelas.
	app.Get("/oauth2/authorize/:provider", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "login SSO/OAuth2 hanya tersedia pada edisi cloud/terlisensi",
		})
	})
	app.Post("/oauth2/authorize/:provider", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "login SSO/OAuth2 hanya tersedia pada edisi cloud/terlisensi",
		})
	})

	// Stub SockJS info: backend Go belum implement WebSocket/STOMP,
	// tapi frontend (notifikasi, import, export) selalu GET /ws/info.
	// Balas info minimal agar tidak jadi error CORS/404 berulang.
	// Koneksi WS penuh tetap belum didukung (client akan fallback/close
	// dengan graceful, bukan Cross-Origin blocked).
	app.Get("/ws/info", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"websocket":     true,
			"origins":       []string{"*:*"},
			"cookie_needed": false,
			"entropy":       123456,
		})
	})
	app.All("/ws/*", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "websocket not implemented"})
	})

	pillarsapi.Routes(app)
	agenda.New(db, cfg).Routes(app)

	auth.New(db, cfg).Routes(app.Group("/auth"))
	workorder.New(db, cfg).Routes(app)
	asset.New(db, cfg).Routes(app)
	location.New(db, cfg).Routes(app)
	part.New(db, cfg).Routes(app)
	purchaseorder.New(db, cfg).Routes(app)
	checklist.New(db, cfg).Routes(app)
	meter.New(db, cfg).Routes(app)
	comment.New(db, cfg).Routes(app)
	filemeta.New(db, cfg).Routes(app)
	preventivemaintenance.New(db, cfg).Routes(app)
	team.New(db, cfg).Routes(app)
	vendor.New(db, cfg).Routes(app)
	customer.New(db, cfg).Routes(app)
	notification.New(db, cfg).Routes(app)
	appuser.New(db, cfg).Routes(app)
	role.New(db, cfg).Routes(app)
	company.New(db, cfg).Routes(app)
	customfield.New(db, cfg).Routes(app)
	labor.New(db, cfg).Routes(app)
	task.New(db, cfg).Routes(app)
	reading.New(db, cfg).Routes(app)
	assetdowntime.New(db, cfg).Routes(app)
	workorderhistory.New(db, cfg).Routes(app)
	additionalcost.New(db, cfg).Routes(app)
	partquantity.New(db, cfg).Routes(app)
	relation.New(db, cfg).Routes(app)
	schedule.New(db, cfg).Routes(app)
	workordermetertrigger.New(db, cfg).Routes(app)
	multiparts.New(db, cfg).Routes(app)
	apikey.New(db, cfg).Routes(app)
	impexp.New(db, cfg).Routes(app)
	analytics.New(db, cfg).Routes(app)
	workload.New(db, cfg).Routes(app)
	requestportal.New(db, cfg).Routes(app)
	misc.New(db, cfg).Routes(app)
	parttransaction.New(db, cfg).Routes(app)
	publicrequest.New(db, cfg).Routes(app)
	maintenance.New(db, cfg).Routes(app)
	remaining.New(db, cfg).Routes(app)
	settings.New(db, cfg).Routes(app)

	// TimeCategory & CostCategory memakai handler kategori generik.
	category.New(db, cfg, "time_category").Routes(app, "/time-categories")
	category.New(db, cfg, "cost_category").Routes(app, "/cost-categories")

	// Kategori: satu handler generik untuk 5 tabel kategori.
	category.New(db, cfg, "asset_category").Routes(app, "/asset-categories")
	category.New(db, cfg, "part_category").Routes(app, "/part-categories")
	category.New(db, cfg, "work_order_category").Routes(app, "/work-order-categories")
	category.New(db, cfg, "purchase_order_category").Routes(app, "/purchase-order-categories")
	category.New(db, cfg, "meter_category").Routes(app, "/meter-categories")
	return app
}

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	log.Println("terhubung ke PostgreSQL")

	// PM scheduler: buat WO otomatis dari preventive maintenance jatuh tempo.
	// Atur via PM_SCHEDULER_INTERVAL (mis. "30m", "1h"); "0"/"off" menonaktifkan.
	if iv := os.Getenv("PM_SCHEDULER_INTERVAL"); iv != "0" && iv != "off" {
		if iv == "" {
			iv = "30m"
		}
		if d, err := time.ParseDuration(iv); err == nil && d > 0 {
			go scheduler.Start(context.Background(), db, d)
		} else {
			log.Printf("scheduler: interval tidak valid %q, nonaktif", iv)
		}
	}

	app := setupApp(cfg, db)

	log.Printf("cmms-go listen di :%s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{"message": err.Error()})
}
