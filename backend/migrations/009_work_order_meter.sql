-- Migration 009: tautan WO -> meter (untuk WO dari trigger meter).
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS meter_id BIGINT REFERENCES meter(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_work_order_meter ON work_order(meter_id);
