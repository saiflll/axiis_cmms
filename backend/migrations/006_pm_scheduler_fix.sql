-- 006: Perbaikan scheduler PM (frekuensi, aset/lokasi/prioritas di PM)
-- Scheduler memajukan due_date sesuai frequency_days saat membuat WO,
-- sehingga WO tidak dibuat berulang-ulang.

ALTER TABLE preventive_maintenance ADD COLUMN IF NOT EXISTS frequency_days INT DEFAULT 30;
ALTER TABLE preventive_maintenance ADD COLUMN IF NOT EXISTS asset_id BIGINT;
ALTER TABLE preventive_maintenance ADD COLUMN IF NOT EXISTS location_id BIGINT;
ALTER TABLE preventive_maintenance ADD COLUMN IF NOT EXISTS priority INT DEFAULT 2;

-- Pastikan due_date ada (dipakai scheduler)
ALTER TABLE preventive_maintenance ADD COLUMN IF NOT EXISTS due_date TIMESTAMPTZ;
