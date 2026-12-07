-- 012: Sparepart - picker wajib + relasi part <-> mesin (many-to-many).
--
-- 1. Nama pengambil untuk transaksi OUT
ALTER TABLE part_transaction ADD COLUMN IF NOT EXISTS picker_name VARCHAR(200);

-- 2. Relasi part <-> asset (mesin): satu part bisa dipakai di banyak mesin,
--    satu mesin memakai banyak part. Untuk "part ini dipakai di mana".
CREATE TABLE IF NOT EXISTS part_asset (
  part_id BIGINT NOT NULL REFERENCES part(id) ON DELETE CASCADE,
  asset_id BIGINT NOT NULL REFERENCES asset(id) ON DELETE CASCADE,
  notes TEXT,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  PRIMARY KEY (part_id, asset_id)
);
CREATE INDEX IF NOT EXISTS idx_part_asset_asset ON part_asset(asset_id);
