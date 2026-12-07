// Package filemeta menangani endpoint di bawah /files,
// meniru FileController pada backend Spring Boot asli.
//
// Catatan: backend asli menyimpan file di MinIO/S3. Versi Go ini menyimpan
// file di disk lokal (FILE_STORAGE_PATH) dengan API metadata yang sama,
// sehingga frontend tidak perlu diubah.
package filemeta

import (
	"context"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cmms-go/internal/config"
	"cmms-go/internal/middleware"
	"cmms-go/internal/models"
	pagefmt "cmms-go/internal/page"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db      *pgxpool.Pool
	cfg     *config.Config
	storage string
}

func New(db *pgxpool.Pool, cfg *config.Config) *Handler {
	storage := os.Getenv("FILE_STORAGE_PATH")
	if storage == "" {
		storage = "./storage"
	}
	os.MkdirAll(storage, 0755)
	return &Handler{db: db, cfg: cfg, storage: storage}
}

func (h *Handler) Routes(r fiber.Router) {
	r.Post("/files/upload/request-portal/:uuid", h.uploadPortal)
	r.Get("/files/:id/download", h.download)
	// Logo kustom untuk branding (dipakai frontend saat lisensi BRANDING aktif).
	// Disajikan publik karena logo ikut ditampilkan di halaman publik.
	r.Get("/images/custom-logo.png", h.customLogo)
	r.Get("/images/custom-logo-white.png", h.customLogoWhite)
	g := r.Group("/files", middleware.JWTProtected(h.cfg))
	g.Post("/upload", h.upload)
	g.Post("/search", h.search)
	g.Get("/:id", h.getByID)
	g.Patch("/:id", h.patch)
	g.Delete("/:id", h.delete)
}

// customLogo menyajikan file logo kustom dari storage. Bila file belum ada,
// dikembalikan 404 (frontend memakai logo bawaan sebagai fallback).
func (h *Handler) customLogo(c *fiber.Ctx) error {
	return h.serveLogo(c, "custom-logo.png")
}

func (h *Handler) customLogoWhite(c *fiber.Ctx) error {
	return h.serveLogo(c, "custom-logo-white.png")
}

func (h *Handler) serveLogo(c *fiber.Ctx, name string) error {
	p := filepath.Join(h.storage, name)
	if _, err := os.Stat(p); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "logo kustom belum diunggah",
		})
	}
	c.Set(fiber.HeaderContentType, "image/png")
	return c.SendFile(p)
}

const columns = `id, name, url, type, hidden, created_at, updated_at`

func fileTypeToStr(v *int) string {
	if v != nil && *v == 0 {
		return "IMAGE"
	}
	return "OTHER"
}

func fileTypeToInt(s string) int {
	if s == "IMAGE" {
		return 0
	}
	return 1
}

func scanFile(s interface{ Scan(...interface{}) error }) (models.FileRecord, error) {
	var f models.FileRecord
	var ftype *int
	var name, url *string
	err := s.Scan(&f.ID, &name, &url, &ftype, &f.Hidden,
		&f.CreatedAt, &f.UpdatedAt)
	if name != nil {
		f.Name = *name
	}
	if url != nil {
		f.Path = *url
	}
	f.Type = fileTypeToStr(ftype)
	return f, err
}

func scanFileWithLinked(s interface{ Scan(...interface{}) error }) (models.FileRecord, error) {
	var f models.FileRecord
	var ftype *int
	var name, url, linked *string
	err := s.Scan(&f.ID, &name, &url, &ftype, &f.Hidden,
		&f.CreatedAt, &f.UpdatedAt, &linked)
	if name != nil {
		f.Name = *name
	}
	if url != nil {
		f.Path = *url
	}
	if linked != nil {
		f.LinkedEntity = *linked
	}
	f.Type = fileTypeToStr(ftype)
	return f, err
}

type SearchRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Query    string `json:"query"`
}

