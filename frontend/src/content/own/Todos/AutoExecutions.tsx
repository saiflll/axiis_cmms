import { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  List,
  ListItem,
  ListItemText,
  Typography
} from '@mui/material';
import { useNavigate } from 'react-router-dom';
import api from 'src/utils/api';

/**
 * Riwayat pengerjaan otomatis Preventive Maintenance.
 *
 * Work Order berikut dibuat otomatis oleh scheduler dari rencana PM.
 * Satu Work Order = satu siklus pengerjaan.
 */
export default function AutoExecutions() {
  const navigate = useNavigate();
  const [rows, setRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const d: any = await api.post('work-orders/search', {
        page: 1,
        pageSize: 100,
        filterFields: [{ field: 'woSource', operation: 'eq', value: 'PM' }],
        sortField: 'createdAt',
        direction: 'DESC'
      });
      setRows(d.content || []);
    } catch {
      setRows([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  if (loading) {
    return (
      <Box sx={{ p: 4, textAlign: 'center' }}>
        <CircularProgress size={32} />
      </Box>
    );
  }

  return (
    <Box>
      <Alert severity="info" sx={{ mb: 2 }}>
        Work Order di bawah dibuat otomatis oleh scheduler dari rencana
        Preventive Maintenance. Satu Work Order = satu siklus pengerjaan.
      </Alert>
      <Card>
        <CardContent>
          <Typography variant="h6" sx={{ fontWeight: 700, mb: 1 }}>
            Riwayat Pengerjaan Otomatis ({rows.length})
          </Typography>
          {rows.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Belum ada pengerjaan otomatis. Work Order PM dibuat otomatis saat
              jadwal jatuh tempo.
            </Typography>
          ) : (
            <List dense disablePadding>
              {rows.map((w) => (
                <ListItem key={w.id} divider disablePadding>
                  <ListItemText
                    primary={
                      <Box
                        sx={{ alignItems: 'center', display: 'flex', gap: 1 }}
                      >
                        <Chip
                          size="small"
                          label="AUTO"
                          color="secondary"
                          variant="outlined"
                        />
                        <Typography variant="body2" sx={{ fontWeight: 600 }}>
                          {w.title}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {w.customId}
                        </Typography>
                      </Box>
                    }
                    secondary={[
                      w.dueDate
                        ? `Siklus: ${new Date(w.dueDate).toLocaleDateString('id-ID')}`
                        : null,
                      w.status ? `Status: ${w.status}` : null,
                      w.estimatedStartDate
                        ? `Mulai: ${new Date(
                            w.estimatedStartDate
                          ).toLocaleDateString('id-ID')}`
                        : null
                    ]
                      .filter(Boolean)
                      .join(' • ')}
                    secondaryTypographyProps={{ variant: 'caption' }}
                  />
                  <Button
                    size="small"
                    onClick={() => navigate(`/app/work-orders/${w.id}`)}
                  >
                    Detail
                  </Button>
                </ListItem>
              ))}
            </List>
          )}
        </CardContent>
      </Card>
    </Box>
  );
}
