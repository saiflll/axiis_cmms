/**
 * Palet warna bersama untuk kalender (Work Order & Todo).
 *
 * - Warna "line"/bar event ditentukan oleh PILAR pekerjaan (6 Pilar CMMS),
 *   sehingga tiap jenis mudah dibedakan sekilas.
 * - Warna "lampu" prioritas dipakai sebagai bolak di kedua ujung bar event,
 *   seperti lampu lalu lintas.
 * - Warna hijau muda dipakai untuk Agenda Internal (To Do).
 * - Warna oranye muda dipakai untuk Agenda Work Order (To Do kategori WO).
 */

import { pillarColor } from './pillars';

export type Priority = 'HIGH' | 'MEDIUM' | 'LOW' | 'NONE';

/** Warna line/bar event berdasarkan pilar pekerjaan. */
export const getTypeColor = (raw?: string | null): string =>
  pillarColor(raw);

/** Warna "lampu" untuk prioritas (dipakai sebagai bolak di ujung line). */
export const PRIORITY_DOT_COLORS: Record<string, string> = {
  HIGH: '#EF4444',
  CRITICAL: '#EF4444',
  URGENT: '#EF4444',
  MEDIUM: '#F59E0B',
  LOW: '#3B82F6',
  NONE: '#94A3B8'
};

export const getPriorityDotColor = (raw?: string | null): string => {
  const key = (raw || 'NONE').toUpperCase().trim();
  return PRIORITY_DOT_COLORS[key] || PRIORITY_DOT_COLORS.NONE;
};

/** Agenda internal (To Do) — hijau muda. */
export const TODO_LINE_COLOR = '#86EFAC';
export const TODO_LINE_BORDER = '#4ADE80';

/** Agenda Work Order (To Do kategori WO) — jingga muda. */
export const WO_TODO_LINE_COLOR = '#FDBA74';
export const WO_TODO_LINE_BORDER = '#FB923C';

/** Warna default event (netral). */
export const DEFAULT_LINE_COLOR = '#94A3B8';
