import { useRef, type MutableRefObject } from 'react';
import {
  Box,
  Card,
  CardContent,
  CircularProgress,
  Divider,
  IconButton,
  Stack,
  Tooltip,
  Typography
} from '@mui/material';
import FullCalendar from '@fullcalendar/react';
import dayGridPlugin from '@fullcalendar/daygrid';
import interactionPlugin from '@fullcalendar/interaction';
import listPlugin from '@fullcalendar/list';
import timeGridPlugin from '@fullcalendar/timegrid';
import { format } from 'date-fns';
import ArrowBackTwoToneIcon from '@mui/icons-material/ArrowBackTwoTone';
import ArrowForwardTwoToneIcon from '@mui/icons-material/ArrowForwardTwoTone';
import TodayTwoToneIcon from '@mui/icons-material/TodayTwoTone';
import type { Locale as DateLocale } from 'date-fns';
import type { AgendaItem, Cursor, TodoItem } from '../types';
import { todoDate } from '../constants';
import { toYMD } from 'src/utils/dateFormat';
import {
  getMonthMarks,
  markColor,
  markLabel,
  type DayMark
} from 'src/utils/indonesianCalendar';
import { pillarColor } from 'src/utils/pillars';
import { TODO_LINE_BORDER, WO_TODO_LINE_BORDER } from 'src/utils/calendarColors';
import Legend from './Legend';
import { FullCalendarWrapper } from 'src/content/own/components/calendar/FullCalendarWrapper';

type GoTo = (action: 'prev' | 'next' | 'today') => void;

