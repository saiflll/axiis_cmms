-- 015_schema_fixes.sql — Perbaikan hasil test run 2026-10-12.
-- Schema yang di-generate dari Liquibase kehilangan beberapa default;
-- tanpa ini, CREATE asset/location/work-order/dll gagal (500).
-- Idempotent: aman dijalankan ulang.

-- 1. Sequence untuk semua PK bigint 'id' yang tidak punya default
DO $$
DECLARE r RECORD;
BEGIN
  FOR r IN
    SELECT c.table_name
    FROM information_schema.columns c
    JOIN information_schema.table_constraints tc
      ON tc.table_name = c.table_name
     AND tc.table_schema = c.table_schema
     AND tc.constraint_type = 'PRIMARY KEY'
    WHERE c.table_schema = 'public'
      AND c.column_name = 'id'
      AND c.data_type = 'bigint'
      AND c.column_default IS NULL
      AND c.is_identity = 'NO'
  LOOP
    EXECUTE format('CREATE SEQUENCE IF NOT EXISTS %I', r.table_name || '_id_seq');
    EXECUTE format(
      'SELECT setval(%L, COALESCE((SELECT max(id) FROM %I), 0) + 1, false)',
      r.table_name || '_id_seq', r.table_name);
    EXECUTE format(
      'ALTER TABLE %I ALTER COLUMN id SET DEFAULT nextval(%L)',
      r.table_name, r.table_name || '_id_seq');
  END LOOP;
END $$;

-- 2. Default has_children (record baru belum punya anak)
ALTER TABLE asset ALTER COLUMN has_children SET DEFAULT false;
ALTER TABLE location ALTER COLUMN has_children SET DEFAULT false;

-- 3. Auto-generate custom_id (AST-/LOC-/PM-/REQ-) agar scan backend tidak gagal
-- public_request dari schema.sql belum punya kolom custom_id (tabel lain sudah).
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS custom_id VARCHAR(64);

CREATE OR REPLACE FUNCTION gen_custom_id() RETURNS trigger AS $$
BEGIN
  IF NEW.custom_id IS NULL THEN
    NEW.custom_id := upper(TG_ARGV[0]) || '-' || NEW.id::text;
  END IF;
  RETURN NEW;
END; $$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_custom_id ON asset;
CREATE TRIGGER trg_custom_id BEFORE INSERT ON asset
  FOR EACH ROW EXECUTE FUNCTION gen_custom_id('AST');

DROP TRIGGER IF EXISTS trg_custom_id ON location;
CREATE TRIGGER trg_custom_id BEFORE INSERT ON location
  FOR EACH ROW EXECUTE FUNCTION gen_custom_id('LOC');

DROP TRIGGER IF EXISTS trg_custom_id ON preventive_maintenance;
CREATE TRIGGER trg_custom_id BEFORE INSERT ON preventive_maintenance
  FOR EACH ROW EXECUTE FUNCTION gen_custom_id('PM');

DROP TRIGGER IF EXISTS trg_custom_id ON public_request;
CREATE TRIGGER trg_custom_id BEFORE INSERT ON public_request
  FOR EACH ROW EXECUTE FUNCTION gen_custom_id('REQ');

-- Backfill baris lama yang custom_id-nya NULL
UPDATE asset SET custom_id = 'AST-' || id WHERE custom_id IS NULL;
UPDATE location SET custom_id = 'LOC-' || id WHERE custom_id IS NULL;
UPDATE preventive_maintenance SET custom_id = 'PM-' || id WHERE custom_id IS NULL;
UPDATE public_request SET custom_id = 'REQ-' || id WHERE custom_id IS NULL;
