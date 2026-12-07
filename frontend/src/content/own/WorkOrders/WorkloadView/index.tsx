import { useCallback, useContext, useEffect, useMemo, useState } from 'react';
import {
  Avatar,
  Box,
  Button,
  ButtonGroup,
  Card,
  CardContent,
  CardHeader,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  FormControl,
  Grid,
  IconButton,
  InputLabel,
  MenuItem,
  OutlinedInput,
  Pagination,
  Select,
  Stack,
  TextField,
  Tooltip,
  Typography,
  alpha,
  useTheme
} from '@mui/material';
import {
  addDays,
  addWeeks,
  differenceInCalendarWeeks,
  eachDayOfInterval,
  endOfWeek,
  format,
  isAfter,
  isSameDay,
  isSameMonth,
  startOfMonth,
  startOfWeek,
  subMonths,
  subWeeks
} from 'date-fns';
import { useTranslation } from 'react-i18next';
import { useDispatch, useSelector } from 'src/store';
import {
  getOverview,
  getUnscheduled,
  scheduleWorkOrder,
  unscheduleWorkOrder
} from 'src/slices/workload';
import { getUsersMini } from 'src/slices/user';
import type {
  WorkloadDayDTO,
  WorkloadOverviewDTO,
  WorkloadWorkOrderDTO
} from 'src/models/owns/workload';
import {
  DragDropContext,
  Draggable,
  Droppable,
  type DropResult
} from 'react-beautiful-dnd';
import ArrowForwardTwoToneIcon from '@mui/icons-material/ArrowForwardTwoTone';
import ArrowBackTwoToneIcon from '@mui/icons-material/ArrowBackTwoTone';
import TodayTwoToneIcon from '@mui/icons-material/TodayTwoTone';
import CalendarMonthTwoToneIcon from '@mui/icons-material/CalendarMonthTwoTone';
import ViewWeekTwoToneIcon from '@mui/icons-material/ViewWeekTwoTone';
import RefreshTwoToneIcon from '@mui/icons-material/RefreshTwoTone';
import LocalFireDepartmentTwoToneIcon from '@mui/icons-material/LocalFireDepartmentTwoTone';
import HotelTwoToneIcon from '@mui/icons-material/HotelTwoTone';
import CheckCircleTwoToneIcon from '@mui/icons-material/CheckCircleTwoTone';
import { CustomSnackBarContext } from '../../../../contexts/CustomSnackBarContext';
import { CompanySettingsContext } from '../../../../contexts/CompanySettingsContext';
import api from 'src/utils/api';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import useTitle from 'src/hooks/useTitle';
import { compactIconButtonSx } from 'src/theme/compactControls';

interface WorkloadViewProps {
  handleOpenDetails?: (id: number, type: string) => void;
}

// -------------------------------------------------------------
// STAGE & COLOR DEFINITION (User requirement: Biru Tua vs Merah Crimson)
// -------------------------------------------------------------
const HEAT_STAGES = [
  {
    key: 'none',
    label: 'Kosong / Libur',
    desc: '0 Pekerjaan',
    color: '#94a3b8',
    bgLight: '#f1f5f9',
    bgDark: '#1e293b',
    border: 'rgba(0,0,0,0.06)'
  },
  {
    key: 'relaxed',
    label: 'Santai',
    desc: '1 Pekerjaan (<= 2 jam)',
    color: '#ffffff',
    bgLight: '#1e3a8a', // Biru Tua (Deep Navy)
    bgDark: '#1e40af',
    border: '#172554'
  },
  {
    key: 'moderate',
    label: 'Sedang',
    desc: '2 Pekerjaan (3-4 jam)',
    color: '#ffffff',
    bgLight: '#0284c7', // Ocean Blue
    bgDark: '#0369a1',
    border: '#075985'
  },
  {
    key: 'optimal',
    label: 'Optimal',
    desc: '3-4 Pekerjaan (5-7 jam)',
    color: '#ffffff',
    bgLight: '#ea580c', // Amber / Orange
    bgDark: '#c2410c',
    border: '#9a3412'
  },
  {
    key: 'overload',
    label: 'Overload (Cape)',
    desc: '>= 5 Pekerjaan (>= 8 jam)',
    color: '#ffffff',
    bgLight: '#dc2626', // Merah Crimson
    bgDark: '#b91c1c',
    border: '#991b1b'
  }
];

