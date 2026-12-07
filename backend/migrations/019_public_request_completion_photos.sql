-- Migrasi 019: Tambah kolom completion_photos untuk menyimpan bukti foto hasil penyelesaian pekerjaan
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS completion_photos TEXT;
