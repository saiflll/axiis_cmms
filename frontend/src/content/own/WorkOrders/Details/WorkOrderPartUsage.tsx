import { useEffect, useState } from 'react';
import {
  Box,
  Chip,
  CircularProgress,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography
} from '@mui/material';
import api from 'src/utils/api';

// WorkOrderPartUsage: daftar transaksi stok sparepart (IN/OUT) yang
// dikaitkan dengan Work Order ini lewat field "Work Order" pada form
// Barang Keluar. Read-only — pemakaian dicatat di halaman Barang Keluar.
export default function WorkOrderPartUsage({ workOrderId }: { workOrderId: number }) {
  const [rows, setRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const d: any = await api.post('part-transactions/search', {
          workOrderId,
          limit: 100
        });
        if (active) setRows(d.content || []);
      } catch {
        if (active) setRows([]);
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [workOrderId]);

  if (loading) {
    return (
      <Stack width={'100%'} alignItems={'center'}>
        <CircularProgress />
      </Stack>
    );
  }

  if (rows.length === 0) {
    return (
      <Typography variant="body2" color="text.secondary">
        Belum ada sparepart yang keluar untuk Work Order ini. Catat pemakaian di
        halaman Barang Keluar dan pilih Work Order ini.
      </Typography>
    );
  }

  return (
    <Box sx={{ overflowX: 'auto' }}>
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Waktu</TableCell>
            <TableCell>Sparepart</TableCell>
            <TableCell align="right">Jumlah</TableCell>
            <TableCell>Tipe</TableCell>
            <TableCell>Tujuan / Ket.</TableCell>
            <TableCell>Pengambil</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {rows.map((r: any) => (
            <TableRow key={r.id}>
              <TableCell sx={{ whiteSpace: 'nowrap' }}>
                {new Date(r.createdAt).toLocaleString('id-ID', {
                  day: '2-digit',
                  month: 'short',
                  hour: '2-digit',
                  minute: '2-digit'
                })}
              </TableCell>
              <TableCell>{r.partName}</TableCell>
              <TableCell align="right">{r.quantity}</TableCell>
              <TableCell>
                <Chip
                  size="small"
                  label={r.type}
                  color={r.type === 'IN' ? 'success' : 'warning'}
                />
              </TableCell>
              <TableCell>{r.destination || r.notes || '-'}</TableCell>
              <TableCell>{r.pickerName || '-'}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Box>
  );
}
