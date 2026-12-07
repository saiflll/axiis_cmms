import { useState } from 'react';
import {
  Box,
  Button,
  Card,
  Chip,
  Grid,
  IconButton,
  Stack,
  Tooltip,
  Typography,
  alpha,
  useTheme
} from '@mui/material';
import QrCode2TwoToneIcon from '@mui/icons-material/QrCode2TwoTone';
import TrackChangesTwoToneIcon from '@mui/icons-material/TrackChangesTwoTone';
import Inventory2TwoToneIcon from '@mui/icons-material/Inventory2TwoTone';
import PrintTwoToneIcon from '@mui/icons-material/PrintTwoTone';
import ContentCopyTwoToneIcon from '@mui/icons-material/ContentCopyTwoTone';
import OpenInNewTwoToneIcon from '@mui/icons-material/OpenInNewTwoTone';
import CheckTwoToneIcon from '@mui/icons-material/CheckTwoTone';
import BuildTwoToneIcon from '@mui/icons-material/BuildTwoTone';
import HandymanTwoToneIcon from '@mui/icons-material/HandymanTwoTone';
import AssignmentTwoToneIcon from '@mui/icons-material/AssignmentTwoTone';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import useTitle from 'src/hooks/useTitle';
import { copyText, printQrCard, qrUrl } from 'src/utils/qr';

type FormEntry = {
  type: string;
  code: string;
  title: string;
  badge: string;
  icon: any;
  color: string;
  urlPath: string;
};

const QR_PORTALS: FormEntry[] = [
  {
    type: 'UNIFIED',
    code: 'FRM-ENG-ALL',
    title: 'Portal Pengajuan Unified',
    badge: 'Disarankan',
    icon: QrCode2TwoToneIcon,
    color: '#2563eb',
    urlPath: '/request/wo'
  },
  {
    type: 'TRACK',
    code: 'TRACKING',
    title: 'Lacak & Upload TTD Basah',
    badge: 'Tracking',
    icon: TrackChangesTwoToneIcon,
    color: '#059669',
    urlPath: '/request/track'
  },
  {
    type: 'STOCK_OUT',
    code: 'GUDANG',
    title: 'Form Barang Keluar',
    badge: 'Warehouse',
    icon: Inventory2TwoToneIcon,
    color: '#d97706',
    urlPath: '/stock-out'
  },
  {
    type: 'CORRECTIVE',
    code: 'FRM/ENG/005',
    title: 'Corrective Maintenance',
    badge: 'Breakdown / Perbaikan',
    icon: BuildTwoToneIcon,
    color: '#dc2626',
    urlPath: '/request/corrective'
  },
  {
    type: 'SUPPORT',
    code: 'FRM/ENG/006',
    title: 'Support Technical',
    badge: 'Bantuan / Fabrikasi',
    icon: HandymanTwoToneIcon,
    color: '#7c3aed',
    urlPath: '/request/support'
  }
];

