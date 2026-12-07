-- Data demo inventaris AXIIS:
-- 100 mesin, 100 tool, 20 jenis sparepart per mesin, dan 10 jenis per tool.
-- Sparepart dipakai bersama sebagai katalog dan ditautkan melalui part_asset.
-- Aman dijalankan berulang kali.

BEGIN;

-- Ubah 100 placeholder yang sudah ada tanpa mengganti ID atau relasinya.
WITH seed AS (
  SELECT
    n,
    (ARRAY[
      'Pompa Sentrifugal', 'Motor Induksi', 'Kompresor Udara',
      'Belt Conveyor', 'Gearbox Helikal', 'Mesin Bubut CNC',
      'Mesin Frais CNC', 'Mesin Injection Molding', 'Chiller Industri',
      'Hydraulic Press'
    ])[((n - 1) % 10) + 1] || ' - Unit ' || lpad(n::text, 3, '0') AS name,
    (ARRAY[
      'Grundfos', 'Siemens', 'Atlas Copco', 'SEW-Eurodrive', 'Bonfiglioli',
      'Mazak', 'Haas', 'Engel', 'Daikin', 'Komatsu'
    ])[((n - 1) % 10) + 1] AS manufacturer,
    (ARRAY[
      'CR-32-160', 'IE3-15KW', 'GA-22', 'BC-600', 'R87-DRN',
      'QT-250', 'VF-2', 'Victory-120', 'EWAD-150', 'HCP-100'
    ])[((n - 1) % 10) + 1] AS model,
    (ARRAY[
      '15 kW', '15 kW', '22 kW', '7.5 kW', '5.5 kW',
      '11 kW', '7.5 kW', '18 kW', '150 kW', '30 kW'
    ])[((n - 1) % 10) + 1] AS power
  FROM generate_series(1, 100) AS n
)
UPDATE asset a
SET
  name = s.name,
  custom_id = 'SEED-MCH-' || lpad(s.n::text, 3, '0'),
  kode_bm = 'BM-MCH-' || lpad(s.n::text, 3, '0'),
  description = s.name || ' untuk mendukung proses produksi dan pemeliharaan.',
  manufacturer = s.manufacturer,
  model = s.model,
  power = s.power,
  serial_number = 'AX-MCH-' || lpad(s.n::text, 4, '0'),
  bar_code = 'BC-MCH-' || lpad(s.n::text, 4, '0'),
  area = 'Produksi - Line ' || lpad((((s.n - 1) % 10) + 1)::text, 2, '0'),
  acquisition_cost = 25000000 + (s.n % 12) * 3500000,
  in_service_date = NOW() - ((s.n % 60)::text || ' months')::interval,
  warranty_expiration_date = NOW() + INTERVAL '12 months',
  location_id = (
    SELECT l.id FROM location l WHERE l.company_id = 1 ORDER BY l.id LIMIT 1
  ),
  additional_infos = 'Data demo inventaris AXIIS',
  status = 0,
  archived = false,
  asset_type = 'MACHINE',
  updated_at = NOW()
FROM seed s
WHERE a.company_id = 1
  AND a.name = 'Machine-' || s.n;

