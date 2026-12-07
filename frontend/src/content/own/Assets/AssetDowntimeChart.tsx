import { useEffect, useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert,
  TextField,
  Button
} from '@mui/material';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  ReferenceLine
} from 'recharts';
import api from 'src/utils/api';

// AssetDowntimeChart: grafik downtime per mesin per periode.
// Dipasang di detail aset — memakai POST /analytics/assets/downtimes.
interface Props {
  assetId: number;
  assetName?: string;
}

function toISODate(d: Date): string {
  return d.toISOString().slice(0, 10);
}

export default function AssetDowntimeChart({ assetId, assetName }: Props) {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [rows, setRows] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const end = new Date();
  const start0 = new Date();
  start0.setDate(start0.getDate() - 90);
  const [start, setStart] = useState(toISODate(start0));
  const [endS, setEndS] = useState(toISODate(end));

  const load = async () => {
    setLoading(true);
    setError('');
    try {
      const d: any = await api.post('analytics/assets/downtimes', {
        startDate: start,
        endDate: endS,
        assetId
      });
      // respons: {total, downtimes: [{assetId, assetName, count, ...}]} atau array
      const list = Array.isArray(d) ? d : d.downtimes || d.items || d.content || [];
      const mine = list.filter((x: any) => String(x.assetId) === String(assetId));
      const data = (mine.length ? mine : list).map((x: any, i: number) => ({
        name: x.assetName || x.name || assetName || `Mesin ${x.assetId ?? i + 1}`,
        downtime: Number(x.downtimeHours ?? x.totalHours ?? x.count ?? 0),
        kejadian: Number(x.count ?? x.total ?? 0)
      }));
      setRows(data);
      setTotal(data.reduce((s: number, r: any) => s + r.downtime, 0));
    } catch (e: any) {
      setError(e?.message || 'Gagal memuat downtime.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [assetId]);

  const avg = rows.length ? total / rows.length : 0;

  return (
    <Card sx={{ mt: 3 }}>
      <CardContent>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1, flexWrap: 'wrap', gap: 1 }}>
          <Typography variant="h6" sx={{ fontWeight: 600 }}>
            Downtime {assetName ? `— ${assetName}` : 'Mesin'}
          </Typography>
          <Box sx={{ display: 'flex', gap: 1, alignItems: 'center' }}>
            <TextField
              type="date"
              size="small"
              label="Dari"
              value={start}
              onChange={(e) => setStart(e.target.value)}
              InputLabelProps={{ shrink: true }}
            />
            <TextField
              type="date"
              size="small"
              label="Sampai"
              value={endS}
              onChange={(e) => setEndS(e.target.value)}
              InputLabelProps={{ shrink: true }}
            />
            <Button variant="outlined" size="small" onClick={load}>
              Tampilkan
            </Button>
          </Box>
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          Total downtime periode ini: <strong>{total.toFixed(1)} jam</strong>
          {rows.length > 1 && (
            <> &nbsp;|&nbsp; Rata-rata: <strong>{avg.toFixed(1)} jam</strong></>
          )}
        </Typography>
        {error && <Alert severity="warning" sx={{ mb: 2 }}>{error}</Alert>}
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
            <CircularProgress />
          </Box>
        ) : rows.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            Belum ada data downtime pada periode ini.
          </Typography>
        ) : (
          <ResponsiveContainer width="100%" height={280}>
            <BarChart data={rows} margin={{ top: 8, right: 8, left: -8, bottom: 40 }}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="name" angle={-25} textAnchor="end" interval={0} tick={{ fontSize: 11 }} />
              <YAxis label={{ value: 'Jam', angle: -90, position: 'insideLeft' }} />
              <Tooltip
                formatter={(value: any, name: any) =>
                  name === 'downtime' ? [`${value} jam`, 'Downtime'] : [value, 'Kejadian']
                }
              />
              <ReferenceLine y={avg} stroke="#ef4444" strokeDasharray="4 4" label="Rata-rata" />
              <Bar dataKey="downtime" name="Downtime (jam)" fill="#f59e0b" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  );
}
