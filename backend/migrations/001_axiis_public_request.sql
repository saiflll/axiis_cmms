-- Migration 001: AXIIS — kolom Excel + pengajuan publik + workflow
-- Jalankan setelah schema.sql

-- 1. Kolom tambahan untuk part (struktur Excel Sparepart)
ALTER TABLE part ADD COLUMN IF NOT EXISTS needs_per_machine NUMERIC;
ALTER TABLE part ADD COLUMN IF NOT EXISTS max_quantity INTEGER;
ALTER TABLE part ADD COLUMN IF NOT EXISTS photo_url VARCHAR(500);
ALTER TABLE part ADD COLUMN IF NOT EXISTS doc_url VARCHAR(500);

-- 2. Kolom tambahan untuk vendor (struktur Excel Kontak Vendor)
ALTER TABLE vendor ADD COLUMN IF NOT EXISTS scope VARCHAR(255);
ALTER TABLE vendor ADD COLUMN IF NOT EXISTS contact_person VARCHAR(255);

-- 3. Tabel pengajuan publik (eksternal tanpa akun)
-- Alur: DIAJUKAN -> DIVERIFIKASI -> DIKERJAKAN -> SELESAI -> DITUTUP
CREATE TABLE IF NOT EXISTS public_request (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL UNIQUE,
    type VARCHAR(30) NOT NULL,              -- WO, CORRECTIVE, PREVENTIVE, MAINTENANCE, FABRIKASI
    requester_name VARCHAR(255) NOT NULL,
    requester_position VARCHAR(255),
    requester_dept VARCHAR(255),
    requester_contact VARCHAR(255),
    description TEXT NOT NULL,              -- uraian
    asset_id BIGINT,                        -- referensi asset/mesin (opsional)
    asset_name VARCHAR(255),                -- nama mesin bebas (bila tidak pilih asset)
    location VARCHAR(255),
    material_needs TEXT,                    -- kebutuhan material
    status VARCHAR(20) NOT NULL DEFAULT 'DIAJUKAN',
    -- diisi supervisor saat verifikasi
    estimate_date DATE,
    estimate_notes TEXT,
    assigned_to BIGINT,                     -- PIC pelaksana (own_user.id)
    -- progres pengerjaan
    progress_notes TEXT,
    started_at TIMESTAMP,
    -- penyelesaian
    completed_at TIMESTAMP,
    completion_notes TEXT,                  -- deskripsi action
    -- verifikasi atasan (tanda tangan disimpan sebagai text/base64)
    requester_boss_name VARCHAR(255),
    requester_boss_sign TEXT,
    executor_boss_name VARCHAR(255),
    executor_boss_sign TEXT,
    requester_sign TEXT,                    -- tanda tangan pemohon (canvas base64)
    action_plan TEXT,                       -- rencana tindakan diisi SPV saat verifikasi
    -- konversi ke WO internal (opsional)
    work_order_id BIGINT,
    company_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_public_request_company ON public_request(company_id);
CREATE INDEX IF NOT EXISTS idx_public_request_status ON public_request(status);
CREATE INDEX IF NOT EXISTS idx_public_request_uuid ON public_request(uuid);

-- 4. Riwayat status pengajuan (audit trail tahapan)
CREATE TABLE IF NOT EXISTS public_request_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES public_request(id) ON DELETE CASCADE,
    from_status VARCHAR(20),
    to_status VARCHAR(20) NOT NULL,
    changed_by BIGINT,                      -- own_user.id (null bila sistem/eksternal)
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_prh_request ON public_request_history(request_id);

-- 5. Transaksi stok sparepart IN/OUT (konsep spirit, terintegrasi AXIIS)
DROP TABLE IF EXISTS part_transaction CASCADE;
CREATE TABLE IF NOT EXISTS part_transaction (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    part_id BIGINT NOT NULL REFERENCES part(id) ON DELETE RESTRICT,
    user_id BIGINT,                          -- own_user.id pencatat
    type VARCHAR(12) NOT NULL,               -- IN, OUT, ADJUSTMENT
    quantity NUMERIC NOT NULL,
    notes TEXT,                              -- tujuan/keterangan pemakaian
    photo_url VARCHAR(500),                  -- foto bukti
    company_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_part_tx_part ON part_transaction(part_id);
CREATE INDEX IF NOT EXISTS idx_part_tx_company ON part_transaction(company_id);
