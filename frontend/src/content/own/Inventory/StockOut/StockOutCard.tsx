import { useEffect, useState, useContext, useRef } from 'react';
import {
  Box, Button, Card, CardContent, Typography, Grid, TextField, MenuItem,
  Alert, CircularProgress, Chip, Divider
} from '@mui/material';
import PhotoCameraIcon from '@mui/icons-material/PhotoCamera';
import QrCodeIcon from '@mui/icons-material/QrCode';
import { CompanySettingsContext } from 'src/contexts/CompanySettingsContext';
import api from 'src/utils/api';
import { apiUrl } from 'src/config';
import useTitle from 'src/hooks/useTitle';
// StockOutCard: form Barang Keluar sebagai CARD (bukan popup) + live preview.
// - Form: part, jumlah, tujuan (wajib), foto (wajib, upload), nama pengambil (wajib)
// - Kanan: live preview kartu OUT (nama part, jumlah, tujuan, pengambil, jam, foto)
// - Setelah simpan: tampilkan QR code per transaksi (link bukti)
function qrUrl(url: string) {
  return `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(url)}`;
}

interface StockOutCardProps {
  /** Mode mandiri: halaman dibuka via link/QR (bukan lewat navbar). */
  standalone?: boolean;
}

export default function StockOutCard({ standalone }: StockOutCardProps = {}) {
  useTitle('Barang Keluar');
  const { uploadFiles } = useContext(CompanySettingsContext);

  const [parts, setParts] = useState<any[]>([]);
  const [workOrders, setWorkOrders] = useState<any[]>([]);
  const [form, setForm] = useState({
    partId: '', quantity: '', destination: '', pickerName: '', notes: '', workOrderId: ''
  });
  const [photoFile, setPhotoFile] = useState<File | null>(null);
  const [photoPreview, setPhotoPreview] = useState('');
  const [photoUrl, setPhotoUrl] = useState('');
  const [uploading, setUploading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState<any[]>([]);
  const fileRef = useRef<HTMLInputElement>(null);
  const [now, setNow] = useState(new Date());

  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(t);
  }, []);

  useEffect(() => {
    (async () => {
      try {
        const p: any = await api.post('parts/search', { page: 1, pageSize: 500 });
        setParts(p.content || p || []);
        const wo: any = await api.post('work-orders/search', { page: 1, pageSize: 200 });
        setWorkOrders(wo.content || []);
      } catch (e: any) {
        setError('Gagal memuat daftar part');
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  const part = parts.find((p: any) => String(p.id) === form.partId);

  const onPhoto = (e: any) => {
    const f = e.target.files && e.target.files[0];
    if (!f) return;
    setPhotoFile(f);
    setPhotoPreview(URL.createObjectURL(f));
    setPhotoUrl('');
  };

  const uploadPhoto = async (): Promise<string> => {
    if (photoUrl) return photoUrl;
    if (!photoFile) throw new Error('Foto bukti wajib diisi.');
    setUploading(true);
    try {
      const uploaded = await uploadFiles([], [photoFile]);
      const first: any = Array.isArray(uploaded) ? uploaded[0] : uploaded;
      const id = first && (first.id ?? first);
      if (!id) throw new Error('Upload foto gagal.');
      const url = `${apiUrl}files/${id}/download`;
      setPhotoUrl(url);
      return url;
    } finally {
      setUploading(false);
    }
  };

  // Scan QR / barcode (keyboard-wedge scanner ketik + Enter): cocokkan ke
  // barcode / id / nama part lalu pilih otomatis di dropdown.
  const [scan, setScan] = useState('');
  const onScan = () => {
    const q = scan.trim();
    if (!q) return;
    const ql = q.toLowerCase();
    const found =
      parts.find((p: any) => String(p.barcode || p.barCode || '') === q) ||
      parts.find((p: any) => String(p.id) === q) ||
      parts.find(
        (p: any) => String(p.name || '').toLowerCase() === ql
      );
    if (found) {
      setForm({ ...form, partId: String(found.id) });
      setError('');
      setScan('');
    } else {
      setError(`Part tidak ditemukan untuk kode "${q}".`);
    }
  };

  const submit = async () => {
    if (!form.partId || Number(form.quantity) <= 0) {
      setError('Pilih part dan isi jumlah yang valid.');
      return;
    }
    if (!form.destination.trim()) { setError('Tujuan wajib diisi.'); return; }
    if (!form.pickerName.trim()) { setError('Nama pengambil wajib diisi.'); return; }
    setSaving(true); setError('');
    try {
      const url = await uploadPhoto();
      const r: any = await api.post('part-transactions', {
        items: [{
          partId: Number(form.partId),
          type: 'OUT',
          quantity: Number(form.quantity),
          destination: form.destination,
          photoUrl: url,
          pickerName: form.pickerName,
          notes: form.notes,
          workOrderId: form.workOrderId ? Number(form.workOrderId) : undefined
        }]
      });
      const newID = Array.isArray(r?.ids) && r.ids.length ? r.ids[0] : null;
      const wo = workOrders.find((w: any) => String(w.id) === form.workOrderId);
      const tx = {
        partName: part ? part.name : '',
        quantity: Number(form.quantity),
        destination: form.destination,
        pickerName: form.pickerName,
        photoUrl: url,
        workOrderLabel: wo ? (wo.customId || `WO-${wo.id}`) : '',
        createdAt: new Date().toISOString(),
        id: newID
      };
      setSaved([tx, ...saved]);
      setForm({ partId: '', quantity: '', destination: '', pickerName: '', notes: '', workOrderId: '' });
      setPhotoFile(null); setPhotoPreview(''); setPhotoUrl('');
    } catch (e: any) {
      setError(e.message || 'Gagal menyimpan');
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box>;

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      {standalone && (
        <Box
          sx={{
            alignItems: 'center',
            bgcolor: 'background.paper',
            borderBottom: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            gap: 1.5,
            mb: 2,
            mx: { xs: -2, md: -3 },
            px: { xs: 2, md: 3 },
            py: 1.5
          }}
        >
          <Box
            component="img"
            src="/static/images/logo/axiis-icon.svg"
            alt="AXIIS"
            onError={(e: any) => {
              e.target.style.display = 'none';
            }}
            sx={{ height: 32 }}
          />
          <Typography variant="h6" sx={{ fontWeight: 700 }}>
            AXIIS — Barang Keluar
          </Typography>
        </Box>
      )}
      <Typography variant="h4" sx={{ mb: 2, fontWeight: 700 }}>
        Barang Keluar
      </Typography>
      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}

      <Grid container spacing={2}>
        {/* KIRI: form card */}
        <Grid item xs={12} md={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ mb: 2, fontWeight: 600 }}>
                Form Pengambilan
              </Typography>
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                <Box sx={{ display: 'flex', gap: 1 }}>
                  <TextField fullWidth size="small" label="Scan QR / Barcode"
                    placeholder="Scan lalu Enter"
                    value={scan}
                    onChange={(e) => setScan(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') {
                        e.preventDefault();
                        onScan();
                      }
                    }}
                    InputProps={{
                      startAdornment: (
                        <QrCodeIcon fontSize="small" sx={{ mr: 1, color: 'text.secondary' }} />
                      )
                    }}
                  />
                  <Button variant="outlined" onClick={onScan}>
                    Cari
                  </Button>
                </Box>
                <TextField select fullWidth size="small" label="Part *"
                  value={form.partId}
                  onChange={(e) => setForm({ ...form, partId: e.target.value })}>
                  {parts.map((p: any) => (
                    <MenuItem key={p.id} value={String(p.id)}>
                      {p.name} (stok: {p.quantity}{p.unit ? ' ' + p.unit : ''})
                    </MenuItem>
                  ))}
                </TextField>
                <TextField fullWidth size="small" type="number" label="Jumlah *"
                  value={form.quantity}
                  onChange={(e) => setForm({ ...form, quantity: e.target.value })} />
                <TextField fullWidth size="small" label="Tujuan *"
                  placeholder="cth: Mesin Shumai Forming-1 / WO-123"
                  value={form.destination}
                  onChange={(e) => setForm({ ...form, destination: e.target.value })} />
                <TextField fullWidth size="small" label="Nama Pengambil *"
                  placeholder="cth: Budi"
                  value={form.pickerName}
                  onChange={(e) => setForm({ ...form, pickerName: e.target.value })} />
                <TextField select fullWidth size="small" label="Work Order (opsional)"
                  value={form.workOrderId}
                  onChange={(e) => setForm({ ...form, workOrderId: e.target.value })}>
                  <MenuItem value="">— Tidak terkait WO —</MenuItem>
                  {workOrders.map((w: any) => (
                    <MenuItem key={w.id} value={String(w.id)}>
                      {w.customId || `WO-${w.id}`} — {w.title}
                    </MenuItem>
                  ))}
                </TextField>
                <Box>
                  <input ref={fileRef} type="file" accept="image/*" hidden onChange={onPhoto} />
                  <Button variant="outlined" startIcon={<PhotoCameraIcon />}
                    onClick={() => fileRef.current && fileRef.current.click()}>
                    {photoFile ? 'Ganti Foto' : 'Ambil / Pilih Foto *'}
                  </Button>
                  {photoPreview && (
                    <Box sx={{ mt: 1 }}>
                      <img src={photoPreview} alt="bukti"
                        style={{ maxWidth: 200, maxHeight: 150, borderRadius: 8 }} />
                    </Box>
                  )}
                </Box>
                <TextField fullWidth size="small" label="Keterangan (opsional)"
                  value={form.notes} multiline rows={2}
                  onChange={(e) => setForm({ ...form, notes: e.target.value })} />
                <Button variant="contained" color="warning" size="large"
                  onClick={submit} disabled={saving || uploading}>
                  {saving ? <CircularProgress size={24} /> : 'Simpan Pengambilan'}
                </Button>
              </Box>
            </CardContent>
          </Card>
        </Grid>

        {/* KANAN: live preview kartu */}
        <Grid item xs={12} md={6}>
          <Typography variant="h6" sx={{ mb: 1, fontWeight: 600 }}>
            Live Preview Kartu
          </Typography>
          <Card sx={{ borderLeft: '4px solid #f59e0b' }}>
            <CardContent>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Chip label="OUT" color="warning" size="small" />
                <Typography variant="caption" color="text.secondary">
                  {now.toLocaleString('id-ID')}
                </Typography>
              </Box>
              <Typography variant="h6" sx={{ mt: 1, fontWeight: 700 }}>
                {part ? part.name : '(pilih part)'}
              </Typography>
              <Typography variant="body2" color="text.secondary">
                Jumlah: <b>{form.quantity || '-'}</b> {part && part.unit ? part.unit : ''}
              </Typography>
              <Divider sx={{ my: 1 }} />
              <Typography variant="body2"><b>Tujuan:</b> {form.destination || '-'}</Typography>
              <Typography variant="body2"><b>Pengambil:</b> {form.pickerName || '-'}</Typography>
              {form.workOrderId && (
                <Typography variant="body2">
                  <b>Work Order:</b>{' '}
                  {(() => {
                    const w = workOrders.find((x: any) => String(x.id) === form.workOrderId);
                    return w ? `${w.customId || `WO-${w.id}`} — ${w.title}` : `WO-${form.workOrderId}`;
                  })()}
                </Typography>
              )}
              {photoPreview && (
                <Box sx={{ mt: 1 }}>
                  <img src={photoPreview} alt="bukti"
                    style={{ maxWidth: '100%', maxHeight: 220, borderRadius: 8 }} />
                </Box>
              )}
            </CardContent>
          </Card>

          {saved.length > 0 && (
            <Box sx={{ mt: 2 }}>
              <Typography variant="h6" sx={{ mb: 1, fontWeight: 600 }}>
                Baru Disimpan
              </Typography>
              {saved.map((s: any, i: number) => {
                const link = s.id
                  ? `${window.location.origin}/app/stock-out/proof/${s.id}`
                  : '';
                return (
                  <Card key={i} sx={{ mb: 1.5 }}>
                    <CardContent sx={{ display: 'flex', gap: 2, alignItems: 'center' }}>
                      {link ? (
                        <img src={qrUrl(link)} alt="QR bukti"
                          style={{ width: 120, height: 120 }} />
                      ) : (
                        <QrCodeIcon sx={{ fontSize: 48, color: 'text.disabled' }} />
                      )}
                      <Box sx={{ flex: 1 }}>
                        <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                          <QrCodeIcon fontSize="small" sx={{ verticalAlign: 'middle', mr: 0.5 }} />
                          {s.partName}
                        </Typography>
                        <Typography variant="body2">
                          {s.quantity} pcs — {s.destination}
                        </Typography>
                        {s.workOrderLabel && (
                          <Typography variant="body2">
                            Work Order: <b>{s.workOrderLabel}</b>
                          </Typography>
                        )}
                        <Typography variant="body2" color="text.secondary">
                          {s.pickerName} • {new Date(s.createdAt).toLocaleString('id-ID')}
                        </Typography>
                        {link && (
                          <Typography variant="caption" sx={{ wordBreak: 'break-all', fontFamily: 'monospace' }}>
                            {link}
                          </Typography>
                        )}
                      </Box>
                      {s.photoUrl && (
                        <img src={s.photoUrl} alt="bukti"
                          style={{ width: 90, height: 90, objectFit: 'cover', borderRadius: 8 }} />
                      )}
                    </CardContent>
                  </Card>
                );
              })}
            </Box>
          )}
        </Grid>
      </Grid>
    </Box>
  );
}
