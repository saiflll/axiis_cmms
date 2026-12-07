# AXIIS Backend (Go)

Rewrite backend [AXIIS (Asset Excellence & Inspection Integrated System)](https://github.com/Grashjs/cmms) (Java Spring Boot)
ke Go + Fiber. Frontend (React) dan mobile (React Native) **tidak diubah** —
backend Go meniru persis route dan format JSON API aslinya, sehingga
frontend yang sudah ada langsung jalan (nginx meneruskan `/api/` ke backend).

## Struktur

```
cmd/server          entry point (listen :8080)
internal/config     konfigurasi via environment variables
internal/database   koneksi PostgreSQL (pgx)
internal/middleware  JWT auth (Bearer token)
internal/models     model database (mengikuti skema asli)
internal/auth       POST /auth/signin, /refresh, /logout, GET /auth/me
internal/workorder  /work-orders (search, CRUD, change-status, urgent)
internal/asset      /assets (search, nfc/barcode lookup, by location/part, children, mini, CRUD)
internal/location   /locations (search, children, mini, CRUD)
```

## Menjalankan

```bash
cp .env.example .env   # sesuaikan DB_HOST dkk.
go run ./cmd/server
```

Butuh PostgreSQL dengan skema database AXIIS (Asset Excellence & Inspection Integrated System) yang sudah ada
(hasil migrasi backend Java asli).

## Status modul

**Rewrite selesai — seluruh 65 controller + analytics + zapier terport ke Go.**
Total **1023 route** terdaftar, `go vet` bersih, test registrasi route lolos.

Modul inti: auth, work-orders (+history, +meter-trigger, +config), assets
(+downtime), locations (+floor-plan), parts (+quantity, +category), purchase-orders,
requests (+portal), checklists, meters (+reading), comments, files, notifications,
preventive-maintenance (+schedule), teams, vendors, customers, users, roles,
companies, labor, tasks, additional-costs, relations, categories generik
(asset/part/WO/PO/meter/time/cost), settings, webhooks, api-keys, currencies,
import/export CSV, analytics, workload, billing, misc.

### Cara test
```bash
go vet ./...
go test ./cmd/server/ -v   # verifikasi semua route terdaftar
```

## Catatan lisensi

Kode asli AXIIS (Asset Excellence & Inspection Integrated System) berlisensi AGPL-3.0. Rewrite yang diturunkan dari
kode tersebut tunduk pada kewajiban AGPL yang sama.
