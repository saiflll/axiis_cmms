-- 028: Kolom upload dokumen bertanda tangan basah oleh atasan pemohon
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS signed_doc_url text;
