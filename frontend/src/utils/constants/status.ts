import type { ReactNode } from 'react';

/**
 * Pemetaan status/label/warna terpusat.
 *
 * Sebelumnya diduplikasi di:
 *  - Dashboard/DashboardAnalytics.tsx (WO_STATUS_LABEL, PIE_COLORS)
 *  - PublicRequests/constants.ts + Detail.tsx + PublicRequestFilterBar.tsx
 *  - public/Request/RequestTrack.tsx + PreventiveTab.tsx (PM)
 *  - DailyReports/index.tsx + public/Request/DailyReportForm.tsx
 *
 * Semua modul konsumen tinggal import dari sini.
 */

export interface StatusMeta {
  label: string;
  color: string;
}

/** Status Work Order (13 nilai, sesuai backend enums.WorkOrderStatusToString). */
export const WO_STATUS: Record<string, StatusMeta> = {
  DRAFT: { label: 'Draf', color: '#94a3b8' },
  APPROVED: { label: 'Disetujui', color: '#2563eb' },
  PLANNED: { label: 'Direncanakan', color: '#0ea5e9' },
  SCHEDULED: { label: 'Dijadwalkan', color: '#0284c7' },
  OPEN: { label: 'Terbuka', color: '#f59e0b' },
  IN_PROGRESS: { label: 'Dikerjakan', color: '#3b82f6' },
  ON_HOLD: { label: 'Tertunda', color: '#f97316' },
  COMPLETE: { label: 'Selesai', color: '#22c55e' },
  VERIFIED: { label: 'Diverifikasi', color: '#16a34a' },
  CLOSED: { label: 'Ditutup', color: '#15803d' },
  REJECTED: { label: 'Ditolak', color: '#dc2626' },
  CANCELLED: { label: 'Dibatalkan', color: '#64748b' }
};

/** Status pengajuan eksternal / public request. */
export const PR_STATUS: Record<string, StatusMeta> = {
  DIAJUKAN: { label: 'Diajukan', color: '#f59e0b' },
  DITINJAU: { label: 'Ditinjau', color: '#0ea5e9' },
  DISETUJUI: { label: 'Disetujui', color: '#2563eb' },
  DIPROSES: { label: 'Diproses', color: '#3b82f6' },
  SELESAI: { label: 'Selesai', color: '#22c55e' },
  DITOLAK: { label: 'Ditolak', color: '#dc2626' },
  DIBATALKAN: { label: 'Dibatalkan', color: '#64748b' }
};

/** Status Preventive Maintenance. */
export const PM_STATUS: Record<string, StatusMeta> = {
  DIPROSES: { label: 'Diproses', color: '#3b82f6' },
  DITINJAU: { label: 'Ditinjau', color: '#0ea5e9' },
  DISETUJUI: { label: 'Disetujui', color: '#2563eb' },
  DIBATALKAN: { label: 'Dibatalkan', color: '#64748b' }
};

/** Tipe item laporan harian. */
export const DAILY_TYPE: Record<string, StatusMeta> = {
  BREAKDOWN: { label: 'Kerusakan', color: '#dc2626' },
  ACTIVITY: { label: 'Pekerjaan', color: '#2563eb' },
  PM: { label: 'Perawatan', color: '#059669' }
};

/** Status item laporan harian. */
export const DAILY_STATUS: Record<string, StatusMeta> = {
  OPEN: { label: 'Open', color: '#dc2626' },
  PENDING: { label: 'Pending', color: '#f59e0b' },
  CLOSE: { label: 'Selesai', color: '#22c55e' }
};

/** Helper: ambil meta dengan fallback aman. */
export const statusMeta = (
  map: Record<string, StatusMeta>,
  status?: string | null,
  fallback: StatusMeta = { label: '—', color: '#94a3b8' }
): StatusMeta => (status ? map[status.toUpperCase()] ?? fallback : fallback);

/** Helper: opsi Select dari pemetaan status. */
export const statusOptions = (
  map: Record<string, StatusMeta>
): { value: string; label: string }[] =>
  Object.entries(map).map(([value, meta]) => ({ value, label: meta.label }));
