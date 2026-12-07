import React, { useState } from 'react';
import {
  Box,
  TextField,
  InputAdornment,
  Button,
  Menu,
  MenuItem,
  Chip,
  Typography,
  IconButton,
  Tooltip
} from '@mui/material';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import ClearTwoToneIcon from '@mui/icons-material/ClearTwoTone';
import RefreshTwoToneIcon from '@mui/icons-material/RefreshTwoTone';
import KeyboardArrowDownTwoToneIcon from '@mui/icons-material/KeyboardArrowDownTwoTone';
import FlagTwoToneIcon from '@mui/icons-material/FlagTwoTone';
import LabelTwoToneIcon from '@mui/icons-material/LabelTwoTone';
import { StatusDot, SignalPriority, PillarBadge } from './WOVisuals';
import { PILLARS } from '../../../utils/pillars';

export interface WOFilterValues {
  query: string;
  status: string;
  priority: string;
  woType: string;
}

interface WOFilterBarProps {
  values: WOFilterValues;
  onChange: (newValues: WOFilterValues) => void;
  onReset: () => void;
  totalElements: number;
}

export const STATUS_OPTIONS = [
  { value: '', label: 'Semua Status' },
  // Daftar utama hanya menampilkan WO yang sudah disetujui/ditolak.
  // Work Order berstatus DRAFT bisa dicari lewat opsi ini.
  { value: 'DRAFT', label: 'Belum Disetujui (DRAFT)' },
  { value: 'OPEN', label: 'Terbuka (Open)' },
  { value: 'IN_PROGRESS', label: 'Sedang Dikerjakan (In Progress)' },
  { value: 'ON_HOLD', label: 'Ditunda (On Hold)' },
  { value: 'COMPLETE', label: 'Selesai (Complete)' },
  { value: 'APPROVED', label: 'Disetujui (Approved)' },
  { value: 'CANCELLED', label: 'Dibatalkan (Cancelled)' }
];

export const PRIORITY_OPTIONS = [
  { value: '', label: 'Semua Urgensi' },
  { value: 'HIGH', label: 'Tinggi (High / 3 Sinyal Merah)' },
  { value: 'MEDIUM', label: 'Sedang (Medium / 2 Sinyal)' },
  { value: 'LOW', label: 'Rendah (Low / 1 Sinyal Biru)' },
  { value: 'NONE', label: 'Tidak Ada (None)' }
];

export const TYPE_OPTIONS = [
  { value: '', label: 'Semua Jenis' },
  ...PILLARS.map((p) => ({
    value: p.code,
    label: `${p.name} (${p.short})`
  }))
];

interface WOFilterMenusProps {
  values: WOFilterValues;
  onChange: (newValues: WOFilterValues) => void;
  /** Mode compact: tombol ikon saja supaya muat satu baris. */
  compact?: boolean;
}

/**
 * Dropdown filter Status / Urgensi / Jenis. Dipakai dua kali:
 * - mode penuh di WOFilterBar (tampilan tabel)
 * - mode compact di toolbar kalender (satu baris)
 */
