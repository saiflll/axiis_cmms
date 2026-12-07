// Package middleware berisi JWT auth, meniru perilaku Spring Security
// pada backend asli (token di header Authorization: Bearer ...).
package middleware

import (
	"context"
	"strings"

	"cmms-go/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Claims adalah isi JWT: sub = user id.
type Claims struct {
	UserID int64 `json:"sub"`
	jwt.RegisteredClaims
}

// JWTProtected memvalidasi Bearer token dan menyimpan user id di context.
func JWTProtected(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "missing token"})
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid token format"})
		}

		token, err := jwt.ParseWithClaims(parts[1], &Claims{}, func(t *jwt.Token) (interface{}, error) {
			// Security: tolak algorithm confusion attack (hanya terima HS256)
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid signing method")
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid or expired token"})
		}
		claims, ok := token.Claims.(*Claims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid token claims"})
		}
		c.Locals("userID", claims.UserID)
		return c.Next()
	}
}

// CurrentUserID mengambil user id yang disimpan JWTProtected.
func CurrentUserID(c *fiber.Ctx) int64 {
	if v, ok := c.Locals("userID").(int64); ok {
		return v
	}
	return 0
}

// UserCompanyID mengambil company_id milik user saat ini, untuk scoping
// multi-company seperti CompanyAudit pada backend asli. Mengembalikan nil
// bila user tidak terikat ke company mana pun (mis. superadmin) — dalam
// hal itu tidak ada filter company yang diterapkan.
func UserCompanyID(ctx context.Context, db *pgxpool.Pool, userID int64) *int64 {
	var companyID *int64
	err := db.QueryRow(ctx, `SELECT company_id FROM own_user WHERE id=$1`, userID).Scan(&companyID)
	if err != nil {
		return nil
	}
	return companyID
}
