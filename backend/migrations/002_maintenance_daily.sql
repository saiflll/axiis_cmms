-- AXIIS: modul maintenance harian mengikuti Excel Maintenance_Engineering_CP3.xlsx
-- Issue/Temuan PM, Daily Report, To Do List

-- 1. Issue / Temuan (sheet: Issue, Temuan PM, Machinary Issue)
CREATE TABLE IF NOT EXISTS maintenance_issue (
    id BIGSERIAL PRIMARY KEY,
    tanggal DATE NOT NULL DEFAULT CURRENT_DATE,
    asset_id BIGINT REFERENCES asset(id),
    mesin VARCHAR(255),
    issue TEXT NOT NULL,
    root_cause TEXT,
    action_plan TEXT,
    current_step VARCHAR(100) NOT NULL DEFAULT 'TERBUKA',
    realisasi TEXT,
    kebutuhan_sparepart TEXT,
    dokumen_url TEXT,
    pic VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'TERBUKA',
    work_order_id BIGINT,
    company_id BIGINT NOT NULL,
    created_by BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_missue_company ON maintenance_issue(company_id);
CREATE INDEX IF NOT EXISTS idx_missue_status ON maintenance_issue(status);
CREATE INDEX IF NOT EXISTS idx_missue_asset ON maintenance_issue(asset_id);

-- 2. Daily Report (sheet: Daily Report, FILTER BREAKDOWN MAINTENANCE)
CREATE TABLE IF NOT EXISTS daily_report (
    id BIGSERIAL PRIMARY KEY,
    tanggal DATE NOT NULL DEFAULT CURRENT_DATE,
    shift VARCHAR(50),
    mesin VARCHAR(255),
    asset_id BIGINT REFERENCES asset(id),
    kategori VARCHAR(100),
    kendala TEXT,
    action TEXT,
    mpp VARCHAR(255),
    issue_id BIGINT REFERENCES maintenance_issue(id),
    company_id BIGINT NOT NULL,
    created_by BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_dreport_company ON daily_report(company_id);
CREATE INDEX IF NOT EXISTS idx_dreport_tanggal ON daily_report(tanggal);

-- 3. To Do List (sheet: To Do List, Issue Daily Meeting)
CREATE TABLE IF NOT EXISTS todo_list (
    id BIGSERIAL PRIMARY KEY,
    uraian TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    pic VARCHAR(255),
    due_date DATE,
    note TEXT,
    issue_id BIGINT REFERENCES maintenance_issue(id),
    company_id BIGINT NOT NULL,
    created_by BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_todo_company ON todo_list(company_id);
CREATE INDEX IF NOT EXISTS idx_todo_status ON todo_list(status);

-- 4. Kolom tambahan asset untuk Kode BM & Mapping (sheet: Kode BM)
ALTER TABLE asset ADD COLUMN IF NOT EXISTS kode_bm VARCHAR(100);
ALTER TABLE asset ADD COLUMN IF NOT EXISTS line VARCHAR(100);
