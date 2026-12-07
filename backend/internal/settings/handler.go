// Package settings menangani endpoint settings:
// /company-settings, /user-settings, /ui-configurations.
// Meniru controller-controller settings pada backend Spring Boot asli.
package settings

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
	jwt := middleware.JWTProtected(h.cfg)

	cs := r.Group("/company-settings", jwt)
	cs.Get("/:id", h.getCompanySettings)

	us := r.Group("/user-settings", jwt)
	us.Get("/:id", h.getUserSettings)
	us.Patch("/:id", h.patchUserSettings)

	ui := r.Group("/ui-configurations", jwt)
	ui.Patch("/", h.patchUiConfiguration)
}

func fieldTypeToString(v *int32) string {
	if v == nil {
		return "OPTIONAL"
	}
	switch *v {
	case 1:
		return "HIDDEN"
	case 2:
		return "REQUIRED"
	default:
		return "OPTIONAL"
	}
}

func strOr(def string, v *string) string {
	if v == nil || *v == "" {
		return def
	}
	return *v
}

// getCompanySettings mengembalikan objek CompanySettings penuh sesuai model
// frontend (id, generalPreferences, workOrderConfiguration,
// workOrderRequestConfiguration). Sebelumnya hanya {id, name} — bahkan query
// -nya menunjuk kolom "name" yang tidak ada sehingga selalu 404 dan halaman
// yang memakai companySettings (Requests, Analytics, Report) crash di
// workOrderRequestConfiguration.fieldConfigurations.
func (h *Handler) getCompanySettings(c *fiber.Ctx) error {
	ctx := context.Background()
	var id int64
	if err := h.db.QueryRow(ctx,
		`SELECT id FROM company_settings WHERE id=$1`, c.Params("id")).
		Scan(&id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "settings not found"})
	}

	// --- work order request configuration + fields ---
	var reqCfgID *int64
	_ = h.db.QueryRow(ctx,
		`SELECT id FROM work_order_request_configuration WHERE company_settings_id=$1`, id).
		Scan(&reqCfgID)
	reqFields := []fiber.Map{}
	if reqCfgID != nil {
		rows, err := h.db.Query(ctx,
			`SELECT id, field_name, field_type
			 FROM field_configuration
			 WHERE work_order_request_configuration_id=$1 ORDER BY id`, *reqCfgID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var fid int64
				var fname string
				var ftype *int32
				if err := rows.Scan(&fid, &fname, &ftype); err != nil {
					continue
				}
				reqFields = append(reqFields, fiber.Map{
					"id": fid, "fieldName": fname, "fieldType": fieldTypeToString(ftype),
				})
			}
		}
	}

	// --- work order configuration + fields ---
	var woCfgID *int64
	if err := h.db.QueryRow(ctx,
		`SELECT id FROM work_order_configuration WHERE company_settings_id=$1`, id).
		Scan(&woCfgID); err != nil {
		woCfgID = nil
	}
	woFields := []fiber.Map{}
	if woCfgID != nil {
		rows, err := h.db.Query(ctx,
			`SELECT id, field_name, field_type
			 FROM field_configuration
			 WHERE work_order_configuration_id=$1 ORDER BY id`, *woCfgID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var fid int64
				var fname string
				var ftype *int32
				if err := rows.Scan(&fid, &fname, &ftype); err != nil {
					continue
				}
				woFields = append(woFields, fiber.Map{
					"id": fid, "fieldName": fname, "fieldType": fieldTypeToString(ftype),
				})
			}
		}
	}

	// --- general preferences (dengan default aman bila NULL) ---
	var gpID *int64
	var askFb, autoReq, autoWO, disNotif, laborCost, woUpd bool
	var businessType, dateFormat, language *int32
	var timeZone, timezone *string
	_ = h.db.QueryRow(ctx,
		`SELECT id, ask_feed_back_onwoclosed, auto_assign_requests,
			auto_assign_work_orders, business_type, date_format,
			disable_closed_work_orders_notif, labor_cost_in_total_cost,
			language, time_zone, wo_update_for_requesters, timezone
		 FROM general_preferences WHERE company_settings_id=$1`, id).
		Scan(&gpID, &askFb, &autoReq, &autoWO, &businessType, &dateFormat,
			&disNotif, &laborCost, &language, &timeZone, &woUpd, &timezone)
	dateFmt := "DDMMYY"
	if dateFormat != nil && *dateFormat == 0 {
		dateFmt = "MMDDYY"
	}
	tz := strOr("", timeZone)
	if tz == "" {
		tz = strOr("UTC", timezone)
	}
	lang := "EN"
	_ = language
	var gpOut interface{}
	if gpID != nil {
		gpOut = fiber.Map{
			"id": *gpID, "language": lang, "dateFormat": dateFmt,
			"currency":     fiber.Map{"code": "$"},
			"businessType": businessType, "timeZone": tz,
			"autoAssignWorkOrders": autoWO, "autoAssignRequests": autoReq,
			"disableClosedWorkOrdersNotif": disNotif,
			"askFeedBackOnWOClosed":        askFb, "laborCostInTotalCost": laborCost,
			"woUpdateForRequesters": woUpd,
		}
	}

	var reqOut interface{}
	if reqCfgID != nil {
		reqOut = fiber.Map{"id": *reqCfgID, "fieldConfigurations": reqFields}
	}
	var woOut interface{}
	if woCfgID != nil {
		woOut = fiber.Map{"id": *woCfgID, "workOrderFieldConfigurations": woFields}
	}

	return c.JSON(fiber.Map{
		"id":                            id,
		"generalPreferences":            gpOut,
		"workOrderConfiguration":        woOut,
		"workOrderRequestConfiguration": reqOut,
	})
}

func (h *Handler) getUserSettings(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	var s struct {
		ID       int64  `json:"id"`
		Language string `json:"language"`
		Theme    string `json:"theme"`
	}
	err := h.db.QueryRow(context.Background(),
		`SELECT id, language, theme FROM user_settings WHERE user_id=$1`, uid).
		Scan(&s.ID, &s.Language, &s.Theme)
	if err != nil {
		// default bila belum ada
		return c.JSON(fiber.Map{"language": "en", "theme": "light"})
	}
	return c.JSON(s)
}

func (h *Handler) patchUserSettings(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	var req struct {
		Language *string `json:"language"`
		Theme    *string `json:"theme"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	_, err := h.db.Exec(context.Background(),
		`INSERT INTO user_settings (user_id, language, theme, updated_at)
		 VALUES ($1,$2,$3,$4)
		 ON CONFLICT (user_id) DO UPDATE
		 SET language=COALESCE(EXCLUDED.language, user_settings.language),
		     theme=COALESCE(EXCLUDED.theme, user_settings.theme),
		     updated_at=EXCLUDED.updated_at`,
		uid, req.Language, req.Theme, time.Now())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update failed"})
	}
	return h.getUserSettings(c)
}

func (h *Handler) patchUiConfiguration(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	for k, v := range req {
		str, _ := v.(string)
		h.db.Exec(context.Background(),
			`INSERT INTO ui_configuration (company_id, key, value, updated_at)
			 VALUES ($1,$2,$3,$4)
			 ON CONFLICT (company_id, key) DO UPDATE
			 SET value=EXCLUDED.value, updated_at=EXCLUDED.updated_at`,
			companyID, k, str, time.Now())
	}
	return c.JSON(fiber.Map{"success": true})
}
