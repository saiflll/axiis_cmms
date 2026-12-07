-- 011: Lengkapi transisi WO + migrasi status lama ke alur baru.
--
-- 1. Transisi tambahan (melengkapi 005):
--    - DRAFT bisa REJECTED langsung (tidak harus APPROVED dulu)
--    - CANCELLED bisa dari semua status aktif (pembatalan WO)
INSERT INTO work_order_transition (from_status, to_status, allowed_roles) VALUES
  (4, 10, 'supervisor,manager,admin'),   -- DRAFT -> REJECTED
  (5, 11, 'supervisor,manager,admin'),   -- APPROVED -> CANCELLED
  (6, 11, 'supervisor,manager,admin'),   -- PLANNED -> CANCELLED
  (7, 11, 'supervisor,manager,admin'),   -- SCHEDULED -> CANCELLED
  (0, 11, 'supervisor,manager,admin'),   -- OPEN -> CANCELLED (kompatibilitas)
  (1, 11, 'supervisor,manager,admin'),   -- IN_PROGRESS -> CANCELLED
  (2, 11, 'supervisor,manager,admin'),   -- ON_HOLD -> CANCELLED
  (0, 5, 'supervisor,manager,admin'),    -- OPEN -> APPROVED (migrasi jalur lama)
  (0, 6, 'supervisor,manager,admin')     -- OPEN -> PLANNED (migrasi jalur lama)
ON CONFLICT (from_status, to_status) DO NOTHING;

-- 2. Migrasi data lama: WO berstatus OPEN (0, alur Atlas lama) dipindah ke
--    DRAFT (4) agar masuk alur baru. Riwayat dicatat.
INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
SELECT id, 0, 4, NULL, 'Migrasi otomatis: OPEN (alur lama) -> DRAFT (alur baru)', NOW()
FROM work_order WHERE status = 0;

UPDATE work_order SET status = 4, updated_at = NOW() WHERE status = 0;
