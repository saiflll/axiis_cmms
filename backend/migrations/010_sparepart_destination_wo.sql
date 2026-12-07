-- 007: Sparepart transaction hardening (saran review Renagge 2026-10-09)
-- - kolom destination (tujuan pengambilan OUT) di part_transaction
-- - kolom work_order_id: link transaksi ke Work Order
ALTER TABLE part_transaction
    ADD COLUMN IF NOT EXISTS destination VARCHAR(255),
    ADD COLUMN IF NOT EXISTS work_order_id BIGINT REFERENCES work_order(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_part_tx_wo ON part_transaction(work_order_id);
