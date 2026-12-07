import { useEffect, useMemo, useRef, useState } from 'react';
import frLocale from '@fullcalendar/core/locales/fr';
import enLocale from '@fullcalendar/core/locales/en-gb';
import FullCalendar, { LocaleSingularArg } from '@fullcalendar/react';
import dayGridPlugin from '@fullcalendar/daygrid';
import timeGridPlugin from '@fullcalendar/timegrid';
import interactionPlugin from '@fullcalendar/interaction';
import listPlugin from '@fullcalendar/list';
import {
  Box,
  Button,
  Card,
  CircularProgress,
  Divider,
  Grid,
  IconButton,
  List,
  ListItem,
  ListItemText,
  Stack,
  styled,
  Typography,
  useMediaQuery,
  useTheme
} from '@mui/material';
import CloseTwoToneIcon from '@mui/icons-material/CloseTwoTone';
import { PillarBadge } from '../WOVisuals';
import { WOFilterValues } from '../WOFilterBar';
import { pillarName } from '../../../../utils/pillars';
import {
  getMonthMarks,
  markColor,
  markLabel,
  type DayMark
} from '../../../../utils/indonesianCalendar';

import type { View } from 'src/models/calendar';
import { useDispatch, useSelector } from 'src/store';
import WorkOrder, { Priority } from 'src/models/owns/workOrder';
import { CalendarEvent, getWorkOrderEvents } from 'src/slices/workOrder';
import Actions from './Actions';
import i18n from 'i18next';
import PreventiveMaintenance from 'src/models/owns/preventiveMaintenance';
import {
  getCalendarLocale,
  getDateLocale,
  getSupportedLanguage,
  supportedLanguages
} from '../../../../i18n/i18n';
import { Locale as DateLocale } from 'date-fns';
import { formatDateNumericLong, toYMD } from 'src/utils/dateFormat';
import enGb from '@fullcalendar/core/locales/en-gb';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { FilterField } from 'src/models/owns/page';
import { loadFilterFields } from 'src/utils/filter';
import {
  getPriorityDotColor as calendarPriorityDotColor,
  getTypeColor as calendarTypeColor
} from 'src/utils/calendarColors';
import _ from 'lodash';

import { FullCalendarWrapper } from 'src/content/own/components/calendar/FullCalendarWrapper';

interface Event {
  id: string;
  allDay: boolean;
  color?: string;
  description: string;
  end: Date;
  start: Date;
  title: string;
  extendedProps: {
    type: string;
    priority?: Priority;
    lineColor?: string;
    isPM?: boolean;
  };
}

interface OwnProps {
  handleAddWorkOrder: (date: Date) => void;
  handleOpenDetails: (id: number, type: string) => void;
  companyId: number | null;
  eventsRefreshTrigger?: number;
  filterFields?: FilterField[];
  /** Nilai filter global WO (untuk toolbar ringkas di header kalender). */
  filterValues?: WOFilterValues;
  onFilterChange?: (v: WOFilterValues) => void;
  onFilterReset?: () => void;
  totalElements?: number;
}

const FILTERS_STORAGE_KEY = 'workOrder_filters';
const DEFAULT_FILTER_FIELDS: FilterField[] = [
  { field: 'archived', operation: 'eq', value: false },
  {
    field: 'priority',
    operation: 'in',
    values: ['NONE', 'LOW', 'MEDIUM', 'HIGH'],
    value: '',
    enumName: 'PRIORITY'
  },
  {
    field: 'status',
    operation: 'in',
    values: ['OPEN', 'IN_PROGRESS', 'ON_HOLD'],
    value: '',
    enumName: 'STATUS'
  }
];

const getInitialFilterFields = (): FilterField[] =>
  loadFilterFields(FILTERS_STORAGE_KEY, DEFAULT_FILTER_FIELDS);

