# AXIIS — Asset Excellence & Inspection Integrated System

Backend Go (rewrite dari Atlas CMMS Java/Spring) + frontend React. Tanpa sistem lisensi/subscription — semua fitur terbuka.

## Isi paket

- `backend/` — source Go (Fiber + pgx + JWT + BCrypt)
- `frontend/` — source React (tanpa `node_modules`, install sendiri)
- `schema.sql` — 130 tabel PostgreSQL (di-generate dari Liquibase XML Atlas CMMS)
- `seed.sql` — data awal (company + role)

## Kebutuhan

- Go 1.24+
- Bun 1.x (atau Node.js 18+ & npm)
- PostgreSQL 14+

## Cara jalan (Windows / PowerShell)

### 1. Database

```powershell
$env:PGPASSWORD = "postgres"   # password superuser PostgreSQL
createdb -U postgres -h localhost axiis

psql -U postgres -h localhost -d axiis -f schema.sql
psql -U postgres -h localhost -d axiis -f seed.sql

# Sequence untuk kolom id (schema tidak membawa default)
psql -U postgres -h localhost -d axiis -c @'
DO $$
DECLARE t RECORD;
BEGIN
  FOR t IN SELECT tablename FROM pg_tables WHERE schemaname='public' LOOP
    BEGIN
      EXECUTE format('CREATE SEQUENCE IF NOT EXISTS %I_id_seq', t.tablename);
      EXECUTE format('ALTER TABLE %I ALTER COLUMN id SET DEFAULT nextval(%L)', t.tablename, t.tablename || '_id_seq');
    EXCEPTION WHEN OTHERS THEN NULL;
    END;
  END LOOP;
END $$;
'@
```

Langkah berikutnya (`015_schema_fixes.sql`) menyinkronkan sequence dengan baris
yang sudah ada, jadi jangan insert data manual sebelum migrasi dijalankan.

### 2. Migrasi (wajib)

`schema.sql` berasal dari Liquibase lama; backend Go butuh kolom/tabel tambahan
dari `backend/migrations/`. Jalankan berurutan:

```powershell
Get-ChildItem backend/migrations/*.sql | Sort-Object Name | ForEach-Object {
  psql -U postgres -h localhost -d axiis -v ON_ERROR_STOP=1 -f $_.FullName
}
```

`001_axiis_public_request.sql` boleh gagal pada `idx_part_tx_part` di database
baru — kolomnya dibuat oleh `016_schema_fixes_2.sql`, jadi aman dilanjutkan.

Setelah semua migrasi selesai, jalankan seed inventaris:

```powershell
psql -U postgres -h localhost -d axiis -v ON_ERROR_STOP=1 -f seed_inventory.sql
```

### 3. Buat user admin

```powershell
cd backend
$hash = go run ./cmd/hashpass "admin123"
psql -U postgres -h localhost -d axiis -c @"
INSERT INTO own_user (created_at, updated_at, email, enabled, first_name, last_name,
  owns_company, password, phone, rate, username, company_id, role_id)
VALUES (NOW(), NOW(), 'admin@axiis.id', true, 'Admin', 'AXIIS',
  true, '$hash', '', 0, 'admin', 1, 1);
"@
```

Login: **admin@axiis.id** / **admin123** (ganti password setelah login).

`seed_inventory.sql` menyiapkan 100 mesin, 100 tool, 20 jenis sparepart yang
ditautkan ke setiap mesin, dan 10 jenis sparepart tambahan untuk setiap tool.
Seed ini aman dijalankan ulang. Pada database Docker yang sudah berjalan,
jalankan dari PowerShell di folder proyek:

```powershell
Get-Content -Raw .\seed_inventory.sql | docker exec -i axiis_db psql -U postgres -d axiis
```

### 4. Jalankan backend

```powershell
cd backend
copy .env.example .env   # sesuaikan DB_HOST/DB_USER/DB_PASSWORD/DB_NAME bila perlu
go run .
# backend listen di http://localhost:8080 (cek: /health -> {"status":"UP"})
```

`backend/main.go` hanya meneruskan ke `go run ./cmd/server`, jadi `go run .`
dan `go run ./cmd/server` sama-sama bisa.

### 5. Jalankan frontend

```powershell
cd frontend
bun install            # sekali saja
bun run dev
# buka http://localhost:3000
```

`frontend/.env` sudah berisi `API_URL=http://localhost:8080`, dan backend
mengizinkan CORS dari `http://localhost:3000`.

## Catatan

- Enum Java (status work order, priority, dsb) disimpan sebagai INTEGER di DB; backend mengonversi otomatis ke string untuk API.
- Tabel user bernama `own_user` (bawaan schema Atlas).
- Lisensi: AGPL-3.0 (mengikuti lisensi Atlas CMMS asli).
