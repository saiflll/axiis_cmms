import { ReactNode, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box,
  Card,
  CardActionArea,
  CardHeader,
  Typography,
  Button,
  Divider,
  List,
  ListItem,
  ListItemButton,
  ListItemText,
  Chip,
  CircularProgress,
  Alert,
  Stack
} from '@mui/material';
import { alpha, Theme } from '@mui/material/styles';
import AssignmentIcon from '@mui/icons-material/Assignment';
import BuildIcon from '@mui/icons-material/Build';
import ChecklistIcon from '@mui/icons-material/PlaylistAddCheck';
import ReportProblemIcon from '@mui/icons-material/ReportProblem';
import InventoryIcon from '@mui/icons-material/Inventory';
import api from 'src/utils/api';
import { getDayAndMonthAndYear } from 'src/utils/dates';
import DashboardAnalytics from './DashboardAnalytics';
import AgendaReportCard from './AgendaReportCard';
import useTitle from 'src/hooks/useTitle';

type ChipColor = 'default' | 'primary' | 'secondary' | 'error' | 'info' | 'success' | 'warning';
type PaletteKey = Exclude<ChipColor, 'default'>;

const statusColor: Record<string, ChipColor> = {
  DIAJUKAN: 'warning',
  DIVERIFIKASI: 'info',
  DIRENCANAKAN: 'primary',
  DIKONVERSI: 'warning',
  SELESAI: 'success',
  DITUTUP: 'default',
  DITOLAK: 'error'
};

interface StatCardProps {
  label: string;
  value: number;
  icon: ReactNode;
  color: PaletteKey;
  onClick: () => void;
}

function StatCard({ label, value, icon, color, onClick }: StatCardProps) {
  return (
    <Card variant="outlined" sx={{ borderRadius: 2 }}>
      <CardActionArea onClick={onClick} sx={{ height: '100%', px: 1.5, py: 1 }}>
        <Stack direction="row" alignItems="center" spacing={1.25}>
          <Box
            sx={{
              display: 'flex',
              p: 0.75,
              borderRadius: 1.5,
              color: `${color}.main`,
              bgcolor: (theme: Theme) => alpha(theme.palette[color].main, 0.12)
            }}
          >
            {icon}
          </Box>
          <Typography variant="body2" color="text.secondary" sx={{ flex: 1, minWidth: 0 }}>
            {label}
          </Typography>
          <Typography variant="h4" sx={{ fontWeight: 700, color: `${color}.main` }}>
            {value}
          </Typography>
        </Stack>
      </CardActionArea>
    </Card>
  );
}

interface PanelProps {
  area: string;
  title: string;
  actionLabel: string;
  onAction: () => void;
  children: ReactNode;
}

function Panel({ area, title, actionLabel, onAction, children }: PanelProps) {
  return (
    <Card variant="outlined" sx={{ gridArea: area, borderRadius: 2, minWidth: 0 }}>
      <CardHeader
        title={title}
        titleTypographyProps={{ variant: 'subtitle1', fontWeight: 600 }}
        action={
          <Button size="small" onClick={onAction}>
            {actionLabel}
          </Button>
        }
        sx={{ px: 2, py: 1 }}
      />
      <Divider />
      {children}
    </Card>
  );
}

function EmptyState({ text }: { text: string }) {
  return (
    <Typography variant="body2" color="text.secondary" align="center" sx={{ py: 4, px: 2 }}>
      {text}
    </Typography>
  );
}

