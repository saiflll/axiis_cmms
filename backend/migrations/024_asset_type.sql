-- Migrasi 024: Jenis aset (MACHINE / TOOL).
--
-- Sebelumnya "mesin" dan "alat" tidak dibedakan sama sekali di data model,
-- sehingga keduanya hanya berupa daftar aset yang sama. Sekarang aset punya
-- jenis eksplisit supaya bisa dipisahkan pada tab Machine & Tool, dan
-- sparepart (part) tetap berada di modul Sparepart Management.
ALTER TABLE asset ADD COLUMN IF NOT EXISTS asset_type VARCHAR(20) NOT NULL DEFAULT 'MACHINE';

-- Backfill: asset yang punya parent (komponen dari mesin) dianggap TOOL,
-- asset tanpa parent (mesin utama) dianggap MACHINE.
UPDATE asset SET asset_type = 'TOOL'
WHERE parent_asset_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_asset_type ON asset(asset_type);
