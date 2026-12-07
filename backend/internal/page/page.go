// Package page menyediakan helper untuk format respons paginasi Spring Data,
// sesuai yang diharapkan frontend React (interface Page<T>).
package page

import "github.com/gofiber/fiber/v2"

// Response membangun respons Page Spring dari daftar content.
func Response(content interface{}, totalElements int64, page, pageSize int) fiber.Map {
	if content == nil {
		content = []interface{}{}
	}
	totalPages := 0
	if pageSize > 0 {
		totalPages = int((totalElements + int64(pageSize) - 1) / int64(pageSize))
	}
	number := page - 1
	if number < 0 {
		number = 0
	}
	count := 0
	switch c := content.(type) {
	case []interface{}:
		count = len(c)
	default:
		// untuk slice lain, biarkan numberOfElements dihitung frontend
		count = 0
	}
	return fiber.Map{
		"content":          content,
		"totalElements":    totalElements,
		"totalPages":       totalPages,
		"last":             number >= totalPages-1,
		"size":             pageSize,
		"number":           number,
		"numberOfElements": count,
		"first":            number == 0,
		"empty":            count == 0,
		"sort": fiber.Map{
			"empty":    true,
			"sorted":   false,
			"unsorted": true,
		},
	}
}
