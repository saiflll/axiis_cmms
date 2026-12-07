import { useEffect, useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  List,
  ListItem,
  ListItemText,
  IconButton,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Autocomplete,
  Chip,
  CircularProgress,
  Alert
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import PrecisionManufacturingIcon from '@mui/icons-material/PrecisionManufacturing';
import api from 'src/utils/api';

// VendorAssets: kelola relasi vendor <-> mesin (many-to-many) dengan scope.
// Menampilkan kontak + scope vendor, daftar mesin yang disuplai,
// tambah/hapus relasi. Endpoint: GET/POST/DELETE /vendors/:id/assets
interface Props {
  vendorId: number;
  vendorName?: string;
  vendorScope?: string;
  contactName?: string;
  contactPhone?: string;
}

export default function VendorAssets({
  vendorId,
  vendorName,
  vendorScope,
  contactName,
  contactPhone
}: Props) {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [items, setItems] = useState<any[]>([]);
  const [open, setOpen] = useState(false);
  const [assets, setAssets] = useState<any[]>([]);
  const [pick, setPick] = useState<any>(null);
  const [scope, setScope] = useState('');
  const [saving, setSaving] = useState(false);

  const load = async () => {
    setLoading(true);
    setError('');
    try {
      const d: any = await api.get(`vendors/${vendorId}/assets`);
      setItems(Array.isArray(d) ? d : d.content || []);
    } catch (e: any) {
      setError(e?.message || 'Gagal memuat relasi mesin.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [vendorId]);

  const openAdd = async () => {
    setOpen(true);
    setPick(null);
    setScope('');
    try {
      const d: any = await api.get('assets/mini');
      setAssets(Array.isArray(d) ? d : d.content || []);
    } catch {
      setAssets([]);
    }
  };

  const save = async () => {
    if (!pick) return;
    setSaving(true);
    try {
      await api.post(`vendors/${vendorId}/assets`, {
        assetId: pick.id,
        scope: scope.trim() || undefined
      });
      setOpen(false);
      load();
    } catch (e: any) {
      setError(e?.message || 'Gagal menambah relasi.');
    } finally {
      setSaving(false);
    }
  };

  const remove = async (assetId: number) => {
    if (!window.confirm('Hapus relasi vendor-mesin ini?')) return;
    try {
      await api.delete(`vendors/${vendorId}/assets/${assetId}`);
      load();
    } catch (e: any) {
      setError(e?.message || 'Gagal menghapus relasi.');
    }
  };

  return (
    <Card sx={{ mt: 3 }}>
      <CardContent>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
          <Typography variant="h6" sx={{ fontWeight: 600 }}>
            Mesin yang Disuplai
          </Typography>
          <Button variant="outlined" size="small" startIcon={<AddIcon />} onClick={openAdd}>
            Tambah Mesin
          </Button>
        </Box>

        {/* Info kontak + scope vendor */}
        <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap', mb: 2 }}>
          {vendorScope && <Chip label={`Scope: ${vendorScope}`} color="primary" variant="outlined" />}
          {contactName && <Chip label={`Kontak: ${contactName}`} variant="outlined" />}
          {contactPhone && <Chip label={contactPhone} variant="outlined" />}
        </Box>

        {error && <Alert severity="warning" sx={{ mb: 2 }}>{error}</Alert>}
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', p: 3 }}>
            <CircularProgress size={28} />
          </Box>
        ) : items.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            Belum ada mesin yang terhubung dengan {vendorName || 'vendor ini'}.
          </Typography>
        ) : (
          <List dense>
            {items.map((it: any) => (
              <ListItem
                key={it.assetId || it.id}
                divider
                secondaryAction={
                  <IconButton edge="end" color="error" onClick={() => remove(it.assetId || it.id)}>
                    <DeleteIcon />
                  </IconButton>
                }
              >
                <PrecisionManufacturingIcon sx={{ mr: 1.5, color: 'text.secondary' }} />
                <ListItemText
                  primary={it.assetName || it.name || `Mesin #${it.assetId || it.id}`}
                  secondary={it.scope ? `Scope: ${it.scope}` : it.notes || undefined}
                />
              </ListItem>
            ))}
          </List>
        )}
      </CardContent>

      <Dialog open={open} onClose={() => setOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Hubungkan ke Mesin</DialogTitle>
        <DialogContent>
          <Autocomplete
            options={assets}
            getOptionLabel={(o: any) => o.name || o.code || `Mesin #${o.id}`}
            value={pick}
            onChange={(_, v) => setPick(v)}
            renderInput={(params) => (
              <TextField {...params} label="Pilih mesin" margin="normal" fullWidth />
            )}
          />
          <TextField
            label="Scope / bagian yang disuplai (opsional)"
            fullWidth
            margin="normal"
            value={scope}
            onChange={(e) => setScope(e.target.value)}
            placeholder="cth: sparepart elektrikal, jasa kalibrasi"
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>Batal</Button>
          <Button variant="contained" onClick={save} disabled={!pick || saving}>
            {saving ? 'Menyimpan...' : 'Simpan'}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
}
