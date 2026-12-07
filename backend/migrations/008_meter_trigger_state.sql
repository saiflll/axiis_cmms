-- Migration 008: status terakhir evaluasi untuk work order meter trigger.
-- last_value: nilai reading terakhir yang dievaluasi (untuk deteksi edge OK->alarm).
-- last_triggered_at: kapan terakhir memicu WO.
ALTER TABLE work_order_meter_trigger ADD COLUMN IF NOT EXISTS last_value NUMERIC;
ALTER TABLE work_order_meter_trigger ADD COLUMN IF NOT EXISTS last_triggered_at TIMESTAMPTZ;
