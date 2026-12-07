/**
 * Format tanggal terpusat (Bahasa Indonesia).
 *
 * Menggantikan:
 *  - `fmt` di Todos/index.tsx
 *  - `fmtLocal` di WorkOrders/Calendar/index.tsx
 *  - `.toISOString().slice(0, 10)` (bergeser 1 hari di zona UTC+7)
 *  - 13+ pemanggilan `toLocaleDateString('id-ID', ...)` yang tersebar
 */

const pad = (n: number) => String(n).padStart(2, '0');

/** Date → "YYYY-MM-DD" berdasarkan waktu LOKAL (aman untuk WIB). */
export const toYMD = (d: Date): string =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** "YYYY-MM-DD" | Date → string tanggal lokal. */
export const toLocalDate = (value: string | Date): Date => {
  if (value instanceof Date) return value;
  return new Date(`${value.slice(0, 10)}T00:00:00`);
};

/** Format tanggal pendek: "23 Nov 2026". */
export const formatDateShort = (value: string | Date): string =>
  toLocalDate(value).toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  });

/** Format tanggal tanpa hari: "23 November 2026". */
export const formatDateNumericLong = (value: string | Date): string =>
  toLocalDate(value).toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  });

/** Format tabel: "Sen, 23 Nov 2026". */
export const formatDateTable = (value: string | Date): string =>
  toLocalDate(value).toLocaleDateString('id-ID', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  });

/** Format tanggal lengkap: "Senin, 23 November 2026". */
export const formatDateLong = (value: string | Date): string =>
  toLocalDate(value).toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  });

/** Format tanggal + jam: "23 Nov 2026, 14:30". */
export const formatDateTime = (value: string | Date): string =>
  toLocalDate(value).toLocaleString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  });

/** Tanggal hari ini sebagai "YYYY-MM-DD". */
export const todayYMD = (): string => toYMD(new Date());

/** Ambil bagian tanggal dari string ISO/DB tanpa konversi UTC. */
export const ymd = (value?: string | null): string => (value || '').slice(0, 10);