function ApplicationsCalendar({
  handleAddWorkOrder,
  handleOpenDetails,
  companyId,
  eventsRefreshTrigger = 0,
  filterFields: externalFilterFields,
  filterValues,
  onFilterChange,
  onFilterReset,
  totalElements = 0
}: OwnProps) {
  const theme = useTheme();
  const navigate = useNavigate();
  const { t, i18n } = useTranslation();
  const calendarRef = useRef<FullCalendar | null>(null);
  const dispatch = useDispatch();
  const { calendar, loadingGet } = useSelector((state) => state.workOrders);
  const [date, setDate] = useState<Date>(new Date());
  const [view, setView] = useState<View>('dayGridMonth');
  const [visibleRange, setVisibleRange] = useState<{ start: Date; end: Date }>({
    start: null,
    end: null
  });
  const fallbackFilterFields = useMemo(() => getInitialFilterFields(), []);
  const filterFields = externalFilterFields ?? fallbackFilterFields;
  const getLanguage = i18n.language;
  const [calendarLocale, setCalendarLocale] = useState<LocaleSingularArg>(enGb);
  // Hari yang diklik di kalender -> menampilkan daftar WO hari tersebut.
  const [selectedDay, setSelectedDay] = useState<string | null>(null);
  // Penanda kalender nasional (merah = libur, hijau = hari nasional).
  const dayMarks = useMemo(
    () => getMonthMarks(date.getFullYear(), date.getMonth()),
    [date]
  );

  useEffect(() => {
    getCalendarLocale(i18n.language).then(setCalendarLocale);
  }, [i18n.language]);

  // Work Order pada hari yang diklik.
  const dayWorkOrders = useMemo(() => {
    if (!selectedDay) return [];
    return (calendar.events || [])
      .filter((e) => toYMD(new Date(e.date)) === selectedDay)
      .map((e) => ({
        id: e.event.id,
        title: e.event.title,
        status: (e.event as WorkOrder).status,
        priority: e.event.priority,
        woType: e.event.woType,
        type: e.type,
        isPM: e.type === 'PREVENTIVE_MAINTENANCE'
      }));
  }, [calendar.events, selectedDay]);

  // Warna bar/line event ditentukan oleh JENIS request (woType), bukan
  // prioritas. Prioritas ditampilkan sebagai bolak "lampu" di kedua ujung.
  const getTypeColor = (raw?: string | null) => calendarTypeColor(raw);

  const getEventFromWO = (
    eventPayload: CalendarEvent<WorkOrder | PreventiveMaintenance>
  ): Event => {
    const ev = eventPayload.event;
    const isComplete =
      'status' in ev && (ev as WorkOrder).status === 'COMPLETE';
    // Event PM (Preventive Maintenance) memakai warna pilar PREVENTIVE.
    const isPM = eventPayload.type === 'PREVENTIVE_MAINTENANCE';
    const lineColor = isComplete
      ? theme.colors.alpha.black[30]
      : getTypeColor(isPM ? 'PREVENTIVE' : ev.woType);
    return {
      // id tetap numerik agar Number(id) bekerja saat event diklik.
      // Event PM memakai id negative supaya tidak bentrok dengan WO.
      id: isPM
        ? `-${eventPayload.event.id}`
        : eventPayload.event.id.toString(),
      allDay: false,
      color: lineColor,
      description: eventPayload.event?.description,
      end: new Date(eventPayload.endDate),
      start: new Date(eventPayload.date),
      title: isPM ? `PM: ${eventPayload.event.title}` : eventPayload.event.title,
      extendedProps: {
        type: eventPayload.type,
        priority: ev.priority,
        lineColor,
        isPM
      }
    };
  };

  // Render event: dot prioritas kiri + judul 1 baris truncated.
  // Strip prefix "[PILAR] " supaya tidak double dengan warna bar FullCalendar.
  const renderEventContent = (arg: any) => {
    const dotColor = calendarPriorityDotColor(arg.event.extendedProps?.priority);
    // Hapus prefix "[XXXX] " yang di-set saat build event title.
    const raw = (arg.event.title || '') as string;
    const title = raw.replace(/^\[[A-Z_]+\]\s*/, '');
    return (
      <Box
        sx={{
          alignItems: 'center',
          display: 'flex',
          gap: '4px',
          maxWidth: '100%',
          overflow: 'hidden',
        }}
      >
        <Box
          sx={{
            bgcolor: dotColor,
            borderRadius: '50%',
            flexShrink: 0,
            height: 6,
            width: 6,
          }}
        />
        <Box
          component="span"
          sx={{
            fontSize: 11,
            fontWeight: 600,
            lineHeight: '16px',
            overflow: 'hidden',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
          }}
        >
          {title}
        </Box>
      </Box>
    );
  };
  const handleDateToday = (): void => {
    const calItem = calendarRef.current;

    if (calItem) {
      const calApi = calItem.getApi();

      calApi.today();
      setDate(calApi.getDate());
    }
  };
  useEffect(() => {
    if (visibleRange.start && visibleRange.end)
      dispatch(
        getWorkOrderEvents(
          visibleRange.start,
          visibleRange.end,
          companyId,
          filterFields
        )
      );
  }, [
    visibleRange.start,
    visibleRange.end,
    companyId,
    filterFields,
    eventsRefreshTrigger
  ]);
  const changeView = (changedView: View): void => {
    const calItem = calendarRef.current;

    if (calItem) {
      const calApi = calItem.getApi();

      calApi.changeView(changedView);
      setView(changedView);
    }
  };

  const handleDatePrev = (): void => {
    const calItem = calendarRef.current;

    if (calItem) {
      const calApi = calItem.getApi();

      calApi.prev();
      setDate(calApi.getDate());
    }
  };

  const handleDateNext = (): void => {
    const calItem = calendarRef.current;

    if (calItem) {
      const calApi = calItem.getApi();

      calApi.next();
      setDate(calApi.getDate());
    }
  };

  return (
    <Grid item xs={12}>
      {/* Toolbar 1 baris: nav tanggal, judul bulan, pencarian & filter.
          Diletakkan di luar grid agar melebar penuh (tidak terpotong). */}
      <Actions
        date={date}
        onNext={handleDateNext}
        onPrevious={handleDatePrev}
        onToday={handleDateToday}
        changeView={changeView}
        view={view}
        filterValues={filterValues}
        onFilterChange={onFilterChange}
        onFilterReset={onFilterReset}
        totalElements={totalElements}
      />
      <Divider />
      <Grid container spacing={2}>
        {/* KIRI: kalender */}
        <Grid item xs={12} md={8}>
      <FullCalendarWrapper>
        {loadingGet && (
          <Stack position="absolute" top={'45%'} left={'45%'} zIndex={10}>
            <CircularProgress size={64} />
          </Stack>
        )}
        <FullCalendar
          allDaySlot={false}
          initialDate={date}
          initialView="dayGridMonth"
          locale={calendarLocale}
          droppable
          eventDisplay="block"
          eventContent={(arg) => renderEventContent(arg)}
          dayCellContent={(arg) => {
            const key = toYMD(arg.date);
            const mark = dayMarks[key] as DayMark;
            const isSelected = key === selectedDay;
            const isToday = key === toYMD(new Date());
            return (
              <Box
                sx={{
                  alignItems: 'center',
                  display: 'flex',
                  gap: 0.4,
                  justifyContent: 'flex-end'
                }}
              >
                {mark && (
                  <Box
                    title={markLabel(mark)}
                    sx={{
                      bgcolor: markColor(mark),
                      borderRadius: '50%',
                      height: 6,
                      width: 6
                    }}
                  />
                )}
                <Typography
                  component="span"
                  sx={{
                    bgcolor: isSelected ? 'primary.main' : 'transparent',
                    borderRadius: '50%',
                    color: isSelected
                      ? 'primary.contrastText'
                      : mark === 'red'
                      ? '#E53935'
                      : mark === 'green'
                      ? '#2E7D32'
                      : 'text.primary',
                    fontSize: 13,
                    fontWeight: isSelected || isToday ? 800 : 500,
                    lineHeight: 1.5,
                    px: 0.6,
                    ...(isToday && !isSelected
                      ? { border: '1px solid', borderColor: 'primary.main' }
                      : {})
                  }}
                >
                  {arg.date.getDate()}
                </Typography>
              </Box>
            );
          }}
          eventClick={(arg) => {
            // Event PM (Preventive Maintenance) -> buka halaman PM.
            // id PM dibuat negatif (mis. "-15") agar tidak bentrok dengan WO.
            const rawId = Number(arg.event.id);
            if (rawId < 0) {
              navigate(`/app/preventive-maintenances/${Math.abs(rawId)}`);
              return;
            }
            handleOpenDetails(
              rawId,
              arg.event.extendedProps.type
            );
          }}
          // Klik hari -> tampilkan daftar pekerjaan pada hari itu.
          // Pembuatan WO hanya lewat tombol "+ Work Order".
          dateClick={(event) => setSelectedDay(toYMD(event.date))}
          dayMaxEventRows={4}
          datesSet={(arg) =>
            setVisibleRange({ start: arg.start, end: arg.end })
          }
          events={calendar.events.map((eventPayload) =>
            getEventFromWO(eventPayload)
          )}
          headerToolbar={false}
          height={660}
          ref={calendarRef}
          rerenderDelay={10}
          weekends
          plugins={[
            dayGridPlugin,
            timeGridPlugin,
            interactionPlugin,
            listPlugin
          ]}
        />
      </FullCalendarWrapper>

      {/* Panel hari yang diklik: daftar pekerjaan pada tanggal tersebut. */}
        </Grid>

        {/* KANAN: daftar pekerjaan pada hari yang diklik (sama seperti Planning) */}
        <Grid item xs={12} md={4}>
        <Card sx={{ p: 2.5, height: '100%' }}>
          <Stack
            direction="row"
            justifyContent="space-between"
            alignItems="center"
            sx={{ mb: 1.5 }}
          >
            <Box>
              <Typography variant="h6" sx={{ fontWeight: 700 }}>
                {selectedDay
                  ? formatDateNumericLong(selectedDay)
                  : 'Pilih Tanggal'}
              </Typography>
              <Typography variant="caption" color="text.secondary">
                {selectedDay
                  ? `${dayWorkOrders.length} pekerjaan terjadwal`
                  : 'Klik salah satu tanggal di kalender'}
              </Typography>
            </Box>
            {selectedDay && (
              <IconButton size="small" onClick={() => setSelectedDay(null)}>
                <CloseTwoToneIcon fontSize="small" />
              </IconButton>
            )}
          </Stack>
          <Divider sx={{ mb: 1.5 }} />
          {dayWorkOrders.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Tidak ada pekerjaan pada tanggal ini. Work Order baru dibuat
              lewat tombol &quot;+ Work Order&quot;.
            </Typography>
          ) : (
            <List dense disablePadding>
              {dayWorkOrders.map((w) => (
                <ListItem
                  key={`${w.type}-${w.id}`}
                  divider
                  disablePadding
                  sx={{ py: 1 }}
                  secondaryAction={
                    <Button
                      size="small"
                      onClick={() => {
                        if (w.isPM) {
                          navigate(`/app/preventive-maintenances/${w.id}`);
                        } else {
                          handleOpenDetails(w.id, w.type);
                        }
                      }}
                    >
                      {t('details') || 'Detail'}
                    </Button>
                  }
                >
                  <ListItemText
                    primary={
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        <PillarBadge woType={w.woType} />
                        <Typography variant="body2" sx={{ fontWeight: 600 }}>
                          {w.title}
                        </Typography>
                      </Box>
                    }
                    secondary={[
                      w.isPM ? 'Preventive Maintenance' : pillarName(w.woType),
                      w.status ? `Status: ${w.status}` : null
                    ]
                      .filter(Boolean)
                      .join(' • ')}
                    secondaryTypographyProps={{ variant: 'caption' }}
                  />
                </ListItem>
              ))}
            </List>
          )}
        </Card>
        </Grid>
      </Grid>
    </Grid>
  );
}

export default ApplicationsCalendar;