func (h *Handler) search(c *fiber.Ctx) error {
	var req SearchRequest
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

	where := ""
	args := []interface{}{}
	if req.Query != "" {
		where = " WHERE f.name ILIKE $1"
		args = append(args, "%"+req.Query+"%")
	}
	linkedSubquery := `COALESCE(
		(SELECT 'Work Order: ' || COALESCE(wo.title, '#' || wo.id) FROM work_order_files wof JOIN work_order wo ON wo.id = wof.work_order_id WHERE wof.files_id = f.id LIMIT 1),
		(SELECT 'Work Order: ' || COALESCE(wo.title, '#' || wo.id) FROM work_order wo WHERE wo.image_id = f.id LIMIT 1),
		(SELECT 'Asset: ' || a.name FROM asset a WHERE a.image_id = f.id LIMIT 1),
		(SELECT 'PM: ' || pm.name FROM preventive_maintenance_files pmf JOIN preventive_maintenance pm ON pm.id = pmf.preventive_maintenance_id WHERE pmf.files_id = f.id LIMIT 1),
		(SELECT 'Request: ' || r.title FROM request_files rf JOIN request r ON r.id = rf.request_id WHERE rf.files_id = f.id LIMIT 1),
		(SELECT 'Request: ' || r.title FROM request r WHERE r.image_id = f.id LIMIT 1),
		(SELECT 'Part: ' || p.name FROM part p WHERE p.image_id = f.id LIMIT 1),
		(SELECT 'Location: ' || l.name FROM location l WHERE l.image_id = f.id LIMIT 1),
		''
	)`
	query := `SELECT f.id, f.name, f.url, f.type, f.hidden, f.created_at, f.updated_at, ` + linkedSubquery + ` FROM file f` + where +
		` ORDER BY f.created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)
	// Total untuk paginasi (filter sama, tanpa LIMIT/OFFSET).
	var total int64
	countWhere := ""
	if req.Query != "" {
		countWhere = " WHERE name ILIKE $1"
	}
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM file`+countWhere, args...).Scan(&total)
	args = append(args, req.PageSize, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "query failed"})
	}
	defer rows.Close()
	list := []models.FileRecord{}
	for rows.Next() {
		f, err := scanFileWithLinked(rows)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "scan failed"})
		}
		list = append(list, f)
	}
	items := make([]interface{}, len(list))
	for i, v := range list {
		items[i] = v
	}
	return c.JSON(pagefmt.Response(items, total, req.Page, req.PageSize))
}

// upload meniru POST /files/upload (multipart form, field "files" (bisa banyak)
// atau "file" (tunggal, kompatibel lama)). Mengembalikan ARRAY agar cocok
// dengan frontend (filesResponse.map).
func (h *Handler) upload(c *fiber.Ctx) error {
	var fhs []*multipart.FileHeader
	if fh, err := c.FormFile("file"); err == nil {
		fhs = append(fhs, fh)
	}
	if form, err := c.MultipartForm(); err == nil && form != nil {
		fhs = append(fhs, form.File["files"]...)
		fhs = append(fhs, form.File["file"]...)
	}
	// hilangkan duplikat (field "file" dibaca dua kali di atas)
	seen := map[*multipart.FileHeader]bool{}
	uniq := fhs[:0]
	for _, fh := range fhs {
		if !seen[fh] {
			seen[fh] = true
			uniq = append(uniq, fh)
		}
	}
	fhs = uniq
	if len(fhs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "file is required"})
	}
	now := time.Now()
	uid := middleware.CurrentUserID(c)
	companyID := middleware.UserCompanyID(context.Background(), h.db, uid)
	out := []models.FileRecord{}
	for _, fh := range fhs {
		filename := strconv.FormatInt(now.UnixNano(), 10) + "_" + filepath.Base(fh.Filename)
		dst := filepath.Join(h.storage, filename)
		if err := c.SaveFile(fh, dst); err != nil {
			continue
		}
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		fileType := "OTHER"
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" || ext == ".svg" {
			fileType = "IMAGE"
		}
		var f models.FileRecord
		var ftype *int
		var fname, furl *string
		err := h.db.QueryRow(context.Background(),
			`INSERT INTO file (name, url, type, hidden, company_id, created_at, updated_at)
			 VALUES ($1,$2,$3,false,$4,$5,$5) RETURNING `+columns,
			fh.Filename, dst, fileTypeToInt(fileType), companyID, now).Scan(
			&f.ID, &fname, &furl, &ftype, &f.Hidden,
			&f.CreatedAt, &f.UpdatedAt)
		if err != nil {
			os.Remove(dst)
			continue
		}
		if fname != nil {
			f.Name = *fname
		}
		if furl != nil {
			f.Path = *furl
		}
		f.Type = fileTypeToStr(ftype)
		out = append(out, f)
	}
	if len(out) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "save failed"})
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *Handler) getByID(c *fiber.Ctx) error {
	f, err := scanFile(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM file WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "file not found"})
	}
	return c.JSON(f)
}

