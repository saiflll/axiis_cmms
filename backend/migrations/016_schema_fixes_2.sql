-- 016_schema_fixes_2.sql — Perbaikan lanjutan hasil audit flow 2026-10-12.
-- Idempotent: aman dijalankan ulang.

-- 1. part_transaction: tabel bawaan schema lama tidak punya kolom yang dipakai backend.
--    (Migrasi 001 gagal karena CREATE TABLE IF NOT EXISTS no-op di tabel existing.)
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS id BIGINT GENERATED ALWAYS AS IDENTITY;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS part_id BIGINT;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS user_id BIGINT;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS type VARCHAR(12);
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS quantity NUMERIC;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS notes TEXT;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS photo_url VARCHAR(500);
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS company_id BIGINT;
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS created_at TIMESTAMP NOT NULL DEFAULT NOW();
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'part_transaction_pkey') THEN
    ALTER TABLE part_transaction ADD PRIMARY KEY (id);
  END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_part_tx_part ON part_transaction(part_id);
CREATE INDEX IF NOT EXISTS idx_part_tx_company ON part_transaction(company_id);

-- 2. preventive_maintenance: kolom NOT NULL tanpa default yang tidak diisi backend.
ALTER TABLE preventive_maintenance ALTER COLUMN estimated_duration SET DEFAULT 0;
ALTER TABLE preventive_maintenance ALTER COLUMN required_signature SET DEFAULT false;
ALTER TABLE preventive_maintenance ALTER COLUMN title DROP NOT NULL;

-- 3. vendor: kolom NOT NULL tanpa default yang tidak diisi backend.
ALTER TABLE vendor ALTER COLUMN company_name DROP NOT NULL;
ALTER TABLE vendor ALTER COLUMN rate SET DEFAULT 0;
