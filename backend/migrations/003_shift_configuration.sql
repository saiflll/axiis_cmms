-- Migration 003: kolom shift per user (dipakai modul shift-configurations).
ALTER TABLE shift_configuration ADD COLUMN IF NOT EXISTS user_id BIGINT;
ALTER TABLE shift_configuration ADD COLUMN IF NOT EXISTS shift_start VARCHAR(20);
ALTER TABLE shift_configuration ADD COLUMN IF NOT EXISTS shift_end VARCHAR(20);
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'shift_configuration_user_id_key') THEN
    ALTER TABLE shift_configuration ADD CONSTRAINT shift_configuration_user_id_key UNIQUE (user_id);
  END IF;
END $$;
