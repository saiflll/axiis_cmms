// Package pillarsapi menyediakan endpoint metadata 6 Pilar CMMS agar
// frontend (form, filter, kalender, tooltip) memakai definisi yang sama
// dengan backend.
package pillarsapi

import (
	"cmms-go/internal/pillars"

	"github.com/gofiber/fiber/v2"
)

// Routes mendaftarkan endpoint pilar.
func Routes(r fiber.Router) {
	r.Get("/pillars", list)
}

// list mengembalikan definisi lengkap 6 Pilar (warna, tata kelola, contoh).
func list(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"pillars": pillars.All,
		"codes":   pillars.Codes(),
	})
}
