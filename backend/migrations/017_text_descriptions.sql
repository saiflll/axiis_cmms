-- 017_text_descriptions.sql — Kolom deskripsi/catatan dibuat TEXT.
-- Alasan: form memakai textarea multiline, tetapi kolomnya VARCHAR(255).
-- Akibatnya simpan data gagal (HTTP 500 "value too long for type character varying(255)").
-- Idempotent: aman dijalankan ulang (VARCHAR -> TEXT selalu berhasil).

ALTER TABLE work_order               ALTER COLUMN description TYPE TEXT;
ALTER TABLE work_order               ALTER COLUMN feedback    TYPE TEXT;
ALTER TABLE request                  ALTER COLUMN description TYPE TEXT;
ALTER TABLE asset                    ALTER COLUMN description TYPE TEXT;
ALTER TABLE part                     ALTER COLUMN description TYPE TEXT;
ALTER TABLE preventive_maintenance   ALTER COLUMN description TYPE TEXT;
ALTER TABLE customer                 ALTER COLUMN description TYPE TEXT;
ALTER TABLE vendor                   ALTER COLUMN description TYPE TEXT;
ALTER TABLE team                     ALTER COLUMN description TYPE TEXT;
ALTER TABLE additional_cost          ALTER COLUMN description TYPE TEXT;
ALTER TABLE work_order_meter_trigger ALTER COLUMN description TYPE TEXT;
ALTER TABLE checklist                ALTER COLUMN description TYPE TEXT;
ALTER TABLE role                     ALTER COLUMN description TYPE TEXT;
ALTER TABLE task                     ALTER COLUMN notes       TYPE TEXT;
