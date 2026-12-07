// Package appuser menangani endpoint di bawah /users,
// meniru UserController pada backend Spring Boot asli.
package appuser

import (
	"context"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"
	pagefmt "cmms-go/internal/page"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func New(db *pgxpool.Pool, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Routes(r fiber.Router) {
	g := r.Group("/users", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Post("/invite", h.invite)
	g.Get("/mini", h.mini)
	g.Get("/mini/disabled", h.miniDisabled)
	g.Get("/invitations/last-week", h.invitationsLastWeek)
	g.Post("/", h.createUser)
	g.Get("/:id", h.getByID)
	g.Patch("/:id/disable", h.disable)
	g.Patch("/:id/enable", h.enable)
	g.Patch("/:id/role", h.changeRole)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

const columns = `id, first_name, last_name, email, COALESCE(phone,''),
	COALESCE(job_title,''), username, enabled, owns_company, role_id, company_id,
	created_at, updated_at`

func scanUser(s interface{ Scan(...interface{}) error }) (models.User, error) {
	var u models.User
	var phone, jobTitle string
	err := s.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &phone,
		&jobTitle, &u.Username, &u.Enabled, &u.OwnsCompany, &u.RoleID,
		&u.CompanyID, &u.CreatedAt, &u.UpdatedAt)
	u.Phone, u.JobTitle = &phone, &jobTitle
	return u, err
}

// roleCodeToString memetakan kode integer DB / nama ke RoleCode frontend.
func roleCodeToString(name string, code *int) string {
	if name == "Admin" {
		return "ADMIN"
	}
	if code != nil {
		switch *code {
		case 0:
			return "ADMIN"
		case 1:
			return "LIMITED_ADMIN"
		case 2:
			return "TECHNICIAN"
		case 3:
			return "LIMITED_TECHNICIAN"
		case 4:
			return "VIEW_ONLY"
		case 5:
			return "REQUESTER"
		}
	}
	return "USER_CREATED"
}

// enrichUsers menempelkan objek role agar cocok dengan UserResponseDTO frontend.
// Role yang hilang (seed kosong) diganti default ADMIN agar tabel tidak crash.
func (h *Handler) enrichUsers(list []models.User) []interface{} {
	ids := []int64{}
	seen := map[int64]bool{}
	for _, u := range list {
		if u.RoleID != nil && !seen[*u.RoleID] {
			seen[*u.RoleID] = true
			ids = append(ids, *u.RoleID)
		}
	}
	roleMap := map[int64]fiber.Map{}
	if len(ids) > 0 {
		ph := []string{}
		args := []interface{}{}
		for i, id := range ids {
			ph = append(ph, "$"+strconv.Itoa(i+1))
			args = append(args, id)
		}
		rows, err := h.db.Query(context.Background(),
			`SELECT id, name, code FROM role WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id int64
				var name string
				var code *int
				if err := rows.Scan(&id, &name, &code); err == nil {
					cs := roleCodeToString(name, code)
					roleMap[id] = fiber.Map{"id": id, "name": name, "code": cs}
				}
			}
		}
	}
	items := make([]interface{}, len(list))
	for i, u := range list {
		role, ok := fiber.Map{}, false
		if u.RoleID != nil {
			role, ok = roleMap[*u.RoleID]
		}
		if !ok {
			rid := int64(0)
			if u.RoleID != nil {
				rid = *u.RoleID
			}
			role = fiber.Map{"id": rid, "name": "Admin", "code": "ADMIN"}
		}
		items[i] = fiber.Map{
			"id": u.ID, "firstName": u.FirstName, "lastName": u.LastName,
			"email": u.Email, "username": u.Username, "phone": u.Phone,
			"jobTitle": u.JobTitle, "enabled": u.Enabled, "ownsCompany": u.OwnsCompany,
			"companyId": u.CompanyID, "roleId": u.RoleID, "role": role,
			"lastLogin": u.LastLogin, "createdAt": u.CreatedAt, "updatedAt": u.UpdatedAt,
		}
	}
	return items
}

func (h *Handler) companyScope(c *fiber.Ctx, where *[]string, args *[]interface{}) {
	uid := middleware.CurrentUserID(c)
	if companyID := middleware.UserCompanyID(context.Background(), h.db, uid); companyID != nil {
		*where = append(*where, "company_id=$"+strconv.Itoa(len(*args)+1))
		*args = append(*args, *companyID)
	}
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req struct {
		Page     int    `json:"page"`
		PageSize int    `json:"pageSize"`
		Query    string `json:"query"`
	}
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
		where = append(where, "(first_name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR last_name ILIKE $"+strconv.Itoa(len(args)+1)+
			" OR email ILIKE $"+strconv.Itoa(len(args)+1)+")")
		args = append(args, "%"+req.Query+"%")
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM own_user`+whereStr, args...).Scan(&total)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` FROM own_user`+whereStr+` ORDER BY first_name ASC LIMIT $`+
			strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2),
		append(args, req.PageSize, offset)...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			continue
		}
		list = append(list, u)
	}
	items := h.enrichUsers(list)
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

func (h *Handler) mini(c *fiber.Ctx) error {
	where := []string{"enabled=true"}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	rows, err := h.db.Query(context.Background(),
		`SELECT id, first_name, last_name, email FROM own_user WHERE `+
			strings.Join(where, " AND ")+` ORDER BY first_name ASC LIMIT 500`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var fn, ln, email string
		if err := rows.Scan(&id, &fn, &ln, &email); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "firstName": fn, "lastName": ln, "email": email})
	}
	return c.JSON(list)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	u, err := scanUser(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM own_user WHERE `+strings.Join(where, " AND "), args...))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	return c.JSON(h.enrichUsers([]models.User{u})[0])
}

// invite meniru POST /users/invite {role:{id}, emails[], disableSendingEmail}.
func (h *Handler) invite(c *fiber.Ctx) error {
	var req struct {
		Role                map[string]interface{} `json:"role"`
		RoleID              *int64                 `json:"roleId"`
		Emails              []string               `json:"emails"`
		DisableSendingEmail bool                   `json:"disableSendingEmail"`
	}
	if err := c.BodyParser(&req); err != nil || len(req.Emails) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "emails are required"})
	}
	roleID := req.RoleID
	if roleID == nil {
		if f, ok := req.Role["id"].(float64); ok {
			v := int64(f)
			roleID = &v
		}
	}
	ctx := context.Background()
	uid := middleware.CurrentUserID(c)
	now := time.Now()
	for _, email := range req.Emails {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}
		_, _ = h.db.Exec(ctx,
			`INSERT INTO user_invitation (email, role_id, created_at, updated_at, created_by)
			 VALUES ($1,$2,$3,$3,$4)`, email, roleID, now, uid)
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{
		"firstName": "first_name", "lastName": "last_name", "email": "email",
		"phone": "phone", "jobTitle": "job_title", "enabled": "enabled",
		"roleId": "role_id", "imageId": "image_id",
	}
	setParts, args := []string{}, []interface{}{}
	for k, v := range req {
		if col, ok := allowed[k]; ok {
			setParts = append(setParts, col+"=$"+strconv.Itoa(len(args)+1))
			args = append(args, v)
		}
	}
	if len(setParts) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "nothing to update"})
	}
	setParts = append(setParts, "updated_at=$"+strconv.Itoa(len(args)+1))
	args = append(args, time.Now())

	where := []string{"id=$" + strconv.Itoa(len(args)+1)}
	args = append(args, c.Params("id"))
	cWhere := []string{}
	h.companyScope(c, &cWhere, &args)
	where = append(where, cWhere...)

	var u models.User
	err := h.db.QueryRow(context.Background(),
		`UPDATE own_user SET `+strings.Join(setParts, ", ")+` WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone,
		&u.JobTitle, &u.Username, &u.Enabled, &u.OwnsCompany, &u.RoleID,
		&u.CompanyID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	return c.JSON(u)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	where := []string{"id=$1"}
	args := []interface{}{c.Params("id")}
	h.companyScope(c, &where, &args)
	// soft delete: disable user (seperti aslinya yang menonaktifkan)
	ct, err := h.db.Exec(context.Background(),
		`UPDATE own_user SET enabled=false WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

// miniDisabled meniru GET /users/mini/disabled.
func (h *Handler) miniDisabled(c *fiber.Ctx) error {
	where := []string{"enabled=false"}
	args := []interface{}{}
	h.companyScope(c, &where, &args)
	rows, err := h.db.Query(context.Background(),
		`SELECT id, first_name, last_name, email FROM own_user WHERE `+
			strings.Join(where, " AND ")+` ORDER BY first_name ASC LIMIT 500`, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var id int64
		var fn, ln, email string
		if err := rows.Scan(&id, &fn, &ln, &email); err != nil {
			continue
		}
		list = append(list, fiber.Map{"id": id, "firstName": fn, "lastName": ln, "email": email})
	}
	return c.JSON(list)
}

// invitationsLastWeek meniru GET /users/invitations/last-week.
func (h *Handler) invitationsLastWeek(c *fiber.Ctx) error {
	rows, err := h.db.Query(context.Background(),
		`SELECT ui.email, ui.role_id, COALESCE(r.name,'')
		 FROM user_invitation ui LEFT JOIN role r ON r.id=ui.role_id
		 WHERE ui.created_at >= NOW() - INTERVAL '7 days'
		 ORDER BY ui.created_at DESC LIMIT 200`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []fiber.Map{}
	for rows.Next() {
		var email string
		var roleID int64
		var roleName string
		if err := rows.Scan(&email, &roleID, &roleName); err != nil {
			continue
		}
		list = append(list, fiber.Map{"email": email, "roleId": roleID, "roleName": roleName})
	}
	return c.JSON(list)
}

// createUser meniru POST /users (buat user langsung).
func (h *Handler) createUser(c *fiber.Ctx) error {
	var req struct {
		FirstName string                 `json:"firstName"`
		LastName  string                 `json:"lastName"`
		Email     string                 `json:"email"`
		Username  string                 `json:"username"`
		Password  string                 `json:"password"`
		Phone     string                 `json:"phone"`
		JobTitle  string                 `json:"jobTitle"`
		RoleID    *int64                 `json:"roleId"`
		Role      map[string]interface{} `json:"role"`
		Enabled   *bool                  `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil || req.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "email is required"})
	}
	roleID := req.RoleID
	if roleID == nil {
		if f, ok := req.Role["id"].(float64); ok {
			v := int64(f)
			roleID = &v
		}
	}
	username := req.Username
	if username == "" {
		username = req.Email
	}
	pass := req.Password
	if pass == "" {
		pass = "changeme-" + strconv.FormatInt(time.Now().Unix(), 10)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(pass), 12)
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	now := time.Now()
	var u models.User
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO own_user
		 (first_name, last_name, email, username, password, phone, job_title,
		  enabled, role_id, company_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)
		 RETURNING `+columns,
		req.FirstName, req.LastName, req.Email, username, string(hash),
		req.Phone, req.JobTitle, enabled, roleID, companyID, now).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone,
		&u.JobTitle, &u.Username, &u.Enabled, &u.OwnsCompany, &u.RoleID,
		&u.CompanyID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(u)
}

func (h *Handler) setEnabled(c *fiber.Ctx, enabled bool) error {
	where := []string{"id=$2"}
	args := []interface{}{enabled, c.Params("id")}
	h.companyScope(c, &where, &args)
	var u models.User
	err := h.db.QueryRow(context.Background(),
		`UPDATE own_user SET enabled=$1, updated_at=NOW() WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone,
		&u.JobTitle, &u.Username, &u.Enabled, &u.OwnsCompany, &u.RoleID,
		&u.CompanyID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	return c.JSON(u)
}

