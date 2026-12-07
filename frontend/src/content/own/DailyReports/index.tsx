import { useEffect, useState, useContext, useMemo } from 'react';
import {
  Box,
  Button,
  Card,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  IconButton,
  InputAdornment,
  MenuItem,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TablePagination,
  TableRow,
  TextField,
  Tooltip,
  Typography,
  alpha,
  useTheme
} from '@mui/material';
import DeleteTwoToneIcon from '@mui/icons-material/DeleteTwoTone';
import VisibilityTwoToneIcon from '@mui/icons-material/VisibilityTwoTone';
import ContentCopyTwoToneIcon from '@mui/icons-material/ContentCopyTwoTone';
import OpenInNewTwoToneIcon from '@mui/icons-material/OpenInNewTwoTone';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import BuildTwoToneIcon from '@mui/icons-material/BuildTwoTone';
import HandymanTwoToneIcon from '@mui/icons-material/HandymanTwoTone';
import AssignmentTwoToneIcon from '@mui/icons-material/AssignmentTwoTone';
import FilterAltOffTwoToneIcon from '@mui/icons-material/FilterAltOffTwoTone';
import {
  FolderTab,
  FolderTabCard,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import api, { getErrorMessage } from 'src/utils/api';
import { CustomSnackBarContext } from 'src/contexts/CustomSnackBarContext';
import useTitle from 'src/hooks/useTitle';
import useSearch from 'src/hooks/useSearch';
import { copyText } from 'src/utils/qr';
import { formatDateLong, formatDateTable } from 'src/utils/dateFormat';
import { DAILY_STATUS, DAILY_TYPE, statusMeta } from 'src/utils/constants/status';
import {
  compactButtonSx,
  compactIconButtonSx,
  compactTextFieldSx
} from 'src/theme/compactControls';

type ItemType = 'BREAKDOWN' | 'ACTIVITY' | 'PM';
type ItemStatus = 'OPEN' | 'CLOSE' | 'PENDING';

type WorkItem = {
  tipe: ItemType;
  mesin: string;
  problem: string;
  action: string;
  status: ItemStatus;
  timeStart: string;
  timeEnd: string;
  sparepart: string;
  workOrderId?: string;
};

export default function DailyReports() {
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const theme = useTheme();
  useTitle('Laporan Harian');

  const [filterDate, setFilterDate] = useState('');
  const [filterShift, setFilterShift] = useState('');
  const [searchQuery, setSearchQuery] = useState('');

  const { rows: reports, loading, reload, setRows: setReports } = useSearch<any>(
    'maintenance/daily-reports',
    useMemo(() => (filterDate ? { date: filterDate, pageSize: 200 } : { pageSize: 200 }), [filterDate])
  );

  // Pagination
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(10);

  // Detail Modal
  const [detailReport, setDetailReport] = useState<any | null>(null);

  const publicFormUrl =
    typeof window !== 'undefined'
      ? `${window.location.origin}/request/daily-report`
      : '/request/daily-report';

  const handleDelete = async (id: number) => {
    if (!window.confirm('Hapus rekaman laporan harian ini?')) return;
    try {
      await api.deletes(`maintenance/daily-reports/${id}`);
      showSnackBar('Laporan harian berhasil dihapus', 'success');
      reload();
    } catch (e: any) {
      showSnackBar(getErrorMessage(e, 'Gagal menghapus laporan'), 'error');
    }
  };

  const copyLink = () => {
    copyText(publicFormUrl, (ok) => {
      if (ok) showSnackBar('Tautan formulir publik tersalin ke clipboard', 'success');
      else showSnackBar('Tautan: ' + publicFormUrl, 'success');
    });
  };

  // Filter & Search
  const filteredReports = reports.filter((r) => {
    if (filterShift && String(r.shift) !== filterShift) return false;
    if (!searchQuery) return true;
    const q = searchQuery.toLowerCase();
    const mppMatch = (r.mpp || '').toLowerCase().includes(q);
    const contentMatch = (r.content || '').toLowerCase().includes(q);
    return mppMatch || contentMatch;
  });

  const parseContent = (r: any): { items: WorkItem[]; followUps: string[] } => {
    let parsed: any = {};
    try {
      parsed = JSON.parse(r.content || '{}');
    } catch {
      parsed = {};
    }
    return {
      items: parsed.items || [],
      followUps: parsed.followUps || []
    };
  };

  return (
    <Box sx={{ p: { xs: 2, sm: 3 } }}>
      <FolderTabsContainer sx={{ mb: 0, flexWrap: 'wrap', rowGap: 1 }}>
        <FolderTabs value="REPORTS">
          <FolderTab label="Laporan Harian" value="REPORTS" />
        </FolderTabs>

        <Stack
          direction="row"
          spacing={1}
          flexWrap="wrap"
          alignItems="center"
          sx={{ pb: 0.75, width: { xs: '100%', md: 'auto' }, justifyContent: { xs: 'flex-start', md: 'flex-end' } }}
        >
          <TextField
            size="small"
            placeholder="Cari teknisi/mesin..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            InputProps={{
              startAdornment: (
                <InputAdornment position="start">
                  <SearchTwoToneIcon fontSize="small" />
                </InputAdornment>
              )
            }}
            sx={{
              minWidth: 180,
              ...compactTextFieldSx
            }}
          />

          <TextField
            size="small"
            type="date"
            value={filterDate}
            onChange={(e) => setFilterDate(e.target.value)}
            sx={{
              width: 140,
              ...compactTextFieldSx
            }}
          />

          <TextField
            size="small"
            select
            value={filterShift}
            onChange={(e) => setFilterShift(e.target.value)}
            SelectProps={{ displayEmpty: true }}
            sx={{
              width: 110,
              ...compactTextFieldSx
            }}
          >
            <MenuItem value="">Semua Shift</MenuItem>
            <MenuItem value="1">Shift 1</MenuItem>
            <MenuItem value="2">Shift 2</MenuItem>
            <MenuItem value="3">Shift 3</MenuItem>
          </TextField>

          <Tooltip title="Reset Filter">
              <IconButton
                size="small"
                onClick={() => {
                  setFilterDate('');
                  setFilterShift('');
                  setSearchQuery('');
                }}
                sx={compactIconButtonSx}
              >
                <FilterAltOffTwoToneIcon fontSize="small" />
              </IconButton>
            </Tooltip>

            <Button
              size="small"
              variant="outlined"
              startIcon={<ContentCopyTwoToneIcon fontSize="small" />}
              onClick={copyLink}
              sx={compactButtonSx}
            >
              Salin Link Form
            </Button>

            <Button
              size="small"
              variant="contained"
              startIcon={<OpenInNewTwoToneIcon fontSize="small" />}
              onClick={() => window.open(publicFormUrl, '_blank')}
              sx={compactButtonSx}
            >
              Buka Form Input
            </Button>
        </Stack>
      </FolderTabsContainer>

      {/* Table Card */}
      <FolderTabCard
        sx={{
          borderRadius: '0 0 12px 12px',
          boxShadow: '0 2px 10px rgba(0,0,0,0.03)',
          overflow: 'hidden'
        }}
      >
        <TableContainer>
          <Table size="medium">
            <TableHead>
              <TableRow sx={{ bgcolor: alpha(theme.palette.background.default, 0.7) }}>
                <TableCell sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  TANGGAL &amp; SHIFT
                </TableCell>
                <TableCell sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  TEKNISI (MPP)
                </TableCell>
                <TableCell sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  RINGKASAN PEKERJAAN
                </TableCell>
                <TableCell sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  MESIN / PROBLEM UTAMA
                </TableCell>
                <TableCell sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  STATUS
                </TableCell>
                <TableCell align="center" sx={{ fontWeight: 700, fontSize: '0.78rem' }}>
                  AKSI
                </TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={6} align="center" sx={{ py: 6 }}>
                    <CircularProgress size={32} />
                  </TableCell>
                </TableRow>
              ) : filteredReports.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} align="center" sx={{ py: 6 }}>
                    <Typography color="text.secondary">
                      Tidak ada data laporan harian ditemukan.
                    </Typography>
                  </TableCell>
                </TableRow>
              ) : (
                filteredReports
                  .slice(page * rowsPerPage, page * rowsPerPage + rowsPerPage)
                  .map((r) => {
                    const { items } = parseContent(r);
                    const breakdownCount = items.filter(
                      (i) => i.tipe === 'BREAKDOWN'
                    ).length;
                    const activityCount = items.filter(
                      (i) => i.tipe === 'ACTIVITY'
                    ).length;
                    const pmCount = items.filter((i) => i.tipe === 'PM').length;

                    const allDone =
                      items.length > 0 &&
                      items.every((i) => i.status === 'CLOSE');
                    const hasPending = items.some(
                      (i) => i.status === 'PENDING'
                    );

                    const dateFormatted = formatDateTable(r.tanggal);

                    return (
                      <TableRow
                        key={r.id}
                        hover
                        sx={{
                          transition: 'background-color 0.15s ease'
                        }}
                      >
                        {/* Tanggal & Shift */}
                        <TableCell>
                          <Typography
                            variant="body2"
                            sx={{ fontWeight: 700, fontSize: '0.85rem' }}
                          >
                            {dateFormatted}
                          </Typography>
                          <Chip
                            size="small"
                            label={`Shift ${r.shift || '-'}`}
                            color="primary"
                            variant="outlined"
                            sx={{
                              height: 20,
                              fontSize: '0.7rem',
                              fontWeight: 700,
                              mt: 0.5
                            }}
                          />
                        </TableCell>

                        {/* Teknisi (MPP) */}
                        <TableCell>
                          <Typography
                            variant="body2"
                            sx={{ fontWeight: 600, color: 'text.primary' }}
                          >
                            {r.mpp || '—'}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            ID #{r.id}
                          </Typography>
                        </TableCell>

                        {/* Ringkasan Badges */}
                        <TableCell>
                          <Stack direction="row" spacing={0.75} flexWrap="wrap">
                            {breakdownCount > 0 && (
                              <Chip
                                size="small"
                                icon={<BuildTwoToneIcon fontSize="small" />}
                                label={`${breakdownCount} Kerusakan`}
                                sx={{
                                  height: 22,
                                  fontSize: '0.72rem',
                                  fontWeight: 700,
                                  bgcolor: alpha('#dc2626', 0.1),
                                  color: '#dc2626'
                                }}
                              />
                            )}
                            {activityCount > 0 && (
                              <Chip
                                size="small"
                                icon={<HandymanTwoToneIcon fontSize="small" />}
                                label={`${activityCount} Pekerjaan`}
                                sx={{
                                  height: 22,
                                  fontSize: '0.72rem',
                                  fontWeight: 700,
                                  bgcolor: alpha('#2563eb', 0.1),
                                  color: '#2563eb'
                                }}
                              />
                            )}
                            {pmCount > 0 && (
                              <Chip
                                size="small"
                                icon={<AssignmentTwoToneIcon fontSize="small" />}
                                label={`${pmCount} Perawatan`}
                                sx={{
                                  height: 22,
                                  fontSize: '0.72rem',
                                  fontWeight: 700,
                                  bgcolor: alpha('#059669', 0.1),
                                  color: '#059669'
                                }}
                              />
                            )}
                            {items.length === 0 && (
                              <Typography variant="caption" color="text.secondary">
                                Tidak ada rincian
                              </Typography>
                            )}
                          </Stack>
                        </TableCell>

                        {/* Mesin & Problem Utama */}
                        <TableCell sx={{ maxWidth: 280 }}>
                          {items.length > 0 ? (
                            <Box>
                              <Typography
                                variant="body2"
                                sx={{ fontWeight: 700 }}
                                noWrap
                              >
                                {items[0].mesin || 'Mesin Umum'}
                              </Typography>
                              <Typography
                                variant="caption"
                                color="text.secondary"
                                sx={{
                                  display: '-webkit-box',
                                  WebkitLineClamp: 1,
                                  WebkitBoxOrient: 'vertical',
                                  overflow: 'hidden'
                                }}
                              >
                                {items[0].problem || items[0].action || '—'}
                              </Typography>
                              {items.length > 1 && (
                                <Typography
                                  variant="caption"
                                  color="primary"
                                  sx={{ fontWeight: 600 }}
                                >
                                  +{items.length - 1} tugas lainnya
                                </Typography>
                              )}
                            </Box>
                          ) : (
                            <Typography variant="caption" color="text.secondary">
                              —
                            </Typography>
                          )}
                        </TableCell>

                        {/* Status */}
                        <TableCell>
                          <Chip
                            size="small"
                            label={
                              allDone
                                ? 'Selesai'
                                : hasPending
                                ? 'Menunggu'
                                : 'Aktif'
                            }
                            color={
                              allDone
                                ? 'success'
                                : hasPending
                                ? 'warning'
                                : 'info'
                            }
                            sx={{
                              height: 22,
                              fontSize: '0.72rem',
                              fontWeight: 700
                            }}
                          />
                        </TableCell>

                        {/* Aksi */}
                        <TableCell align="center">
                          <Stack
                            direction="row"
                            spacing={0.5}
                            justifyContent="center"
                          >
                            <Tooltip arrow title="Lihat Rincian">
                              <IconButton
                                size="small"
                                color="primary"
                                onClick={() => setDetailReport(r)}
                              >
                                <VisibilityTwoToneIcon fontSize="small" />
                              </IconButton>
                            </Tooltip>
                            <Tooltip arrow title="Hapus Laporan">
                              <IconButton
                                size="small"
                                color="error"
                                onClick={() => handleDelete(r.id)}
                              >
                                <DeleteTwoToneIcon fontSize="small" />
                              </IconButton>
                            </Tooltip>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    );
                  })
              )}
            </TableBody>
          </Table>
        </TableContainer>

        <TablePagination
          component="div"
          count={filteredReports.length}
          page={page}
          onPageChange={(_, p) => setPage(p)}
          rowsPerPage={rowsPerPage}
          onRowsPerPageChange={(e) => {
            setRowsPerPage(parseInt(e.target.value, 10));
            setPage(0);
          }}
          labelRowsPerPage="Baris per halaman:"
        />
      </FolderTabCard>

      {/* Modal Detail Rincian Laporan */}
      {detailReport && (
        <Dialog
          open={Boolean(detailReport)}
          onClose={() => setDetailReport(null)}
          maxWidth="md"
          fullWidth
        >
          <DialogTitle sx={{ pb: 1 }}>
            <Box
              sx={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center'
              }}
            >
              <Box>
                <Typography variant="h4" sx={{ fontWeight: 800 }}>
                  Rincian Laporan Harian
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  Shift {detailReport.shift} · {formatDateLong(detailReport.tanggal)}{' '}
                  · MPP: {detailReport.mpp || '—'}
                </Typography>
              </Box>
              <Chip
                label={`ID #${detailReport.id}`}
                size="small"
                variant="outlined"
              />
            </Box>
          </DialogTitle>
          <Divider />
          <DialogContent sx={{ pt: 2 }}>
            {(() => {
              const { items, followUps } = parseContent(detailReport);
              return (
                <Stack spacing={2.5}>
                  <Box>
                    <Typography
                      variant="subtitle2"
                      sx={{ fontWeight: 700, mb: 1 }}
                    >
                      Daftar Pekerjaan ({items.length})
                    </Typography>
                    <TableContainer
                      component={Card}
                      variant="outlined"
                      sx={{ borderRadius: 1.5 }}
                    >
                      <Table size="small">
                        <TableHead>
                          <TableRow sx={{ bgcolor: '#f8fafc' }}>
                            <TableCell sx={{ fontWeight: 700 }}>Tipe</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Mesin</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Uraian Masalah</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Tindakan</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Waktu</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Sparepart</TableCell>
                            <TableCell sx={{ fontWeight: 700 }}>Status</TableCell>
                          </TableRow>
                        </TableHead>
                        <TableBody>
                          {items.length === 0 ? (
                            <TableRow>
                              <TableCell colSpan={7} align="center">
                                Tidak ada rincian pekerjaan.
                              </TableCell>
                            </TableRow>
                          ) : (
                            items.map((it, idx) => {
                              const type = statusMeta(DAILY_TYPE, it.tipe);
                              const status = statusMeta(DAILY_STATUS, it.status);
                              return (
                                <TableRow key={idx}>
                                  <TableCell>
                                    <Chip
                                      size="small"
                                      label={type.label}
                                      sx={{
                                        fontWeight: 700,
                                        fontSize: '0.7rem',
                                        bgcolor: `${type.color}1a`,
                                        color: type.color
                                      }}
                                    />
                                  </TableCell>
                                  <TableCell sx={{ fontWeight: 600 }}>
                                    {it.mesin || '—'}
                                  </TableCell>
                                  <TableCell>{it.problem || '—'}</TableCell>
                                  <TableCell>{it.action || '—'}</TableCell>
                                  <TableCell>
                                    {it.timeStart
                                      ? `${it.timeStart} – ${it.timeEnd || '?'}`
                                      : '—'}
                                  </TableCell>
                                  <TableCell>{it.sparepart || '—'}</TableCell>
                                  <TableCell>
                                    <Chip
                                      size="small"
                                      label={status.label}
                                      color={
                                        it.status === 'CLOSE'
                                          ? 'success'
                                          : it.status === 'PENDING'
                                          ? 'warning'
                                          : 'error'
                                      }
                                      variant="outlined"
                                      sx={{ height: 20, fontSize: '0.68rem', fontWeight: 700 }}
                                    />
                                  </TableCell>
                                </TableRow>
                              );
                            })
                          )}
                        </TableBody>
                      </Table>
                    </TableContainer>
                  </Box>

                  {followUps.length > 0 && (
                    <Box
                      sx={{
                        p: 2,
                        borderRadius: 1.5,
                        bgcolor: alpha(theme.palette.warning.main, 0.08),
                        border: `1px solid ${alpha(theme.palette.warning.main, 0.2)}`
                      }}
                    >
                      <Typography
                        variant="subtitle2"
                        sx={{ fontWeight: 700, color: 'warning.dark', mb: 0.5 }}
                      >
                        Catatan &amp; Follow Up:
                      </Typography>
                      {followUps.map((f, i) => (
                        <Typography
                          key={i}
                          variant="body2"
                          sx={{ display: 'block' }}
                        >
                          • {f}
                        </Typography>
                      ))}
                    </Box>
                  )}
                </Stack>
              );
            })()}
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button
              variant="outlined"
              onClick={() => setDetailReport(null)}
            >
              Tutup
            </Button>
          </DialogActions>
        </Dialog>
      )}
    </Box>
  );
}
