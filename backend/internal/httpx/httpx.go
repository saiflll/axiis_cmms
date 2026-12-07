// Package httpx berisi helper HTTP yang dipakai lintas modul.
package httpx

import "github.com/gofiber/fiber/v2"

// SearchRequest adalah body umum POST /search.
type SearchRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Query    string `json:"query"`
}

// Normalize mengisi default pagination.
// PageSize di-clamp (bukan di-reset) supaya permintaan besar tetap honoured.
func (r *SearchRequest) Normalize() (limit, offset int) {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 {
		r.PageSize = 20
	} else if r.PageSize > 500 {
		r.PageSize = 500
	}
	return r.PageSize, (r.Page - 1) * r.PageSize
}

// PageResult membungkus hasil pencarian.
func PageResult(c *fiber.Ctx, data interface{}, page, pageSize int) error {
	return c.JSON(fiber.Map{"data": data, "page": page, "pageSize": pageSize})
}

// Err mengirim respons error JSON.
func Err(c *fiber.Ctx, code int, msg string) error {
	return c.Status(code).JSON(fiber.Map{"message": msg})
}