// disable meniru PATCH /users/{id}/disable.
func (h *Handler) disable(c *fiber.Ctx) error { return h.setEnabled(c, false) }

// enable meniru PATCH /users/{id}/enable.
func (h *Handler) enable(c *fiber.Ctx) error { return h.setEnabled(c, true) }

// changeRole meniru PATCH /users/{id}/role?role={roleId}.
func (h *Handler) changeRole(c *fiber.Ctx) error {
	roleID := c.Query("role")
	if roleID == "" {
		var body struct {
			RoleID *int64                 `json:"roleId"`
			Role   map[string]interface{} `json:"role"`
		}
		_ = c.BodyParser(&body)
		if body.RoleID != nil {
			roleID = strconv.FormatInt(*body.RoleID, 10)
		} else if f, ok := body.Role["id"].(float64); ok {
			roleID = strconv.FormatInt(int64(f), 10)
		}
	}
	if roleID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "role is required"})
	}
	where := []string{"id=$2"}
	args := []interface{}{roleID, c.Params("id")}
	h.companyScope(c, &where, &args)
	var u models.User
	err := h.db.QueryRow(context.Background(),
		`UPDATE own_user SET role_id=$1, updated_at=NOW() WHERE `+strings.Join(where, " AND ")+
			` RETURNING `+columns, args...).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone,
		&u.JobTitle, &u.Username, &u.Enabled, &u.OwnsCompany, &u.RoleID,
		&u.CompanyID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	return c.JSON(u)
}
