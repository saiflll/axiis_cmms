-- Migration 006: seed konfigurasi bawaan (request + work order + preferensi umum).
-- Mengisi baris konfigurasi + field default OPTIONAL agar halaman tidak crash.

-- 1. Baris konfigurasi per company_settings yang belum punya
INSERT INTO work_order_request_configuration (company_settings_id)
SELECT cs.id FROM company_settings cs
WHERE NOT EXISTS (
  SELECT 1 FROM work_order_request_configuration w
  WHERE w.company_settings_id = cs.id
);

INSERT INTO work_order_configuration (company_settings_id)
SELECT cs.id FROM company_settings cs
WHERE NOT EXISTS (
  SELECT 1 FROM work_order_configuration w
  WHERE w.company_settings_id = cs.id
);

INSERT INTO general_preferences (
  ask_feed_back_onwoclosed, auto_assign_requests, auto_assign_work_orders,
  disable_closed_work_orders_notif, labor_cost_in_total_cost,
  wo_update_for_requesters, company_settings_id
)
SELECT false, false, false, false, true, false, cs.id
FROM company_settings cs
WHERE NOT EXISTS (
  SELECT 1 FROM general_preferences g
  WHERE g.company_settings_id = cs.id
);

-- 2. Field default untuk form request (OPTIONAL=0)
INSERT INTO field_configuration (field_name, field_type, work_order_request_configuration_id)
SELECT f.field_name, 0, w.id
FROM work_order_request_configuration w
CROSS JOIN (VALUES
  ('asset'), ('location'), ('primaryUser'), ('category'),
  ('dueDate'), ('team')
) AS f(field_name)
WHERE NOT EXISTS (
  SELECT 1 FROM field_configuration e
  WHERE e.work_order_request_configuration_id = w.id
    AND e.field_name = f.field_name
);

-- 3. Field default untuk form work order (OPTIONAL=0)
INSERT INTO field_configuration (field_name, field_type, work_order_configuration_id)
SELECT f.field_name, 0, w.id
FROM work_order_configuration w
CROSS JOIN (VALUES
  ('asset'), ('location'), ('primaryUser'), ('category'), ('dueDate'),
  ('team'), ('priority'), ('description'), ('estimatedDuration'), ('files')
) AS f(field_name)
WHERE NOT EXISTS (
  SELECT 1 FROM field_configuration e
  WHERE e.work_order_configuration_id = w.id
    AND e.field_name = f.field_name
);
