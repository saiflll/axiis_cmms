import React, { useState } from 'react';
import {
  Box,
  Button,
  Chip,
  IconButton,
  InputAdornment,
  Menu,
  MenuItem,
  Stack,
  TextField,
  Typography
} from '@mui/material';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import ClearTwoToneIcon from '@mui/icons-material/ClearTwoTone';
import RefreshTwoToneIcon from '@mui/icons-material/RefreshTwoTone';
import KeyboardArrowDownTwoToneIcon from '@mui/icons-material/KeyboardArrowDownTwoTone';
import {
  compactButtonSx,
  compactIconButtonSx,
  compactTextFieldSx
} from 'src/theme/compactControls';
import { SignalPriority, StatusDot } from '../../WorkOrders/WOVisuals';
import {
  PR_STATUS_LABEL,
  PR_STATUS_VISUAL,
  PR_TYPE_LABEL,
  PR_URGENCY_LABEL
} from '../constants';

export interface PublicRequestFilterValues {
  query: string;
  status: string;
  type: string;
  urgency: string;
  dateFrom: string;
  dateTo: string;
}

interface PublicRequestFilterBarProps {
  values: PublicRequestFilterValues;
  onChange: (v: PublicRequestFilterValues) => void;
  onReset: () => void;
  totalElements: number;
  sx?: any;
}

const STATUS_OPTIONS = [
  { value: '', label: 'Semua Status' },
  { value: 'DIAJUKAN', label: 'Diajukan' },
  { value: 'DIVERIFIKASI', label: 'Diverifikasi' },
  { value: 'DIRENCANAKAN', label: 'Direncanakan' },
  { value: 'DIKONVERSI', label: 'Dikonversi' },
  { value: 'SELESAI', label: 'Selesai' },
  { value: 'DITUTUP', label: 'Ditutup' },
  { value: 'DITOLAK', label: 'Ditolak' },
  { value: 'DIBATALKAN', label: 'Dibatalkan' }
];

const TYPE_OPTIONS = [
  { value: '', label: 'Semua Dokumen' },
  { value: 'CORRECTIVE', label: 'Corrective (005)' },
  { value: 'SUPPORT', label: 'Support (006)' }
];

const URGENCY_OPTIONS = [
  { value: '', label: 'Semua Urgensi' },
  { value: 'KRITIS', label: 'Kritis' },
  { value: 'MENDESAK', label: 'Mendesak' },
  { value: 'NORMAL', label: 'Normal' }
];

const urgencyPriority = (u: string) =>
  u === 'KRITIS' ? 'HIGH' : u === 'MENDESAK' ? 'MEDIUM' : 'NONE';

/**
 * Filter bar untuk Pengajuan Eksternal (Public Request), gaya sama dengan
 * WOFilterBar agar konsisten dengan tab lain.
 */
