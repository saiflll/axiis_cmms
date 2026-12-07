-- 018: kebutuhan sparepart terstruktur pada pengajuan publik
-- Kebutuhan sparepart sebelumnya hanya teks bebas (material_needs). Sekarang
-- SPV bisa memilih sparepart langsung dari stok (nama + jumlah), sehingga:
--   1. saat pengajuan DIKONVERSI (work order dibuat) baris part_quantity WO
--      terisi otomatis, dan
--   2. stok bisa langsung dikurangi lewat part_transaction OUT.
-- Teks bebas (material_needs) tetap dipakai untuk material di luar stok.

ALTER TABLE public_request ADD COLUMN IF NOT EXISTS estimate_duration integer;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS reduce_stock boolean NOT NULL DEFAULT true;

CREATE TABLE IF NOT EXISTS public_request_part (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id bigint NOT NULL,
    part_id    bigint NOT NULL,
    quantity   integer NOT NULL DEFAULT 1,
    created_at timestamp without time zone NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_public_request_part_req ON public_request_part (request_id);
