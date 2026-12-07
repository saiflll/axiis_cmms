import { Box, Typography, Chip } from '@mui/material';
import ConstructionTwoToneIcon from '@mui/icons-material/ConstructionTwoTone';

// Placeholder untuk fitur yang belum diimplementasikan.
// Tampilkan abu-abu dengan label "Coming Soon".
export default function ComingSoon({ title, desc }: { title?: string; desc?: string }) {
  return (
    <Box sx={{
      p: 6, textAlign: 'center', bgcolor: '#f5f5f5', borderRadius: 2,
      border: '1px dashed #ccc', color: '#999'
    }}>
      <ConstructionTwoToneIcon sx={{ fontSize: 48, color: '#bbb', mb: 1 }} />
      <Typography variant="h6" sx={{ color: '#888' }}>{title || 'Fitur ini'}</Typography>
      <Chip label="Coming Soon" size="small" sx={{ mt: 1, bgcolor: '#e0e0e0', color: '#888' }} />
      {desc && <Typography variant="body2" sx={{ mt: 2, color: '#aaa' }}>{desc}</Typography>}
    </Box>
  );
}
