-- 026: Dokumen Work Order publik (FRM/ENG/005 & FRM/ENG/006)
--
-- Tujuan:
--   1. Menyimpan semua field yang diminta formulir kertas 005/006
--      (Line, Product, Nomor Mesin, Issue, Root Cause, Action, Work Time,
--       Close, posisi atasan, pelaksana + tanda tangan pelaksana).
--   2. Menyimpan spesifikasi / nomor part / keterangan per sparepart.
--   3. Memberi Work Order token publik acak (tidak bisa ditebak dari id)
--      supaya dokumen bisa dibuka & dicetak tanpa login.
--   4. Membetulkan penomoran WO hasil konversi pengajuan: dulu memakai
--      custom_id 'REQ-<id>' (ikut nomor pengajuan), sekarang kembali ke
--      'WO-<id>' seperti Work Order lain.

-- ---------------------------------------------------------------------------
-- public_request: field dokumen 005/006
-- ---------------------------------------------------------------------------
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS product varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS line_name varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS machine_no varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS requester_boss_position varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS executor_name varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS executor_position varchar;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS executor_sign text;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS issue text;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS root_cause text;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS action_taken text;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS work_time_minutes integer;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS closed_at timestamp without time zone;

-- ---------------------------------------------------------------------------
-- public_request_part: kolom tabel "Sparepart & Material"
-- (No, Item, Spesifikasi, Qty, Nomor Part, Keterangan)
-- ---------------------------------------------------------------------------
ALTER TABLE public_request_part ADD COLUMN IF NOT EXISTS spec varchar;
ALTER TABLE public_request_part ADD COLUMN IF NOT EXISTS part_number varchar;
ALTER TABLE public_request_part ADD COLUMN IF NOT EXISTS note varchar;

-- ---------------------------------------------------------------------------
-- work_order.public_token
-- ---------------------------------------------------------------------------
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS public_token uuid;
UPDATE work_order SET public_token = gen_random_uuid() WHERE public_token IS NULL;
ALTER TABLE work_order ALTER COLUMN public_token SET DEFAULT gen_random_uuid();
ALTER TABLE work_order ALTER COLUMN public_token SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_work_order_public_token
    ON work_order (public_token);

-- ---------------------------------------------------------------------------
-- Perbaikan penomoran: WO hasil konversi pengajuan memakai nomor WO sendiri.
-- Nilai dibiarkan NULL supaya handler memakai fallback 'WO-'||id.
-- ---------------------------------------------------------------------------
UPDATE work_order
   SET custom_id = NULL
 WHERE wo_source = 'PUBLIC_REQUEST'
   AND custom_id LIKE 'REQ-%';
