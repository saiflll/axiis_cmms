/** Konstanta bersama untuk halaman Pengajuan Eksternal (Public Request). */

export interface PublicRequestRow {
  id: number;
  customId?: string;
  type: string;
  requesterName: string;
  requesterDept?: string | null;
  requesterPosition?: string | null;
  requesterContact?: string | null;
  description: string;
  symptoms?: string | null;
  urgency: string;
  assetId?: number | null;
  assetName?: string | null;
  location?: string | null;
  status: string;
  estimateDate?: string | null;
  estimateDuration?: number | null;
  assignedTo?: number | null;
  workOrderId?: number | null;
  companyId: number;
  createdAt: string;
  updatedAt: string;
  suggestedAction?: string | null;
  planTime?: string | null;
  executorBossPosition?: string | null;
  preventiveStatus?: string | null;
  signedDocUrl?: string | null;
}

export const PR_STATUS_LABEL: Record<string, string> = {
  DIAJUKAN: 'Diajukan',
  DIVERIFIKASI: 'Diverifikasi',
  DIRENCANAKAN: 'Direncanakan',
  DIKONVERSI: 'Dikonversi',
  SELESAI: 'Selesai',
  DITUTUP: 'Ditutup',
  DITOLAK: 'Ditolak',
  DIBATALKAN: 'Dibatalkan'
};

/** Mapping status pengajuan -> status visual (StatusDot). */
export const PR_STATUS_VISUAL: Record<string, string> = {
  DIAJUKAN: 'PENDING',
  DIVERIFIKASI: 'PLANNED',
  DIRENCANAKAN: 'SCHEDULED',
  DIKONVERSI: 'IN_PROGRESS',
  SELESAI: 'COMPLETE',
  DITUTUP: 'CLOSED',
  DITOLAK: 'REJECTED',
  DIBATALKAN: 'CANCELLED'
};

export const PR_TYPE_LABEL: Record<string, string> = {
  CORRECTIVE: 'Corrective',
  SUPPORT: 'Support',
  WO: 'Work Order',
  MAINTENANCE: 'Maintenance',
  FABRIKASI: 'Fabrikasi',
  IMPROVISASI: 'Improvisasi'
};

export const PR_URGENCY_LABEL: Record<string, string> = {
  NORMAL: 'Normal',
  MENDESAK: 'Mendesak',
  KRITIS: 'Kritis'
};

/** Warna chip urgency. */
export const PR_URGENCY_COLOR: Record<string, 'error' | 'warning' | 'default'> = {
  KRITIS: 'error',
  MENDESAK: 'warning',
  NORMAL: 'default'
};
