import { Box, Card, Stack, Typography } from '@mui/material';
import { PILLARS } from 'src/utils/pillars';

interface Props {
  label?: string;
  value?: { value: string } | string | null;
  onChange: (value: string) => void;
  error?: boolean;
  errorMessage?: any;
  required?: boolean;
}

/**
 * Pemilih Pilar Pekerjaan (6 Pilar CMMS).
 *
 * Tampil sebagai kartu berwarna — huruf singkatan dalam lingkaran warna
 * signature, nama pilar, dan cakupan pekerjaan. Lebih jelas & lengkap
 * dibanding dropdown biasa, dan konsisten dengan form pengajuan publik.
 */
export default function PillarPicker({
  label = 'Pilar Pekerjaan',
  value,
  onChange,
  error,
  errorMessage,
  required
}: Props) {
  const current = typeof value === 'string' ? value : value?.value;

  return (
    <Box>
      <Typography
        variant="subtitle2"
        sx={{ fontWeight: 700, mb: 0.5, color: error ? 'error.main' : 'text.primary' }}
      >
        {label}
        {required ? ' *' : ''}
      </Typography>
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
        Menentukan jenis pekerjaan & warna signature pada kalender.
      </Typography>
      <Stack direction="row" spacing={1} flexWrap="wrap">
        {PILLARS.map((p) => {
          const active = current === p.code;
          return (
            <Card
              key={p.code}
              onClick={() => onChange(p.code)}
              sx={{
                cursor: 'pointer',
                width: { xs: '100%', sm: 'calc(33.333% - 8px)' },
                minWidth: 150,
                p: 1.2,
                borderRadius: 1.5,
                border: '2px solid',
                borderColor: active ? p.color : 'divider',
                bgcolor: active ? `${p.color}14` : 'background.paper',
                transition: 'all 0.15s ease',
                '&:hover': { borderColor: p.color, bgcolor: `${p.color}0f` }
              }}
            >
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                <Box
                  sx={{
                    alignItems: 'center',
                    border: `2px solid ${p.color}`,
                    borderRadius: '50%',
                    color: p.color,
                    display: 'flex',
                    flexShrink: 0,
                    fontFamily: 'monospace, sans-serif',
                    fontSize: 12,
                    fontWeight: 800,
                    height: 24,
                    justifyContent: 'center',
                    width: 24
                  }}
                >
                  {p.short}
                </Box>
                <Box sx={{ minWidth: 0 }}>
                  <Typography
                    variant="body2"
                    sx={{ fontWeight: 700, lineHeight: 1.2 }}
                    noWrap
                  >
                    {p.name}
                  </Typography>
                  <Typography variant="caption" color="text.secondary" noWrap>
                    {p.owner}
                  </Typography>
                </Box>
              </Box>
            </Card>
          );
        })}
      </Stack>
      {error && (
        <Typography variant="caption" color="error" sx={{ display: 'block', mt: 0.5 }}>
          {errorMessage}
        </Typography>
      )}
    </Box>
  );
}
