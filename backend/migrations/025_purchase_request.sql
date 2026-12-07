-- Migrasi 025: Purchase Request (PR) yang tersimpan.
--
-- Sebelumnya Purchase Request hanya dokumen cetak di browser (tidak pernah
-- masuk database). Sekarang PR tersimpan sebagai Purchase Order dengan
-- sumber MANUAL (dibuat user) atau AUTO (dihasilkan sistem, mis. dari
-- sparepart stok menipis), beserta daftar item yang diminta.
ALTER TABLE purchase_order ADD COLUMN IF NOT EXISTS source VARCHAR(20) NOT NULL DEFAULT 'MANUAL';
ALTER TABLE purchase_order ADD COLUMN IF NOT EXISTS reference VARCHAR(120);

CREATE TABLE IF NOT EXISTS purchase_order_part (
    id BIGSERIAL PRIMARY KEY,
    purchase_order_id BIGINT NOT NULL REFERENCES purchase_order(id) ON DELETE CASCADE,
    part_id BIGINT,
    quantity INTEGER NOT NULL DEFAULT 1,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pop_part_po ON purchase_order_part(purchase_order_id);
