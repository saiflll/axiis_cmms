import {
  Box, Card, Typography, Chip, Button, Grid, TextField, MenuItem,
  CircularProgress, Alert, Divider, Stepper, Step, StepLabel, Dialog,
  DialogTitle, DialogContent, DialogActions, Autocomplete, Table,
  TableHead, TableRow, TableCell, TableBody, IconButton, Checkbox,
  FormControlLabel, Link
} from '@mui/material';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import CameraAltTwoToneIcon from '@mui/icons-material/CameraAltTwoTone';
import CloseIcon from '@mui/icons-material/Close';
import { useEffect, useState, useRef,  } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from 'src/utils/api';
import DocumentPreview from '../components/DocumentPreview';
import { DOC_INFO, variantForType } from 'src/content/public/Request/DocumentSheet';
import { PILLARS } from 'src/utils/pillars';
import AssignmentTurnedInTwoToneIcon from '@mui/icons-material/AssignmentTurnedInTwoTone';
import PrintTwoToneIcon from '@mui/icons-material/PrintTwoTone';
import useTitle from 'src/hooks/useTitle';

// Alur nyata pengajuan: eksekusi ada di Work Order (dibuat otomatis saat
// DIKONVERSI), jadi tidak ada tahap DIKERJAKAN di sini.
const STAGES = ['DIAJUKAN', 'DIVERIFIKASI', 'DIRENCANAKAN', 'DIKONVERSI', 'SELESAI', 'DITUTUP'];
const STATUS_COLOR: Record<string, any> = {
  DIAJUKAN: 'default', DIVERIFIKASI: 'info', DIRENCANAKAN: 'primary',
  DIKONVERSI: 'warning', SELESAI: 'success', DITUTUP: 'secondary',
  DITOLAK: 'error', DIBATALKAN: 'secondary'
};
const STATUS_LABEL: Record<string, string> = {
  DIAJUKAN: 'Diajukan', DIVERIFIKASI: 'Diverifikasi', DIRENCANAKAN: 'Direncanakan',
  DIKONVERSI: 'Dikonversi', SELESAI: 'Selesai', DITUTUP: 'Ditutup',
  DITOLAK: 'Ditolak', DIBATALKAN: 'Dibatalkan'
};

