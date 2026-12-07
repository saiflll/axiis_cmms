-- Migrasi 021: Normalisasi ke 6 Pilar CMMS.
--
--.work_order.wo_type dan public_request.type dinormalisasi ke 6 Pilar
-- kanonik:
--   PREVENTIVE, CORRECTIVE, SUPPORT, FABRICATION, IMPROVISASI, INSPECTION
--
-- Tipe lama "MAINTENANCE" dipecah sesuai maknanya:
--   - MAINTENANCE dengan schedule (preventive_maintenance_id terisi)
--     -> PREVENTIVE
--   - MAINTENANCE tanpa schedule -> CORRECTIVE
-- Tipe "WO" -> CORRECTIVE, "FABRIKASI" -> FABRICATION, "INSPEKSI" -> INSPECTION.

-- 1. Work Order
UPDATE work_order SET wo_type = 'PREVENTIVE'
WHERE UPPER(wo_type) IN ('MAINTENANCE', 'PM') AND pm_id IS NOT NULL;

UPDATE work_order SET wo_type = 'CORRECTIVE'
WHERE UPPER(wo_type) IN ('MAINTENANCE', 'PM', 'WO', 'KOREKTIF');

UPDATE work_order SET wo_type = 'FABRICATION' WHERE UPPER(wo_type) = 'FABRIKASI';
UPDATE work_order SET wo_type = 'INSPECTION'  WHERE UPPER(wo_type) IN ('INSPEKSI', 'CALIBRATION', 'KALIBRASI');
UPDATE work_order SET wo_type = 'SUPPORT'     WHERE UPPER(wo_type) IN ('TECHSUPPORT', 'TS');
UPDATE work_order SET wo_type = 'IMPROVISASI' WHERE UPPER(wo_type) IN ('IMPROVEMENT', 'KAIZEN');
UPDATE work_order SET wo_type = 'PREVENTIVE'  WHERE UPPER(wo_type) IN ('PREVENTIF');
UPDATE work_order SET wo_type = 'CORRECTIVE'  WHERE UPPER(wo_type) IN ('MODIFIKASI', 'EMERGENCY', 'PROGRESS', 'PROGRES');

-- 2. Public Request (jenis pengajuan)
UPDATE public_request SET type = 'CORRECTIVE'  WHERE UPPER(type) IN ('WO', 'MAINTENANCE');
UPDATE public_request SET type = 'FABRICATION' WHERE UPPER(type) = 'FABRIKASI';
UPDATE public_request SET type = 'INSPECTION'  WHERE UPPER(type) = 'INSPEKSI';
UPDATE public_request SET type = 'IMPROVISASI' WHERE UPPER(type) IN ('IMPROVEMENT', 'KAIZEN');
UPDATE public_request SET type = 'PREVENTIVE'  WHERE UPPER(type) IN ('PREVENTIF', 'PM');