export const WOFilterMenus: React.FC<WOFilterMenusProps> = ({
  values,
  onChange,
  compact = false
}) => {
  const [statusAnchor, setStatusAnchor] = useState<null | HTMLElement>(null);
  const [priorityAnchor, setPriorityAnchor] = useState<null | HTMLElement>(null);
  const [typeAnchor, setTypeAnchor] = useState<null | HTMLElement>(null);

  const selectedStatus =
    STATUS_OPTIONS.find((s) => s.value === values.status) || STATUS_OPTIONS[0];
  const selectedPriority =
    PRIORITY_OPTIONS.find((p) => p.value === values.priority) ||
    PRIORITY_OPTIONS[0];
  const selectedType =
    TYPE_OPTIONS.find((t) => t.value === values.woType) || TYPE_OPTIONS[0];

  // Tombol filter ringkas: ikon saja + tooltip, supaya muat satu baris.
  // Di mode compact tombol diletakkan di dalam grup berlatar, jadi tanpa
  // border sendiri (menghindari garis dobel) dan aktif = lingkaran biru.
  const btnSx = (active: boolean) =>
    compact
      ? {
          borderRadius: 1.5,
          minWidth: 30,
          height: 30,
          width: 30,
          p: 0,
          color: active ? '#fff' : 'text.secondary',
          bgcolor: active ? 'primary.main' : 'transparent',
          '&:hover': {
            bgcolor: active ? 'primary.dark' : 'action.selected'
          }
        }
      : {
          borderRadius: 2,
          textTransform: 'none',
          fontWeight: 600,
          fontSize: 13,
          px: 1.5,
          borderColor: active ? 'primary.main' : 'divider',
          bgcolor: active ? undefined : 'background.default'
        };

  return (
    <>
      {/* Filter Status */}
      <Tooltip
        arrow
        placement="top"
        title={
          values.status
            ? `Status: ${selectedStatus.label}`
            : 'Filter Status'
        }
      >
        <Button
          size="small"
          variant={compact ? 'text' : values.status ? 'contained' : 'outlined'}
          color={values.status ? 'primary' : 'inherit'}
          onClick={(e) => setStatusAnchor(e.currentTarget)}
          endIcon={!compact ? <KeyboardArrowDownTwoToneIcon fontSize="small" /> : undefined}
          aria-label="Filter Status"
          sx={btnSx(Boolean(values.status))}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            {values.status ? (
              <>
                <StatusDot
                  status={values.status}
                  ring={compact ? '#fff' : undefined}
                />
                {!compact && <span>{selectedStatus.label.split(' ')[0]}</span>}
              </>
            ) : (
              <>
                <FlagTwoToneIcon fontSize="small" />
                {!compact && <span>Status: Semua</span>}
              </>
            )}
          </Box>
        </Button>
      </Tooltip>
      <Menu
        anchorEl={statusAnchor}
        open={Boolean(statusAnchor)}
        onClose={() => setStatusAnchor(null)}
        PaperProps={{ sx: { minWidth: 200, borderRadius: 2, mt: 0.5 } }}
      >
        {STATUS_OPTIONS.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={values.status === opt.value}
            onClick={() => {
              onChange({ ...values, status: opt.value });
              setStatusAnchor(null);
            }}
            sx={{ display: 'flex', alignItems: 'center', gap: 1.2, py: 1 }}
          >
            {opt.value ? <StatusDot status={opt.value} /> : <Box sx={{ width: 11 }} />}
            <Typography variant="body2" sx={{ fontWeight: values.status === opt.value ? 700 : 400 }}>
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>

      {/* Filter Urgensi */}
      <Tooltip
        arrow
        placement="top"
        title={
          values.priority
            ? `Urgensi: ${selectedPriority.label}`
            : 'Filter Urgensi'
        }
      >
        <Button
          size="small"
          variant={compact ? 'text' : values.priority ? 'contained' : 'outlined'}
          color={values.priority ? 'primary' : 'inherit'}
          onClick={(e) => setPriorityAnchor(e.currentTarget)}
          endIcon={!compact ? <KeyboardArrowDownTwoToneIcon fontSize="small" /> : undefined}
          aria-label="Filter Urgensi"
          sx={btnSx(Boolean(values.priority))}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            {values.priority ? (
              <>
                <SignalPriority priority={values.priority} />
                {!compact && <span>{selectedPriority.label.split(' ')[0]}</span>}
              </>
            ) : (
              <>
                <SignalPriority priority="NONE" />
                {!compact && <span>Urgensi: Semua</span>}
              </>
            )}
          </Box>
        </Button>
      </Tooltip>
      <Menu
        anchorEl={priorityAnchor}
        open={Boolean(priorityAnchor)}
        onClose={() => setPriorityAnchor(null)}
        PaperProps={{ sx: { minWidth: 220, borderRadius: 2, mt: 0.5 } }}
      >
        {PRIORITY_OPTIONS.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={values.priority === opt.value}
            onClick={() => {
              onChange({ ...values, priority: opt.value });
              setPriorityAnchor(null);
            }}
            sx={{ display: 'flex', alignItems: 'center', gap: 1.2, py: 1 }}
          >
            {opt.value ? <SignalPriority priority={opt.value} /> : <Box sx={{ width: 14 }} />}
            <Typography variant="body2" sx={{ fontWeight: values.priority === opt.value ? 700 : 400 }}>
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>

      {/* Filter Jenis */}
      <Tooltip
        arrow
        placement="top"
        title={
          values.woType ? `Jenis: ${selectedType.label}` : 'Filter Jenis Order'
        }
      >
        <Button
          size="small"
          variant={compact ? 'text' : values.woType ? 'contained' : 'outlined'}
          color={values.woType ? 'primary' : 'inherit'}
          onClick={(e) => setTypeAnchor(e.currentTarget)}
          endIcon={!compact ? <KeyboardArrowDownTwoToneIcon fontSize="small" /> : undefined}
          aria-label="Filter Jenis"
          sx={btnSx(Boolean(values.woType))}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            {values.woType ? (
              <>
                <PillarBadge
                  woType={values.woType}
                  ring={compact ? '#fff' : undefined}
                />
                {!compact && <span>{selectedType.label.split(' ')[0]}</span>}
              </>
            ) : (
              <>
                <LabelTwoToneIcon fontSize="small" />
                {!compact && <span>Jenis: Semua</span>}
              </>
            )}
          </Box>
        </Button>
      </Tooltip>
      <Menu
        anchorEl={typeAnchor}
        open={Boolean(typeAnchor)}
        onClose={() => setTypeAnchor(null)}
        PaperProps={{ sx: { minWidth: 200, borderRadius: 2, mt: 0.5 } }}
      >
        {TYPE_OPTIONS.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={values.woType === opt.value}
            onClick={() => {
              onChange({ ...values, woType: opt.value });
              setTypeAnchor(null);
            }}
            sx={{ display: 'flex', alignItems: 'center', gap: 1.2, py: 1 }}
          >
            {opt.value ? <PillarBadge woType={opt.value} /> : <Box sx={{ width: 24 }} />}
            <Typography variant="body2" sx={{ fontWeight: values.woType === opt.value ? 700 : 400 }}>
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>
    </>
  );
};

export const WOFilterBar: React.FC<WOFilterBarProps> = ({
  values,
  onChange,
  onReset,
  totalElements
}) => {
  const hasActiveFilter = Boolean(
    values.query || values.status || values.priority || values.woType
  );

  const activeCount = [values.status, values.priority, values.woType].filter(
    Boolean
  ).length + (values.query ? 1 : 0);

  return (
    <Box
      sx={{
        width: '100%',
        px: { xs: 1.5, sm: 2.5 },
        py: 1.5,
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 1.5,
        bgcolor: 'background.paper',
        borderRadius: 1.5
      }}
    >
      {/* Kiri: Search & Filter Dropdowns */}
      <Box
        sx={{
          display: 'flex',
          flexWrap: 'wrap',
          alignItems: 'center',
          gap: 1
        }}
      >
        {/* 1. Input Pencarian Teks */}
        <TextField
          size="small"
          placeholder="Cari ID, judul, deskripsi..."
          value={values.query}
          onChange={(e) => onChange({ ...values, query: e.target.value })}
          sx={{
            minWidth: { xs: 180, sm: 240 },
            '& .MuiOutlinedInput-root': {
              borderRadius: 2,
              bgcolor: 'background.default'
            }
          }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <SearchTwoToneIcon fontSize="small" color="action" />
              </InputAdornment>
            ),
            endAdornment: values.query ? (
              <InputAdornment position="end">
                <IconButton
                  size="small"
                  onClick={() => onChange({ ...values, query: '' })}
                  edge="end"
                >
                  <ClearTwoToneIcon fontSize="small" />
                </IconButton>
              </InputAdornment>
            ) : null
          }}
        />

        {/* 2-4. Dropdown Status / Urgensi / Jenis */}
        <WOFilterMenus values={values} onChange={onChange} />

        {/* 5. Tombol Reset / Hapus Filter */}
        {hasActiveFilter && (
          <Button
            size="small"
            variant="text"
            color="error"
            onClick={onReset}
            startIcon={<RefreshTwoToneIcon fontSize="small" />}
            sx={{
              textTransform: 'none',
              fontWeight: 600,
              fontSize: 13,
              borderRadius: 2
            }}
          >
            Reset Filter ({activeCount})
          </Button>
        )}
      </Box>

      {/* Kanan: Badge Total Baris */}
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
        <Chip
          label={`${totalElements} Order`}
          size="small"
          variant="outlined"
          color="primary"
          sx={{ fontWeight: 700, fontSize: 12, borderRadius: 1.5 }}
        />
      </Box>
    </Box>
  );
};