export default function Dashboard() {
  useTitle('Dashboard');
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [pending, setPending] = useState(0);
  const [planned, setPlanned] = useState(0);
  const [lowStock, setLowStock] = useState<any[]>([]);
  const [recent, setRecent] = useState<any[]>([]);
  const [openIssues, setOpenIssues] = useState(0);
  const [openTodos, setOpenTodos] = useState(0);
  const [partialLoadError, setPartialLoadError] = useState(false);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const results = await Promise.allSettled([
          api.post('public-requests/search', { status: 'DIAJUKAN', page: 1, pageSize: 1 }),
          api.post('public-requests/search', { status: 'DIRENCANAKAN', page: 1, pageSize: 1 }),
          api.get('part-transactions/low-stock'),
          api.post('public-requests/search', { page: 1, pageSize: 5 }),
          api.post('maintenance/issues/search', { status: 'TERBUKA', page: 1, pageSize: 1 }),
          api.post('maintenance/todos/search', { status: 'OPEN', page: 1, pageSize: 1 })
        ]);
        if (!active) return;
        setPartialLoadError(results.some((result) => result.status === 'rejected'));
        const valueAt = (index: number) =>
          results[index].status === 'fulfilled'
            ? (results[index] as PromiseFulfilledResult<any>).value
            : undefined;
        setPending(valueAt(0)?.totalElements ?? 0);
        setPlanned(valueAt(1)?.totalElements ?? 0);
        setLowStock((valueAt(2) as any) ?? []);
        setRecent(valueAt(3)?.content ?? []);
        setOpenIssues(valueAt(4)?.totalElements ?? 0);
        setOpenTodos(valueAt(5)?.totalElements ?? 0);
      } catch (e) {
        if (active) {
          console.error(e);
          setPartialLoadError(true);
        }
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', p: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  // Urutan mengikuti alur kerja: pengajuan -> WO -> issue -> to-do -> stok
  const summaryCards: StatCardProps[] = [
    {
      label: 'Menunggu verifikasi',
      value: pending,
      icon: <AssignmentIcon fontSize="small" />,
      color: 'warning',
      onClick: () => navigate('/app/requests')
    },
    {
      label: 'Siap dikonversi ke WO',
      value: planned,
      icon: <BuildIcon fontSize="small" />,
      color: 'primary',
      onClick: () => navigate('/app/requests')
    },
    {
      label: 'Issue terbuka',
      value: openIssues,
      icon: <ReportProblemIcon fontSize="small" />,
      color: 'secondary',
      onClick: () => navigate('/app/issues')
    },
    {
      label: 'To-do belum selesai',
      value: openTodos,
      icon: <ChecklistIcon fontSize="small" />,
      color: 'info',
      onClick: () => navigate('/app/todos')
    },
    {
      label: 'Sparepart stok menipis',
      value: lowStock.length,
      icon: <InventoryIcon fontSize="small" />,
      color: 'error',
      onClick: () => navigate('/app/stock-transactions')
    }
  ];

  // Yang kekurangannya paling besar tampil lebih dulu
  const criticalStock = [...lowStock]
    .sort((a, b) => a.quantity - a.minQuantity - (b.quantity - b.minQuantity))
    .slice(0, 5);

  return (
    <Box sx={{ p: { xs: 1.5, md: 2 }, maxWidth: 1800, mx: 'auto' }}>
      {partialLoadError && (
        <Alert severity="warning" sx={{ mb: 1.5 }}>
          Sebagian ringkasan gagal dimuat. Angka 0 atau daftar kosong bisa jadi belum akurat.
        </Alert>
      )}

      <Box
        sx={{
          display: 'grid',
          gap: 1.5,
          gridTemplateColumns: {
            xs: 'minmax(0, 1fr)',
            md: 'repeat(2, minmax(0, 1fr))',
            lg: 'repeat(3, minmax(0, 1fr))'
          },
          gridTemplateAreas: {
            xs: '"stats" "bulan" "andal" "status" "selesai" "stok" "ajuan"',
            md: '"stats stats" "bulan bulan" "andal status" "selesai stok" "ajuan ajuan"',
            lg: '"stats stats stats" "bulan bulan andal" "status selesai stok" "ajuan ajuan ajuan"'
          }
        }}
      >
        <Box
          sx={{
            gridArea: 'stats',
            display: 'grid',
            gap: 1.5,
            gridTemplateColumns: {
              xs: 'minmax(0, 1fr)',
              sm: 'repeat(2, minmax(0, 1fr))',
              md: 'repeat(3, minmax(0, 1fr))',
              lg: 'repeat(5, minmax(0, 1fr))'
            }
          }}
        >
          {summaryCards.map((card) => (
            <StatCard key={card.label} {...card} />
          ))}
        </Box>

        {/* Mengisi area "bulan" dan "selesai" */}
        <AgendaReportCard />

        {/* Mengisi area "andal" dan "status" */}
        <DashboardAnalytics />

        <Panel
          area="stok"
          title="Stok Menipis"
          actionLabel={lowStock.length > 5 ? `Lihat semua (${lowStock.length})` : 'Kelola stok'}
          onAction={() => navigate('/app/stock-transactions')}
        >
          {criticalStock.length === 0 ? (
            <EmptyState text="Semua stok aman." />
          ) : (
            <List dense disablePadding>
              {criticalStock.map((p: any, i: number) => (
                <ListItem
                  key={p.id}
                  divider={i < criticalStock.length - 1}
                  sx={{ gap: 1, py: 0 }}
                >
                  <ListItemText
                    primary={p.name}
                    secondary={`Stok: ${p.quantity} ${p.unit || ''} (min: ${p.minQuantity})`}
                  />
                  <Chip
                    label={p.quantity <= 0 ? 'Habis' : 'Menipis'}
                    color={p.quantity <= 0 ? 'error' : 'warning'}
                    size="small"
                  />
                </ListItem>
              ))}
            </List>
          )}
        </Panel>

        <Panel
          area="ajuan"
          title="Pengajuan Terbaru"
          actionLabel="Lihat semua"
          onAction={() => navigate('/app/requests')}
        >
          {recent.length === 0 ? (
            <EmptyState text="Belum ada pengajuan." />
          ) : (
            <List
              dense
              disablePadding
              sx={{
                display: 'grid',
                columnGap: 2,
                gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' }
              }}
            >
              {recent.map((r: any) => (
                <ListItemButton
                  key={r.id}
                  divider
                  onClick={() => navigate(`/app/requests/${r.id}`)}
                  sx={{ gap: 2, py: 0 }}
                >
                  <ListItemText
                    primary={`${r.type} — ${r.requesterName}`}
                    secondary={getDayAndMonthAndYear(r.createdAt)}
                  />
                  <Chip
                    label={r.status}
                    color={statusColor[r.status] || 'default'}
                    size="small"
                    variant="outlined"
                  />
                </ListItemButton>
              ))}
            </List>
          )}
        </Panel>
      </Box>
    </Box>
  );
}