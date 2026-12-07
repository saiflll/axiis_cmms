import { useEffect, useState } from 'react';
import {
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  List,
  ListItem,
  ListItemText,
  Stack,
  TextField,
  Typography
} from '@mui/material';
import ReportProblemIcon from '@mui/icons-material/ReportProblem';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import api from 'src/utils/api';

/**
 * Temuan (issue) yang terkait dengan Work Order ini.
 *
 * Temuan dikelola langsung dari halaman Work Order: bisa ditambah (dengan
 * tautan ke WO) dan dilihat detailnya di dialog — tidak ada lagi halaman
 * Issue terpisah.
 */
interface Props {
  workOrderId: number;
  woSource?: string;
  requestId?: number | null;
}

interface IssueForm {
  issue: string;
  rootCause: string;
  actionPlan: string;
  pic: string;
  mesin: string;
}

const EMPTY_FORM: IssueForm = {
  issue: '',
  rootCause: '',
  actionPlan: '',
  pic: '',
  mesin: ''
};

export default function WOIssueLink({ workOrderId, woSource }: Props) {
  const [loading, setLoading] = useState(true);
  const [issues, setIssues] = useState<any[]>([]);
  const [openCreate, setOpenCreate] = useState(false);
  const [detail, setDetail] = useState<any>(null);
  const [form, setForm] = useState<IssueForm>(EMPTY_FORM);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const load = async () => {
    try {
      const d: any = await api
        .post('maintenance/issues/search', { workOrderId, page: 1, pageSize: 20 })
        .catch(() => null);
      const list = d ? (Array.isArray(d) ? d : d.content || []) : [];
      setIssues(list);
    } catch {
      setIssues([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [workOrderId]);

  const submit = async () => {
    if (!form.issue.trim()) return;
    setSaving(true);
    setError('');
    try {
      await api.post('maintenance/issues', {
        ...form,
        workOrderId
      });
      setOpenCreate(false);
      setForm(EMPTY_FORM);
      await load();
    } catch (e: any) {
      setError(e?.message || 'Gagal menyimpan temuan');
    } finally {
      setSaving(false);
    }
  };

  return (
    <Card sx={{ mt: 3 }}>
      <CardContent>
        <Box
          sx={{
            alignItems: 'center',
            display: 'flex',
            gap: 1,
            mb: 1
          }}
        >
          <ReportProblemIcon color="warning" />
          <Typography variant="h6" sx={{ fontWeight: 600, flex: 1 }}>
            Temuan Terkait
          </Typography>
          {woSource === 'FINDING' && (
            <Chip label="Dibuat dari temuan" color="warning" size="small" />
          )}
          <Button
            size="small"
            variant="contained"
            startIcon={<AddTwoToneIcon />}
            onClick={() => setOpenCreate(true)}
          >
            Tambah Temuan
          </Button>
        </Box>

        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', p: 2 }}>
            <CircularProgress size={24} />
          </Box>
        ) : issues.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            Belum ada temuan yang terhubung dengan Work Order ini. Temuan bisa
            ditambahkan langsung di sini.
          </Typography>
        ) : (
          <List dense>
            {issues.map((is: any) => (
              <ListItem
                key={is.id}
                divider
                secondaryAction={
                  <Button size="small" onClick={() => setDetail(is)}>
                    Lihat Detail
                  </Button>
                }
              >
                <ListItemText
                  primary={is.title || is.issue || `Temuan #${is.id}`}
                  secondary={[
                    is.mesin ? `Mesin: ${is.mesin}` : null,
                    is.status ? `Status: ${is.status}` : null,
                    is.findingStatus ? `Finding: ${is.findingStatus}` : null
                  ]
                    .filter(Boolean)
                    .join(' • ')}
                />
              </ListItem>
            ))}
          </List>
        )}
      </CardContent>

      {/* Dialog tambah temuan */}
      <Dialog
        fullWidth
        maxWidth="sm"
        open={openCreate}
        onClose={() => setOpenCreate(false)}
      >
        <DialogTitle sx={{ p: 3 }}>
          <Typography variant="h6" sx={{ fontWeight: 700 }}>
            Tambah Temuan
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Temuan otomatis tertaut ke Work Order ini.
          </Typography>
        </DialogTitle>
        <DialogContent dividers sx={{ p: 3 }}>
          <Stack spacing={2}>
            <TextField
              fullWidth
              size="small"
              label="Temuan *"
              multiline
              minRows={2}
              value={form.issue}
              onChange={(e) => setForm({ ...form, issue: e.target.value })}
            />
            <TextField
              fullWidth
              size="small"
              label="Mesin / Aset"
              value={form.mesin}
              onChange={(e) => setForm({ ...form, mesin: e.target.value })}
            />
            <TextField
              fullWidth
              size="small"
              label="Root Cause"
              value={form.rootCause}
              onChange={(e) => setForm({ ...form, rootCause: e.target.value })}
            />
            <TextField
              fullWidth
              size="small"
              label="Action Plan"
              multiline
              minRows={2}
              value={form.actionPlan}
              onChange={(e) => setForm({ ...form, actionPlan: e.target.value })}
            />
            <TextField
              fullWidth
              size="small"
              label="PIC"
              value={form.pic}
              onChange={(e) => setForm({ ...form, pic: e.target.value })}
            />
            {error && (
              <Typography variant="body2" color="error">
                {error}
              </Typography>
            )}
          </Stack>
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setOpenCreate(false)}>Batal</Button>
          <Button
            variant="contained"
            onClick={submit}
            disabled={saving || !form.issue.trim()}
          >
            {saving ? '...' : 'Simpan'}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Dialog detail temuan */}
      <Dialog
        fullWidth
        maxWidth="sm"
        open={!!detail}
        onClose={() => setDetail(null)}
      >
        <DialogTitle sx={{ p: 3 }}>
          <Typography variant="h6" sx={{ fontWeight: 700 }}>
            Detail Temuan
          </Typography>
        </DialogTitle>
        <DialogContent dividers sx={{ p: 3 }}>
          {detail && (
            <Stack spacing={1.5}>
              <DetailRow label="Temuan" value={detail.issue} />
              <DetailRow label="Mesin" value={detail.mesin} />
              <DetailRow label="Status" value={detail.status} />
              <DetailRow label="Finding" value={detail.findingStatus} />
              <DetailRow label="Root Cause" value={detail.rootCause} />
              <DetailRow label="Action Plan" value={detail.actionPlan} />
              <DetailRow
                label="Kebutuhan Sparepart"
                value={detail.kebutuhanSparepart}
              />
              <DetailRow label="PIC" value={detail.pic} />
            </Stack>
          )}
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button variant="contained" onClick={() => setDetail(null)}>
            Tutup
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
}

const DetailRow: React.FC<{ label: string; value?: string | null }> = ({
  label,
  value
}) => (
  <Box>
    <Typography variant="caption" color="text.secondary">
      {label}
    </Typography>
    <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap' }}>
      {value || '-'}
    </Typography>
  </Box>
);
