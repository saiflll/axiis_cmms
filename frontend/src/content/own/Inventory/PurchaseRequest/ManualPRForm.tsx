import { useEffect, useState,  } from 'react';
import {
  Box, Button, Card, CardContent, Typography, Grid, TextField, MenuItem,
  Table, TableBody, TableCell, TableHead, TableRow, Alert, CircularProgress,
  IconButton, Divider, Chip, List, ListItem, ListItemText, Stack } from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import PrintIcon from '@mui/icons-material/Print';
import SaveIcon from '@mui/icons-material/Save';
import api from 'src/utils/api';
import useTitle from 'src/hooks/useTitle';

// ManualPRForm: Purchase Request manual dengan live preview dokumen.
// - Kiri: form tambah item (pilih part, jumlah, keterangan) + daftar draft
// - Kanan: live preview dokumen PR (gaya FRM-ENG-006) + tombol print
// - Bisa juga tarik dari daftar stok menipis
export default function ManualPRForm() {
  useTitle('Purchase Request Manual');

  const [parts, setParts] = useState<any[]>([]);
  const [drafts, setDrafts] = useState<any[]>([]);
  const [row, setRow] = useState({ partId: '', quantity: '', notes: '' });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState<any>(null);
  const [history, setHistory] = useState<any[]>([]);

  const today = new Date().toLocaleDateString('id-ID', {
    day: 'numeric', month: 'long', year: 'numeric'
  });
  const prNo = `PR-M/${new Date().getFullYear()}/${String(new Date().getMonth() + 1).padStart(2, '0')}/${Date.now().toString().slice(-4)}`;

  useEffect(() => {
    loadHistory();
  }, []);

  useEffect(() => {
    (async () => {
      try {
        const p: any = await api.post('parts/search', { page: 1, pageSize: 500 });
        setParts(p.content || p || []);
      } catch (e: any) {
        setError('Gagal memuat daftar part');
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  const addItem = () => {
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

  // Riwayat Purchase Request yang sudah tersimpan.
  const loadHistory = async () => {
    try {
      const d: any = await api.post('purchase-orders/search', {
        page: 1,
        pageSize: 50
      });
      setHistory(d.content || []);
    } catch {
      setHistory([]);
    }
  };

  // Simpan PR ke backend (Purchase Order + item part).
  const savePR = async () => {
    if (drafts.length === 0) return;
    setSaving(true);
    setError('');
    try {
      const now = new Date();
      const ref = `PR-M/${now.getFullYear()}/${String(now.getMonth() + 1).padStart(2, '0')}/${String(now.getDate()).padStart(2, '0')}`;
      const res: any = await api.post('purchase-orders', {
        name: `Purchase Request ${ref}`,
        source: 'MANUAL',
        reference: ref,
        items: drafts.map((d: any) => ({
          partId: d.partId ? Number(d.partId) : null,
          quantity: Number(d.quantity) || 1,
          notes: d.notes || ''
        }))
      });
      setSaved(res);
      setDrafts([]);
      await loadHistory();
    } catch (e: any) {
      setError(e?.message || 'Gagal menyimpan Purchase Request');
    } finally {
      setSaving(false);
    }
  };

  const loadLowStock = async () => {
    try {
      const l: any = await api.get('part-transactions/low-stock');
      const list = Array.isArray(l) ? l : [];
      const mapped = list.map((p: any) => ({
        partId: p.id,
        partName: p.name,
        unit: p.unit || '',
        quantity: 1,
        notes: `Stok menipis (sisa ${p.quantity})`
      }));
      setDrafts([...drafts, ...mapped]);
    } catch (e: any) {
      setError('Gagal memuat stok menipis');
    }
  };

  const delDraft = (i: number) => setDrafts(drafts.filter((_, x) => x !== i));

  if (loading) return <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box>;

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      <Typography variant="h4" sx={{ mb: 2, fontWeight: 700 }}>
        Purchase Request Manual
      </Typography>
      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
      {saved && (
        <Alert severity="success" sx={{ mb: 2 }}>
          Purchase Request tersimpan: {saved.name} (status {saved.status}). Buka
          Purchase Order untuk diproses.
        </Alert>
      )}

      {/* Riwayat Purchase Request: manual vs auto */}
      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Typography variant="h6" sx={{ mb: 1, fontWeight: 600 }}>
            Riwayat Purchase Request ({history.length})
          </Typography>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
            MANUAL = dibuat user di halaman ini. AUTO = dihasilkan sistem
            (mis. dari sparepart stok menipis).
          </Typography>
          {history.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Belum ada Purchase Request tersimpan.
            </Typography>
          ) : (
            <List dense disablePadding>
              {history.map((h: any) => (
                <ListItem key={h.id} divider disablePadding>
                  <ListItemText
                    primary={
                      <Box sx={{ alignItems: 'center', display: 'flex', gap: 1 }}>
                        <Chip
                          size="small"
                          label={h.source || 'MANUAL'}
                          color={h.source === 'AUTO' ? 'secondary' : 'primary'}
                          variant="outlined"
                        />
                        <Typography variant="body2" sx={{ fontWeight: 600 }}>
                          {h.name}
                        </Typography>
                      </Box>
                    }
                    secondary={[
                      h.reference ? `Ref: ${h.reference}` : null,
                      `Status: ${h.status}`,
                      h.createdAt
                        ? new Date(h.createdAt).toLocaleDateString('id-ID')
                        : null,
                      (h.parts || []).length
                        ? `${h.parts.length} item`
                        : null
                    ]
                      .filter(Boolean)
                      .join(' • ')}
                    secondaryTypographyProps={{ variant: 'caption' }}
                  />
                </ListItem>
              ))}
            </List>
          )}
        </CardContent>
      </Card>

      <Grid container spacing={2}>
        {/* KIRI: form input */}
        <Grid item xs={12} md={5}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ mb: 2, fontWeight: 600 }}>
                Tambah Item PR
              </Typography>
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
                <TextField fullWidth size="small" label="Keterangan"
                  value={row.notes} multiline rows={2}
                  onChange={(e) => setRow({ ...row, notes: e.target.value })} />
                <Box sx={{ display: 'flex', gap: 1 }}>
                  <Button variant="contained" startIcon={<AddIcon />} onClick={addItem}>
                    Tambah ke PR
                  </Button>
                  <Button variant="outlined" onClick={loadLowStock}>
                    Dari Stok Menipis
                  </Button>
                </Box>
              </Box>

              <Divider sx={{ my: 2 }} />
              <Typography variant="subtitle1" sx={{ fontWeight: 600, mb: 1 }}>
                Draft Item ({drafts.length})
              </Typography>
              {drafts.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Belum ada item. Tambahkan part di atas.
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
            </CardContent>
          </Card>
        </Grid>

        {/* KANAN: live preview dokumen */}
        <Grid item xs={12} md={7}>
          <Box sx={{ display: 'flex', justifyContent: 'flex-end', mb: 1 }}>
            <Stack direction="row" spacing={1}>
              <Button variant="outlined" startIcon={<SaveIcon />}
                onClick={savePR} disabled={drafts.length === 0 || saving}>
                {saving ? 'Menyimpan...' : 'Simpan PR'}
              </Button>
              <Button variant="contained" startIcon={<PrintIcon />}
                onClick={() => window.print()} disabled={drafts.length === 0}>
                Cetak / Print
              </Button>
            </Stack>
          </Box>
          <Card className="pr-doc" sx={{ p: 4 }}>
            <style>{`
              @media print {
                body * { visibility: hidden; }
                .pr-doc, .pr-doc * { visibility: visible; }
                .pr-doc { position: absolute; left: 0; top: 0; width: 100%; box-shadow: none !important; }
              }
            `}</style>
            <Typography variant="h6" align="center" gutterBottom sx={{ fontWeight: 700 }}>
              PURCHASE REQUEST — PERMINTAAN PEMBELIAN SPAREPART
            </Typography>
            <Typography variant="body2" align="center" color="text.secondary" gutterBottom>
              No: {prNo} &nbsp;|&nbsp; Tanggal: {today}
            </Typography>
            {drafts.length === 0 ? (
              <Alert severity="info" sx={{ mt: 2 }}>
                Preview dokumen muncul di sini setelah item ditambahkan.
              </Alert>
            ) : (
              <Table sx={{ mt: 2 }}>
                <TableHead>
                  <TableRow>
                    <TableCell>No</TableCell>
                    <TableCell>Nama Part</TableCell>
                    <TableCell align="right">Jumlah</TableCell>
                    <TableCell>Keterangan</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {drafts.map((d: any, i: number) => (
                    <TableRow key={i}>
                      <TableCell>{i + 1}</TableCell>
                      <TableCell>{d.partName}</TableCell>
                      <TableCell align="right">{d.quantity} {d.unit}</TableCell>
                      <TableCell>{d.notes || '-'}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
            <Box sx={{ display: 'flex', justifyContent: 'space-between', mt: 6 }}>
              <Box sx={{ textAlign: 'center', minWidth: 140 }}>
                <Typography variant="body2" color="text.secondary">Dibuat oleh</Typography>
                <Box sx={{ height: 60 }} />
                <Typography variant="body2">( ........................ )</Typography>
              </Box>
              <Box sx={{ textAlign: 'center', minWidth: 140 }}>
                <Typography variant="body2" color="text.secondary">Disetujui</Typography>
                <Box sx={{ height: 60 }} />
                <Typography variant="body2">( ........................ )</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}
