import React from 'react';
import { Box, Tooltip, Typography } from '@mui/material';
import { getPillar } from '../../../utils/pillars';

// ---------------------------------------------------------------------------
// 1. SignalPriority: Indikator urgensi 3 sinyal (biru kurang, penuh saat merah)
// ---------------------------------------------------------------------------
interface SignalPriorityProps {
  priority: string | null | undefined;
}

export const SignalPriority: React.FC<SignalPriorityProps> = ({ priority }) => {
  const p = (priority || 'NONE').toUpperCase();

  // Konfigurasi 3 bar:
  // LOW: 1 bar biru aktif, bar 2-3 redup
  // MEDIUM: 2 bar aktif (biru/amber), bar 3 redup
  // HIGH: 3 bar penuh aktif warna merah!
  let activeBars = 0;
  let activeColor = '#94a3b8'; // abu-abu default
  let label = 'Prioritas: Tidak Ada';

  if (p === 'LOW') {
    activeBars = 1;
    activeColor = '#0284c7'; // Biru
    label = 'Prioritas: Rendah (1/3)';
  } else if (p === 'MEDIUM') {
    activeBars = 2;
    activeColor = '#0284c7'; // Biru sedang / oranye
    label = 'Prioritas: Sedang (2/3)';
  } else if (p === 'HIGH' || p === 'CRITICAL' || p === 'URGENT') {
    activeBars = 3;
    activeColor = '#dc2626'; // Merah penuh!
    label = 'Prioritas: Tinggi (3/3 Penuh)';
  }

  // Bar non-aktif dibuat sedikit lebih gelap agar tetap terlihat di atas
  // latar abu-abu muda (mis. tombol filter compact di toolbar kalender).
  const inactiveColor = '#cbd5e1';

  return (
    <Tooltip title={label} arrow placement="top">
      <Box
        component="span"
        sx={{
          display: 'inline-flex',
          alignItems: 'flex-end',
          gap: '2.5px',
          height: 16,
          px: 0.5,
          py: 0.2,
          cursor: 'help'
        }}
      >
        {/* Bar 1 (Tinggi 6px) */}
        <Box
          component="span"
          sx={{
            width: 3.5,
            height: 6,
            borderRadius: '1.5px',
            bgcolor: activeBars >= 1 ? activeColor : inactiveColor,
            transition: 'all 0.2s'
          }}
        />
        {/* Bar 2 (Tinggi 10px) */}
        <Box
          component="span"
          sx={{
            width: 3.5,
            height: 10,
            borderRadius: '1.5px',
            bgcolor: activeBars >= 2 ? activeColor : inactiveColor,
            transition: 'all 0.2s'
          }}
        />
        {/* Bar 3 (Tinggi 14px) */}
        <Box
          component="span"
          sx={{
            width: 3.5,
            height: 14,
            borderRadius: '1.5px',
            bgcolor: activeBars >= 3 ? activeColor : inactiveColor,
            transition: 'all 0.2s'
          }}
        />
      </Box>
    </Tooltip>
  );
};

// ---------------------------------------------------------------------------
// 2. WOTypeBadge: Huruf C (Corrective), M (Maintenance), F (Fabrikasi), dst.
// ---------------------------------------------------------------------------
interface WOTypeBadgeProps {
  woType?: string | null;
  title?: string | null;
  categoryName?: string | null;
}

/**
 * Badge Pilar Pekerjaan (6 Pilar CMMS).
 *
 * Tampil sebagai satu huruf di dalam lingkaran dengan border warna signature
 * pilar. Keterangan lengkap (nama, cakupan, pengelola) muncul saat hover.
 */
