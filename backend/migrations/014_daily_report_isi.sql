-- 014: Daily Report - kolom isi (JSON) untuk format laporan harian baru.
-- Frontend menyimpan seluruh struktur laporan (breakdown, activity,
-- sparepart/issue, follow-up) sebagai satu JSON di kolom ini.
-- Kolom baris lama (mesin/kategori/kendala/action) tetap dipertahankan
-- untuk kompatibilitas data lama.
ALTER TABLE daily_report ADD COLUMN IF NOT EXISTS isi TEXT;