function getStageByTasks(taskCount: number, durationMinutes: number) {
  if (taskCount === 0 && durationMinutes === 0) return HEAT_STAGES[0];
  if (taskCount === 1 || durationMinutes <= 120) return HEAT_STAGES[1]; // Santai
  if (taskCount === 2 || durationMinutes <= 240) return HEAT_STAGES[2]; // Sedang
  if (taskCount <= 4 || durationMinutes <= 450) return HEAT_STAGES[3]; // Optimal
  return HEAT_STAGES[4]; // Overload (Cape) - Crimson
}

/** Jumlah teknisi per halaman (3 kolom × 3 baris). */
const PAGE_SIZE = 9;

export default function WorkloadView({ handleOpenDetails }: WorkloadViewProps) {
  const { t }: { t: any } = useTranslation();
  useTitle('Workload');
  const theme = useTheme();
  const dispatch = useDispatch();
  const { overview, unscheduled, loadingOverview } = useSelector(
    (state) => state.workload
  );
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const technicians = useSelector((state) => state.users.usersMini);

  // View Mode: 'heatmap' (default 6 bulan) vs 'weekly' (papan penjadwalan mingguan)
  const [viewMode, setViewMode] = useState<'heatmap' | 'weekly'>('heatmap');
  const [selectedUserIds, setSelectedUserIds] = useState<number[]>([]);
  const [currentDate, setCurrentDate] = useState<Date>(new Date());
  const [page, setPage] = useState(0);

  // Pastikan daftar teknisi tersedia (ringan, ±300 mini user).
  useEffect(() => {
    if (!technicians.length) dispatch(getUsersMini());
  }, [technicians.length, dispatch]);

  // Halaman teknisi: 9 per halaman agar load awal ringan.
  const filteredUsers = useMemo(
    () =>
      selectedUserIds.length
        ? technicians.filter((u) => selectedUserIds.includes(u.id))
        : technicians,
    [technicians, selectedUserIds]
  );
  const totalUsers = filteredUsers.length;
  const totalPages = Math.max(1, Math.ceil(totalUsers / PAGE_SIZE));

  // Jaga halaman tetap valid saat daftar berubah.
  useEffect(() => {
    if (page > totalPages - 1) setPage(0);
  }, [page, totalPages]);
  useEffect(() => {
    setPage(0);
  }, [selectedUserIds]);

  const pageUsers = useMemo(
    () =>
      filteredUsers.slice(page * PAGE_SIZE, page * PAGE_SIZE + PAGE_SIZE),
    [filteredUsers, page]
  );
  const pageUserIds = useMemo(() => pageUsers.map((u) => u.id), [pageUsers]);

  // 6-Month range calculation
  const { startDate6M, endDate6M, allDays6M, weeksCount } = useMemo(() => {
    const end = endOfWeek(new Date(), { weekStartsOn: 1 });
    const rawStart = subMonths(new Date(), 6);
    const start = startOfWeek(rawStart, { weekStartsOn: 1 });
    const days = eachDayOfInterval({ start, end });
    const weeks = differenceInCalendarWeeks(end, start, { weekStartsOn: 1 }) + 1;
    return {
      startDate6M: format(start, 'yyyy-MM-dd'),
      endDate6M: format(end, 'yyyy-MM-dd'),
      allDays6M: days,
      weeksCount: weeks
    };
  }, []);

  // Weekly range calculation
  const weekStart = useMemo(
    () => startOfWeek(currentDate, { weekStartsOn: 1 }),
    [currentDate]
  );
  const weekEnd = useMemo(
    () => endOfWeek(currentDate, { weekStartsOn: 1 }),
    [currentDate]
  );
  const weekDays = useMemo(
    () => Array.from({ length: 7 }, (_, i) => addDays(weekStart, i)),
    [weekStart]
  );

  const formatDate = useCallback((d: Date) => format(d, 'yyyy-MM-dd'), []);

  // Fetch data — hanya untuk 9 teknisi pada halaman aktif (payload ringan).
  const loadData = useCallback(() => {
    if (!pageUserIds.length) return;
    if (viewMode === 'heatmap') {
      dispatch(getOverview(startDate6M, endDate6M, pageUserIds));
    } else {
      dispatch(
        getOverview(formatDate(weekStart), formatDate(weekEnd), pageUserIds)
      );
      dispatch(getUnscheduled());
    }
  }, [
    viewMode,
    startDate6M,
    endDate6M,
    weekStart,
    weekEnd,
    pageUserIds,
    dispatch,
    formatDate
  ]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  // Map user data from overview
  const userList = useMemo(() => {
    if (!overview?.days) return [];
    const map = new Map<
      number,
      {
        userId: number;
        fullName: string;
        dailyData: Map<
          string,
          { count: number; minutes: number; workOrders: WorkloadWorkOrderDTO[] }
        >;
      }
    >();

    for (const day of overview.days) {
      for (const u of day.users) {
        if (!map.has(u.userId)) {
          map.set(u.userId, {
            userId: u.userId,
            fullName: u.fullName || `Teknisi #${u.userId}`,
            dailyData: new Map()
          });
        }
        const userObj = map.get(u.userId)!;
        const count = u.workOrders?.length || 0;
        const minutes = u.allocatedMinutes || 0;
        userObj.dailyData.set(day.date, {
          count,
          minutes,
          workOrders: u.workOrders || []
        });
      }
    }

    return Array.from(map.values());
  }, [overview]);

  // Month labels above the 26-week columns
  const monthLabels = useMemo(() => {
    const labels: { index: number; name: string }[] = [];
    let lastMonth = -1;
    for (let w = 0; w < weeksCount; w++) {
      const dayForWeek = addDays(startOfWeek(subMonths(new Date(), 6), { weekStartsOn: 1 }), w * 7);
      const m = dayForWeek.getMonth();
      if (m !== lastMonth) {
        labels.push({
          index: w,
          name: format(dayForWeek, 'MMM')
        });
        lastMonth = m;
      }
    }
    return labels;
  }, [weeksCount]);

  const handlePrevWeek = () => setCurrentDate((d) => subWeeks(d, 1));
  const handleNextWeek = () => setCurrentDate((d) => addWeeks(d, 1));
  const handleThisWeek = () => setCurrentDate(new Date());

  // Drag and drop for weekly board
  const onDragEnd = async (result: DropResult) => {
    const { destination, source, draggableId } = result;
    if (!destination) return;
    if (
      destination.droppableId === source.droppableId &&
      destination.index === source.index
    )
      return;

    const woId = Number(draggableId.replace('wo-', ''));
    if (!woId) return;

    if (destination.droppableId === 'unscheduled') {
      const foundWo =
        overview?.days
          ?.flatMap((d) => d.users)
          .flatMap((u) => u.workOrders)
          .find((w) => w.id === woId) || ({ id: woId } as any);
      dispatch(unscheduleWorkOrder(woId, foundWo));
      return;
    }

    const match = destination.droppableId.match(/^user-(\d+)-(.+)$/);
    if (!match) return;
    const destUserId = Number(match[1]);
    const destDate = match[2];

    dispatch(
      scheduleWorkOrder(woId, {
        localDate: destDate,
        estimatedDuration: null,
        primaryUserId: destUserId
      })
    );
  };

  return (
    <Box sx={{ p: { xs: 1.5, sm: 3 } }}>
      {/* Folder Tabs Navigation (matching Request style) */}
      <FolderTabsContainer sx={{ mb: 2, flexWrap: 'wrap', rowGap: 1 }}>
        <FolderTabs
          value={viewMode}
          onChange={(_, val) => setViewMode(val)}
        >
          <FolderTab
            icon={<CalendarMonthTwoToneIcon />}
            iconPosition="start"
            label="Matriks 6 Bulan (Aktivitas)"
            value="heatmap"
          />
          <FolderTab
            icon={<ViewWeekTwoToneIcon />}
            iconPosition="start"
            label="Papan Mingguan"
            value="weekly"
          />
        </FolderTabs>
        <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: 0.5 }}>
          <Tooltip title="Muat ulang">
            <IconButton
              size="small"
              onClick={loadData}
              sx={{
                ...compactIconButtonSx,
                bgcolor: 'background.paper'
              }}
            >
              <RefreshTwoToneIcon fontSize="small" />
            </IconButton>
          </Tooltip>
        </Stack>
      </FolderTabsContainer>

      {/* Legend Bar */}
      <Card
        sx={{
          p: 1.5,
          mb: 3,
          display: 'flex',
          flexWrap: 'wrap',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 1.5,
          bgcolor: alpha(theme.palette.background.paper, 0.7),
          borderRadius: 2
        }}
      >
        <Typography variant="caption" sx={{ fontWeight: 700, color: 'text.secondary' }}>
          Indikator Beban Kerja:
        </Typography>
        <Stack direction="row" spacing={1.5} alignItems="center" flexWrap="wrap">
          {HEAT_STAGES.map((st) => (
            <Box
              key={st.key}
              sx={{ display: 'flex', alignItems: 'center', gap: 0.75 }}
            >
              <Box
                sx={{
                  width: 13,
                  height: 13,
                  borderRadius: '3px',
                  bgcolor: theme.palette.mode === 'dark' ? st.bgDark : st.bgLight,
                  border: `1px solid ${st.border}`
                }}
              />
              <Typography variant="caption" sx={{ fontWeight: 600, fontSize: '0.78rem' }}>
                {st.label}
              </Typography>
            </Box>
          ))}
        </Stack>
      </Card>

      {/* Pagination teknisi: 9 per halaman agar load awal ringan */}
      {totalUsers > 0 && (
        <Box
          sx={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            flexWrap: 'wrap',
            gap: 1,
            mb: 2
          }}
        >
          <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
            Menampilkan{' '}
            <b>
              {page * PAGE_SIZE + 1}–
              {Math.min((page + 1) * PAGE_SIZE, totalUsers)}
            </b>{' '}
            dari <b>{totalUsers}</b> teknisi
          </Typography>
          <Pagination
            size="small"
            color="primary"
            shape="rounded"
            count={totalPages}
            page={page + 1}
            onChange={(_, p) => setPage(p - 1)}
            showFirstButton
            showLastButton
          />
        </Box>
      )}

      {/* Loading indicator */}
      {loadingOverview && (
        <Box sx={{ display: 'flex', justifyContent: 'center', my: 4 }}>
          <CircularProgress size={32} />
        </Box>
      )}

      {/* ------------------------------------------------------------- */}
      {/* 1. GITHUB HEATMAP 6-BULAN VIEW                                 */}
      {/* ------------------------------------------------------------- */}
      {viewMode === 'heatmap' && (
        userList.length === 0 && !loadingOverview ? (
          <Card sx={{ p: 4, textAlign: 'center' }}>
            <Typography color="text.secondary">
              Belum ada data teknisi atau pekerjaan dalam 6 bulan terakhir.
            </Typography>
          </Card>
        ) : (
          <Grid container spacing={2.5}>
            {userList.map((user) => {
              // Calculate summary stats for this user
              let totalTasks = 0;
              let overloadDays = 0;
              let relaxedDays = 0;
              let activeDays = 0;

              user.dailyData.forEach((dayData) => {
                if (dayData.count > 0) {
                  totalTasks += dayData.count;
                  activeDays++;
                  if (dayData.count >= 5 || dayData.minutes >= 480) overloadDays++;
                  else if (dayData.count === 1) relaxedDays++;
                }
              });

              return (
                <Grid item xs={12} sm={6} md={4} key={user.userId}>
                  <Card
                    sx={{
                      p: { xs: 2, sm: 2.5 },
                      borderRadius: 2,
                      boxShadow: '0 2px 10px rgba(0,0,0,0.03)',
                      border: `1px solid ${alpha(theme.palette.divider, 0.6)}`,
                      display: 'flex',
                      flexDirection: 'column',
                      height: '100%'
                    }}
                  >
                    {/* User info row */}
                    <Box
                      sx={{
                        display: 'flex',
                        flexDirection: 'column',
                        mb: 2,
                        gap: 1.5
                      }}
                    >
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
                        <Avatar
                          sx={{
                            bgcolor: alpha(theme.palette.primary.main, 0.15),
                            color: theme.palette.primary.main,
                            fontWeight: 700,
                            width: 38,
                            height: 38
                          }}
                        >
                          {user.fullName.slice(0, 2).toUpperCase()}
                        </Avatar>
                        <Box sx={{ minWidth: 0, flex: 1 }}>
                          <Typography variant="h5" sx={{ fontWeight: 700, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                            {user.fullName}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            PIC Teknisi · ID #{user.userId}
                          </Typography>
                        </Box>
                      </Box>

                      {/* Stats pills */}
                      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.75 }}>
                        <Chip
                          size="small"
                          icon={<CheckCircleTwoToneIcon fontSize="small" />}
                          label={`${totalTasks} Tugas`}
                          sx={{ fontWeight: 700, fontSize: '0.72rem' }}
                        />
                        <Chip
                          size="small"
                          icon={<LocalFireDepartmentTwoToneIcon fontSize="small" />}
                          label={`${overloadDays} Overload`}
                          sx={{
                            bgcolor: alpha('#dc2626', 0.1),
                            color: '#dc2626',
                            fontWeight: 700,
                            fontSize: '0.72rem'
                          }}
                        />
                        <Chip
                          size="small"
                          icon={<HotelTwoToneIcon fontSize="small" />}
                          label={`${relaxedDays} Santai`}
                          sx={{
                            bgcolor: alpha('#1e3a8a', 0.1),
                            color: '#1e3a8a',
                            fontWeight: 700,
                            fontSize: '0.72rem'
                          }}
                        />
                      </Box>
                    </Box>

                  {/* 6-Month Heatmap Matrix (GitHub style) */}
                  <Box sx={{ overflowX: 'auto', pb: 1 }}>
                    <Box sx={{ minWidth: 700, width: 'max-content' }}>
                      {/* Month names header */}
                      <Box
                        sx={{
                          display: 'grid',
                          gridTemplateColumns: `36px repeat(${weeksCount}, 14px)`,
                          gap: '3px',
                          mb: 0.5
                        }}
                      >
                        <Box />
                        {Array.from({ length: weeksCount }).map((_, wIdx) => {
                          const lbl = monthLabels.find((m) => m.index === wIdx);
                          return (
                            <Box key={wIdx} sx={{ textAlign: 'left' }}>
                              {lbl && (
                                <Typography
                                  variant="caption"
                                  sx={{
                                    fontSize: '0.68rem',
                                    fontWeight: 700,
                                    color: 'text.secondary'
                                  }}
                                >
                                  {lbl.name}
                                </Typography>
                              )}
                            </Box>
                          );
                        })}
                      </Box>

                      {/* Day rows (Mon-Sun) */}
                      {['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'].map(
                        (dayName, dayOfWeekIdx) => (
                          <Box
                            key={dayName}
                            sx={{
                              display: 'grid',
                              gridTemplateColumns: `36px repeat(${weeksCount}, 14px)`,
                              gap: '3px',
                              alignItems: 'center',
                              mb: '3px'
                            }}
                          >
                            <Typography
                              variant="caption"
                              sx={{
                                fontSize: '0.68rem',
                                color: 'text.secondary',
                                fontWeight: 600,
                                userSelect: 'none'
                              }}
                            >
                              {dayOfWeekIdx % 2 === 0 ? dayName : ''}
                            </Typography>

                            {/* Squares for each week */}
                            {Array.from({ length: weeksCount }).map((_, wIdx) => {
                              const cellDate = addDays(
                                startOfWeek(subMonths(new Date(), 6), {
                                  weekStartsOn: 1
                                }),
                                wIdx * 7 + dayOfWeekIdx
                              );
                              const isFuture = isAfter(cellDate, new Date());
                              const dateStr = format(cellDate, 'yyyy-MM-dd');
                              const dayInfo = user.dailyData.get(dateStr) || {
                                count: 0,
                                minutes: 0,
                                workOrders: []
                              };
                              const stage = isFuture
                                ? HEAT_STAGES[0]
                                : getStageByTasks(dayInfo.count, dayInfo.minutes);

                              const stageDot = (
                                <Box
                                  component="span"
                                  sx={{
                                    display: 'inline-block',
                                    width: 9,
                                    height: 9,
                                    borderRadius: '3px',
                                    bgcolor: stage.bgLight,
                                    border: `1px solid ${stage.border}`,
                                    flexShrink: 0
                                  }}
                                />
                              );

                              const tooltipTitle = (
                                <Box sx={{ minWidth: 200, maxWidth: 320 }}>
                                  <Typography
                                    sx={{
                                      fontWeight: 800,
                                      fontSize: '0.82rem',
                                      lineHeight: 1.3
                                    }}
                                  >
                                    {format(cellDate, 'EEEE, d MMM yyyy')}
                                  </Typography>

                                  <Box
                                    sx={{
                                      display: 'flex',
                                      alignItems: 'center',
                                      gap: 0.75,
                                      mt: 0.75
                                    }}
                                  >
                                    {stageDot}
                                    <Typography
                                      sx={{ fontSize: '0.74rem', fontWeight: 700 }}
                                    >
                                      {isFuture ? 'Belum berjalan' : stage.label}
                                    </Typography>
                                  </Box>

                                  <Typography
                                    sx={{ fontSize: '0.72rem', opacity: 0.9, mt: 0.25 }}
                                  >
                                    {isFuture
                                      ? 'Tidak ada jadwal (tanggal mendatang)'
                                      : `${dayInfo.count} pekerjaan · ${dayInfo.minutes} menit`}
                                  </Typography>

                                  {dayInfo.workOrders.length > 0 && (
                                    <Box
                                      sx={{
                                        mt: 0.75,
                                        pt: 0.75,
                                        borderTop:
                                          '1px solid rgba(255,255,255,0.18)'
                                      }}
                                    >
                                      {dayInfo.workOrders
                                        .slice(0, 4)
                                        .map((w, idx) => (
                                          <Box
                                            key={idx}
                                            sx={{
                                              display: 'flex',
                                              alignItems: 'flex-start',
                                              gap: 0.6,
                                              mb: 0.4
                                            }}
                                          >
                                            <Box
                                              component="span"
                                              sx={{
                                                width: 6,
                                                height: 6,
                                                mt: '5px',
                                                borderRadius: '50%',
                                                bgcolor: stage.bgLight,
                                                flexShrink: 0
                                              }}
                                            />
                                            <Typography
                                              sx={{
                                                fontSize: '0.72rem',
                                                lineHeight: 1.25
                                              }}
                                            >
                                              {w.title || `WO #${w.id}`}
                                            </Typography>
                                          </Box>
                                        ))}
                                      {dayInfo.workOrders.length > 4 && (
                                        <Typography
                                          sx={{
                                            fontSize: '0.7rem',
                                            fontStyle: 'italic',
                                            opacity: 0.8
                                          }}
                                        >
                                          +{dayInfo.workOrders.length - 4}{' '}
                                          pekerjaan lainnya
                                        </Typography>
                                      )}
                                    </Box>
                                  )}
                                </Box>
                              );

                              return (
                                <Tooltip
                                  key={wIdx}
                                  arrow
                                  placement="top"
                                  enterDelay={80}
                                  title={tooltipTitle}
                                  componentsProps={{
                                    tooltip: {
                                      sx: {
                                        bgcolor: '#0f172a',
                                        color: '#f8fafc',
                                        maxWidth: 340,
                                        p: 1.25,
                                        borderRadius: 1.5,
                                        boxShadow:
                                          '0 10px 28px rgba(0,0,0,0.35)',
                                        '& .MuiTooltip-arrow': {
                                          color: '#0f172a'
                                        }
                                      }
                                    }
                                  }}
                                >
                                  <Box
                                    sx={{
                                      width: 14,
                                      height: 14,
                                      borderRadius: '2.5px',
                                      bgcolor: isFuture
                                        ? 'transparent'
                                        : theme.palette.mode === 'dark'
                                        ? stage.bgDark
                                        : stage.bgLight,
                                      border: isFuture
                                        ? '1px dashed rgba(0,0,0,0.12)'
                                        : `1px solid ${stage.border}`,
                                      cursor: isFuture ? 'default' : 'pointer',
                                      transition: 'transform 0.12s ease',
                                      '&:hover': {
                                        transform: isFuture
                                          ? 'none'
                                          : 'scale(1.3)',
                                        zIndex: 2
                                      }
                                    }}
                                  />
                                </Tooltip>
                              );
                            })}
                          </Box>
                        )
                      )}
                    </Box>
                  </Box>
                </Card>
              </Grid>
            );
          })}
        </Grid>
      ))}

      {/* ------------------------------------------------------------- */}
      {/* 2. PAPAN MINGGUAN (WEEKLY DRAG & DROP BOARD)                  */}
      {/* ------------------------------------------------------------- */}
      {viewMode === 'weekly' && (
        <Card sx={{ p: 2, borderRadius: 2 }}>
          {/* Week navigation */}
          <Box
            sx={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              mb: 2,
              flexWrap: 'wrap',
              gap: 1
            }}
          >
            <Stack direction="row" spacing={1} alignItems="center">
              <IconButton size="small" onClick={handlePrevWeek}>
                <ArrowBackTwoToneIcon fontSize="small" />
              </IconButton>
              <Button size="small" variant="outlined" onClick={handleThisWeek}>
                Minggu Ini
              </Button>
              <IconButton size="small" onClick={handleNextWeek}>
                <ArrowForwardTwoToneIcon fontSize="small" />
              </IconButton>
              <Typography variant="subtitle2" sx={{ fontWeight: 700, ml: 1 }}>
                {format(weekStart, 'd MMM')} – {format(weekEnd, 'd MMM yyyy')}
              </Typography>
            </Stack>
          </Box>

          <DragDropContext onDragEnd={onDragEnd}>
            <Box sx={{ overflowX: 'auto' }}>
              <Box sx={{ minWidth: 800 }}>
                {/* Header row: days of the week */}
                <Grid container spacing={1} sx={{ mb: 1, fontWeight: 700 }}>
                  <Grid item xs={2.5}>
                    <Typography variant="caption" sx={{ fontWeight: 700 }}>
                      Teknisi
                    </Typography>
                  </Grid>
                  {weekDays.map((d) => (
                    <Grid item xs key={format(d, 'yyyy-MM-dd')}>
                      <Typography
                        variant="caption"
                        sx={{
                          fontWeight: 700,
                          color: isSameDay(d, new Date())
                            ? 'primary.main'
                            : 'text.secondary'
                        }}
                      >
                        {format(d, 'EEE, d MMM')}
                      </Typography>
                    </Grid>
                  ))}
                </Grid>

                <Divider sx={{ mb: 1.5 }} />

                {/* User rows */}
                {userList.map((user) => (
                  <Grid
                    container
                    spacing={1}
                    key={user.userId}
                    alignItems="flex-start"
                    sx={{
                      mb: 1.5,
                      p: 1,
                      borderRadius: 1.5,
                      bgcolor: alpha(theme.palette.background.default, 0.5)
                    }}
                  >
                    <Grid item xs={2.5}>
                      <Typography variant="body2" sx={{ fontWeight: 700 }}>
                        {user.fullName}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        ID #{user.userId}
                      </Typography>
                    </Grid>

                    {weekDays.map((d) => {
                      const dateStr = format(d, 'yyyy-MM-dd');
                      const droppableId = `user-${user.userId}-${dateStr}`;
                      const dayData = user.dailyData.get(dateStr);
                      const wos = dayData?.workOrders || [];
                      const stage = getStageByTasks(wos.length, dayData?.minutes || 0);

                      return (
                        <Grid item xs key={dateStr}>
                          <Droppable droppableId={droppableId}>
                            {(provided) => (
                              <Box
                                ref={provided.innerRef}
                                {...provided.droppableProps}
                                sx={{
                                  minHeight: 65,
                                  p: 0.75,
                                  borderRadius: 1,
                                  border: `1px solid ${alpha(theme.palette.divider, 0.4)}`,
                                  bgcolor:
                                    wos.length > 0
                                      ? alpha(stage.bgLight, 0.08)
                                      : 'transparent'
                                }}
                              >
                                {wos.map((wo, index) => (
                                  <Draggable
                                    key={wo.id}
                                    draggableId={`wo-${wo.id}`}
                                    index={index}
                                  >
                                    {(p2) => (
                                      <Box
                                        ref={p2.innerRef}
                                        {...p2.draggableProps}
                                        {...p2.dragHandleProps}
                                        sx={{
                                          p: 0.5,
                                          mb: 0.5,
                                          borderRadius: 0.75,
                                          bgcolor: theme.palette.background.paper,
                                          border: `1px solid ${stage.border}`,
                                          boxShadow: '0 1px 2px rgba(0,0,0,0.05)',
                                          cursor: 'grab'
                                        }}
                                      >
                                        <Typography
                                          variant="caption"
                                          sx={{
                                            fontWeight: 700,
                                            display: 'block',
                                            lineHeight: 1.1
                                          }}
                                          noWrap
                                        >
                                          {wo.title}
                                        </Typography>
                                      </Box>
                                    )}
                                  </Draggable>
                                ))}
                                {provided.placeholder}
                              </Box>
                            )}
                          </Droppable>
                        </Grid>
                      );
                    })}
                  </Grid>
                ))}
              </Box>
            </Box>
          </DragDropContext>
        </Card>
      )}
    </Box>
  );
}