-- Tambahkan data yang belum ada. custom_id menjadi kunci idempotensi seed.
WITH machine_seed AS (
  SELECT
    n,
    (ARRAY[
      'Pompa Sentrifugal', 'Motor Induksi', 'Kompresor Udara',
      'Belt Conveyor', 'Gearbox Helikal', 'Mesin Bubut CNC',
      'Mesin Frais CNC', 'Mesin Injection Molding', 'Chiller Industri',
      'Hydraulic Press'
    ])[((n - 1) % 10) + 1] || ' - Unit ' || lpad(n::text, 3, '0') AS name,
    (ARRAY[
      'Grundfos', 'Siemens', 'Atlas Copco', 'SEW-Eurodrive', 'Bonfiglioli',
      'Mazak', 'Haas', 'Engel', 'Daikin', 'Komatsu'
    ])[((n - 1) % 10) + 1] AS manufacturer,
    (ARRAY[
      'CR-32-160', 'IE3-15KW', 'GA-22', 'BC-600', 'R87-DRN',
      'QT-250', 'VF-2', 'Victory-120', 'EWAD-150', 'HCP-100'
    ])[((n - 1) % 10) + 1] AS model,
    (ARRAY[
      '15 kW', '15 kW', '22 kW', '7.5 kW', '5.5 kW',
      '11 kW', '7.5 kW', '18 kW', '150 kW', '30 kW'
    ])[((n - 1) % 10) + 1] AS power,
    'MACHINE'::varchar AS asset_type,
    'SEED-MCH-' || lpad(n::text, 3, '0') AS custom_id,
    'BM-MCH-' || lpad(n::text, 3, '0') AS kode_bm,
    'AX-MCH-' || lpad(n::text, 4, '0') AS serial_number,
    'BC-MCH-' || lpad(n::text, 4, '0') AS bar_code,
    'Produksi - Line ' || lpad((((n - 1) % 10) + 1)::text, 2, '0') AS area
  FROM generate_series(1, 100) AS n
), tool_seed AS (
  SELECT
    n,
    (ARRAY[
      'Multimeter Digital True RMS', 'Tang Ampere Digital',
      'Kunci Torsi', 'Impact Wrench', 'Bor Baterai',
      'Gerinda Tangan 4.5 Inch', 'Mesin Las Inverter 300A',
      'Dongkrak Hidrolik 5 Ton', 'Chain Block 2 Ton',
      'Jangka Sorong Digital'
    ])[((n - 1) % 10) + 1] || ' - Unit ' || lpad(n::text, 3, '0') AS name,
    (ARRAY[
      'Fluke', 'Hioki', 'Kingtony', 'Makita', 'Bosch',
      'DCA', 'Lincoln Electric', 'Enerpac', 'Kito', 'Mitutoyo'
    ])[((n - 1) % 10) + 1] AS manufacturer,
    (ARRAY[
      '117', 'CM3289', '34423', 'TW-900', 'GSR-18V',
      'AG-4.5', 'SMAW-300', 'RCS-5', 'CB-2T', 'CD-150'
    ])[((n - 1) % 10) + 1] AS model,
    (ARRAY[
      'Baterai', 'Baterai', 'Manual', '18 V', '18 V',
      '750 W', '300 A', 'Manual', 'Manual', 'Baterai'
    ])[((n - 1) % 10) + 1] AS power,
    'TOOL'::varchar AS asset_type,
    'SEED-TOL-' || lpad(n::text, 3, '0') AS custom_id,
    'BM-TOL-' || lpad(n::text, 3, '0') AS kode_bm,
    'AX-TOL-' || lpad(n::text, 4, '0') AS serial_number,
    'BC-TOL-' || lpad(n::text, 4, '0') AS bar_code,
    'Tool Room'::varchar AS area
  FROM generate_series(1, 100) AS n
), seed_assets AS (
  SELECT * FROM machine_seed
  UNION ALL
  SELECT * FROM tool_seed
)
INSERT INTO asset (
  created_at, updated_at, archived, has_children, name, description,
  manufacturer, model, power, serial_number, bar_code, area, status,
  in_service_date, warranty_expiration_date, acquisition_cost, company_id,
  custom_id, kode_bm, asset_type, location_id
)
SELECT
  NOW(), NOW(), false, false, s.name,
  s.name || ' - data demo untuk inventaris AXIIS.',
  s.manufacturer, s.model, s.power, s.serial_number, s.bar_code, s.area, 0,
  NOW() - ((s.n % 60)::text || ' months')::interval,
  NOW() + INTERVAL '12 months',
  CASE WHEN s.asset_type = 'MACHINE'
    THEN 25000000 + (s.n % 12) * 3500000
    ELSE 500000 + (s.n % 10) * 250000
  END,
  1, s.custom_id, s.kode_bm, s.asset_type,
  (SELECT l.id FROM location l WHERE l.company_id = 1 ORDER BY l.id LIMIT 1)
