-- 013: Relasi vendor <-> mesin/asset (many-to-many).
-- Satu vendor bisa menyuplai banyak mesin/bagian, satu mesin bisa punya banyak vendor.
-- Scope: kategori layanan/barang yang disediakan vendor untuk asset tersebut.
CREATE TABLE IF NOT EXISTS vendor_asset (
  vendor_id BIGINT NOT NULL REFERENCES vendor(id) ON DELETE CASCADE,
  asset_id BIGINT NOT NULL REFERENCES asset(id) ON DELETE CASCADE,
  scope TEXT, -- cth: "sparepart mekanik", "jasa kalibrasi", "suplier oli"
  created_at TIMESTAMPTZ DEFAULT NOW(),
  PRIMARY KEY (vendor_id, asset_id)
);
CREATE INDEX IF NOT EXISTS idx_vendor_asset_asset ON vendor_asset(asset_id);
