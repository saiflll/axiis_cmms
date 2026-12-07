import { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Card,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Grid,
  IconButton,
  Menu,
  MenuItem,
  Stack,
  Tooltip,
  Typography
} from '@mui/material';
import CloseTwoToneIcon from '@mui/icons-material/CloseTwoTone';
import RefreshTwoToneIcon from '@mui/icons-material/RefreshTwoTone';
import ArrowDropDownTwoToneIcon from '@mui/icons-material/ArrowDropDownTwoTone';
import VisibilityTwoToneIcon from '@mui/icons-material/VisibilityTwoTone';
import PrintTwoToneIcon from '@mui/icons-material/PrintTwoTone';
import api from 'src/utils/api';
import DocumentSheet, {
  toDocModel
} from 'src/content/public/Request/DocumentSheet';

export type PreventiveStatus =
  | 'DIPROSES'
  | 'DITINJAU'
  | 'DISETUJUI'
  | 'DIBATALKAN';

const STATUS_CONFIG: Record<
  PreventiveStatus,
  { label: string; color: 'info' | 'warning' | 'success' | 'error' }
> = {
  DIPROSES: { label: 'Diproses', color: 'info' },
  DITINJAU: { label: 'Ditinjau', color: 'warning' },
  DISETUJUI: { label: 'Disetujui', color: 'success' },
  DIBATALKAN: { label: 'Dibatalkan', color: 'error' }
};

const ALL_STATUSES: PreventiveStatus[] = [
  'DIPROSES',
  'DITINJAU',
  'DISETUJUI',
  'DIBATALKAN'
];

