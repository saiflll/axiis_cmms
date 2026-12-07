import type { ElementType, FC, ReactNode } from 'react';
import { useState } from 'react';
import { format } from 'date-fns';
import { Locale as DateLocale } from 'date-fns';
import PropTypes, { Validator } from 'prop-types';
import {
  Box,
  Button,
  Chip,
  Grid,
  IconButton,
  InputAdornment,
  TextField,
  Tooltip,
  Typography
} from '@mui/material';
import ViewAgendaTwoToneIcon from '@mui/icons-material/ViewAgendaTwoTone';
import ViewDayTwoToneIcon from '@mui/icons-material/ViewDayTwoTone';
import CalendarViewMonthTwoToneIcon from '@mui/icons-material/CalendarViewMonthTwoTone';
import ViewWeekTwoToneIcon from '@mui/icons-material/ViewWeekTwoTone';
import FilterAltTwoToneIcon from '@mui/icons-material/FilterAltTwoTone';
import type { View } from 'src/models/calendar';
import { useTranslation } from 'react-i18next';
import TodayTwoToneIcon from '@mui/icons-material/TodayTwoTone';
import ArrowForwardTwoToneIcon from '@mui/icons-material/ArrowForwardTwoTone';
import ArrowBackTwoToneIcon from '@mui/icons-material/ArrowBackTwoTone';
import CalendarMonthTwoToneIcon from '@mui/icons-material/CalendarMonthTwoTone';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import ClearTwoToneIcon from '@mui/icons-material/ClearTwoTone';
import RefreshTwoToneIcon from '@mui/icons-material/RefreshTwoTone';
import { useNavigate } from 'react-router-dom';
import i18n from 'i18next';
import useDateLocale from '../../../../hooks/useDateLocale';
import {
  WOFilterMenus,
  WOFilterValues
} from '../WOFilterBar';

interface ActionsProps {
  children?: ReactNode;
  className?: string;
  date: Date;
  onNext?: () => void;
  onPrevious?: () => void;
  onToday?: () => void;
  handleCreateEvent?: () => void;
  changeView?: (view: View) => void;
  view: View;
  onFilterClick?: () => void;
  hasActiveFilters?: boolean;
  /** Nilai filter global WO (dipakai untuk toolbar ringkas). */
  filterValues?: WOFilterValues;
  onFilterChange?: (v: WOFilterValues) => void;
  onFilterReset?: () => void;
  totalElements?: number;
}

interface ViewOption {
  label: string;
  value: View;
  icon: ElementType;
}

const viewOptions: ViewOption[] = [
  {
    label: 'month',
    value: 'dayGridMonth',
    icon: CalendarViewMonthTwoToneIcon
  },
  {
    label: 'week',
    value: 'timeGridWeek',
    icon: ViewWeekTwoToneIcon
  },
  {
    label: 'day',
    value: 'timeGridDay',
    icon: ViewDayTwoToneIcon
  },
  {
    label: 'agenda',
    value: 'listWeek',
    icon: ViewAgendaTwoToneIcon
  }
];

