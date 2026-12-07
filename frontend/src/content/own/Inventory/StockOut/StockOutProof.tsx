import { useEffect, useState,  } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box, Button, Card, CardContent, Typography, Grid, Chip, Divider,
  CircularProgress, Alert
} from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import api from 'src/utils/api';
import useTitle from 'src/hooks/useTitle';

// StockOutProof: halaman bukti satu transaksi stok (target QR pada kartu
// Barang Keluar). Menampilkan part, jumlah, tujuan, pengambil, foto, dan
// Work Order terkait (bila ada).
export default function StockOutProof() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [tx, setTx] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useTitle('Bukti Transaksi Stok');
    (async () => {
      try {
        const d: any = await api.get(`part-transactions/${id}`);
        setTx(d);
      } catch (e: any) {
        setError(e?.message || 'Transaksi tidak ditemukan.');
      } finally {
        setLoading(false);
      }
    })();

  if (loading) return <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box>;

  return (
    <Box sx={{ p: { xs: 2, md: 3 }, maxWidth: 720, mx: 'auto' }}>
      <Button startIcon={<ArrowBackIcon />} onClick={() => navigate('/app/stock-transactions')}
        sx={{ mb: 2 }}>
        Kembali
      </Button>
      {error && <Alert severity="error">{error}</Alert>}
      {tx && (
        <Card sx={{ borderLeft: `4px solid ${tx.type === 'IN' ? '#10b981' : '#f59e0b'}` }}>
          <CardContent>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <Chip label={tx.type} color={tx.type === 'IN' ? 'success' : 'warning'} size="small" />
              <Typography variant="caption" color="text.secondary">
                {new Date(tx.createdAt).toLocaleString('id-ID')}
              </Typography>
            </Box>
            <Typography variant="h5" sx={{ mt: 1, fontWeight: 700 }}>
              {tx.partName}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
              Transaksi #{tx.id}
            </Typography>
            <Divider sx={{ my: 1.5 }} />
            <Grid container spacing={1}>
              <Grid item xs={4}><Typography variant="body2" color="text.secondary">Jumlah</Typography></Grid>
              <Grid item xs={8}><Typography variant="body2"><b>{tx.quantity}</b></Typography></Grid>
              <Grid item xs={4}><Typography variant="body2" color="text.secondary">Tujuan</Typography></Grid>
              <Grid item xs={8}><Typography variant="body2">{tx.destination || '-'}</Typography></Grid>
              <Grid item xs={4}><Typography variant="body2" color="text.secondary">Pengambil</Typography></Grid>
              <Grid item xs={8}><Typography variant="body2">{tx.pickerName || '-'}</Typography></Grid>
              {tx.workOrderId && (
                <>
                  <Grid item xs={4}><Typography variant="body2" color="text.secondary">Work Order</Typography></Grid>
                  <Grid item xs={8}>
                    <Typography variant="body2">WO-{tx.workOrderId}</Typography>
                  </Grid>
                </>
              )}
              <Grid item xs={4}><Typography variant="body2" color="text.secondary">Keterangan</Typography></Grid>
              <Grid item xs={8}><Typography variant="body2">{tx.notes || '-'}</Typography></Grid>
            </Grid>
            {tx.photoUrl && (
              <Box sx={{ mt: 2 }}>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 0.5 }}>
                  Foto bukti
                </Typography>
                <img src={tx.photoUrl} alt="bukti"
                  style={{ maxWidth: '100%', maxHeight: 360, borderRadius: 8 }} />
              </Box>
            )}
          </CardContent>
        </Card>
      )}
    </Box>
  );
}