export default function CalendarView({
  cursor,
  selected,
  loading,
  events,
  dateLocale,
  t,
  goTo,
  pickDate,
  startEdit,
  calendarRef
}: {
  cursor: Cursor;
  selected: string;
  loading: boolean;
  events: any[];
  dateLocale: DateLocale;
  t: (key: string, fallback?: string) => string;
  goTo: GoTo;
  pickDate: (date: string) => void;
  startEdit: (todo: TodoItem) => void;
  calendarRef: MutableRefObject<FullCalendar | null>;
}) {
  const dayMarks = getMonthMarks(cursor.y, cursor.m);

  return (
    <Box>
      {/* Toolbar: navigasi + judul bulan */}
      <Box
        sx={{
          alignItems: 'center',
          display: 'flex',
          flexWrap: { xs: 'wrap', md: 'nowrap' },
          gap: 1.5,
          mb: 1.5
        }}
      >
        <Box
          sx={{
            alignItems: 'center',
            bgcolor: 'action.hover',
            borderRadius: 2,
            display: 'flex',
            gap: 0.25,
            p: 0.25
          }}
        >
          <Tooltip arrow title={t('previous', 'Sebelumnya')}>
            <IconButton size="small" onClick={() => goTo('prev')} sx={{ borderRadius: 1.5 }}>
              <ArrowBackTwoToneIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Tooltip arrow title={t('today', 'Hari ini')}>
            <IconButton size="small" onClick={() => goTo('today')} sx={{ borderRadius: 1.5, color: 'primary.main' }}>
              <TodayTwoToneIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Tooltip arrow title={t('next', 'Berikutnya')}>
            <IconButton size="small" onClick={() => goTo('next')} sx={{ borderRadius: 1.5 }}>
              <ArrowForwardTwoToneIcon fontSize="small" />
            </IconButton>
          </Tooltip>
        </Box>

        <Box sx={{ alignItems: 'baseline', display: 'flex', gap: 0.75 }}>
          <Typography sx={{ fontSize: 22, fontWeight: 800, textTransform: 'capitalize', whiteSpace: 'nowrap' }}>
            {format(new Date(cursor.y, cursor.m, 1), 'MMMM', { locale: dateLocale })}
          </Typography>
          <Typography sx={{ color: 'text.secondary', fontSize: 15, fontWeight: 600 }}>
            {format(new Date(cursor.y, cursor.m, 1), 'yyyy', { locale: dateLocale })}
          </Typography>
        </Box>
      </Box>

      <Card sx={{ mb: 2 }}>
        <CardContent sx={{ p: 0, '&:last-child': { pb: 0 } }}>
          <FullCalendarWrapper sx={{ p: 0 }}>
            {loading && (
              <Stack position="absolute" top="45%" left="45%" zIndex={10}>
                <CircularProgress size={48} />
              </Stack>
            )}
            <FullCalendar
              allDaySlot={false}
              initialDate={new Date(cursor.y, cursor.m, 1)}
              initialView="dayGridMonth"
              droppable
              eventDisplay="block"
              eventClick={(arg) => {
                const todo = arg.event.extendedProps?.todo as TodoItem;
                if (todo) {
                  pickDate(todoDate(todo, 'startDate'));
                  startEdit(todo);
                } else {
                  const a = arg.event.extendedProps?.agenda as AgendaItem;
                  if (a) {
                    pickDate(a.startDate);
                    if (a.kind === 'PM') {
                      window.location.href = `/app/preventive-maintenance/${a.id}`;
                    }
                  }
                }
              }}
              dateClick={(arg) => pickDate(toYMD(arg.date))}
              dayCellContent={(arg) => {
                const key = toYMD(arg.date);
                const mark = dayMarks[key] as DayMark;
                const isSelected = key === selected;
                const isToday = key === toYMD(new Date());
                const dayOfWeek = arg.date.getDay();
                const isSunday = dayOfWeek === 0;
                const isFriday = dayOfWeek === 5;
                const isHoliday = isSunday || mark === 'red';

                return (
                  <Box sx={{ alignItems: 'center', display: 'flex', gap: 0.4, justifyContent: 'flex-end' }}>
                    {mark && (
                      <Box
                        title={markLabel(mark)}
                        sx={{ bgcolor: markColor(mark), borderRadius: '50%', height: 6, width: 6 }}
                      />
                    )}
                    <Typography
                      component="span"
                      sx={{
                        bgcolor: isSelected ? 'primary.main' : 'transparent',
                        borderRadius: '50%',
                        color: isSelected
                          ? 'primary.contrastText'
                          : isHoliday
                          ? '#e53935'
                          : isFriday || mark === 'green'
                          ? '#16a34a'
                          : 'text.primary',
                        fontSize: 13,
                        fontWeight: isSelected || isToday ? 800 : isHoliday || isFriday ? 700 : 500,
                        lineHeight: 1.5,
                        px: 0.6,
                        ...(isToday && !isSelected ? { border: '1px solid', borderColor: 'primary.main' } : {})
                      }}
                    >
                      {arg.date.getDate()}
                    </Typography>
                  </Box>
                );
              }}
              dayMaxEventRows={4}
              events={events}
              headerToolbar={false}
              height="100%"
              ref={calendarRef}
              rerenderDelay={10}
              weekends
              plugins={[dayGridPlugin, timeGridPlugin, interactionPlugin, listPlugin]}
            />
          </FullCalendarWrapper>

          <Box
            sx={{
              alignItems: 'center',
              borderTop: '1px solid',
              borderColor: 'divider',
              display: 'flex',
              flexWrap: 'wrap',
              gap: 1.75,
              mt: 1.5,
              p: 2,
              pt: 1.25
            }}
          >
            <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 700 }}>
              Legenda
            </Typography>
            <Legend color="#ea580c" label="PM" />
            <Legend color="#0284c7" label="Work Order" />
            <Legend color="#dc143c" label="Corrective" />
            <Legend color="#6366f1" label="Support" />
            <Legend color={TODO_LINE_BORDER} label="Internal" />
            <Divider orientation="vertical" flexItem sx={{ borderColor: 'divider' }} />
            <Legend color="#e53935" label="Libur / Minggu" dot />
            <Legend color="#16a34a" label="Jumat / Nasional" dot />
            <Legend color="text.secondary" label="Hari biasa" dot />
          </Box>
        </CardContent>
      </Card>
    </Box>
  );
}