const Actions: FC<ActionsProps> = ({
  date,
  onNext,
  onPrevious,
  onToday,
  changeView,
  view,
  onFilterClick,
  hasActiveFilters,
  filterValues,
  onFilterChange,
  onFilterReset,
  totalElements = 0
}) => {
  const { t }: { t: any } = useTranslation();
  const dateLocale = useDateLocale();
  const navigate = useNavigate();

  // Kolom pencarian disembunyikan di layar sempit supaya toolbar tetap 1 baris.
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchValue, setSearchValue] = useState('');

  const hasFilter = Boolean(
    filterValues?.query ||
    filterValues?.status ||
    filterValues?.priority ||
    filterValues?.woType
  );

  const submitSearch = (value: string) => {
    if (onFilterChange && filterValues) {
      onFilterChange({ ...filterValues, query: value });
    }
  };

  return (
    <Box
      sx={{
        display: 'flex',
        alignItems: 'center',
        gap: 1.5,
        flexWrap: { xs: 'wrap', md: 'nowrap' },
        py: 1.25
      }}
    >
      {/* 1. Grup navigasi tanggal (segmented control) */}
      <Box
        sx={{
          alignItems: 'center',
          bgcolor: 'action.hover',
          borderRadius: 2,
          display: 'flex',
          flexShrink: 0,
          gap: 0.25,
          p: 0.25
        }}
      >
        <Tooltip arrow placement="top" title={t('previous')}>
          <IconButton
            size="small"
            onClick={onPrevious}
            sx={{ borderRadius: 1.5, color: 'text.primary' }}
          >
            <ArrowBackTwoToneIcon fontSize="small" />
          </IconButton>
        </Tooltip>
        <Tooltip arrow placement="top" title={t('today')}>
          <IconButton
            size="small"
            onClick={onToday}
            sx={{ borderRadius: 1.5, color: 'primary.main' }}
          >
            <TodayTwoToneIcon fontSize="small" />
          </IconButton>
        </Tooltip>
        <Tooltip arrow placement="top" title={t('next')}>
          <IconButton
            size="small"
            onClick={onNext}
            sx={{ borderRadius: 1.5, color: 'text.primary' }}
          >
            <ArrowForwardTwoToneIcon fontSize="small" />
          </IconButton>
        </Tooltip>
      </Box>

      {/* 2. Judul bulan & tahun (fokus utama toolbar) */}
      <Box
        sx={{
          alignItems: 'baseline',
          display: 'flex',
          gap: 0.75,
          flexShrink: 0,
          minWidth: 0
        }}
      >
        <Typography
          sx={{
            fontSize: 22,
            fontWeight: 800,
            letterSpacing: '-0.3px',
            lineHeight: 1.2,
            textTransform: 'capitalize',
            whiteSpace: 'nowrap'
          }}
        >
          {format(date, 'MMMM', { locale: dateLocale })}
        </Typography>
        <Typography
          sx={{
            color: 'text.secondary',
            fontSize: 15,
            fontWeight: 600,
            lineHeight: 1.2
          }}
        >
          {format(date, 'yyyy', { locale: dateLocale })}
        </Typography>
      </Box>

      {/* 3. Pencarian */}
      {searchOpen ? (
        <TextField
          size="small"
          autoFocus
          placeholder="Cari Work Order..."
          value={searchValue}
          onChange={(e) => setSearchValue(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              submitSearch(searchValue);
              setSearchOpen(false);
            }
            if (e.key === 'Escape') setSearchOpen(false);
          }}
          onBlur={() => {
            submitSearch(searchValue);
            setSearchOpen(false);
          }}
          sx={{
            width: { xs: 160, md: 230 },
            '& .MuiOutlinedInput-root': { borderRadius: 2 }
          }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <SearchTwoToneIcon fontSize="small" color="action" />
              </InputAdornment>
            ),
            endAdornment: searchValue ? (
              <InputAdornment position="end">
                <IconButton
                  size="small"
                  edge="end"
                  onClick={() => {
                    setSearchValue('');
                    submitSearch('');
                  }}
                >
                  <ClearTwoToneIcon fontSize="small" />
                </IconButton>
              </InputAdornment>
            ) : null
          }}
        />
      ) : (
        <Tooltip arrow placement="top" title="Cari Work Order">
          <IconButton
            size="small"
            onClick={() => {
              setSearchValue(filterValues?.query || '');
              setSearchOpen(true);
            }}
            sx={{
              bgcolor: 'action.hover',
              borderRadius: 2,
              color: 'text.primary',
              flexShrink: 0,
              height: 34,
              width: 34,
              '&:hover': { bgcolor: 'action.selected' }
            }}
          >
            <SearchTwoToneIcon fontSize="small" />
          </IconButton>
        </Tooltip>
      )}

      {/* 4. Grup filter (Status / Urgensi / Jenis) */}
      {filterValues && onFilterChange && (
        <Box
          sx={{
            alignItems: 'center',
            bgcolor: 'action.hover',
            borderRadius: 2,
            display: 'flex',
            flexShrink: 0,
            gap: 0.25,
            p: 0.25
          }}
        >
          <Tooltip arrow placement="top" title="Filter Work Order">
            <Box sx={{ display: 'flex', mx: 0.5 }}>
              <FilterAltTwoToneIcon fontSize="small" color="action" />
            </Box>
          </Tooltip>
          <WOFilterMenus
            values={filterValues}
            onChange={onFilterChange}
            compact
          />
        </Box>
      )}

      {/* 5. Reset filter */}
      {hasFilter && onFilterReset && (
        <Tooltip arrow placement="top" title="Reset semua filter">
          <IconButton
            size="small"
            color="error"
            onClick={onFilterReset}
            sx={{ borderRadius: 1.5, flexShrink: 0 }}
          >
            <RefreshTwoToneIcon fontSize="small" />
          </IconButton>
        </Tooltip>
      )}

      {/* 6. Spacer + jumlah order + workload */}
      <Box sx={{ flex: 1, minWidth: 8 }} />

      <Chip
        label={`${totalElements} Work Order`}
        size="small"
        sx={{
          bgcolor: 'action.hover',
          borderRadius: 1.5,
          color: 'text.primary',
          flexShrink: 0,
          fontSize: 12,
          fontWeight: 700
        }}
      />

      <Button
        size="small"
        variant="outlined"
        startIcon={<CalendarMonthTwoToneIcon fontSize="small" />}
        onClick={() => navigate('/app/workload')}
        sx={{
          borderRadius: 2,
          flexShrink: 0,
          fontWeight: 600,
          minWidth: 0,
          px: 1.5,
          textTransform: 'none'
        }}
      >
        {t('workload') || 'Workload'}
      </Button>
    </Box>
  );
};

Actions.propTypes = {
  children: PropTypes.node,
  className: PropTypes.string,
  date: PropTypes.instanceOf(Date).isRequired,
  onNext: PropTypes.func,
  onPrevious: PropTypes.func,
  onToday: PropTypes.func,
  handleCreateEvent: PropTypes.func,
  changeView: PropTypes.func,
  view: PropTypes.oneOf([
    'dayGridMonth',
    'timeGridWeek',
    'timeGridDay',
    'listWeek'
  ]),
  filterValues: PropTypes.any as unknown as Validator<WOFilterValues>,
  onFilterChange: PropTypes.func,
  onFilterReset: PropTypes.func,
  totalElements: PropTypes.number
};

Actions.defaultProps = {
  onNext: () => {},
  onPrevious: () => {},
  onToday: () => {},
  handleCreateEvent: () => {},
  changeView: () => {},
  onFilterClick: null,
  hasActiveFilters: false,
  filterValues: undefined,
  onFilterChange: undefined,
  onFilterReset: undefined,
  totalElements: 0
};

export default Actions;
