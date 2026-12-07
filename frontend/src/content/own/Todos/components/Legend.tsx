import { Box, Typography } from '@mui/material';

export default function Legend({
  color,
  label,
  dot
}: {
  color: string;
  label: string;
  dot?: boolean;
}) {
  return (
    <Box sx={{ alignItems: 'center', display: 'flex', gap: 0.6 }}>
      <Box
        sx={{
          bgcolor: color,
          borderRadius: dot ? '50%' : '2px',
          flexShrink: 0,
          height: dot ? 8 : 10,
          width: dot ? 8 : 16
        }}
      />
      <Typography
        variant="caption"
        color="text.secondary"
        sx={{ fontWeight: 600, whiteSpace: 'nowrap' }}
      >
        {label}
      </Typography>
    </Box>
  );
}
