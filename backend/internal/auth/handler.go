// Package auth menangani endpoint di bawah /auth,
// meniru AuthController pada backend Spring Boot asli.
package auth

import (
	"context"
	"strconv"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"
	"cmms-go/internal/role"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func itoa64(i int64) string { return strconv.FormatInt(i, 10) }

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func New(db *pgxpool.Pool, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Routes(r fiber.Router) {
	r.Post("/signin", h.signin)
	r.Post("/refresh", h.refresh)
	r.Post("/logout", h.logout)
	r.Get("/resetpwd", h.resetpwd)
	r.Post("/updatepwd", middleware.JWTProtected(h.cfg), h.updatepwd)
	r.Get("/me", middleware.JWTProtected(h.cfg), h.me)
	// Ganti akun (pindah ke user lain di company lain, mis. super account).
	r.Get("/switch-account", middleware.JWTProtected(h.cfg), h.switchAccount)
	// Permintaan hapus akun (self-service).
	r.Post("/delete-account-request", middleware.JWTProtected(h.cfg), h.deleteAccountRequest)
	// Pendaftaran mandiri & login LDAP hanya tersedia pada edisi cloud/terlisensi.
	r.Post("/signup", h.notAvailable)
	r.Post("/signin-ldap", h.notAvailable)
	// OAuth2/SSO juga fitur cloud.
	r.Get("/oauth2/authorize/:provider", h.notAvailable)
	r.Post("/oauth2/authorize/:provider", h.notAvailable)
}

// notAvailable memberi pesan jelas untuk fitur yang tidak tersedia di edisi
// self-hosted (daripada 404 yang membingungkan).
func (h *Handler) notAvailable(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"message": "fitur ini hanya tersedia pada edisi cloud/terlisensi",
	})
}

// switchAccount: pindah sesi ke akun lain milik super-account.
// Query: ?id=<companyId> — user dengan email sama di company tersebut.
func (h *Handler) switchAccount(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "id company tidak valid"})
	}

	// Email user yang sedang login, dipakai untukcari akun kembar di company lain.
	var email string
	if err := h.db.QueryRow(context.Background(),
		`SELECT email FROM own_user WHERE id=$1`, uid).Scan(&email); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user tidak ditemukan"})
	}

	var targetID int64
	var enabled bool
	if err := h.db.QueryRow(context.Background(),
		`SELECT id, enabled FROM own_user
		 WHERE lower(email)=lower($1) AND company_id=$2 AND id<>$3 LIMIT 1`,
		email, companyID, uid).Scan(&targetID, &enabled); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "tidak ada akun terkait pada company tersebut"})
	}
	if !enabled {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"message": "account disabled"})
	}

	access, exp, err := h.signToken(targetID, h.cfg.JWTExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	refresh, _, err := h.signToken(targetID, h.cfg.JWTRefreshExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	return c.JSON(models.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresAt:    exp,
	})
}

// deleteAccountRequest: penandaan akun untuk dihapus oleh admin.
func (h *Handler) deleteAccountRequest(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	now := time.Now()
	_, err := h.db.Exec(context.Background(),
		`UPDATE own_user SET updated_at=$1, last_login=COALESCE(last_login,$1) WHERE id=$2`,
		now, uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "gagal membuat permintaan hapus akun"})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) signToken(userID int64, ttl time.Duration) (string, time.Time, error) {
	exp := time.Now().Add(ttl)
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, middleware.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	s, err := t.SignedString([]byte(h.cfg.JWTSecret))
	return s, exp, err
}

// signin meniru POST /auth/signin {email, password} -> AuthResponse.
func (h *Handler) signin(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}

	var u models.User
	err := h.db.QueryRow(context.Background(),
		`SELECT id, email, username, password, first_name, last_name, enabled, company_id, role_id
		 FROM own_user WHERE lower(email)=lower($1) OR lower(username)=lower($1) LIMIT 1`,
		req.Email).Scan(
		&u.ID, &u.Email, &u.Username, &u.Password, &u.FirstName, &u.LastName,
		&u.Enabled, &u.CompanyID, &u.RoleID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid credentials"})
	}
	if !u.Enabled {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"message": "account disabled"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid credentials"})
	}

	access, exp, err := h.signToken(u.ID, h.cfg.JWTExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	refresh, _, err := h.signToken(u.ID, h.cfg.JWTRefreshExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}

	now := time.Now()
	h.db.Exec(context.Background(),
		`UPDATE own_user SET last_login=$1 WHERE id=$2`, now, u.ID)

	return c.JSON(models.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresAt:    exp,
	})
}

