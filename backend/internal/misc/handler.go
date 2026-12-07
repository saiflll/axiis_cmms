// Package misc menangani endpoint kecil/misc yang tersisa.
//
// Endpoint lama (/field-configurations, /zapier, /license) sudah dihapus
// karena menulis ke kolom/tabel yang tidak ada di skema AXIIS.
package misc

import (
	"cmms-go/internal/config"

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

// Routes mendaftarkan endpoint misc yang masih aktif.
// Saat ini tidak ada route yang tersisa; fungsi dipertahankan agar
// pemanggilan dari main.go tetap valid.
func (h *Handler) Routes(r fiber.Router) {}
