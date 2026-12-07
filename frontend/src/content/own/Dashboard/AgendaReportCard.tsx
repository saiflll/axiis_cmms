import { useEffect, useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  CircularProgress,
  IconButton,
  Typography
} from '@mui/material';
import api from 'src/utils/api';
import { PILLARS, pillarColor } from 'src/utils/pillars';

interface ReportCardData {
  agendaPreventive: number;
  agendaInternal: number;
  agendaInternalDone: number;
  agendaInternalCompletion: number;
  workOrdersTotal: number;
  workOrdersDone: number;
  workOrdersCompletion: number;
  laborHours: number;
  pmWorkOrders: number;
  pmWorkOrdersDone: number;
  workOrdersByPillar: { code: string; total: number; done: number }[];
}

/**
 * Laporan bulanan Dashboard: mengisi grid area "bulan" dan "selesai".
 *
 * Menampilkan KPI: agenda PM, agenda internal, Work Order, jam kerja, serta
 * penyelesaian Work Order tiap pilar.
 */
export default function AgendaReportCard() {
  const now = new Date();
  const [data, setData] = useState<ReportCardData | null>(null);
  const [cursor, setCursor] = useState({
    y: now.getFullYear(),
    m: now.getMonth()
  });

  useEffect(() => {
    let active = true;
    api
      .get(`agenda/report-card?year=${cursor.y}&month=${cursor.m + 1}`)
      .then((d: any) => {
        if (active) setData(d);
      })
      .catch(() => {
        if (active) setData(null);
      });
    return () => {
      active = false;
    };
  }, [cursor]);

  const monthName = new Date(cursor.y, cursor.m, 1).toLocaleDateString('id-ID', {
    month: 'long',
    year: 'numeric'
  });

  const shift = (delta: number) => {
    setCursor((c) => {
      const d = new Date(c.y, c.m + delta, 1);
      return { y: d.getFullYear(), m: d.getMonth() };
    });
  };

  const metrics = data
    ? [
        {
          label: 'Agenda PM',
          value: data.agendaPreventive,
          hint: `${data.pmWorkOrdersDone}/${data.pmWorkOrders} WO PM selesai`
        },
        {
          label: 'Agenda Internal',
          value: data.agendaInternal,
          hint: `${data.agendaInternalDone} selesai`
        },
        {
          label: 'Work Order',
          value: data.workOrdersTotal,
          hint: `${data.workOrdersDone} selesai`
        },
        {
          label: 'Jam Kerja',
          value: Math.round(data.laborHours * 100) / 100,
          hint: 'jam tercatat bulan ini'
        }
      ]
    : [];

  const loadingText = (
    <Typography variant="body2" color="text.secondary">
      Memuat data...
    </Typography>
  );

  return (
    <>
      <Card variant="outlined" sx={{ gridArea: 'bulan', borderRadius: 2, minWidth: 0 }}>
        <CardContent sx={{ p: 2, '&:last-child': { pb: 2 } }}>
          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <Typography variant="subtitle1" sx={{ fontWeight: 600 }}>
              {monthName}
            </Typography>
            <Box>
              <IconButton size="small" aria-label="Bulan sebelumnya" onClick={() => shift(-1)}>
                ‹
              </IconButton>
              <IconButton size="small" aria-label="Bulan berikutnya" onClick={() => shift(1)}>
                ›
              </IconButton>
            </Box>
          </Box>

          {!data ? (
            loadingText
          ) : (
            <Box
              sx={{
                display: 'grid',
                gap: 1,
                gridTemplateColumns: {
                  xs: 'repeat(2, minmax(0, 1fr))',
                  sm: 'repeat(4, minmax(0, 1fr))'
                }
              }}
            >
              {metrics.map((m) => (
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
          )}
        </CardContent>
      </Card>

      <Card variant="outlined" sx={{ gridArea: 'selesai', borderRadius: 2, minWidth: 0 }}>
        <CardContent sx={{ p: 2, '&:last-child': { pb: 2 } }}>
          <Typography variant="subtitle1" sx={{ fontWeight: 600, mb: 2 }}>
            Penyelesaian WO
          </Typography>
          {!data ? (
            loadingText
          ) : data.workOrdersByPillar.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Belum ada Work Order pada bulan ini.
            </Typography>
          ) : (
            <Box
              sx={{
                display: 'grid',
                gap: 1,
                gridTemplateColumns: 'repeat(auto-fit, minmax(84px, 1fr))'
              }}
            >
              {data.workOrdersByPillar.map((p) => (
                <Ring
                  key={p.code}
                  label={PILLARS.find((x) => x.code === p.code)?.name ?? p.code}
                  color={pillarColor(p.code)}
                  done={p.done}
                  total={p.total}
                />
              ))}
            </Box>
          )}
        </CardContent>
      </Card>
    </>
  );
}

function Ring({
  label,
  color,
  done,
  total
}: {
  label: string;
  color: string;
  done: number;
  total: number;
}) {
  const pct = total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 0;
  return (
    <Box sx={{ textAlign: 'center' }}>
      <Box sx={{ position: 'relative', display: 'inline-flex' }}>
        <CircularProgress
          variant="determinate"
          value={100}
          size={76}
          thickness={5}
          sx={{ color: `${color}22` }}
        />
        <CircularProgress
          variant="determinate"
          value={pct}
          size={76}
          thickness={5}
          sx={{ color, position: 'absolute', left: 0 }}
        />
        <Box
          sx={{
            position: 'absolute',
            inset: 0,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center'
          }}
        >
          <Typography variant="subtitle2" sx={{ fontWeight: 700 }}>
            {pct}%
          </Typography>
        </Box>
      </Box>
      <Typography variant="caption" display="block" sx={{ fontWeight: 600 }}>
        {label}
      </Typography>
      <Typography variant="caption" color="text.secondary">
        {done}/{total} selesai
      </Typography>
    </Box>
  );
}