export default function PreventiveTab() {
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>('');
  const [previewItem, setPreviewItem] = useState<any | null>(null);

  // Status popover state
  const [menuAnchor, setMenuAnchor] = useState<null | HTMLElement>(null);
  const [targetItem, setTargetItem] = useState<any | null>(null);
  const [updating, setUpdating] = useState<boolean>(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data: any = await api.post('public-requests/search', {
        page: 1,
        pageSize: 100,
        type: 'PREVENTIVE',
        sortField: 'createdAt',
        direction: 'DESC'
      });
      setItems(data.content || []);
    } catch (e: any) {
      setError(e?.message || 'Gagal memuat data preventive');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const openStatusMenu = (e: React.MouseEvent<HTMLElement>, item: any) => {
    e.stopPropagation();
    setMenuAnchor(e.currentTarget);
    setTargetItem(item);
  };

  const closeStatusMenu = () => {
    setMenuAnchor(null);
    setTargetItem(null);
  };

  const changeStatus = async (newStatus: PreventiveStatus) => {
    if (!targetItem) return;
    setUpdating(true);
    try {
      const res: any = await api.patch(`public-requests/${targetItem.id}`, {
        preventiveStatus: newStatus
      });
      setItems((prev) =>
        prev.map((it) => (it.id === targetItem.id ? { ...it, ...res } : it))
      );
      if (previewItem && previewItem.id === targetItem.id) {
        setPreviewItem({ ...previewItem, ...res });
      }
      closeStatusMenu();
    } catch (e: any) {
      alert(e?.message || 'Gagal mengubah status');
    } finally {
      setUpdating(false);
    }
  };

  return (
    <Box sx={{ width: '100%' }}>
      <Stack
        direction="row"
        justifyContent="space-between"
        alignItems="center"
        sx={{ mb: 2, px: 1 }}
      >
        <Typography variant="body2" color="text.secondary">
          Menampilkan {items.length} pengajuan Preventive Activity
        </Typography>
        <Button
          variant="outlined"
          size="small"
          startIcon={<RefreshTwoToneIcon />}
          onClick={load}
          disabled={loading}
        >
          Muat Ulang
        </Button>
      </Stack>

      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
          <CircularProgress />
        </Box>
      ) : items.length === 0 ? (
        <Box sx={{ textAlign: 'center', py: 6 }}>
          <Typography variant="body1" color="text.secondary">
            Belum ada pengajuan Preventive Activity.
          </Typography>
        </Box>
      ) : (
        <Grid container spacing={2}>
          {items.map((item) => {
            const rawStatus = (item.preventiveStatus || 'DIPROSES').toUpperCase();
            const curStatus: PreventiveStatus =
              ALL_STATUSES.includes(rawStatus as PreventiveStatus)
                ? (rawStatus as PreventiveStatus)
                : 'DIPROSES';
            const cfg = STATUS_CONFIG[curStatus];
            const dateStr = item.createdAt
              ? new Date(item.createdAt).toLocaleDateString('id-ID', {
                  day: '2-digit',
                  month: 'short',
                  year: 'numeric'
                })
              : '-';

            return (
              <Grid item xs={12} sm={6} md={4} key={item.id}>
                <Card
                  onClick={() => setPreviewItem(item)}
                  sx={{
                    p: 2,
                    cursor: 'pointer',
                    height: '100%',
                    display: 'flex',
                    flexDirection: 'column',
                    justifyContent: 'space-between',
                    border: '1px solid',
                    borderColor: 'divider',
                    borderTop: '4px solid #ea580c',
                    transition: 'all 0.2s',
                    '&:hover': {
                      boxShadow: 3,
                      transform: 'translateY(-2px)'
                    }
                  }}
                >
                  <Box>
                    <Stack
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                      sx={{ mb: 1 }}
                    >
                      <Typography
                        variant="caption"
                        sx={{ fontFamily: 'monospace', fontWeight: 700 }}
                      >
                        {item.customId || `REQ-${item.id}`}
                      </Typography>
                      <Chip
                        label={cfg.label}
                        color={cfg.color}
                        size="small"
                        sx={{ fontWeight: 600, height: 22 }}
                      />
                    </Stack>

                    <Typography
                      variant="h6"
                      sx={{
                        fontSize: 15,
                        fontWeight: 700,
                        lineHeight: 1.3,
                        mb: 0.5
                      }}
                    >
                      {item.assetName || item.machineNo || 'Mesin / Komponen'}
                    </Typography>

                    {item.machineNo && item.assetName && (
                      <Typography
                        variant="caption"
                        color="text.secondary"
                        sx={{ display: 'block', mb: 1 }}
                      >
                        No: {item.machineNo}
                      </Typography>
                    )}

                    <Typography
                      variant="body2"
                      color="text.secondary"
                      sx={{
                        display: '-webkit-box',
                        WebkitLineClamp: 2,
                        WebkitBoxOrient: 'vertical',
                        overflow: 'hidden',
                        mb: 1.5,
                        fontSize: 13
                      }}
                    >
                      {item.description || '-'}
                    </Typography>

                    {item.suggestedAction && (
                      <Box
                        sx={{
                          p: 1,
                          mb: 1.5,
                          borderRadius: 1,
                          bgcolor: 'background.default',
                          border: '1px dashed',
                          borderColor: 'divider'
                        }}
                      >
                        <Typography
                          variant="caption"
                          color="text.secondary"
                          sx={{ display: 'block', fontWeight: 600 }}
                        >
                          Saran Preventive:
                        </Typography>
                        <Typography
                          variant="body2"
                          sx={{
                            fontSize: 12,
                            display: '-webkit-box',
                            WebkitLineClamp: 2,
                            WebkitBoxOrient: 'vertical',
                            overflow: 'hidden'
                          }}
                        >
                          {item.suggestedAction}
                        </Typography>
                      </Box>
                    )}
                  </Box>

                  <Box sx={{ pt: 1, borderTop: '1px solid', borderColor: 'divider' }}>
                    <Stack
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                    >
                      <Box>
                        <Typography variant="caption" sx={{ fontWeight: 600 }}>
                          {item.requesterName || '-'}
                        </Typography>
                        <Typography
                          variant="caption"
                          color="text.secondary"
                          sx={{ display: 'block' }}
                        >
                          {dateStr}
                        </Typography>
                      </Box>

                      <Stack direction="row" spacing={0.5} alignItems="center">
                        <Button
                          size="small"
                          variant="outlined"
                          endIcon={<ArrowDropDownTwoToneIcon />}
                          onClick={(e) => openStatusMenu(e, item)}
                          sx={{ textTransform: 'none', py: 0.3, px: 1, fontSize: 12 }}
                        >
                          Status
                        </Button>
                        <Tooltip title="Preview Dokumen FRM/ENG07/00">
                          <IconButton
                            size="small"
                            color="primary"
                            onClick={(e) => {
                              e.stopPropagation();
                              setPreviewItem(item);
                            }}
                          >
                            <VisibilityTwoToneIcon fontSize="small" />
                          </IconButton>
                        </Tooltip>
                      </Stack>
                    </Stack>
                  </Box>
                </Card>
              </Grid>
            );
          })}
        </Grid>
      )}

      {/* Menu ganti status manual */}
      <Menu
        anchorEl={menuAnchor}
        open={Boolean(menuAnchor)}
        onClose={closeStatusMenu}
      >
        {ALL_STATUSES.map((st) => (
          <MenuItem
            key={st}
            disabled={updating}
            onClick={() => changeStatus(st)}
            selected={
              targetItem &&
              (targetItem.preventiveStatus || 'DIPROSES').toUpperCase() === st
            }
          >
            <Chip
              label={STATUS_CONFIG[st].label}
              color={STATUS_CONFIG[st].color}
              size="small"
              sx={{ fontWeight: 600, mr: 1, minWidth: 80 }}
            />
          </MenuItem>
        ))}
      </Menu>

      {/* Dialog Preview Dokumen FRM/ENG07/00 */}
      <Dialog
        open={Boolean(previewItem)}
        onClose={() => setPreviewItem(null)}
        maxWidth="md"
        fullWidth
        scroll="paper"
      >
        <DialogTitle
          sx={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            pb: 1
          }}
        >
          <Box>
            <Typography variant="h6">
              Preview FRM/ENG07/00 — Request Preventive Activity
            </Typography>
            <Typography variant="caption" color="text.secondary">
              ID: {previewItem?.customId || `REQ-${previewItem?.id}`} • Status:{' '}
              {STATUS_CONFIG[
                (previewItem?.preventiveStatus || 'DIPROSES').toUpperCase() as PreventiveStatus
              ]?.label || 'Diproses'}
            </Typography>
          </Box>
          <IconButton onClick={() => setPreviewItem(null)} size="small">
            <CloseTwoToneIcon />
          </IconButton>
        </DialogTitle>
        <DialogContent dividers sx={{ p: { xs: 1, sm: 2 }, bgcolor: '#f4f5f7' }}>
          {previewItem && (
            <Box
              sx={{
                display: 'flex',
                justifyContent: 'center',
                overflowX: 'auto',
                py: 1
              }}
            >
              <DocumentSheet
                doc={toDocModel(previewItem, { variant: '007' })}
                showPrint={false}
              />
            </Box>
          )}
        </DialogContent>
        <DialogActions sx={{ px: 2, py: 1.5, justifyContent: 'space-between' }}>
          <Button
            startIcon={<PrintTwoToneIcon />}
            variant="outlined"
            onClick={() => window.print()}
          >
            Cetak Dokumen
          </Button>
          <Button onClick={() => setPreviewItem(null)} variant="contained">
            Tutup
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