FROM seed_assets s
WHERE NOT EXISTS (
  SELECT 1 FROM asset a
  WHERE a.company_id = 1 AND a.custom_id = s.custom_id
);

-- Katalog sparepart bersama: 20 jenis untuk mesin dan 10 jenis tambahan
-- untuk tool. Field mengikuti form Sparepart pada aplikasi.
WITH seed_parts AS (
  SELECT * FROM (VALUES
    (1, 'Bearing 6205-2RS', 'Mekanik', 'Bearing radial sealed untuk motor dan pompa.', 85000, 'pcs', 40, 5, 1.0),
    (2, 'Bearing 6307-2RS', 'Mekanik', 'Bearing radial heavy duty untuk gearbox dan conveyor.', 165000, 'pcs', 30, 4, 1.0),
    (3, 'V-Belt Tipe A-42', 'Transmisi', 'Sabuk penggerak untuk unit transmisi ringan.', 55000, 'pcs', 30, 5, 1.0),
    (4, 'V-Belt Tipe B-68', 'Transmisi', 'Sabuk penggerak untuk motor dan conveyor.', 95000, 'pcs', 25, 4, 1.0),
    (5, 'Filter Oli 10 Mikron', 'Filter', 'Elemen filter oli untuk sistem pelumasan.', 125000, 'pcs', 20, 3, 1.0),
    (6, 'Filter Udara Kompresor', 'Filter', 'Elemen filter intake kompresor udara.', 185000, 'pcs', 15, 3, 1.0),
    (7, 'Filter Hidrolik 10 Mikron', 'Filter', 'Elemen filter untuk unit hidrolik.', 210000, 'pcs', 15, 3, 1.0),
    (8, 'Mechanical Seal 25 mm', 'Seal', 'Seal poros pompa berbahan carbon-ceramic.', 325000, 'pcs', 10, 2, 1.0),
    (9, 'O-Ring NBR Set', 'Seal', 'Set O-ring NBR untuk sambungan dan aktuator.', 75000, 'set', 20, 4, 1.0),
    (10, 'Gasket Lembaran 1 mm', 'Seal', 'Lembaran gasket tahan oli dan panas.', 95000, 'lembar', 12, 2, 1.0),
    (11, 'Flexible Coupling Spider L-100', 'Transmisi', 'Insert coupling elastomer untuk penghubung poros.', 110000, 'pcs', 12, 2, 1.0),
    (12, 'Roller Chain 08B', 'Transmisi', 'Rantai roller untuk sistem conveyor.', 145000, 'meter', 20, 4, 1.0),
    (13, 'Sprocket 08B 20T', 'Transmisi', 'Sprocket 20 gigi untuk rantai roller 08B.', 175000, 'pcs', 8, 2, 1.0),
    (14, 'Pressure Switch 0-10 Bar', 'Instrumentasi', 'Saklar tekanan untuk sistem udara dan fluida.', 285000, 'pcs', 8, 2, 1.0),
    (15, 'Kontaktor 18 A 220 V', 'Elektrikal', 'Kontaktor motor 3 fasa dengan coil 220 V.', 245000, 'pcs', 10, 2, 1.0),
    (16, 'Thermal Overload Relay 9-13 A', 'Elektrikal', 'Relay proteksi beban lebih untuk motor.', 195000, 'pcs', 8, 2, 1.0),
    (17, 'Fuse Keramik 10 A', 'Elektrikal', 'Sekring keramik untuk rangkaian kontrol.', 12000, 'pcs', 50, 10, 2.0),
    (18, 'Solenoid Valve 1/2 Inch', 'Pneumatik', 'Katup solenoid 2/2 untuk jalur udara dan air.', 350000, 'pcs', 6, 2, 1.0),
    (19, 'Grease Lithium NLGI 2', 'Pelumas', 'Gemuk serbaguna untuk bearing dan titik pelumasan.', 85000, 'kg', 25, 5, 0.1),
    (20, 'Gear Oil ISO VG 220', 'Pelumas', 'Oli gear industri untuk gearbox tertutup.', 78000, 'liter', 40, 8, 1.0),
    (21, 'Mata Bor HSS 6 mm', 'Tooling', 'Mata bor HSS untuk bor tangan dan mesin bor.', 18000, 'pcs', 30, 6, 1.0),
    (22, 'Mata Gerinda Potong 4.5 Inch', 'Tooling', 'Mata potong metal untuk gerinda tangan.', 12000, 'pcs', 50, 10, 2.0),
    (23, 'Mata Gerinda Asah 4.5 Inch', 'Tooling', 'Mata asah metal untuk gerinda tangan.', 15000, 'pcs', 40, 8, 2.0),
    (24, 'Elektroda Las E6013 2.6 mm', 'Pengelasan', 'Elektroda las umum untuk fabrikasi dan perbaikan.', 42000, 'kg', 25, 5, 1.0),
    (25, 'Kawat Las MIG ER70S-6 0.8 mm', 'Pengelasan', 'Kawat las MIG untuk baja karbon.', 68000, 'kg', 20, 4, 1.0),
    (26, 'Baterai Li-ion 18 V 4 Ah', 'Elektrikal', 'Baterai pengganti untuk perkakas cordless 18 V.', 650000, 'pcs', 8, 2, 1.0),
    (27, 'Charger Baterai 18 V', 'Elektrikal', 'Charger untuk baterai perkakas cordless 18 V.', 420000, 'pcs', 5, 1, 1.0),
    (28, 'Insert Kunci Torsi 1/2 Inch', 'Tooling', 'Adaptor socket drive 1/2 inch untuk kunci torsi.', 95000, 'pcs', 10, 2, 1.0),
    (29, 'Kabel Probe Multimeter', 'Instrumentasi', 'Sepasang kabel probe pengganti multimeter digital.', 65000, 'set', 10, 2, 1.0),
    (30, 'Batu Asah Gerinda Bangku 8 Inch', 'Tooling', 'Batu asah aluminium oxide untuk gerinda bangku.', 135000, 'pcs', 6, 1, 1.0)
  ) AS p(n, name, category, description, cost, unit, quantity, min_quantity, needs_per_machine)
)
INSERT INTO part (
  created_at, updated_at, name, description, category, cost, quantity,
  unit, min_quantity, non_stock, company_id, barcode, area,
  additional_infos, needs_per_machine, max_quantity
)
SELECT
  NOW(), NOW(), p.name, p.description, p.category, p.cost, p.quantity,
  p.unit, p.min_quantity, false, 1,
  'SEED-SP-' || lpad(p.n::text, 3, '0'),
  'Gudang Maintenance', 'Katalog sparepart demo AXIIS',
  p.needs_per_machine, GREATEST(p.quantity * 3, p.min_quantity)