export const PublicRequestFilterBar: React.FC<PublicRequestFilterBarProps> = ({
  values,
  onChange,
  onReset,
  totalElements,
  sx
}) => {
  const [statusAnchor, setStatusAnchor] = useState<null | HTMLElement>(null);
  const [typeAnchor, setTypeAnchor] = useState<null | HTMLElement>(null);
  const [urgencyAnchor, setUrgencyAnchor] = useState<null | HTMLElement>(null);

  const activeCount = Object.values(values).filter(Boolean).length;

  const btnSx = (active: boolean) => ({
    ...compactButtonSx,
    px: 1.25,
    borderColor: active ? 'primary.main' : 'divider',
    bgcolor: active ? undefined : 'background.paper'
  });

  return (
    <Box
      sx={{
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        justifyContent: 'flex-end',
        gap: 1,
        mb: 0.5,
        ...sx
      }}
    >
      {/* Pencarian teks */}
      <TextField
        size="small"
        placeholder="Cari pemohon, mesin..."
        value={values.query}
        onChange={(e) => onChange({ ...values, query: e.target.value })}
        sx={{
          minWidth: 140,
          width: { xs: 140, sm: 180, md: 210 },
          ...compactTextFieldSx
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

      {/* Filter Status */}
      <Button
        size="small"
        variant={values.status ? 'contained' : 'outlined'}
        color={values.status ? 'primary' : 'inherit'}
        onClick={(e) => setStatusAnchor(e.currentTarget)}
        endIcon={<KeyboardArrowDownTwoToneIcon fontSize="small" />}
        sx={btnSx(Boolean(values.status))}
      >
        {values.status ? (
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            <StatusDot status={PR_STATUS_VISUAL[values.status] || 'PENDING'} />
            <span>{PR_STATUS_LABEL[values.status]}</span>
          </Box>
        ) : (
          'Status: Semua'
        )}
      </Button>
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
            {opt.value ? (
              <StatusDot status={PR_STATUS_VISUAL[opt.value] || 'PENDING'} />
            ) : (
              <Box sx={{ width: 11 }} />
            )}
            <Typography
              variant="body2"
              sx={{ fontWeight: values.status === opt.value ? 700 : 400 }}
            >
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>

      {/* Filter Jenis */}
      <Button
        size="small"
        variant={values.type ? 'contained' : 'outlined'}
        color={values.type ? 'primary' : 'inherit'}
        onClick={(e) => setTypeAnchor(e.currentTarget)}
        endIcon={<KeyboardArrowDownTwoToneIcon fontSize="small" />}
        sx={btnSx(Boolean(values.type))}
      >
        {values.type ? PR_TYPE_LABEL[values.type] : 'Jenis: Semua'}
      </Button>
      <Menu
        anchorEl={typeAnchor}
        open={Boolean(typeAnchor)}
        onClose={() => setTypeAnchor(null)}
        PaperProps={{ sx: { minWidth: 180, borderRadius: 2, mt: 0.5 } }}
      >
        {TYPE_OPTIONS.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={values.type === opt.value}
            onClick={() => {
              onChange({ ...values, type: opt.value });
              setTypeAnchor(null);
            }}
          >
            <Typography
              variant="body2"
              sx={{ fontWeight: values.type === opt.value ? 700 : 400 }}
            >
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>

      {/* Filter Urgensi */}
      <Button
        size="small"
        variant={values.urgency ? 'contained' : 'outlined'}
        color={values.urgency ? 'primary' : 'inherit'}
        onClick={(e) => setUrgencyAnchor(e.currentTarget)}
        endIcon={<KeyboardArrowDownTwoToneIcon fontSize="small" />}
        sx={btnSx(Boolean(values.urgency))}
      >
        {values.urgency ? (
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.8 }}>
            <SignalPriority priority={urgencyPriority(values.urgency)} />
            <span>{PR_URGENCY_LABEL[values.urgency]}</span>
          </Box>
        ) : (
          'Urgensi: Semua'
        )}
      </Button>
      <Menu
        anchorEl={urgencyAnchor}
        open={Boolean(urgencyAnchor)}
        onClose={() => setUrgencyAnchor(null)}
        PaperProps={{ sx: { minWidth: 180, borderRadius: 2, mt: 0.5 } }}
      >
        {URGENCY_OPTIONS.map((opt) => (
          <MenuItem
            key={opt.value}
            selected={values.urgency === opt.value}
            onClick={() => {
              onChange({ ...values, urgency: opt.value });
              setUrgencyAnchor(null);
            }}
            sx={{ display: 'flex', alignItems: 'center', gap: 1.2, py: 1 }}
          >
            {opt.value ? (
              <SignalPriority priority={urgencyPriority(opt.value)} />
            ) : (
              <Box sx={{ width: 14 }} />
            )}
            <Typography
              variant="body2"
              sx={{ fontWeight: values.urgency === opt.value ? 700 : 400 }}
            >
              {opt.label}
            </Typography>
          </MenuItem>
        ))}
      </Menu>

      {/* Filter rentang tanggal */}
      <TextField
        size="small"
        type="date"
        label="Dari"
        InputLabelProps={{ shrink: true }}
        value={values.dateFrom}
        onChange={(e) => onChange({ ...values, dateFrom: e.target.value })}
        sx={{
          width: 125,
          ...compactTextFieldSx
        }}
      />
      <TextField
        size="small"
        type="date"
        label="Sampai"
        InputLabelProps={{ shrink: true }}
        value={values.dateTo}
        onChange={(e) => onChange({ ...values, dateTo: e.target.value })}
        sx={{
          width: 125,
          ...compactTextFieldSx
        }}
      />

      {activeCount > 0 && (
        <Button
          size="small"
          variant="text"
          color="error"
          onClick={onReset}
          startIcon={<RefreshTwoToneIcon fontSize="small" />}
          sx={compactButtonSx}
        >
          Reset ({activeCount})
        </Button>
      )}

      <Chip
        label={`${totalElements} Pengajuan`}
        size="small"
        variant="outlined"
        color="primary"
        sx={{
          fontWeight: 700,
          fontSize: 12,
          height: 32,
          borderRadius: 1.5,
          bgcolor: 'background.paper'
        }}
      />
    </Box>
  );
};
