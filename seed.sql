-- Seed awal AXIIS: 1 company + 1 role admin.
-- User dibuat terpisah via cmd/hashpass (lihat README-AXIIS.md).

INSERT INTO company (id, name, employees_count, created_at, updated_at)
VALUES (1, 'AXIIS', 10, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

INSERT INTO company_settings (id, company_id)
VALUES (1, 1)
ON CONFLICT (id) DO NOTHING;

INSERT INTO role (id, name, paid, role_type, company_settings_id)
VALUES (1, 'Admin', true, 1, 1)
ON CONFLICT (id) DO NOTHING;

-- User Admin default: admin@axiis.id / admin123
INSERT INTO own_user (id, created_at, updated_at, email, enabled, first_name, last_name,
  owns_company, password, phone, rate, username, company_id, role_id)
VALUES (1, NOW(), NOW(), 'admin@axiis.id', true, 'Admin', 'AXIIS',
  true, '$2a$10$cKgCOVKRTVeN26soDNth3OTNhnlxw1ZmX8bWGbrVtVQEnegMuEpee', '', 0, 'admin', 1, 1)
ON CONFLICT (id) DO NOTHING;