export default function PublicRequestDetail() {
  useTitle('Detail Pengajuan');
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [data, setData] = useState<any>(null);
  const [history, setHistory] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [dialog, setDialog] = useState<string | null>(null);
  const [form, setForm] = useState({
    estimateDate: '', estimateNotes: '', progressNotes: '', completionNotes: '',
    notes: '', materialNeeds: '', actionPlan: '', bossName: '', execBossName: '',
    assignedTo: '', estimateDuration: '60', reduceStock: true,
    issue: '', rootCause: ''
  });
  // Sparepart terpilih dari stok: {partId, name, unit, stock, cost, quantity}
  const [matParts, setMatParts] = useState<any[]>([]);
  const [partQuery, setPartQuery] = useState('');
  const [partOptions, setPartOptions] = useState<any[]>([]);
  const [partLoading, setPartLoading] = useState(false);
  const [users, setUsers] = useState<any[]>([]);
  useEffect(() => {
    api.get('users/mini').then(setUsers).catch(() => setUsers([]));
  }, []);
  const [preview, setPreview] = useState(false);
  const [bossSign, setBossSign] = useState('');
  const [signOpen, setSignOpen] = useState(false);
  const [completionPhotos, setCompletionPhotos] = useState<string[]>([]);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  // Pencarian sparepart untuk kebutuhan material (debounce 250ms).
  useEffect(() => {
    if (dialog !== 'plan' && dialog !== 'convert') return;
    let active = true;
    setPartLoading(true);
    const t = setTimeout(async () => {
      try {
        const r: any = await api.post('parts/search', { page: 1, pageSize: 20, query: partQuery });
        if (active) setPartOptions(r.content || []);
      } catch {
        if (active) setPartOptions([]);
      } finally {
        if (active) setPartLoading(false);
      }
    }, 250);
    return () => { active = false; clearTimeout(t); };
  }, [partQuery, dialog]);

  const picName = (uid: any) => {
    if (!uid) return '-';
    const u = users.find((x: any) => x.id === uid);
    return u ? `${u.firstName} ${u.lastName}` : `#${uid}`;
  };
  const estimateDuration = data?.estimateDuration || 60;

  const addPart = (p: any) => {
    if (!p) return;
    setMatParts((list) => list.some((x) => x.partId === p.id)
      ? list
      : [...list, {
        partId: p.id, name: p.name, unit: p.unit || '',
        stock: Number(p.quantity) || 0, cost: Number(p.cost) || 0, quantity: 1
      }]);
    setPartQuery('');
  };
  const removePart = (partId: any) => setMatParts((list) => list.filter((x) => x.partId !== partId));
  const setQty = (partId: any, v: string) => {
    const n = Math.max(0, Number(v) || 0);
    setMatParts((list) => list.map((x) => x.partId === partId ? { ...x, quantity: n } : x));
  };
  const matTotal = matParts.reduce((s, p) => s + (Number(p.cost) || 0) * (Number(p.quantity) || 0), 0);

  const openDialog = (d: string) => {
    if (d === 'verify' && data) {
      setBossSign(data.requesterBossSign || '');
    }
    if (d === 'close' && data) {
      setForm((f) => ({
        ...f,
        execBossName: data.executorBossName || '',
        issue: data.issue || '',
        rootCause: data.rootCause || ''
      }));
      setBossSign(data.executorBossSign || '');
    }
    if ((d === 'plan' || d === 'convert') && data) {
      setForm((f) => ({
        ...f,
        materialNeeds: data.materialNeeds || '',
        actionPlan: data.actionPlan || '',
        estimateDate: data.estimateDate ? new Date(data.estimateDate).toISOString().slice(0, 10) : '',
        estimateNotes: data.estimateNotes || '',
        assignedTo: data.assignedTo ? String(data.assignedTo) : '',
        estimateDuration: data.estimateDuration ? String(data.estimateDuration) : '60',
        reduceStock: data.reduceStock !== false
      }));
      setMatParts((data.materialParts || []).map((p: any) => ({
        partId: p.partId, name: p.name, unit: p.unit || '',
        stock: Number(p.stock) || 0, cost: Number(p.cost) || 0, quantity: p.quantity || 1
      })));
      setPartQuery('');
    }
    setError('');
    setDialog(d);
  };

  const load = async () => {
    setLoading(true);
    try {
      const d: any = await api.get(`public-requests/${id}`);
      setData(d);
      const h: any = await api.get(`public-requests/${id}/history`);
      setHistory(h || []);
    } catch (e: any) {
      setError('Gagal memuat data');
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => { load(); }, [id]);

  const resetForm = () => {
    setForm((f) => ({
      ...f,
      estimateDate: '', estimateNotes: '', progressNotes: '', completionNotes: '',
      notes: '', materialNeeds: '', actionPlan: '', assignedTo: '',
      estimateDuration: '60', reduceStock: true
    }));
    setMatParts([]);
    setBossSign('');
    setCompletionPhotos([]);
  };

  const doUpdate = async (status: string) => {
    setError('');
    try {
      const payload: any = { status, notes: form.notes };
      if (status === 'DIVERIFIKASI') {
        payload.requesterBossName = form.bossName;
        if (bossSign) payload.requesterBossSign = bossSign;
      }
      if (status === 'DIRENCANAKAN') {
        payload.estimateDate = form.estimateDate;
        payload.estimateNotes = form.estimateNotes;
        payload.materialNeeds = form.materialNeeds;
        payload.actionPlan = form.actionPlan;
        if (form.assignedTo) payload.assignedTo = Number(form.assignedTo);
        if (form.estimateDuration) payload.estimateDuration = Number(form.estimateDuration);
        payload.reduceStock = form.reduceStock;
        payload.materialParts = matParts.map((p) => ({
          partId: p.partId, quantity: Number(p.quantity) || 1
        }));
      }
      if (status === 'DIKONVERSI') {
        if (dialog === 'progress') {
          const timeStr = new Date().toLocaleString('id-ID');
          const newEntry = `[${timeStr}] ${form.progressNotes.trim()}`;
          payload.progressNotes = data.progressNotes ? `${newEntry}\n\n${data.progressNotes}` : newEntry;
        } else {
          payload.progressNotes = form.progressNotes;
        }
      }
      if (status === 'SELESAI') {
        payload.completionNotes = form.completionNotes;
        if (completionPhotos.length > 0) {
          payload.completionPhotos = JSON.stringify(completionPhotos);
        }
      }
      if (status === 'DITUTUP' && dialog === 'close') {
        payload.executorBossName = form.execBossName;
        payload.issue = form.issue.trim();
        payload.rootCause = form.rootCause.trim();
        if (bossSign) payload.executorBossSign = bossSign;
      }
      await api.patch(`public-requests/${id}`, payload);
      setDialog(null);
      resetForm();
      load();
    } catch (e: any) {
      setError(e.message || 'Gagal update');
    }
  };

  const saveBossSign = () => {
    const c = canvasRef.current;
    if (c) setBossSign(c.toDataURL('image/png'));
    setSignOpen(false);
  };

  if (loading) return <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box>;
  if (!data) return <Box sx={{ p: 4 }}><Alert severity="error">{error || 'Tidak ditemukan'}</Alert></Box>;

  const stageIdx = STAGES.indexOf(data.status);
  const nextActions: { label: string; dialog: string }[] = [];
  if (data.status === 'DIAJUKAN') {
    nextActions.push({ label: 'Verifikasi', dialog: 'verify' });
    nextActions.push({ label: 'Tolak', dialog: 'reject' });
  }
  if (data.status === 'DIVERIFIKASI') {
    nextActions.push({ label: 'Rencanakan Pengerjaan', dialog: 'plan' });
    nextActions.push({ label: 'Tolak', dialog: 'reject' });
  }
  if (data.status === 'DIRENCANAKAN') {
    nextActions.push({ label: 'Buat Work Order & Mulai', dialog: 'convert' });
    nextActions.push({ label: 'Tolak', dialog: 'reject' });
  }
  if (data.status === 'DIKONVERSI') {
    nextActions.push({ label: 'Update Progres', dialog: 'progress' });
    nextActions.push({ label: 'Tandai Selesai', dialog: 'complete' });
    nextActions.push({ label: 'Tutup (Verifikasi Atasan)', dialog: 'close' });
  }
  if (data.status === 'SELESAI') nextActions.push({ label: 'Tutup (Verifikasi Atasan)', dialog: 'close' });

  const sparepartField = (
    <>
      <Autocomplete
        options={partOptions}
        loading={partLoading}
        value={null}
        inputValue={partQuery}
        onInputChange={(_e, v) => setPartQuery(v)}
        onChange={(_e, v: any) => { if (v) addPart(v); }}
        filterOptions={(x) => x}
        isOptionEqualToValue={(a: any, b: any) => a.id === b.id}
        getOptionLabel={(o: any) => o ? `${o.name} (stok ${o.quantity ?? 0}${o.unit ? ' ' + o.unit : ''})` : ''}
        renderInput={(params) => (
          <TextField {...params} label="Cari sparepart dari stok"
            placeholder="Ketik nama / barcode sparepart..."
            helperText="Pilih dari daftar agar stok tersinkron otomatis. Barang yang tidak ada di stok tulis di 'Material lain'." />
        )}
      />
      {matParts.length > 0 && (
        <Table size="small" sx={{ border: '1px solid', borderColor: 'divider', borderRadius: 1 }}>
          <TableHead>
            <TableRow>
              <TableCell>Sparepart</TableCell>
              <TableCell width={90}>Jumlah</TableCell>
              <TableCell width={110}>Stok saat ini</TableCell>
              <TableCell width={40} />
            </TableRow>
          </TableHead>
          <TableBody>
            {matParts.map((p) => (
              <TableRow key={p.partId}>
                <TableCell>
                  {p.name}
                  {p.unit ? <Typography variant="caption" display="block" color="text.secondary">Satuan: {p.unit}</Typography> : null}
                </TableCell>
                <TableCell>
                  <TextField size="small" type="number" value={p.quantity}
                    inputProps={{ min: 1 }} sx={{ width: 76 }}
                    onChange={(e) => setQty(p.partId, e.target.value)} />
                </TableCell>
                <TableCell>
                  {p.stock}
                  {Number(p.quantity) > p.stock && (
                    <Typography variant="caption" display="block" color="error">stok kurang</Typography>
                  )}
                </TableCell>
                <TableCell>
                  <IconButton size="small" onClick={() => removePart(p.partId)}>
                    <DeleteOutlineIcon fontSize="small" />
                  </IconButton>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );

  const docVariant = data ? variantForType(data.type) : '005';
  const docInfo = DOC_INFO[docVariant];
  const docColor = PILLARS.find((p) => p.code === data?.type)?.color ?? '#2563eb';

  return (
    <Box sx={{ p: 3 }}>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 1, mb: 2 }}>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
          <Chip
            label={docInfo.no}
            sx={{
              backgroundColor: docColor,
              color: '#fff',
              fontWeight: 800,
              fontSize: '0.85rem'
            }}
          />
          <Typography variant="h4" sx={{ fontWeight: 800 }}>
            {docInfo.title}
          </Typography>
        </Box>
        <Box sx={{ display: 'flex', gap: 1, alignItems: 'center' }}>
          {data.preventiveStatus && (
            <Chip
              label={`Preventive: ${data.preventiveStatus}`}
              color="info"
              variant="outlined"
            />
          )}
          {data.urgency && data.urgency !== 'NORMAL' && (
            <Chip label={data.urgency === 'KRITIS' ? 'Kritis' : 'Mendesak'}
              color={data.urgency === 'KRITIS' ? 'error' : 'warning'} />
          )}
          <Chip label={STATUS_LABEL[data.status] || data.status} color={STATUS_COLOR[data.status] || 'default'} />
        </Box>
      </Box>

      {/* Dokumen TTD Banner jika ada */}
      {data.signedDocUrl && (
        <Alert
          severity="success"
          icon={<AssignmentTurnedInTwoToneIcon />}
          sx={{ mb: 2, alignItems: 'center' }}
          action={
            <Button
              color="success"
              size="small"
              variant="contained"
              component="a"
              href={data.signedDocUrl}
              target="_blank"
              rel="noreferrer"
            >
              Buka File TTD
            </Button>
          }
        >
          <strong>Dokumen TTD Atasan Pemohon Tersedia:</strong> Dokumen fisik telah dicetak dan ditandatangani oleh atasan pemohon, siap diverifikasi untuk proses selanjutnya.
        </Alert>
      )}

      <Stepper activeStep={stageIdx} sx={{ mb: 3 }}>
        {STAGES.map((s) => <Step key={s}><StepLabel>{STATUS_LABEL[s] || s}</StepLabel></Step>)}
      </Stepper>

      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}

      <Grid container spacing={2}>
        <Grid item xs={12} md={8}>
          <Card sx={{ p: 3, mb: 2 }}>
            <Typography variant="h6" gutterBottom>Detail Pengajuan</Typography>
            <Divider sx={{ mb: 2 }} />
            <Grid container spacing={2}>
              <Grid item xs={6}><Typography variant="caption" color="text.secondary">Pemohon</Typography><Typography>{data.requesterName}</Typography></Grid>
              <Grid item xs={6}><Typography variant="caption" color="text.secondary">Posisi / Dept</Typography><Typography>{data.requesterPosition || '-'} / {data.requesterDept || '-'}</Typography></Grid>
              <Grid item xs={6}><Typography variant="caption" color="text.secondary">Kontak</Typography><Typography>{data.requesterContact || '-'}</Typography></Grid>
              <Grid item xs={6}><Typography variant="caption" color="text.secondary">Tanggal</Typography><Typography>{new Date(data.createdAt).toLocaleString('id-ID')}</Typography></Grid>
              <Grid item xs={12}><Typography variant="caption" color="text.secondary">Uraian Kebutuhan</Typography><Typography style={{ whiteSpace: 'pre-wrap' }}>{data.description}</Typography></Grid>
              {data.symptoms && <Grid item xs={12}><Typography variant="caption" color="text.secondary">Gejala / Keluhan</Typography><Typography style={{ whiteSpace: 'pre-wrap' }}>{data.symptoms}</Typography></Grid>}
              {data.assignedTo && <Grid item xs={6}><Typography variant="caption" color="text.secondary">PIC Pelaksana</Typography><Typography>{picName(data.assignedTo)}</Typography></Grid>}
              {data.assetName && <Grid item xs={6}><Typography variant="caption" color="text.secondary">Mesin/Asset</Typography><Typography>{data.assetName}</Typography></Grid>}
              {data.location && <Grid item xs={6}><Typography variant="caption" color="text.secondary">Lokasi</Typography><Typography>{data.location}</Typography></Grid>}
              <Grid item xs={6}><Typography variant="caption" color="text.secondary">Estimasi Durasi</Typography><Typography>{estimateDuration} jam</Typography></Grid>
              <Grid item xs={12}>
                <Typography variant="caption" color="text.secondary">Kebutuhan Sparepart</Typography>
                {(data.materialParts || []).length === 0 ? (
                  <Typography color="text.secondary">-</Typography>
                ) : (
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell>Sparepart</TableCell>
                        <TableCell width={80}>Jumlah</TableCell>
                        <TableCell width={100}>Stok kini</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {data.materialParts.map((p: any) => (
                        <TableRow key={p.partId}>
                          <TableCell>{p.name || `#${p.partId}`}</TableCell>
                          <TableCell>{p.quantity}{p.unit ? ` ${p.unit}` : ''}</TableCell>
                          <TableCell>{p.stock}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                )}
                {data.reduceStock && (data.materialParts || []).length > 0 && (
                  <Typography variant="caption" color="success.main" display="block" sx={{ mt: 0.5 }}>
                    Stok dikurangi otomatis saat Work Order dibuat.
                  </Typography>
                )}
              </Grid>
              {data.materialNeeds && <Grid item xs={12}><Typography variant="caption" color="text.secondary">Material Lain (di luar stok)</Typography><Typography style={{ whiteSpace: 'pre-wrap' }}>{data.materialNeeds}</Typography></Grid>}
              {data.estimateDate && <Grid item xs={6}><Typography variant="caption" color="text.secondary">Estimasi Selesai</Typography><Typography>{new Date(data.estimateDate).toLocaleDateString('id-ID')}</Typography></Grid>}
              {data.estimateNotes && <Grid item xs={12}><Typography variant="caption" color="text.secondary">Catatan Estimasi</Typography><Typography>{data.estimateNotes}</Typography></Grid>}
              {data.progressNotes && (
                <Grid item xs={12}>
                  <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
                    Riwayat Progres Pengerjaan
                  </Typography>
                  <Box sx={{ mt: 0.5, display: 'flex', flexDirection: 'column', gap: 1 }}>
                    {data.progressNotes.split('\n\n').filter(Boolean).map((entry: string, i: number) => (
                      <Box
                        key={i}
                        sx={{
                          p: 1.5,
                          borderRadius: 1,
                          bgcolor: 'background.default',
                          border: '1px solid',
                          borderColor: 'divider',
                          fontSize: 13,
                          whiteSpace: 'pre-wrap'
                        }}
                      >
                        {entry}
                      </Box>
                    ))}
                  </Box>
                </Grid>
              )}
              {data.completionNotes && (
                <Grid item xs={12}>
                  <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
                    Hasil Pengerjaan
                  </Typography>
                  <Typography style={{ whiteSpace: 'pre-wrap' }}>{data.completionNotes}</Typography>
                  {(() => {
                    let photos: string[] = [];
                    if (data.completionPhotos) {
                      try {
                        photos = JSON.parse(data.completionPhotos);
                      } catch {
                        photos = [data.completionPhotos];
                      }
                    }
                    if (!photos.length) return null;
                    return (
                      <Box sx={{ mt: 1 }}>
                        <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 0.5 }}>
                          Foto Bukti Penyelesaian:
                        </Typography>
                        <Box sx={{ display: 'flex', gap: 1.5, flexWrap: 'wrap' }}>
                          {photos.map((p, idx) => (
                            <Box
                              key={idx}
                              component="a"
                              href={p}
                              target="_blank"
                              rel="noreferrer"
                              sx={{
                                width: 100,
                                height: 100,
                                borderRadius: 1,
                                overflow: 'hidden',
                                border: '1px solid',
                                borderColor: 'divider',
                                display: 'block',
                                transition: 'transform 0.15s ease',
                                '&:hover': { transform: 'scale(1.05)' }
                              }}
                            >
                              <img src={p} alt={`Hasil ${idx + 1}`} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                            </Box>
                          ))}
                        </Box>
                      </Box>
                    );
                  })()}
                </Grid>
              )}
              {data.issue && (
                <Grid item xs={12} md={6}>
                  <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
                    Issue (Permasalahan Sebenarnya)
                  </Typography>
                  <Typography style={{ whiteSpace: 'pre-wrap' }}>{data.issue}</Typography>
                </Grid>
              )}
              {data.rootCause && (
                <Grid item xs={12} md={6}>
                  <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
                    Root Cause (Akar Masalah)
                  </Typography>
                  <Typography style={{ whiteSpace: 'pre-wrap' }}>{data.rootCause}</Typography>
                </Grid>
              )}
              {data.actionPlan && <Grid item xs={12}><Typography variant="caption" color="text.secondary">Action Plan (SPV)</Typography><Typography style={{ whiteSpace: 'pre-wrap' }}>{data.actionPlan}</Typography></Grid>}
              <Grid item xs={6}>
                <Typography variant="caption" color="text.secondary">Tanda Tangan Pemohon</Typography>
                <Box sx={{ border: '1px dashed #aaa', borderRadius: 1, p: 1, minHeight: 90, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  {data.requesterSign ? <img src={data.requesterSign} alt="TTD Pemohon" style={{ maxHeight: 80 }} /> : <Typography variant="caption" color="text.secondary">( belum ditandatangani )</Typography>}
                </Box>
              </Grid>
              <Grid item xs={6}>
                <Typography variant="caption" color="text.secondary">Verifikator (SPV/Manager){data.requesterBossName ? ` — ${data.requesterBossName}` : ''}</Typography>
                <Box sx={{ border: '1px dashed #aaa', borderRadius: 1, p: 1, minHeight: 90, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  {data.requesterBossSign ? <img src={data.requesterBossSign} alt="TTD SPV" style={{ maxHeight: 80 }} /> : <Typography variant="caption" color="text.secondary">( belum ditandatangani )</Typography>}
                </Box>
              </Grid>
              <Grid item xs={6}>
                <Typography variant="caption" color="text.secondary">Atasan Pelaksana{data.executorBossName ? ` — ${data.executorBossName}` : ''}</Typography>
                <Box sx={{ border: '1px dashed #aaa', borderRadius: 1, p: 1, minHeight: 90, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  {data.executorBossSign ? <img src={data.executorBossSign} alt="TTD Atasan" style={{ maxHeight: 80 }} /> : <Typography variant="caption" color="text.secondary">( ditandatangani saat pengajuan ditutup )</Typography>}
                </Box>
              </Grid>
              {data.workOrderId && (
                <Grid item xs={6}>
                  <Typography variant="caption" color="text.secondary">Work Order Terkait</Typography>
                  <Typography>
                    <Link component="button" type="button" onClick={() => navigate(`/app/work-orders/${data.workOrderId}`)}>
                      Buka Work Order #{data.workOrderId}
                    </Link>
                  </Typography>
                </Grid>
              )}
            </Grid>
          </Card>

          <Card sx={{ p: 3 }}>
            <Typography variant="h6" gutterBottom>
              Riwayat Tahapan
            </Typography>
            {history.length > 0 && (
              <Box sx={{ mt: 1 }}>
                {history
                  .slice()
                  .reverse()
                  .map((h, idx) => {
                    const actor = h.changedBy
                      ? users.find((u: any) => u.id === h.changedBy)
                      : null;
                    const actorName = actor
                      ? `${actor.firstName} ${actor.lastName}`
                      : h.changedBy
                      ? `User #${h.changedBy}`
                      : 'Sistem / Pemohon';
                    const isLast = idx === history.length - 1;
                    return (
                      <Box
                        key={h.id}
                        sx={{ display: 'flex', gap: 1.5, pb: isLast ? 0 : 2 }}
                      >
                        {/* Garis waktu */}
                        <Box
                          sx={{
                            display: 'flex',
                            flexDirection: 'column',
                            alignItems: 'center',
                            flexShrink: 0
                          }}
                        >
                          <Box
                            sx={{
                              bgcolor: 'primary.main',
                              borderRadius: '50%',
                              height: 10,
                              mt: 0.5,
                              width: 10
                            }}
                          />
                          {!isLast && (
                            <Box
                              sx={{
                                bgcolor: 'divider',
                                flex: 1,
                                minHeight: 28,
                                width: 2
                              }}
                            />
                          )}
                        </Box>
                        <Box sx={{ pb: 0.5 }}>
                          <Typography variant="body2" sx={{ fontWeight: 700 }}>
                            {STATUS_LABEL[h.fromStatus] || h.fromStatus || 'Baru'}{' '}
                            → {STATUS_LABEL[h.toStatus] || h.toStatus}
                          </Typography>
                          <Typography
                            variant="caption"
                            color="text.secondary"
                            sx={{ display: 'block' }}
                          >
                            {new Date(h.createdAt).toLocaleString('id-ID')} •{' '}
                            {actorName}
                          </Typography>
                          {h.notes && (
                            <Typography
                              variant="body2"
                              sx={{ mt: 0.5, fontStyle: 'italic' }}
                            >
                              {h.notes}
                            </Typography>
                          )}
                        </Box>
                      </Box>
                    );
                  })}
              </Box>
            )}
            {history.length === 0 && (
              <Typography color="text.secondary">Belum ada riwayat</Typography>
            )}
          </Card>
        </Grid>

        <Grid item xs={12} md={4}>
          <Card sx={{ p: 3 }}>
            <Typography variant="h6" gutterBottom>Aksi</Typography>
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
              {nextActions.map((a) => (
                <Button key={a.label} variant={a.dialog === 'reject' ? 'outlined' : 'contained'}
                  color={a.dialog === 'reject' ? 'error' : 'primary'}
                  onClick={() => openDialog(a.dialog)}>
                  {a.label}
                </Button>
              ))}
              {data.workOrderId && (
                <Button variant="outlined" onClick={() => navigate(`/app/work-orders/${data.workOrderId}`)}>
                  Buka Work Order
                </Button>
              )}
              {data.publicToken && (
                <Button
                  variant="outlined"
                  component="a"
                  href={`/t/${data.publicToken}`}
                  target="_blank"
                >
                  Dokumen Publik WO
                </Button>
              )}
              {data.signedDocUrl && (
                <Button
                  variant="outlined"
                  color="success"
                  component="a"
                  href={data.signedDocUrl}
                  target="_blank"
                >
                  Lihat Dokumen TTD Pemohon
                </Button>
              )}
              <Button variant="outlined" onClick={() => setPreview(true)}>
                Preview Dokumen
              </Button>
            </Box>
            <Divider sx={{ my: 2 }} />
            <Typography variant="caption" color="text.secondary">Kode Tracking</Typography>
            <Typography sx={{ fontFamily: 'monospace', fontSize: 12, wordBreak: 'break-all' }}>{data.uuid}</Typography>
          </Card>
        </Grid>
      </Grid>

      {/* Dialog aksi */}
      <Dialog open={!!dialog} onClose={() => setDialog(null)} maxWidth="md" fullWidth>
        <DialogTitle>
          {dialog === 'verify' && 'Verifikasi Pengajuan'}
          {dialog === 'plan' && 'Rencanakan Pengerjaan'}
          {dialog === 'convert' && 'Buat Work Order & Mulai Kerjakan'}
          {dialog === 'progress' && 'Update Progres Pengerjaan'}
          {dialog === 'complete' && 'Selesaikan Pekerjaan'}
          {(dialog === 'close' || dialog === 'reject') && 'Tutup Pengajuan'}
        </DialogTitle>
        <DialogContent sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: 2 }}>
          {error && <Alert severity="error">{error}</Alert>}
          {dialog === 'close' && (
            <>
              <Typography variant="body2" color="text.secondary">
                Penutupan oleh atasan pelaksana sebagai tanda pekerjaan diterima beres. Wajib melengkapi Issue dan Root Cause.
              </Typography>
              <TextField
                label="Issue (Permasalahan Sebenarnya) *"
                placeholder="cth: Bearing fan blower macet total karena pelumasan kering"
                multiline
                rows={2}
                value={form.issue}
                onChange={(e) => setForm({ ...form, issue: e.target.value })}
              />
              <TextField
                label="Root Cause (Penyebab Akar Masalah) *"
                placeholder="cth: Interval pelumasan terlewat akibat jadwal PM belum terjadwal di shift malam"
                multiline
                rows={2}
                value={form.rootCause}
                onChange={(e) => setForm({ ...form, rootCause: e.target.value })}
              />
              <TextField label="Nama Atasan Pelaksana *"
                value={form.execBossName} onChange={(e) => setForm({ ...form, execBossName: e.target.value })} />
              <Box>
                <Typography variant="caption" color="text.secondary">Tanda Tangan Atasan Pelaksana *</Typography>
                <Box sx={{ border: '1px dashed #aaa', borderRadius: 1, p: 1, mt: 0.5, minHeight: 70 }}>
                  {bossSign ? <img src={bossSign} alt="TTD Atasan" style={{ maxHeight: 60 }} /> : <Typography variant="caption" color="text.secondary">Belum ada tanda tangan</Typography>}
                </Box>
                <Box sx={{ display: 'flex', gap: 1, mt: 1 }}>
                  <Button size="small" variant="outlined" onClick={() => setSignOpen(true)}>Tanda Tangan</Button>
                  {bossSign && <Button size="small" onClick={() => setBossSign('')}>Hapus</Button>}
                </Box>
              </Box>
            </>
          )}
          {dialog === 'verify' && (
            <>
              <Typography variant="body2" color="text.secondary">
                Periksa kelengkapan data pemohon. Menyetujui berarti pengajuan valid
                dan layak ditindaklanjuti (jadwal + resource ditentukan di tahap berikutnya).
              </Typography>
              <TextField label="Nama Verifikator (SPV/Manager) *"
                value={form.bossName} onChange={(e) => setForm({ ...form, bossName: e.target.value })} />
              <Box>
                <Typography variant="caption" color="text.secondary">Tanda Tangan Verifikator *</Typography>
                <Box sx={{ border: '1px dashed #aaa', borderRadius: 1, p: 1, mt: 0.5, minHeight: 70 }}>
                  {bossSign ? <img src={bossSign} alt="TTD SPV" style={{ maxHeight: 60 }} /> : <Typography variant="caption" color="text.secondary">Belum ada tanda tangan</Typography>}
                </Box>
                <Box sx={{ display: 'flex', gap: 1, mt: 1 }}>
                  <Button size="small" variant="outlined" onClick={() => setSignOpen(true)}>Tanda Tangan</Button>
                  {bossSign && <Button size="small" onClick={() => setBossSign('')}>Hapus</Button>}
                </Box>
              </Box>
            </>
          )}
          {dialog === 'plan' && (
            <>
              <TextField select label="PIC Pelaksana *" SelectProps={{ native: true }}
                value={form.assignedTo} onChange={(e) => setForm({ ...form, assignedTo: e.target.value })}
                InputLabelProps={{ shrink: true }}>
                <option value="">— Pilih teknisi —</option>
                {users.map((u: any) => (
                  <option key={u.id} value={u.id}>{u.firstName} {u.lastName}</option>
                ))}
              </TextField>
              <Grid container spacing={2}>
                <Grid item xs={6}>
                  <TextField fullWidth type="date" label="Estimasi Selesai *" InputLabelProps={{ shrink: true }}
                    value={form.estimateDate} onChange={(e) => setForm({ ...form, estimateDate: e.target.value })} />
                </Grid>
                <Grid item xs={6}>
                  <TextField fullWidth type="number" label="Estimasi Durasi (jam)"
                    inputProps={{ min: 1 }} InputLabelProps={{ shrink: true }}
                    value={form.estimateDuration}
                    onChange={(e) => setForm({ ...form, estimateDuration: e.target.value })} />
                </Grid>
              </Grid>
              <TextField multiline rows={2} label="Catatan Estimasi"
                value={form.estimateNotes} onChange={(e) => setForm({ ...form, estimateNotes: e.target.value })} />
              <TextField multiline rows={3} label="Action Plan / Rencana Tindakan *"
                placeholder="cth: Ganti bearing, cek alignment, test run 30 menit"
                value={form.actionPlan} onChange={(e) => setForm({ ...form, actionPlan: e.target.value })} />
              {sparepartField}
              <FormControlLabel
                control={<Checkbox checked={form.reduceStock}
                  onChange={(e) => setForm({ ...form, reduceStock: e.target.checked })} />}
                label="Kurangi stok & catat Barang Keluar saat Work Order dibuat"
              />
              <TextField multiline rows={2} label="Material lain (di luar stok)"
                placeholder="cth: Oli SAE 40 x5L, seal karet (tidak ada di stok)"
                value={form.materialNeeds} onChange={(e) => setForm({ ...form, materialNeeds: e.target.value })} />
            </>
          )}
          {dialog === 'convert' && (
            <>
              <Alert severity="info">
                Work Order akan dibuat otomatis (status awal <b>Approved</b>) dengan PIC, durasi,
                dan sparepart di bawah ini.
                {form.reduceStock && matParts.length > 0 ? ' Stok sparepart langsung dikurangi.' : ''}
              </Alert>
              <Box>
                <Typography variant="caption" color="text.secondary">PIC Pelaksana</Typography>
                <Typography>{picName(data.assignedTo)}</Typography>
              </Box>
              <Box>
                <Typography variant="caption" color="text.secondary">Estimasi</Typography>
                <Typography>
                  {data.estimateDate ? new Date(data.estimateDate).toLocaleDateString('id-ID') : '-'}
                  {' · '}{estimateDuration} jam
                </Typography>
              </Box>
              <Box>
                <Typography variant="caption" color="text.secondary">Sparepart</Typography>
                {matParts.length === 0
                  ? <Typography color="text.secondary">-</Typography>
                  : matParts.map((p) => (
                    <Typography key={p.partId}>
                      {p.name} x{p.quantity}
                      {form.reduceStock ? ` (stok ${p.stock} → ${p.stock - p.quantity})` : ''}
                    </Typography>
                  ))}
              </Box>
              <TextField multiline rows={2} label="Catatan Progres Awal (opsional)"
                value={form.progressNotes} onChange={(e) => setForm({ ...form, progressNotes: e.target.value })} />
            </>
          )}
          {dialog === 'progress' && (
            <>
              <Typography variant="body2" color="text.secondary">
                Tambahkan catatan perkembangan pengerjaan (bisa diupdate berkali-kali). Setiap entri akan dicatat dengan stempel waktu otomatis.
              </Typography>
              {data.progressNotes && (
                <Box sx={{ p: 1.5, bgcolor: 'background.default', borderRadius: 1, border: '1px solid', borderColor: 'divider', maxHeight: 160, overflowY: 'auto' }}>
                  <Typography variant="caption" color="text.secondary" display="block" sx={{ fontWeight: 600, mb: 0.5 }}>
                    Progres Sebelumnya:
                  </Typography>
                  <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', fontSize: 13 }}>
                    {data.progressNotes}
                  </Typography>
                </Box>
              )}
              <TextField
                multiline
                rows={3}
                label="Catatan Perkembangan Terbaru *"
                placeholder="cth: Bearing sudah diganti, saat ini lanjut proses alignment motor..."
                value={form.progressNotes}
                onChange={(e) => setForm({ ...form, progressNotes: e.target.value })}
              />
            </>
          )}
          {dialog === 'complete' && (
            <>
              <TextField
                multiline
                rows={3}
                label="Deskripsi Hasil Pengerjaan *"
                placeholder="cth: Penggantian bearing dan alignment selesai. Mesin ditest run normal tanpa getaran."
                value={form.completionNotes}
                onChange={(e) => setForm({ ...form, completionNotes: e.target.value })}
              />
              <Box sx={{ border: '1px dashed #cbd5e1', borderRadius: 1.5, p: 2 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
                  <Box>
                    <Typography variant="subtitle2" sx={{ fontWeight: 600 }}>
                      Foto Bukti Penyelesaian *
                    </Typography>
                    <Typography variant="caption" color="text.secondary">
                      Lampirkan minimal 1 foto hasil perbaikan/pengerjaan mesin
                    </Typography>
                  </Box>
                  <Button
                    variant="outlined"
                    size="small"
                    component="label"
                    startIcon={<CameraAltTwoToneIcon />}
                  >
                    Pilih Foto
                    <input
                      type="file"
                      hidden
                      accept="image/*"
                      multiple
                      onChange={(e) => {
                        const files = Array.from(e.target.files || []);
                        files.forEach((file) => {
                          const reader = new FileReader();
                          reader.onloadend = () => {
                            if (typeof reader.result === 'string') {
                              setCompletionPhotos((prev) => [...prev, reader.result as string]);
                            }
                          };
                          reader.readAsDataURL(file);
                        });
                        e.target.value = '';
                      }}
                    />
                  </Button>
                </Box>
                {completionPhotos.length > 0 ? (
                  <Box sx={{ display: 'flex', gap: 1.5, flexWrap: 'wrap', mt: 1.5 }}>
                    {completionPhotos.map((photo, idx) => (
                      <Box
                        key={idx}
                        sx={{
                          position: 'relative',
                          width: 90,
                          height: 90,
                          borderRadius: 1,
                          overflow: 'hidden',
                          border: '1px solid',
                          borderColor: 'divider'
                        }}
                      >
                        <img
                          src={photo}
                          alt={`Bukti ${idx + 1}`}
                          style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                        />
                        <IconButton
                          size="small"
                          onClick={() => setCompletionPhotos((prev) => prev.filter((_, i) => i !== idx))}
                          sx={{
                            position: 'absolute',
                            top: 2,
                            right: 2,
                            bgcolor: 'rgba(0,0,0,0.6)',
                            color: 'white',
                            p: 0.3,
                            '&:hover': { bgcolor: 'rgba(220,38,38,0.9)' }
                          }}
                        >
                          <CloseIcon sx={{ fontSize: 14 }} />
                        </IconButton>
                      </Box>
                    ))}
                  </Box>
                ) : (
                  <Typography variant="caption" color="error.main" display="block">
                    * Belum ada foto terlampir. Wajib melampirkan foto hasil pekerjaan sebelum menyelesaikan.
                  </Typography>
                )}
              </Box>
            </>
          )}
          <TextField multiline rows={2} label={dialog === 'reject' ? 'Alasan Penolakan *' : 'Catatan (opsional)'}
            value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDialog(null)}>Batal</Button>
          {dialog === 'verify' && (
            <Button variant="outlined" color="error" onClick={() => {
              if (!form.notes.trim()) { setError('Isi alasan penolakan pada kolom Catatan.'); return; }
              doUpdate('DITOLAK');
            }}>Tolak</Button>
          )}
          <Button variant="contained" onClick={() => {
            if (dialog === 'verify' && (!form.bossName.trim() || !bossSign)) {
              setError('Nama verifikator dan tanda tangan wajib diisi.');
              return;
            }
            if (dialog === 'plan' && (!form.assignedTo || !form.estimateDate || !form.actionPlan.trim())) {
              setError('PIC, estimasi selesai, dan action plan wajib diisi.');
              return;
            }
            if (dialog === 'plan' && form.reduceStock && matParts.some((p) => Number(p.quantity) > p.stock)) {
              setError('Ada sparepart yang stoknya kurang. Perbaiki jumlahnya atau matikan pengurangan stok.');
              return;
            }
            if (dialog === 'reject' && !form.notes.trim()) {
              setError('Isi alasan penolakan pada kolom Catatan.');
              return;
            }
            if (dialog === 'progress' && !form.progressNotes.trim()) {
              setError('Catatan perkembangan pengerjaan wajib diisi.');
              return;
            }
            if (dialog === 'complete') {
              if (!form.completionNotes.trim()) {
                setError('Deskripsi hasil pengerjaan wajib diisi.');
                return;
              }
              if (completionPhotos.length === 0) {
                setError('Wajib melampirkan minimal 1 foto bukti penyelesaian.');
                return;
              }
            }
            if (dialog === 'close') {
              if (!form.execBossName.trim() || !bossSign) {
                setError('Nama dan tanda tangan atasan pelaksana wajib diisi.');
                return;
              }
              if (!form.issue.trim()) {
                setError('Issue (permasalahan sebenarnya) wajib diisi untuk melakukan closing.');
                return;
              }
              if (!form.rootCause.trim()) {
                setError('Root Cause (akar penyebab masalah) wajib diisi untuk melakukan closing.');
                return;
              }
            }
            const map: any = {
              verify: 'DIVERIFIKASI', plan: 'DIRENCANAKAN', convert: 'DIKONVERSI',
              progress: 'DIKONVERSI', complete: 'SELESAI', close: 'DITUTUP', reject: 'DITOLAK'
            };
            doUpdate(map[dialog]);
          }}>Simpan</Button>
        </DialogActions>
      </Dialog>

      {/* Dialog tanda tangan */}
      <Dialog open={signOpen} onClose={() => setSignOpen(false)}>
        <DialogTitle>Tanda Tangan</DialogTitle>
        <DialogContent>
          <canvas ref={canvasRef} width={320} height={160}
            style={{ border: '1px solid #ccc', borderRadius: 4, touchAction: 'none', cursor: 'crosshair' }}
            onMouseDown={(e) => { const c = canvasRef.current; if (!c) return; const r = c.getBoundingClientRect(); const x = c.getContext('2d'); if (!x) return; x.strokeStyle = '#111'; x.lineWidth = 2; x.beginPath(); x.moveTo(e.clientX - r.left, e.clientY - r.top); (c as any)._draw = true; }}
            onMouseMove={(e) => { const c = canvasRef.current; if (!c || !(c as any)._draw) return; const r = c.getBoundingClientRect(); const x = c.getContext('2d'); if (!x) return; x.lineTo(e.clientX - r.left, e.clientY - r.top); x.stroke(); }}
            onMouseUp={() => { const c = canvasRef.current; if (c) (c as any)._draw = false; }}
            onMouseLeave={() => { const c = canvasRef.current; if (c) (c as any)._draw = false; }}
            onTouchStart={(e) => { const c = canvasRef.current; if (!c) return; const r = c.getBoundingClientRect(); const t = e.touches[0]; const x = c.getContext('2d'); if (!x) return; x.strokeStyle = '#111'; x.lineWidth = 2; x.beginPath(); x.moveTo(t.clientX - r.left, t.clientY - r.top); (c as any)._draw = true; e.preventDefault(); }}
            onTouchMove={(e) => { const c = canvasRef.current; if (!c || !(c as any)._draw) return; const r = c.getBoundingClientRect(); const t = e.touches[0]; const x = c.getContext('2d'); if (!x) return; x.lineTo(t.clientX - r.left, t.clientY - r.top); x.stroke(); e.preventDefault(); }}
            onTouchEnd={() => { const c = canvasRef.current; if (c) (c as any)._draw = false; }}
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => { const c = canvasRef.current; c?.getContext('2d')?.clearRect(0, 0, c.width, c.height); }}>Hapus</Button>
          <Button onClick={() => setSignOpen(false)}>Batal</Button>
          <Button variant="contained" onClick={saveBossSign}>Simpan</Button>
        </DialogActions>
      </Dialog>

      {/* Preview dokumen */}
      <Dialog open={preview} onClose={() => setPreview(false)} maxWidth="md" fullWidth>
        <DialogContent>
          <DocumentPreview data={data} />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => window.print()}>Cetak</Button>
          <Button onClick={() => setPreview(false)}>Tutup</Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
