-- Migration 004: kolom urutan untuk custom field (dipakai PATCH /custom-fields/reorder).
-- Options disimpan di tabel company_custom_field_options (bawaan schema).
ALTER TABLE company_custom_field ADD COLUMN IF NOT EXISTS "order" INTEGER NOT NULL DEFAULT 0;
