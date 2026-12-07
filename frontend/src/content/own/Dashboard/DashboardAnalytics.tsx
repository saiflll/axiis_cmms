import { ReactNode, useEffect, useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert
} from '@mui/material';
import {
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  Legend
} from 'recharts';
import api from 'src/utils/api';

const WO_STATUS_LABEL: Record<string, string> = {
  DRAFT: 'Draft',
  APPROVED: 'Disetujui',
  PLANNED: 'Direncanakan',
  SCHEDULED: 'Dijadwalkan',
  OPEN: 'Terbuka',
  IN_PROGRESS: 'Dikerjakan',
  ON_HOLD: 'Ditahan',
  COMPLETE: 'Selesai',
  VERIFIED: 'Diverifikasi',
  CLOSED: 'Ditutup',
  REJECTED: 'Ditolak',
  CANCELLED: 'Dibatalkan'
};

const WO_STATUS_INT: Record<string, number> = {
  OPEN: 0, IN_PROGRESS: 1, ON_HOLD: 2, COMPLETE: 3,
  DRAFT: 4, APPROVED: 5, PLANNED: 6, SCHEDULED: 7,
  VERIFIED: 8, CLOSED: 9, REJECTED: 10, CANCELLED: 11
};

const PIE_COLORS = [
  '#3b82f6', '#8b5cf6', '#06b6d4', '#10b981', '#f59e0b',
  '#ef4444', '#ec4899', '#6366f1', '#14b8a6', '#f97316',
  '#84cc16', '#a855f7'
];

function fmtDays(v: number | null | undefined): string {
  if (v == null || isNaN(v) || v <= 0) return '-';
  if (v < 1) return `${Math.round(v * 24)} jam`;
  if (v < 30) return `${v.toFixed(1)} hari`;
  return `${(v / 30).toFixed(1)} bln`;
}

// fmtHours: MTTR dihitung dalam jam (rata-rata durasi downtime).
function fmtHours(v: number | null | undefined): string {
  if (v == null || isNaN(v) || v <= 0) return '-';
  if (v < 24) return `${v.toFixed(1)} jam`;
  return `${(v / 24).toFixed(1)} hari`;
}

export default function DashboardAnalytics() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [mttr, setMttr] = useState<number | null>(null);
  const [mtbf, setMtbf] = useState<number | null>(null);
  const [downtimeCount, setDowntimeCount] = useState(0);
  const [woByStatus, setWoByStatus] = useState<any[]>([]);
  const [totalWO, setTotalWO] = useState(0);

  useEffect(() => {
    (async () => {
      try {
        const [mt, ws] = await Promise.all([
          api.get('analytics/assets/meantimes').catch(() => null),
          // Semua WO non-archived (bukan hanya 30 hari terakhir) agar status
          // DRAFT/APPROVED/... yang dibuat dari aplikasi ikut terhitung.
          api
            .post('analytics/work-orders/incomplete/statuses', {
              start: '2000-01-01T00:00:00Z'
            })
            .catch(() => null)
        ]);
        // meantimes: {betweenDowntimes (hari), betweenMaintenances (hari),
        //             mttrHours (jam), downtimeCount}
        if (mt) {
          const d: any = mt;
          // MTBF = rata-rata jeda antar kerusakan (hari)
          setMtbf(d?.betweenDowntimes ?? null);
          // MTTR = rata-rata lama perbaikan = rata-rata durasi downtime (jam)
          setMttr(d?.mttrHours ?? null);
          setDowntimeCount(Number(d?.downtimeCount) || 0);
        }
        if (ws) {
          const w: any = ws;
          const rows = Object.entries(WO_STATUS_INT).map(([label, intVal]) => {
            // backend mengembalikan kunci numerik ("0".."11") + kunci legacy
            const key = label.toLowerCase().replace('_', '');
            const count =
              (w as any)[intVal] ?? (w as any)[key] ??
              (w as any)[label] ?? 0;
            return { name: WO_STATUS_LABEL[label] || label, value: Number(count) || 0, key: label };
          }).filter((r) => r.value > 0);
          setWoByStatus(rows);
          setTotalWO(
            w.total != null
              ? Number(w.total)
              : rows.reduce((s, r) => s + r.value, 0)
          );
        }
      } catch (e: any) {
        setError(e?.message || 'Gagal memuat analytics.');
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  const card = (area: string, title: string, body: ReactNode) => (
    <Card variant="outlined" sx={{ gridArea: area, borderRadius: 2, minWidth: 0 }}>
      <CardContent sx={{ p: 2, '&:last-child': { pb: 2 } }}>
        <Typography variant="subtitle1" sx={{ fontWeight: 600, mb: 1 }}>
          {title}
        </Typography>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', p: 2 }}>
            <CircularProgress size={24} />
          </Box>
        ) : (
          body
        )}
      </CardContent>
    </Card>
  );

  const reliability = [
    { label: 'MTTR', value: fmtHours(mttr), hint: 'lama perbaikan' },
    { label: 'MTBF', value: fmtDays(mtbf), hint: 'jeda kerusakan' }
  ];

  return (
    <>
      {card(
        'andal',
        'Keandalan',
        <>
          {error && (
            <Alert severity="warning" sx={{ mb: 1 }}>
              {error}
            </Alert>
          )}
          <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1 }}>
            {reliability.map((m) => (
              <Box key={m.label}>
                <Typography variant="caption" color="text.secondary" display="block">
                  {m.label}
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 700 }}>
                  {m.value}
                </Typography>
                <Typography variant="caption" color="text.secondary" display="block">
                  {m.hint}
                </Typography>
              </Box>
            ))}
          </Box>
          {downtimeCount === 0 && (
            <Typography variant="caption" color="text.secondary">
              Belum ada downtime tercatat.
            </Typography>
          )}
        </>
      )}

      {card(
        'status',
        'Status Work Order',
        woByStatus.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            Belum ada data.
          </Typography>
        ) : (
          <>
            <ResponsiveContainer width="100%" height={200}>
              <PieChart>
                <Pie
                  data={woByStatus}
                  dataKey="value"
                  nameKey="name"
                  innerRadius={52}
                  outerRadius={80}
                >
                  {woByStatus.map((r) => (
                    <Cell key={r.key} fill={PIE_COLORS[WO_STATUS_INT[r.key]]} />
                  ))}
                </Pie>
                <Tooltip />
                <Legend
                  layout="vertical"
                  align="right"
                  verticalAlign="middle"
                  wrapperStyle={{ fontSize: 12 }}
                  formatter={(name: string) =>
                    `${name} (${woByStatus.find((r) => r.name === name)?.value ?? 0})`
                  }
                />
              </PieChart>
            </ResponsiveContainer>
            <Typography variant="body2" color="text.secondary" align="center">
              Total {totalWO} work order (non-arsip)
            </Typography>
          </>
        )
      )}
    </>
  );
}