FROM seed_parts p
WHERE NOT EXISTS (
  SELECT 1 FROM part x
  WHERE x.company_id = 1
    AND x.barcode = 'SEED-SP-' || lpad(p.n::text, 3, '0')
);

-- Setiap mesin mendapat 20 jenis sparepart; setiap tool mendapat 10 jenis.
INSERT INTO part_asset (part_id, asset_id, notes)
SELECT
  p.id, a.id,
  CASE WHEN a.asset_type = 'MACHINE'
    THEN 'Kompatibilitas data demo mesin'
    ELSE 'Kompatibilitas data demo tool'
  END
FROM part p
JOIN asset a ON a.company_id = 1
WHERE p.company_id = 1
  AND p.barcode LIKE 'SEED-SP-%'
  AND (
    a.custom_id LIKE 'SEED-MCH-%'
    OR a.custom_id LIKE 'SEED-TOL-%'
  )
  AND (
    (a.asset_type = 'MACHINE'
      AND split_part(p.barcode, '-', 3)::integer BETWEEN 1 AND 20)
    OR
    (a.asset_type = 'TOOL'
      AND split_part(p.barcode, '-', 3)::integer BETWEEN 21 AND 30)
  )
ON CONFLICT (part_id, asset_id) DO NOTHING;

COMMIT;
