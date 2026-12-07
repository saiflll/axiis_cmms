import {
  alpha,
  Box,
  Card,
  CardContent,
  Checkbox,
  Chip,
  CircularProgress,
  IconButton,
  Stack,
  Tooltip,
  Typography,
  useTheme
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import EventBusyTwoToneIcon from '@mui/icons-material/EventBusyTwoTone';
import { formatDateLong } from 'src/utils/dateFormat';
import { pillarColor } from 'src/utils/pillars';
import { CATEGORY_LABEL, PREVENTIVE_COLOR, toCategory } from '../constants';
import type { AgendaItem, TodoItem } from '../types';

export default function SelectedDatePanel({
  selected,
  dayTodos,
  dayAgenda,
  loading,
  toggle,
  startEdit,
  remove
}: {
  selected: string;
  dayTodos: TodoItem[];
  dayAgenda: AgendaItem[];
  loading: boolean;
  toggle: (todo: TodoItem) => void;
  startEdit: (todo: TodoItem) => void;
  remove: (id: number) => void;
}) {
  const theme = useTheme();
  const empty = dayTodos.length === 0 && dayAgenda.length === 0;

  return (
    <Card
      sx={{
        mb: 2,
        border: '2px solid',
        borderColor: 'primary.main',
        boxShadow: '0 4px 20px rgba(0,0,0,0.08)'
      }}
    >
      <CardContent sx={{ p: 2 }}>
        <Box
          sx={{
            alignItems: 'center',
            borderBottom: '1px solid',
            borderColor: 'divider',
            display: 'flex',
            gap: 1,
            justifyContent: 'space-between',
            mb: 1.5,
            pb: 1
          }}
        >
          <Box>
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block', fontWeight: 700 }}>
              Tanggal Terpilih
            </Typography>
            <Typography variant="h5" sx={{ fontWeight: 800, lineHeight: 1.3, color: 'primary.main' }}>
              {formatDateLong(selected)}
            </Typography>
          </Box>
          <Chip
            size="small"
            label={`${dayTodos.length + dayAgenda.length} item`}
            variant="filled"
            color="primary"
            sx={{ fontWeight: 700, fontSize: 11 }}
          />
        </Box>

        {loading ? (
          <Box sx={{ p: 2, textAlign: 'center' }}>
            <CircularProgress size={24} />
          </Box>
        ) : empty ? (
          <Box sx={{ py: 3, textAlign: 'center' }}>
            <EventBusyTwoToneIcon sx={{ color: 'text.disabled', fontSize: 40, mb: 0.5 }} />
            <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 600 }}>
              Belum ada agenda
            </Typography>
            <Typography variant="caption" color="text.secondary">
              Tanggal ini belum ada pekerjaan terjadwal.
            </Typography>
          </Box>
        ) : (
          <Stack spacing={1}>
            {dayAgenda.map((a) => {
              const isPM = a.kind === 'PM';
              const isWO = a.kind === 'WO';
              const isReq = a.kind === 'REQUEST';
              const isCorrective = a.type === 'CORRECTIVE';
              const isSupport = a.type === 'SUPPORT';
              const color = isPM
                ? '#ea580c'
                : isWO
                ? '#0284c7'
                : isCorrective
                ? '#dc143c'
                : isSupport
                ? '#6366f1'
                : '#ea580c';
              const label = isPM
                ? 'Preventive Maintenance'
                : isWO
                ? 'Work Order'
                : isCorrective
                ? 'Corrective Request'
                : isSupport
                ? 'Support Request'
                : 'Preventive Request';

              return (
                <Box
                  key={`${a.kind}-${a.id}`}
                  sx={{
                    display: 'flex',
                    alignItems: 'flex-start',
                    gap: 1,
                    p: 1,
                    borderRadius: 1.5,
                    bgcolor: alpha(color, 0.08),
                    border: `1px solid ${alpha(color, 0.3)}`
                  }}
                >
                  <Box
                    sx={{
                      bgcolor: color,
                      borderRadius: '50%',
                      height: 10,
                      width: 10,
                      mt: 0.5,
                      flexShrink: 0
                    }}
                  />
                  <Box sx={{ flex: 1 }}>
                    <Typography variant="body2" sx={{ fontWeight: 700 }}>
                      {a.title}
                    </Typography>
                    <Typography variant="caption" color="text.secondary">
                      {[
                        a.assetName,
                        a.pic ? `PIC: ${a.pic}` : null,
                        a.status ? `Status: ${a.status}` : null,
                        a.frequencyDays ? `ulang tiap ${a.frequencyDays} hari` : null
                      ]
                        .filter(Boolean)
                        .join(' • ')}
                    </Typography>
                    <Typography
                      variant="caption"
                      sx={{ display: 'block', fontWeight: 700, color, mt: 0.25 }}
                    >
                      {label}
                    </Typography>
                  </Box>
                </Box>
              );
            })}

            {dayTodos.map((r) => (
              <Box
                key={r.id}
                sx={{
                  display: 'flex',
                  alignItems: 'flex-start',
                  gap: 1,
                  p: 1,
                  borderRadius: 1.5,
                  bgcolor: r.status === 'DONE' ? alpha('success.main', 0.05) : 'transparent',
                  border: r.status === 'DONE'
                    ? `1px solid ${alpha('success.main', 0.3)}`
                    : `1px solid ${alpha(theme.palette.divider, 0.6)}`
                }}
              >
                <Checkbox
                  size="small"
                  checked={r.status === 'DONE'}
                  onChange={() => toggle(r)}
                  sx={{ mt: 0.25, color: r.status === 'DONE' ? 'success.main' : undefined }}
                />
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Typography
                    variant="body2"
                    noWrap
                    sx={{
                      fontWeight: 700,
                      textDecoration: r.status === 'DONE' ? 'line-through' : 'none',
                      color: r.status === 'DONE' ? 'text.secondary' : 'text.primary'
                    }}
                  >
                    {r.uraian}
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    {[r.pic ? `PIC: ${r.pic}` : null, CATEGORY_LABEL[toCategory(r.category)]]
                      .filter(Boolean)
                      .join(' • ')}
                  </Typography>
                </Box>
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.5, alignItems: 'flex-end' }}>
                  <Tooltip title="Edit">
                    <IconButton size="small" onClick={() => startEdit(r)} sx={{ color: 'primary.main' }}>
                      <EditIcon fontSize="small" />
                    </IconButton>
                  </Tooltip>
                  <Tooltip title="Hapus">
                    <IconButton size="small" onClick={() => remove(r.id)} sx={{ color: 'error.main' }}>
                      <DeleteIcon fontSize="small" />
                    </IconButton>
                  </Tooltip>
                </Box>
              </Box>
            ))}
          </Stack>
        )}
      </CardContent>
    </Card>
  );
}