export const PillarBadge: React.FC<{
  woType?: string | null;
  title?: string;
  categoryName?: string;
  size?: number;
  /** Warna ring badge (mis. putih saat latar biru solid). */
  ring?: string;
}> = ({ woType, title, categoryName, size = 24, ring }) => {
  const raw =
    woType ||
    categoryName ||
    (title?.startsWith('[') ? title.split(']')[0].replace('[', '') : '') ||
    'CORRECTIVE';

  const pillar = getPillar(raw);
  const color = pillar.color;

  return (
    <Tooltip
      arrow
      placement="top"
      title={
        <Box sx={{ maxWidth: 300 }}>
          <Typography variant="body2" sx={{ fontWeight: 800 }}>
            {pillar.name}
          </Typography>
          <Typography variant="caption" display="block">
            {pillar.description}
          </Typography>
          <Typography variant="caption" display="block" sx={{ mt: 0.5 }}>
            Pengelola: {pillar.owner}
          </Typography>
          {pillar.examples.length > 0 && (
            <Typography variant="caption" display="block" sx={{ mt: 0.5 }}>
              Contoh: {pillar.examples.join(', ')}
            </Typography>
          )}
        </Box>
      }
    >
      <Box
        component="span"
        sx={{
          alignItems: 'center',
          bgcolor: 'transparent',
          border: `2px solid ${ring || color}`,
          borderRadius: '50%',
          color: ring ? '#fff' : color,
          display: 'inline-flex',
          fontFamily: 'monospace, sans-serif',
          fontSize: size > 24 ? 13 : 12,
          fontWeight: 800,
          height: size,
          justifyContent: 'center',
          lineHeight: 1,
          transition: 'transform 0.15s ease, background-color 0.15s ease',
          width: size,
          cursor: 'help',
          '&:hover': {
            bgcolor: `${color}1a`,
            transform: 'scale(1.12)'
          }
        }}
      >
        {pillar.short}
      </Box>
    </Tooltip>
  );
};

// ---------------------------------------------------------------------------
// 3. StatusDot: Cukup bulatan warna saja + tooltip status agar compact & rapi
// ---------------------------------------------------------------------------
interface StatusDotProps {
  status: string | null | undefined;
  /** Diameter bulat (px). Default 11. */
  size?: number;
  /** Warna ring di sekeliling titik (mis. putih saat latar biru solid). */
  ring?: string;
}

export const StatusDot: React.FC<StatusDotProps> = ({
  status,
  size = 11,
  ring
}) => {
  const s = (status || 'OPEN').toUpperCase();

  let dotColor = '#94a3b8'; // Slate default
  let label = s;

  switch (s) {
    case 'OPEN':
      dotColor = '#3b82f6'; // Biru
      label = 'Terbuka (Open)';
      break;
    case 'IN_PROGRESS':
      dotColor = '#06b6d4'; // Cyan
      label = 'Sedang Dikerjakan (In Progress)';
      break;
    case 'ON_HOLD':
      dotColor = '#f59e0b'; // Amber
      label = 'Ditunda (On Hold)';
      break;
    case 'COMPLETE':
      dotColor = '#10b981'; // Hijau
      label = 'Selesai (Complete)';
      break;
    case 'DRAFT':
      dotColor = '#64748b'; // Abu-abu
      label = 'Draf (Draft)';
      break;
    case 'APPROVED':
      dotColor = '#6366f1'; // Indigo
      label = 'Disetujui (Approved)';
      break;
    case 'PENDING':
      dotColor = '#f97316'; // Oranye (menunggu approval)
      label = 'Menunggu Persetujuan (Pending)';
      break;
    case 'PLANNED':
      dotColor = '#8b5cf6'; // Ungu
      label = 'Direncanakan (Planned)';
      break;
    case 'SCHEDULED':
      dotColor = '#a855f7'; // Ungu cerah
      label = 'Terjadwal (Scheduled)';
      break;
    case 'VERIFIED':
    case 'CLOSED':
      dotColor = '#059669'; // Hijau tua
      label = 'Ditutup / Terverifikasi';
      break;
    case 'REJECTED':
      dotColor = '#ef4444'; // Merah
      label = 'Ditolak (Rejected)';
      break;
    case 'CANCELLED':
      dotColor = '#dc2626'; // Merah gelap
      label = 'Dibatalkan (Cancelled)';
      break;
    default:
      dotColor = '#94a3b8';
      label = s;
  }

  return (
    <Tooltip title={label} arrow placement="top">
      <Box
        component="span"
        sx={{
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          width: 20,
          height: 20,
          cursor: 'help'
        }}
      >
        <Box
          component="span"
          sx={{
            width: size,
            height: size,
            borderRadius: '50%',
            bgcolor: dotColor,
            // Ring putih dipakai saat tombol filter aktif (latar biru solid)
            // supaya warna status tetap terbaca.
            boxShadow: ring
              ? `0 0 0 2px ${ring}`
              : `0 0 0 ${Math.max(2, size * 0.22)}px ${dotColor}33`,
            cursor: 'help',
            transition: 'transform 0.15s ease',
            '&:hover': {
              transform: 'scale(1.25)'
            }
          }}
        />
      </Box>
    </Tooltip>
  );
};
