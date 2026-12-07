// Package apikey menangani endpoint di bawah /api-keys,
// meniru ApiKeyController pada backend Spring Boot asli.
package apikey

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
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
	g := r.Group("/api-keys", middleware.JWTProtected(h.cfg))
	g.Post("/search", h.search)
	g.Post("/", h.create)
	g.Post("/:id/rotate", h.rotate)
	g.Delete("/:id", h.delete)
}

const columns = `k.id, k.label, k.user_id, k.company_id, k.last_used, k.created_at, k.updated_at, k.expires_at,
	u.id, u.first_name, u.last_name, u.email`
const fromClause = `FROM api_key k LEFT JOIN own_user u ON u.id=k.user_id`

type ApiKeyUser struct {
	ID        *int64  `json:"id,omitempty"`
	FirstName *string `json:"firstName,omitempty"`
	LastName  *string `json:"lastName,omitempty"`
	Email     *string `json:"email,omitempty"`
}

type ApiKey struct {
	ID        int64       `json:"id" db:"id"`
	Label     string      `json:"label" db:"label"`
	Code      string      `json:"code,omitempty" db:"code"`
	UserID    *int64      `json:"userId,omitempty" db:"user_id"`
	User      *ApiKeyUser `json:"user"`
	CompanyID *int64      `json:"companyId" db:"company_id"`
	LastUsed  *time.Time  `json:"lastUsed" db:"last_used"`
	CreatedAt time.Time   `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time   `json:"updatedAt" db:"updated_at"`
	ExpiresAt *time.Time  `json:"expiresAt" db:"expires_at"`
	RevokedAt *time.Time  `json:"revokedAt"`
}

func scanKey(s interface{ Scan(...interface{}) error }) (ApiKey, error) {
	var k ApiKey
	var u ApiKeyUser
	err := s.Scan(&k.ID, &k.Label, &k.UserID, &k.CompanyID, &k.LastUsed,
		&k.CreatedAt, &k.UpdatedAt, &k.ExpiresAt,
		&u.ID, &u.FirstName, &u.LastName, &u.Email)
	if u.ID != nil {
		k.User = &u
	}
	return k, err
}

func randomKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "cmms_" + hex.EncodeToString(b)
}

func (h *Handler) search(c *fiber.Ctx) error {
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	rows, err := h.db.Query(context.Background(),
		`SELECT `+columns+` `+fromClause+` WHERE k.company_id=$1 ORDER BY k.created_at DESC`, companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []ApiKey{}
	for rows.Next() {
		k, err := scanKey(rows)
		if err != nil {
			continue
		}
		list = append(list, k)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, int64(len(list)), 1, 50))
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	k, err := scanKey(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` `+fromClause+` WHERE k.id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "api key not found"})
	}
	return c.JSON(k)
}

func (h *Handler) create(c *fiber.Ctx) error {
	var req struct {
		Label     string  `json:"label"`
		Name      string  `json:"name"`
		ExpiresAt *string `json:"expiresAt"`
	}
	if err := c.BodyParser(&req); err != nil || (req.Label == "" && req.Name == "") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "label is required"})
	}
	if req.Label == "" {
		req.Label = req.Name
	}
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	key := randomKey()
	now := time.Now()

	var id int64
	var created, updated time.Time
	err := h.db.QueryRow(context.Background(),
		`INSERT INTO api_key (label, code, user_id, company_id, created_at, updated_at, expires_at)
		 VALUES ($1,$2,$3,$4,$5,$5,$6) RETURNING id, created_at, updated_at`,
		req.Label, key, uid, companyID, now, req.ExpiresAt).Scan(&id, &created, &updated)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "create failed: " + err.Error()})
	}
	// key asli hanya ditampilkan sekali saat pembuatan (frontend baca result.code)
	return c.Status(fiber.StatusCreated).JSON(ApiKey{
		ID: id, Label: req.Label, Code: key, UserID: &uid,
		CompanyID: companyID, CreatedAt: created, UpdatedAt: updated,
		ExpiresAt: parseTimePtr(req.ExpiresAt),
	})
}

// rotate meniru POST /api-keys/{id}/rotate: generate ulang secret.
func (h *Handler) rotate(c *fiber.Ctx) error {
	key := randomKey()
	var k ApiKey
	var u ApiKeyUser
	err := h.db.QueryRow(context.Background(),
		`UPDATE api_key SET code=$1, updated_at=$2
		 WHERE id=$3 RETURNING id, label, user_id, company_id, last_used, created_at, updated_at, expires_at`,
		key, time.Now(), c.Params("id")).Scan(
		&k.ID, &k.Label, &k.UserID, &k.CompanyID, &k.LastUsed,
		&k.CreatedAt, &k.UpdatedAt, &k.ExpiresAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "api key not found"})
	}
	if k.UserID != nil {
		_ = h.db.QueryRow(context.Background(),
			`SELECT id, first_name, last_name, email FROM own_user WHERE id=$1`, *k.UserID).
			Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email)
		if u.ID != nil {
			k.User = &u
		}
	}
	k.Code = key
	return c.JSON(k)
}

func parseTimePtr(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, *s); err == nil {
			return &t
		}
	}
	return nil
}

func (h *Handler) delete(c *fiber.Ctx) error {
	ct, err := h.db.Exec(context.Background(),
		`DELETE FROM api_key WHERE id=$1`, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "delete failed"})
	}
	if ct.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "api key not found"})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}