export default function AccessQR() {
  const theme = useTheme();
  const [copied, setCopied] = useState('');
  useTitle('Akses & Portal QR');

  const origin = window.location.origin;

  const copy = (fullUrl: string) =>
    copyText(fullUrl, (ok) => setCopied(ok ? fullUrl : ''));

  const printQR = (entry: FormEntry, fullUrl: string) =>
    printQrCard({ code: entry.code, title: entry.title, url: fullUrl });

  return (
    <Box sx={{ p: { xs: 2, sm: 3 } }}>
      <FolderTabsContainer sx={{ mb: 2.5, flexWrap: 'wrap', rowGap: 1 }}>
        <FolderTabs value="PORTALS">
          <FolderTab
            icon={<QrCode2TwoToneIcon sx={{ fontSize: 18, mr: 0.75 }} />}
            iconPosition="start"
            label="Portal Akses & Cetak QR"
            value="PORTALS"
          />
        </FolderTabs>

        <Box sx={{ pb: 0.75 }}>
          <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 600 }}>
            Pindai atau cetak stiker QR untuk pengajuan cepat di lini produksi / mesin
          </Typography>
        </Box>
      </FolderTabsContainer>

      {/* Grid Kartu QR Ramping */}
      <Grid container spacing={2.5}>
        {QR_PORTALS.map((entry) => {
          const fullUrl = `${origin}${entry.urlPath}`;
          const isCopied = copied === fullUrl;
          const Icon = entry.icon;

          return (
            <Grid item xs={12} sm={6} md={4} key={entry.type}>
              <Card
                sx={{
                  p: 2.5,
                  height: '100%',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  textAlign: 'center',
                  borderRadius: 2,
                  boxShadow: '0 2px 10px rgba(0,0,0,0.03)',
                  border: `1px solid ${alpha(theme.palette.divider, 0.6)}`,
                  transition: 'all 0.2s ease',
                  '&:hover': {
                    transform: 'translateY(-2px)',
                    boxShadow: '0 4px 14px rgba(0,0,0,0.08)'
                  }
                }}
              >
                {/* Header card */}
                <Box
                  sx={{
                    width: '100%',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    mb: 1.5
                  }}
                >
                  <Box
                    sx={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 1,
                      color: entry.color
                    }}
                  >
                    <Icon fontSize="small" />
                    <Typography
                      variant="caption"
                      sx={{ fontWeight: 800, letterSpacing: '0.04em' }}
                    >
                      {entry.code}
                    </Typography>
                  </Box>
                  <Chip
                    size="small"
                    label={entry.badge}
                    sx={{
                      fontWeight: 700,
                      fontSize: '0.7rem',
                      bgcolor: alpha(entry.color, 0.1),
                      color: entry.color
                    }}
                  />
                </Box>

                <Typography
                  variant="subtitle1"
                  sx={{ fontWeight: 700, mb: 1.5, minHeight: 28 }}
                >
                  {entry.title}
                </Typography>

                {/* QR Image Box */}
                <Box
                  sx={{
                    p: 1.5,
                    bgcolor: '#fff',
                    borderRadius: 2,
                    border: '1px solid #e2e8f0',
                    display: 'inline-flex',
                    justifyContent: 'center',
                    alignItems: 'center',
                    mb: 1.5
                  }}
                >
                  <img
                    src={qrUrl(fullUrl)}
                    alt={`QR ${entry.title}`}
                    style={{
                      width: 150,
                      height: 150,
                      display: 'block'
                    }}
                  />
                </Box>

                <Typography
                  variant="caption"
                  color="text.secondary"
                  sx={{
                    fontFamily: 'monospace',
                    fontSize: '0.72rem',
                    wordBreak: 'break-all',
                    px: 1,
                    mb: 2,
                    lineHeight: 1.2
                  }}
                >
                  {entry.urlPath}
                </Typography>

                {/* Actions row */}
                <Stack
                  direction="row"
                  spacing={1}
                  sx={{ mt: 'auto', width: '100%', justifyContent: 'center' }}
                >
                  <Button
                    size="small"
                    variant="contained"
                    startIcon={<PrintTwoToneIcon fontSize="small" />}
                    onClick={() => printQR(entry, fullUrl)}
                    sx={{ fontWeight: 600, fontSize: '0.75rem' }}
                  >
                    Cetak
                  </Button>
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={
                      isCopied ? (
                        <CheckTwoToneIcon fontSize="small" color="success" />
                      ) : (
                        <ContentCopyTwoToneIcon fontSize="small" />
                      )
                    }
                    onClick={() => copy(fullUrl)}
                    sx={{ fontWeight: 600, fontSize: '0.75rem' }}
                  >
                    {isCopied ? 'Tersalin' : 'Salin'}
                  </Button>
                  <Tooltip arrow title="Buka di tab baru">
                    <IconButton
                      size="small"
                      color="primary"
                      onClick={() => window.open(fullUrl, '_blank')}
                      sx={{ border: `1px solid ${alpha(theme.palette.divider, 0.8)}` }}
                    >
                      <OpenInNewTwoToneIcon fontSize="small" />
                    </IconButton>
                  </Tooltip>
                </Stack>
              </Card>
            </Grid>
          );
        })}
      </Grid>
    </Box>
  );
}