func (h *Handler) download(c *fiber.Ctx) error {
	f, err := scanFile(h.db.QueryRow(context.Background(),
		`SELECT `+columns+` FROM file WHERE id=$1`, c.Params("id")))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "file not found"})
	}
	ext := strings.ToLower(filepath.Ext(f.Name))
	isImg := ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" || ext == ".svg"
	if isImg && c.Query("download") != "1" {
		return c.SendFile(f.Path)
	}
	return c.Download(f.Path, f.Name)
}

func (h *Handler) patch(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request"})
	}
	allowed := map[string]string{"name": "name", "hidden": "hidden"}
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
	args = append(args, time.Now(), c.Params("id"))

	var f models.FileRecord
	var ftype *int
	var fname, furl *string
	err := h.db.QueryRow(context.Background(),
		`UPDATE file SET `+strings.Join(setParts, ", ")+
			` WHERE id=$`+strconv.Itoa(len(args))+` RETURNING `+columns,
		args...).Scan(
		&f.ID, &fname, &furl, &ftype, &f.Hidden,
		&f.CreatedAt, &f.UpdatedAt)
	if fname != nil {
		f.Name = *fname
	}
	if furl != nil {
		f.Path = *furl
	}
	f.Type = fileTypeToStr(ftype)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "file not found"})
	}
	return c.JSON(f)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	var path string
	err := h.db.QueryRow(context.Background(),
		`DELETE FROM file WHERE id=$1 RETURNING url`, c.Params("id")).Scan(&path)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "file not found"})
	}
	os.Remove(path)
	return c.JSON(fiber.Map{"success": true, "message": "Deleted successfully"})
}

// uploadPortal meniru POST /files/upload/request-portal/{uuid} (publik).
func (h *Handler) uploadPortal(c *fiber.Ctx) error {
	var companyID int64
	if err := h.db.QueryRow(context.Background(),
		`SELECT company_id FROM request_portal WHERE uuid=$1`, c.Params("uuid")).Scan(&companyID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "portal not found"})
	}
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "files are required"})
	}
	files := form.File["files"]
	if len(files) == 0 {
		files = form.File["file"]
	}
	if len(files) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "files are required"})
	}
	fileType := c.FormValue("type", "OTHER")
	now := time.Now()
	out := []models.FileRecord{}
	for _, fh := range files {
		filename := strconv.FormatInt(now.UnixNano(), 10) + "_" + filepath.Base(fh.Filename)
		dst := filepath.Join(h.storage, filename)
		if err := c.SaveFile(fh, dst); err != nil {
			continue
		}
		var f models.FileRecord
		var ftype *int
		var fname, furl *string
		err := h.db.QueryRow(context.Background(),
			`INSERT INTO file (name, url, type, hidden, company_id, created_at, updated_at)
			 VALUES ($1,$2,$3,false,$4,$5,$5) RETURNING `+columns,
			fh.Filename, dst, fileTypeToInt(fileType), companyID, now).Scan(
			&f.ID, &fname, &furl, &ftype, &f.Hidden,
			&f.CreatedAt, &f.UpdatedAt)
		if fname != nil {
			f.Name = *fname
		}
		if furl != nil {
			f.Path = *furl
		}
		f.Type = fileTypeToStr(ftype)
		if err != nil {
			os.Remove(dst)
			continue
		}
		out = append(out, f)
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}
