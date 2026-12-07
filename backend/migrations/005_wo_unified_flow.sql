-- 005: Work Order sebagai satu-satunya tempat eksekusi (refactor alur)
-- type: CORRECTIVE | PREVENTIVE | INSPECTION | FABRICATION
-- source: REQUEST | PM | FINDING | MANUAL

ALTER TABLE work_order ADD COLUMN IF NOT EXISTS wo_type VARCHAR(20) DEFAULT 'CORRECTIVE';
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS wo_source VARCHAR(20) DEFAULT 'MANUAL';
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS request_id BIGINT;
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS pm_id BIGINT;
ALTER TABLE work_order ADD COLUMN IF NOT EXISTS parent_wo_id BIGINT;

-- History perubahan status WO (nama tabel beda dari work_order_history bawaan Atlas)
CREATE TABLE IF NOT EXISTS wo_status_history (
  id BIGSERIAL PRIMARY KEY,
  work_order_id BIGINT NOT NULL REFERENCES work_order(id) ON DELETE CASCADE,
  from_status INT,
  to_status INT NOT NULL,
  changed_by BIGINT REFERENCES own_user(id),
  note TEXT,
  created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_wo_status_history_wo ON wo_status_history(work_order_id);

-- Aturan transisi status WO (dari -> ke, role yang boleh)
-- Status int: 0=OPEN, 1=IN_PROGRESS, 2=ON_HOLD, 3=COMPLETE
-- Status baru: 4=DRAFT, 5=APPROVED, 6=PLANNED, 7=SCHEDULED, 8=VERIFIED, 9=CLOSED, 10=REJECTED, 11=CANCELLED
CREATE TABLE IF NOT EXISTS work_order_transition (
  id SERIAL PRIMARY KEY,
  from_status INT NOT NULL,
  to_status INT NOT NULL,
  allowed_roles VARCHAR(50) NOT NULL DEFAULT 'all',
  UNIQUE(from_status, to_status)
);

INSERT INTO work_order_transition (from_status, to_status, allowed_roles) VALUES
  (4, 5, 'supervisor,manager,admin'),   -- DRAFT -> APPROVED
  (4, 11, 'supervisor,manager,admin'),  -- DRAFT -> CANCELLED
  (5, 6, 'supervisor,manager,admin'),   -- APPROVED -> PLANNED
  (5, 10, 'supervisor,manager,admin'),  -- APPROVED -> REJECTED
  (6, 7, 'supervisor,manager,admin'),   -- PLANNED -> SCHEDULED
  (7, 1, 'teknisi,supervisor,manager,admin'), -- SCHEDULED -> IN_PROGRESS
  (0, 1, 'teknisi,supervisor,manager,admin'), -- OPEN -> IN_PROGRESS (kompatibilitas)
  (1, 2, 'teknisi,supervisor,manager,admin'), -- IN_PROGRESS -> ON_HOLD
  (2, 1, 'teknisi,supervisor,manager,admin'), -- ON_HOLD -> IN_PROGRESS
  (1, 3, 'teknisi,supervisor,manager,admin'), -- IN_PROGRESS -> COMPLETE
  (3, 8, 'supervisor,manager,admin'),   -- COMPLETE -> VERIFIED
  (8, 9, 'supervisor,manager,admin'),   -- VERIFIED -> CLOSED
  (3, 1, 'supervisor,manager,admin')   -- COMPLETE -> IN_PROGRESS (rework)
ON CONFLICT (from_status, to_status) DO NOTHING;

-- Request disederhanakan: hanya pintu masuk, berakhir saat dikonversi
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS is_public BOOLEAN DEFAULT true;
-- Status request baru: DIAJUKAN -> DIVERIFIKASI -> DIKONVERSI | DITOLAK | DIBATALKAN
-- (status lama DIKERJAKAN/SELESAI/DITUTUP tetap didukung untuk data lama)

-- Issue menjadi Finding dengan 3 status
ALTER TABLE maintenance_issue ADD COLUMN IF NOT EXISTS finding_status VARCHAR(20) DEFAULT 'OPEN';
