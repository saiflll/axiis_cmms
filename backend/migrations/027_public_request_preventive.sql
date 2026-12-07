-- 027: Pengajuan publik PREVENTIVE (FRM/ENG07/00) + status manual
--
-- 1. Tipe PREVENTIVE sekarang boleh diajukan lewat form publik (dokumen 007).
-- 2. Kolom tambahan untuk dokumen 007:
--      suggested_action       = "Saran Preventive Action" (diisi pemohon)
--      plan_time              = "Plan Waktu" (bagian RESPONS & VERIFIKASI)
--      executor_boss_position = "Posisi Atasan Pelaksana"
-- 3. preventive_status: status ringkas khusus pengajuan preventive
--      DIPROSES / DITINJAU / DISETUJUI / DIBATALKAN (diubah manual oleh admin).

ALTER TABLE public_request ADD COLUMN IF NOT EXISTS suggested_action text;
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS plan_time varchar(10);
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS executor_boss_position varchar(255);
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS preventive_status varchar(20);

UPDATE public_request
   SET preventive_status = 'DIPROSES'
 WHERE type = 'PREVENTIVE'
   AND preventive_status IS NULL;

ALTER TABLE public_request ALTER COLUMN preventive_status SET DEFAULT 'DIPROSES';
