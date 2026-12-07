import {
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Grid,
  MenuItem,
  Stack,
  TextField,
  Typography
} from '@mui/material';
import type { PmForm } from '../types';

export default function PmDialog({
  open,
  form,
  saving,
  assets,
  onClose,
  onChange,
  onSubmit
}: {
  open: boolean;
  form: PmForm;
  saving: boolean;
  assets: any[];
  onClose: () => void;
  onChange: (patch: Partial<PmForm>) => void;
  onSubmit: () => void;
}) {
  return (
    <Dialog fullWidth maxWidth="sm" open={open} onClose={onClose}>
      <DialogTitle sx={{ p: 3 }}>
        <Typography variant="h6" sx={{ fontWeight: 700 }}>
          Preventive Maintenance Baru
        </Typography>
        <Typography variant="body2" color="text.secondary">
          Work Order dibuat otomatis oleh scheduler sesuai jadwal.
        </Typography>
      </DialogTitle>
      <DialogContent dividers sx={{ p: 3 }}>
        <Stack spacing={2}>
          <TextField
            fullWidth
            size="small"
            label="Nama Plan *"
            value={form.name}
            onChange={(e) => onChange({ name: e.target.value })}
          />
          <TextField
            fullWidth
            size="small"
            multiline
            minRows={2}
            label="Deskripsi"
            value={form.description}
            onChange={(e) => onChange({ description: e.target.value })}
          />
          <Grid container spacing={1}>
            <Grid item xs={6}>
              <TextField
                fullWidth
                size="small"
                type="date"
                label="Tanggal Mulai"
                InputLabelProps={{ shrink: true }}
                value={form.dueDate}
                onChange={(e) => onChange({ dueDate: e.target.value })}
              />
            </Grid>
            <Grid item xs={6}>
              <TextField
                fullWidth
                size="small"
                type="number"
                label="Frekuensi (hari)"
                value={form.frequencyDays}
                onChange={(e) => onChange({ frequencyDays: e.target.value })}
              />
            </Grid>
          </Grid>
          <TextField
            fullWidth
            size="small"
            select
            label="Mesin / Asset"
            value={form.assetId}
            onChange={(e) => onChange({ assetId: e.target.value })}
          >
            <MenuItem value="">— Tidak ada —</MenuItem>
            {assets.map((a: any) => (
              <MenuItem key={a.id} value={a.id}>
                {a.name || a.customId}
              </MenuItem>
            ))}
          </TextField>
        </Stack>
      </DialogContent>
      <DialogActions sx={{ p: 2 }}>
        <Button onClick={onClose}>Batal</Button>
        <Button variant="contained" onClick={onSubmit} disabled={saving || !form.name.trim()}>
          {saving ? '...' : 'Simpan'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
