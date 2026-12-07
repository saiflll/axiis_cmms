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
import { CATEGORY_LABEL } from '../constants';
import type { TodoCategory, TodoForm } from '../types';

export default function AgendaDialog({
  open,
  editing,
  form,
  saving,
  onClose,
  onChange,
  onSubmit
}: {
  open: boolean;
  editing: boolean;
  form: TodoForm;
  saving: boolean;
  onClose: () => void;
  onChange: (patch: Partial<TodoForm>) => void;
  onSubmit: () => void;
}) {
  return (
    <Dialog fullWidth maxWidth="sm" open={open} onClose={onClose}>
      <DialogTitle sx={{ p: 3 }}>
        <Typography variant="h6" sx={{ fontWeight: 700 }}>
          {editing ? 'Edit Agenda' : 'Tambah Agenda Internal'}
        </Typography>
        <Typography variant="body2" color="text.secondary">
          Agenda internal berdiri sendiri (tidak menjadi Work Order).
        </Typography>
      </DialogTitle>
      <DialogContent dividers sx={{ p: 3 }}>
        <Stack spacing={2}>
          <TextField
            fullWidth
            size="small"
            label="Rencana *"
            value={form.uraian}
            onChange={(e) => onChange({ uraian: e.target.value })}
          />
          <TextField
            fullWidth
            size="small"
            select
            label="Kategori"
            value={form.category}
            onChange={(e) => onChange({ category: e.target.value as TodoCategory })}
          >
            <MenuItem value="INTERNAL">{CATEGORY_LABEL.INTERNAL} (hijau)</MenuItem>
            <MenuItem value="WORK_ORDER">{CATEGORY_LABEL.WORK_ORDER} (jingga)</MenuItem>
          </TextField>
          <Grid container spacing={1}>
            <Grid item xs={6}>
              <TextField
                fullWidth
                size="small"
                type="date"
                label="Mulai"
                InputLabelProps={{ shrink: true }}
                value={form.startDate}
                onChange={(e) =>
                  onChange({
                    startDate: e.target.value,
                    endDate: form.endDate < e.target.value ? e.target.value : form.endDate
                  })
                }
              />
            </Grid>
            <Grid item xs={6}>
              <TextField
                fullWidth
                size="small"
                type="date"
                label="Selesai"
                InputLabelProps={{ shrink: true }}
                value={form.endDate}
                onChange={(e) => onChange({ endDate: e.target.value })}
              />
            </Grid>
          </Grid>
          <TextField
            fullWidth
            size="small"
            label="PIC"
            value={form.pic}
            onChange={(e) => onChange({ pic: e.target.value })}
          />
          <TextField
            fullWidth
            size="small"
            label="Catatan"
            multiline
            minRows={2}
            value={form.note}
            onChange={(e) => onChange({ note: e.target.value })}
          />
        </Stack>
      </DialogContent>
      <DialogActions sx={{ p: 2 }}>
        <Button onClick={onClose}>Batal</Button>
        <Button variant="contained" onClick={onSubmit} disabled={saving || !form.uraian.trim()}>
          {saving ? '...' : 'Simpan'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
