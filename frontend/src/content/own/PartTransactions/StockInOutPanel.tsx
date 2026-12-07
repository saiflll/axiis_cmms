import { useEffect, useState,  } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box, Button, Card, CardContent, Typography, Grid, TextField, MenuItem,
  Table, TableBody, TableCell, TableHead, TableRow, Alert, CircularProgress,
  IconButton, Chip, Avatar
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import SendIcon from '@mui/icons-material/Send';
import Inventory2TwoToneIcon from '@mui/icons-material/Inventory2TwoTone';
import api from 'src/utils/api';
import useTitle from 'src/hooks/useTitle';

// StockInOutPanel: halaman "Transaksi Stok" — khusus BARANG MASUK (IN).
// Barang keluar punya halaman sendiri (Barang Keluar) karena wajib
// tujuan + nama pengambil + foto bukti, jadi tidak digabung di sini.
// - KIRI: tombol "Kirim" di ATAS, form input + draft item
// - KANAN: riwayat lengkap IN & OUT (pengambil, jam, foto, part, qty, tujuan)
export default function StockInOutPanel() {
  useTitle('Transaksi Stok');
  const navigate = useNavigate();

  const [parts, setParts] = useState<any[]>([]);
  const [history, setHistory] = useState<any[]>([]);
  const [drafts, setDrafts] = useState<any[]>([]);
  const [row, setRow] = useState({ partId: '', quantity: '', notes: '' });
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const load = async () => {
    try {
      const [p, h]: any[] = await Promise.all([
        api.post('parts/search', { page: 1, pageSize: 500 }),
        api.post('part-transactions/search', { limit: 100 })
      ]);
      setParts(p.content || p || []);
      setHistory(h.content || []);
    } catch (e: any) {
      setError('Gagal memuat data');
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => { load(); }, []);

  const addDraft = () => {
    if (!row.partId || Number(row.quantity) <= 0) {
      setError('Pilih part dan isi jumlah yang valid.');
      return;
    }
    const part = parts.find((p: any) => String(p.id) === row.partId);
    setDrafts([...drafts, {
      partId: Number(row.partId),
      partName: part ? part.name : '',
      unit: part ? part.unit : '',
      quantity: Number(row.quantity),
      notes: row.notes
    }]);
    setRow({ partId: '', quantity: '', notes: '' });
    setError('');
  };

  const delDraft = (i: number) => setDrafts(drafts.filter((_, x) => x !== i));

  const submit = async () => {
    if (drafts.length === 0) { setError('Tambahkan minimal satu item.'); return; }
    setSaving(true); setError('');
    try {
      await api.post('part-transactions', {
        items: drafts.map((d: any) => ({
          partId: d.partId, type: 'IN', quantity: d.quantity, notes: d.notes
        }))
      });
      setDrafts([]);
      load();
    } catch (e: any) {
      setError(e.message || 'Gagal menyimpan');
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box>;

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      <Typography variant="h4" sx={{ mb: 2, fontWeight: 700 }}>
        Transaksi Stok Sparepart
      </Typography>
      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}

      <Grid container spacing={2}>
        {/* KIRI: form barang masuk */}
        <Grid item xs={12} md={5}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ mb: 2, fontWeight: 600 }}>
                Barang Masuk
              </Typography>

              {/* Tombol kirim di ATAS */}
              <Button variant="contained" size="large" fullWidth
                color="success"
                startIcon={<SendIcon />}
                onClick={submit} disabled={saving || drafts.length === 0}
                sx={{ mb: 2 }}>
                {saving ? <CircularProgress size={24} /> : `Kirim (${drafts.length} item)`}
              </Button>

              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                <TextField select fullWidth size="small" label="Part"
                  value={row.partId}
                  onChange={(e) => setRow({ ...row, partId: e.target.value })}>
                  {parts.map((p: any) => (
                    <MenuItem key={p.id} value={String(p.id)}>
                      {p.name} (stok: {p.quantity}{p.unit ? ' ' + p.unit : ''})
                    </MenuItem>
                  ))}
                </TextField>
                <TextField fullWidth size="small" type="number" label="Jumlah"
                  value={row.quantity}
                  onChange={(e) => setRow({ ...row, quantity: e.target.value })} />
                <TextField fullWidth size="small" label="Keterangan / Vendor"
                  value={row.notes} multiline rows={2}
                  onChange={(e) => setRow({ ...row, notes: e.target.value })} />
                <Button variant="outlined" startIcon={<AddIcon />} onClick={addDraft}>
                  Tambah ke Draft
                </Button>
              </Box>

              <Typography variant="subtitle1" sx={{ fontWeight: 600, mt: 3, mb: 1 }}>
                Draft IN ({drafts.length})
              </Typography>
              {drafts.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Belum ada item draft.
                </Typography>
              ) : (
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Part</TableCell>
                      <TableCell align="right">Qty</TableCell>
                      <TableCell></TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {drafts.map((d: any, i: number) => (
                      <TableRow key={i}>
                        <TableCell>{d.partName}</TableCell>
                        <TableCell align="right">{d.quantity} {d.unit}</TableCell>
                        <TableCell align="right">
                          <IconButton size="small" onClick={() => delDraft(i)}>
                            <DeleteIcon fontSize="small" />
                          </IconButton>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}

              <Alert severity="info" icon={<Inventory2TwoToneIcon fontSize="inherit" />} sx={{ mt: 3 }}>
                Untuk <b>barang keluar</b> (wajib tujuan, nama pengambil, dan foto bukti),
                gunakan halaman <b>Barang Keluar</b>.
                <Box sx={{ mt: 1 }}>
                  <Button size="small" variant="outlined" color="warning"
                    onClick={() => navigate('/app/stock-out')}>
                    Buka Barang Keluar
                  </Button>
                </Box>
              </Alert>
            </CardContent>
          </Card>
        </Grid>

        {/* KANAN: riwayat lengkap */}
        <Grid item xs={12} md={7}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ mb: 2, fontWeight: 600 }}>
                Riwayat Transaksi
              </Typography>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Waktu</TableCell>
                    <TableCell>Bukti</TableCell>
                    <TableCell>Part</TableCell>
                    <TableCell>Tipe</TableCell>
                    <TableCell align="right">Qty</TableCell>
                    <TableCell>Pengambil</TableCell>
                    <TableCell>Tujuan / Ket.</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {history.map((h: any) => (
                    <TableRow key={h.id}>
                      <TableCell sx={{ whiteSpace: 'nowrap' }}>
                        {new Date(h.createdAt).toLocaleString('id-ID', {
                          day: '2-digit', month: 'short',
                          hour: '2-digit', minute: '2-digit'
                        })}
                      </TableCell>
                      <TableCell>
                        {h.photoUrl ? (
                          <Avatar variant="rounded" src={h.photoUrl}
                            sx={{ width: 44, height: 44 }} />
                        ) : (
                          <Avatar variant="rounded" sx={{ width: 44, height: 44, bgcolor: '#e0e0e0' }}>
                            -
                          </Avatar>
                        )}
                      </TableCell>
                      <TableCell>{h.partName}</TableCell>
                      <TableCell>
                        <Chip size="small" label={h.type}
                          color={h.type === 'IN' ? 'success' : h.type === 'OUT' ? 'warning' : 'info'} />
                      </TableCell>
                      <TableCell align="right">{h.quantity}</TableCell>
                      <TableCell>{h.pickerName || '-'}</TableCell>
                      <TableCell>{h.destination || h.notes || '-'}</TableCell>
                    </TableRow>
                  ))}
                  {history.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={7} align="center">
                        Belum ada transaksi.
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}
