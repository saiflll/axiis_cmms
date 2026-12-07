import { useState } from 'react';
import {
  Box, Button, Container, Paper, Table, TableBody, TableCell,
  TableHead, TableRow, Typography, Alert
} from '@mui/material';
import api from 'src/utils/api';

// PurchaseRequestPreview: preview dokumen Purchase Request dari daftar
// sparepart yang stoknya menipis, ala live preview FRM-ENG-006.
// Tinggal print — tidak ada alur approval.
export default function PurchaseRequestPreview() {
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const today = new Date().toLocaleDateString('id-ID', {
    day: 'numeric', month: 'long', year: 'numeric'
  });

  const load = async () => {
    setLoading(true); setError('');
    try {
      const d: any = await api.get('part-transactions/low-stock');
      const list = Array.isArray(d) ? d : d.content || [];
      setItems(list);
    } catch (e: any) {
      setError(e.message || 'Gagal memuat data.');
    } finally {
      setLoading(false);
    }
  };

  useState(() => { load(); });

  const prNo = `PR/${new Date().getFullYear()}/${String(new Date().getMonth() + 1).padStart(2, '0')}/${Date.now().toString().slice(-4)}`;

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
        <Typography variant="h5">Purchase Request — Preview</Typography>
        <Box sx={{ display: 'flex', gap: 1 }}>
          <Button variant="outlined" onClick={load} disabled={loading}>Muat Ulang</Button>
          <Button variant="contained" onClick={() => window.print()}>Cetak / Print</Button>
        </Box>
      </Box>
      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
      <Paper sx={{ p: 4 }} className="pr-doc">
        <style>{`
          @media print {
            body * { visibility: hidden; }
            .pr-doc, .pr-doc * { visibility: visible; }
            .pr-doc { position: absolute; left: 0; top: 0; width: 100%; box-shadow: none !important; }
          }
        `}</style>
        <Typography variant="h6" align="center" gutterBottom>
          PURCHASE REQUEST — PERMINTAAN PEMBELIAN SPAREPART
        </Typography>
        <Typography variant="body2" align="center" color="text.secondary" gutterBottom>
          No: {prNo} &nbsp;|&nbsp; Tanggal: {today}
        </Typography>
        {items.length === 0 ? (
          <Alert severity="info" sx={{ mt: 2 }}>
            {loading ? 'Memuat...' : 'Tidak ada sparepart dengan stok menipis.'}
          </Alert>
        ) : (
          <Table sx={{ mt: 2 }}>
            <TableHead>
              <TableRow>
                <TableCell>No</TableCell>
                <TableCell>Nama Part</TableCell>
                <TableCell>Satuan</TableCell>
                <TableCell align="right">Stok Saat Ini</TableCell>
                <TableCell align="right">Stok Minimum</TableCell>
                <TableCell>Keterangan</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {items.map((it: any, i: number) => (
                <TableRow key={it.id || i}>
                  <TableCell>{i + 1}</TableCell>
                  <TableCell>{it.name}</TableCell>
                  <TableCell>{it.unit || '-'}</TableCell>
                  <TableCell align="right">{it.quantity}</TableCell>
                  <TableCell align="right">{it.min_quantity ?? it.minQuantity ?? '-'}</TableCell>
                  <TableCell>Stok menipis</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 6 }}>
          <Box sx={{ textAlign: 'center', minWidth: 160 }}>
            <Typography variant="body2" color="text.secondary">Dibuat oleh</Typography>
            <Box sx={{ height: 60 }} />
            <Typography variant="body2">( ........................ )</Typography>
          </Box>
          <Box sx={{ textAlign: 'center', minWidth: 160 }}>
            <Typography variant="body2" color="text.secondary">Disetujui</Typography>
            <Box sx={{ height: 60 }} />
            <Typography variant="body2">( ........................ )</Typography>
          </Box>
        </Box>
      </Paper>
    </Container>
  );
}
