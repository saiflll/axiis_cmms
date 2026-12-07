/**
 * 6 Pilar Pekerjaan CMMS — definisi kanonik untuk seluruh frontend.
 *
 * 1. PREVENTIVE   — Preventive Maintenance (Terjadwal)
 * 2. CORRECTIVE  — Corrective Maintenance (Perbaikan)
 * 3. SUPPORT     — Technical Support (Bantuan Teknis)
 * 4. FABRICATION — Fabrication & Modification (Pembuatan/Modifikasi)
 * 5. IMPROVISASI — Improvement & Kaizen (Perbaikan Proses)
 * 6. INSPECTION  — Inspection & Calibration (Pemeriksaan & Kalibrasi)
 *
 * Warna signature per pilar dipakai pada badge, filter, line kalender, dan
 * kartu laporan. API `/pillars` mengembalikan definisi yang sama.
 */

export interface Pillar {
  code: string;
  key: string;
  name: string;
  short: string;
  description: string;
  examples: string[];
  color: string;
  submittable: boolean;
  owner: string;
  note: string;
}

export const PILLARS: Pillar[] = [
  {
    code: 'PREVENTIVE',
    key: 'preventive',
    name: 'Preventive Maintenance',
    short: 'c',
    description: 'Pemeliharaan rutin terjadwal untuk mencegah kerusakan.',
    examples: [
      'Inspeksi panel',
      'Pelumasan & pembersihan',
      'Kalibrasi berkala'
    ],
    color: '#F97316',
    submittable: false,
    owner: 'Engineering / Maintenance',
    note: 'Departemen lain boleh mengusulkan pemeriksaan; rencana dibuat Engineering.'
  },
  {
    code: 'CORRECTIVE',
    key: 'corrective',
    name: 'Corrective Maintenance',
    short: 'C',
    description:
      'Tindakan korektif untuk kerusakan, malfungsi, atau temuan.',
    examples: [
      'Mesin breakdown',
      'Sensor rusak',
      'Motor bermasalah',
      'Perbaikan panel'
    ],
    color: '#EF4444',
    submittable: true,
    owner: 'Engineering / Maintenance',
    note: 'Departemen lain boleh mengajukan langsung.'
  },
  {
    code: 'SUPPORT',
    key: 'support',
    name: 'Technical Support',
    short: 'T',
    description:
      'Bantuan teknis yang tidak selalu memerlukan perbaikan aset.',
    examples: [
      'Troubleshooting',
      'Pengecekan program PLC',
      'Analisis komunikasi perangkat',
      'Konfigurasi sensor'
    ],
    color: '#3B82F6',
    submittable: true,
    owner: 'Engineering / Maintenance / IT',
    note: 'Dikelola sesuai jenis masalahnya.'
  },
  {
    code: 'FABRICATION',
    key: 'fabrication',
    name: 'Fabrication & Modification',
    short: 'F',
    description:
      'Pembuatan baru atau perubahan fisik dan teknis pada peralatan.',
    examples: [
      'Bracket sensor',
      'Dudukan panel',
      'Pelindung mesin',
      'Modifikasi jalur kabel',
      'Pembuatan jig'
    ],
    color: '#8B5CF6',
    submittable: true,
    owner: 'Engineering',
    note: 'Diusulkan departemen lain, dikerjakan Engineering.'
  },
  {
    code: 'IMPROVISASI',
    key: 'improvisasi',
    name: 'Improvement & Kaizen',
    short: 'I',
    description:
      'Pekerjaan untuk meningkatkan efisiensi, keandalan, keselamatan, atau kualitas proses.',
    examples: [
      'Otomasi proses manual',
      'Penambahan sensor',
      'Pengurangan downtime',
      'Peningkatan sistem monitoring'
    ],
    color: '#22C55E',
    submittable: true,
    owner: 'Engineering bersama departemen pemohon',
    note: 'Dikerjakan bersama dengan pemohon.'
  },
  {
    code: 'INSPECTION',
    key: 'inspection',
    name: 'Inspection & Calibration',
    short: 'i',
    description:
      'Pemeriksaan kondisi aset dan verifikasi akurasi alat ukur.',
    examples: [
      'Pengecekan timbangan',
      'Verifikasi sensor suhu',
      'Pemeriksaan keselamatan mesin',
      'Inspeksi kondisi peralatan'
    ],
    color: '#14B8A6',
    submittable: true,
    owner: 'Engineering / Maintenance / tim berwenang',
    note: 'Dapat terjadwal maupun atas permintaan.'
  }
];

/** Alias penamaan lama -> kode kanonik. */
const ALIAS: Record<string, string> = {
  PREVENTIVE: 'PREVENTIVE',
  PREVENTIF: 'PREVENTIVE',
  PM: 'PREVENTIVE',
  MAINTENANCE: 'PREVENTIVE',
  CORRECTIVE: 'CORRECTIVE',
  KOREKTIF: 'CORRECTIVE',
  WO: 'CORRECTIVE',
  SUPPORT: 'SUPPORT',
  TECHSUPPORT: 'SUPPORT',
  TS: 'SUPPORT',
  FABRICATION: 'FABRICATION',
  FABRIKASI: 'FABRICATION',
  FAB: 'FABRICATION',
  IMPROVISASI: 'IMPROVISASI',
  IMPROVEMENT: 'IMPROVISASI',
  KAIZEN: 'IMPROVISASI',
  IMP: 'IMPROVISASI',
  INSPECTION: 'INSPECTION',
  INSPEKSI: 'INSPECTION',
  CALIBRATION: 'INSPECTION',
  KALIBRASI: 'INSPECTION',
  IC: 'INSPECTION'
};

export const PILLAR_FALLBACK = PILLARS[1];

/** Normalisasi penamaan tipe ke kode kanonik 6 Pilar. */
export const normalizePillar = (raw?: string | null): string => {
  const key = (raw || '').toUpperCase().trim();
  if (!key) return PILLAR_FALLBACK.code;
  if (ALIAS[key]) return ALIAS[key];
  const found = Object.keys(ALIAS).find((a) => a.length >= 4 && key.includes(a));
  return found ? ALIAS[found] : PILLAR_FALLBACK.code;
};

/** Ambil definisi pilar. */
export const getPillar = (raw?: string | null): Pillar => {
  const code = normalizePillar(raw);
  return PILLARS.find((p) => p.code === code) || PILLAR_FALLBACK;
};

/** Warna signature pilar. */
export const pillarColor = (raw?: string | null): string =>
  getPillar(raw).color;

/** Label singkat untuk badge (mis. PM, CM, TS, FAB, IMP, IC). */
export const pillarShort = (raw?: string | null): string =>
  getPillar(raw).short;

/** Nama lengkap pilar. */
export const pillarName = (raw?: string | null): string =>
  getPillar(raw).name;
