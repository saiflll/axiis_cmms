import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import {
  Box,
  Button,
  Grid,
  Stack
} from '@mui/material';
import { compactButtonSx } from 'src/theme/compactControls';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import CalendarMonthTwoToneIcon from '@mui/icons-material/CalendarMonthTwoTone';
import EventRepeatTwoToneIcon from '@mui/icons-material/EventRepeatTwoTone';
import AutoAwesomeTwoToneIcon from '@mui/icons-material/AutoAwesomeTwoTone';
import useDateLocale from 'src/hooks/useDateLocale';
import useTitle from 'src/hooks/useTitle';
import PreventiveMaintenance from '../PreventiveMaintenance';
import AutoExecutions from './AutoExecutions';
import CalendarView from './components/CalendarView';
import SelectedDatePanel from './components/SelectedDatePanel';
import AgendaDialog from './components/AgendaDialog';
import PmDialog from './components/PmDialog';
import useTodos from './hooks/useTodos';

/**
 * Halaman Date — orkestrator tipis.
 * Semua state/aksi ada di useTodos; tampilan dipecah per komponen.
 * To Do tidak pernah membuat Work Order: item berdiri sendiri.
 */
export default function Todos() {
  const { t }: { t: any } = useTranslation();
  const dateLocale = useDateLocale();
  const [searchParams, setSearchParams] = useSearchParams();
  useTitle('Date');

  const [tab, setTab] = useState(0);
  const [headerSlot, setHeaderSlot] = useState<HTMLElement | null>(null);
  const [pmCreateSignal, setPmCreateSignal] = useState(0);
  const s = useTodos();

  useEffect(() => {
    const value = searchParams.get('tab');
    if (value === 'pm') setTab(1);
    if (value === 'auto') setTab(2);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const changeTab = (next: number) => {
    setTab(next);
    const params = new URLSearchParams(searchParams);
    if (next === 0) params.delete('tab');
    else params.set('tab', next === 1 ? 'pm' : 'auto');
    setSearchParams(params, { replace: true });
  };

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      <FolderTabsContainer sx={{ mb: tab === 1 ? 0 : 2, flexWrap: 'wrap', rowGap: 1 }}>
        <FolderTabs value={tab} onChange={(_, v) => changeTab(v)}>
          <FolderTab icon={<CalendarMonthTwoToneIcon />} iconPosition="start" label={t('planning_calendar', 'Kalender')} />
          <FolderTab icon={<EventRepeatTwoToneIcon />} iconPosition="start" label={t('pm_plans_manual', 'Rencana PM (Manual)')} />
          <FolderTab icon={<AutoAwesomeTwoToneIcon />} iconPosition="start" label={t('pm_auto_executions', 'Pengerjaan Otomatis')} />
        </FolderTabs>
        {tab === 1 && (
          <Box
            ref={setHeaderSlot}
            sx={{
              display: 'flex',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: 1,
              pb: 0.75,
              width: { xs: '100%', md: 'auto' },
              justifyContent: { xs: 'flex-start', md: 'flex-end' }
            }}
          />
        )}
        {tab === 0 && (
          <Stack direction="row" spacing={1} sx={{ mb: 0.5 }}>
            <Button
              size="small"
              variant="outlined"
              startIcon={<AddTwoToneIcon />}
              onClick={() => s.setOpenPmDialog(true)}
              sx={compactButtonSx}
            >
              Preventive Baru
            </Button>
            <Button
              size="small"
              variant="contained"
              startIcon={<AddTwoToneIcon />}
              onClick={() => { s.resetForm(); s.setOpenAgendaDialog(true); }}
              sx={compactButtonSx}
            >
              Agenda Internal
            </Button>
          </Stack>
        )}
      </FolderTabsContainer>

      {tab === 1 && <PreventiveMaintenance embedded headerSlot={headerSlot} />}
      {tab === 2 && <AutoExecutions />}

      {tab === 0 && (
        <Box>
          <CalendarView
            cursor={s.cursor}
            selected={s.selected}
            loading={s.loading}
            events={s.events}
            dateLocale={dateLocale}
            t={t}
            goTo={s.goTo}
            pickDate={s.pickDate}
            startEdit={s.startEdit}
            calendarRef={s.calendarRef}
          />

          <AgendaDialog
            open={s.openAgendaDialog}
            editing={s.editingId !== null}
            form={s.form}
            saving={s.saving}
            onClose={() => s.setOpenAgendaDialog(false)}
            onChange={(patch) => s.setForm((f) => ({ ...f, ...patch }))}
            onSubmit={async () => { await s.submit(); s.setOpenAgendaDialog(false); }}
          />

          <PmDialog
            open={s.openPmDialog}
            form={s.pmForm}
            saving={s.pmSaving}
            assets={s.assets}
            onClose={() => s.setOpenPmDialog(false)}
            onChange={(patch) => s.setPmForm((f) => ({ ...f, ...patch }))}
            onSubmit={s.submitPm}
          />
        </Box>
      )}
    </Box>
  );
}
