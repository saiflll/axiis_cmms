-- Migrasi 023: Preventive Maintenance tanpa jatuh tempo tidak pernah
-- dijadwalkan (scheduler & kalender hanya membaca PM yang punya due_date).
-- Turunkan dari estimated_start_date / created_at.
UPDATE preventive_maintenance
SET due_date = COALESCE(estimated_start_date, created_at)
WHERE due_date IS NULL;

-- Jadwal yang tidak tertaut ke PM manapun ikut dibersihkan.
DELETE FROM schedule s
WHERE NOT EXISTS (
    SELECT 1 FROM preventive_maintenance pm WHERE pm.schedule_id = s.id
);