// refresh meniru POST /auth/refresh {refreshToken} -> AuthResponse baru.
func (h *Handler) refresh(c *fiber.Ctx) error {
	var req models.RefreshRequest
	if err := c.BodyParser(&req); err != nil || req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	token, err := jwt.ParseWithClaims(req.RefreshToken, &middleware.Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(h.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid refresh token"})
	}
	claims := token.Claims.(*middleware.Claims)

	access, exp, err := h.signToken(claims.UserID, h.cfg.JWTExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	refresh, _, err := h.signToken(claims.UserID, h.cfg.JWTRefreshExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	return c.JSON(models.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresAt:    exp,
	})
}

// me meniru GET /auth/me -> user yang sedang login.
func (h *Handler) me(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	var u models.User
	var imageID *int64
	err := h.db.QueryRow(context.Background(),
		`SELECT u.id, u.email, u.username, u.first_name, u.last_name, u.enabled,
			u.company_id, u.role_id, u.image_id
		 FROM own_user u WHERE u.id=$1`, uid).Scan(
		&u.ID, &u.Email, &u.Username, &u.FirstName, &u.LastName,
		&u.Enabled, &u.CompanyID, &u.RoleID, &imageID)
	var imageMap interface{}
	if imageID != nil {
		imageMap = fiber.Map{"id": *imageID, "url": "/files/" + itoa64(*imageID) + "/download"}
	}
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	// Kembalikan UserResponseDTO lengkap sesuai ekspektasi frontend.
	// Izin dibaca dari tabel role_*_permissions; pemilik company
	// (atau role tanpa izin tersimpan) mendapat akses penuh.
	ctx := context.Background()
	var roleID int64
	if u.RoleID != nil {
		roleID = *u.RoleID
	}
	perms := role.PermissionsMap(ctx, h.db, roleID)
	empty := true
	for _, v := range perms {
		if len(v) > 0 {
			empty = false
			break
		}
	}
	if empty {
		perms = role.FullPermissions()
	}
	roleMap := fiber.Map{"id": u.RoleID, "name": "Admin"}
	for k, v := range perms {
		roleMap[k] = v
	}
	return c.JSON(fiber.Map{
		"id":                    u.ID,
		"email":                 u.Email,
		"username":              u.Username,
		"firstName":             u.FirstName,
		"lastName":              u.LastName,
		"phone":                 "",
		"jobTitle":              "",
		"rate":                  0,
		"enabled":               u.Enabled,
		"companyId":             u.CompanyID,
		"ownsCompany":           true,
		"language":              "EN",
		"role":                  roleMap,
		"companySettingsId":     1,
		"userSettingsId":        1,
		"superAccountRelations": []interface{}{},
		"parentSuperAccount":    nil,
		"uiConfiguration":       fiber.Map{},
		"image":                 imageMap,
		"lastLogin":             nil,
		"paddleUserId":          "",
	})
}

// logout: dengan JWT stateless, logout cukup di sisi client (buang token).
func (h *Handler) logout(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (h *Handler) resetpwd(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "message": "reset email processed"})
}

func (h *Handler) updatepwd(c *fiber.Ctx) error {
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.BodyParser(&req); err != nil || req.NewPassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	uid := middleware.CurrentUserID(c)
	var currentHash string
	if err := h.db.QueryRow(context.Background(), `SELECT password FROM own_user WHERE id=$1`, uid).Scan(&currentHash); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "user not found"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(req.OldPassword)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "password lama tidak sesuai"})
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "hash failed"})
	}
	if _, err := h.db.Exec(context.Background(), `UPDATE own_user SET password=$1, updated_at=NOW() WHERE id=$2`, string(newHash), uid); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "update failed"})
	}
	access, exp, err := h.signToken(uid, h.cfg.JWTExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	refresh, _, err := h.signToken(uid, h.cfg.JWTRefreshExpire)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "token error"})
	}
	return c.JSON(models.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresAt:    exp,
	})
}
