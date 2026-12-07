/**
 * Kalender nasional Indonesia — penanda hari pada kalender.
 *
 * Warna mengikuti kebiasaan kalender nasional:
 *   - MERAH  : hari libur nasional
 *   - HIJAU  : hari nasional (peringatan / hari bendera)
 *   - HITAM  : hari biasa
 *
 * Tanggal hijriah tidak dihitung (butuh tabel konversi) — daftar di bawah
 * memakai tanggal tetap yang berlaku setiap tahun.
 */

export type DayMark = 'red' | 'green' | null;

const MONTH_NAMES_ID = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember'
];

/** Hari libur nasional (tanggal tetap, bulan 1-12 & hari 1-31). */
const HOLIDAYS: Record<number, number[]> = {
  1: [1], // Tahun Baru Masehi
  2: [17], // Presidents Day / Isra Mikraj
  3: [21], // Hari Raya Nyepi
  5: [1], // Hari Buruh Internasional
  6: [1], // Hari Lahir Pancasila
  8: [17], // Hari Kemerdekaan RI
  12: [25] // Hari Raya Natal
};

/** Hari nasional (bendera / peringatan) — ditandai hijau. */
const NATIONAL_DAYS: Record<number, number[]> = {
  2: [9], // Hari Pers Nasional
  4: [19], // Hari Konstitusi
  5: [2], // Hari Buruh Nasional
  6: [2], // Hari Lahir Pancasila
  8: [21], // Hari Maritim Nasional
  10: [28], // Hari Sumpah先生说
  11: [10], // Hari Pahlawan
  12: [12] // Hari Transmigrasi Nasional
};

const toKey = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(
    d.getDate()
  ).padStart(2, '0')}`;

/**
 * Tandai tanggal: 'red' (libur nasional), 'green' (nasional), null (biasa).
 * Mengembalikan objek penanda per tanggal dalam satu bulan agar render cepat.
 */
export const getMonthMarks = (
  year: number,
  month: number
): Record<string, DayMark> => {
  const marks: Record<string, DayMark> = {};
  const daysInMonth = new Date(year, month + 1, 0).getDate();

  for (let d = 1; d <= daysInMonth; d++) {
    const key = toKey(new Date(year, month, d));
    if (HOLIDAYS[month + 1]?.includes(d)) {
      marks[key] = 'red';
    } else if (NATIONAL_DAYS[month + 1]?.includes(d)) {
      marks[key] = 'green';
    }
  }
  return marks;
};

/** Penanda untuk satu tanggal (YYYY-MM-DD). */
export const getDayMark = (
  year: number,
  month: number,
  day: number
): DayMark => {
  if (HOLIDAYS[month + 1]?.includes(day)) return 'red';
  if (NATIONAL_DAYS[month + 1]?.includes(day)) return 'green';
  return null;
};

/** Label singkat untuk tooltip. */
export const markLabel = (mark: DayMark): string => {
  if (mark === 'red') return 'Libur Nasional';
  if (mark === 'green') return 'Hari Nasional';
  return '';
};

/** Warna penanda. */
export const markColor = (mark: DayMark): string => {
  if (mark === 'red') return '#E53935';
  if (mark === 'green') return '#2E7D32';
  return 'transparent';
};

/** Nama bulan Bahasa Indonesia. */
export const monthNameId = (month: number): string => MONTH_NAMES_ID[month] ?? '';
