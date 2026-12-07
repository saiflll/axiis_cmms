import { useEffect, useState, useContext } from 'react';
import { TitleContext } from 'src/contexts/TitleContext';
import {
  Box, Card, CardContent, Chip, Typography, Table, TableHead, TableRow,
  TableCell, TableBody, CircularProgress, Collapse, Alert, IconButton
} from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import api from 'src/utils/api';

// Diagram rantai sparepart per mesin (SVG).
// Mesin = node utama di tengah/kiri, sparepart = node-node terhubung via garis.
function PartsDiagram({ machine, parts }: { machine: any; parts: any[] }) {
  const W = 900, H = Math.max(220, 90 + parts.length * 90);
  const mx = 150, my = H / 2;
  return (
    <Box sx={{ overflowX: 'auto', py: 2 }}>
      <svg width={W} height={H} style={{ minWidth: 600, background: '#fafbfc', borderRadius: 12, border: '1px solid #e5e7eb' }}>
        <defs>
          <marker id="arr" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto">
            <path d="M0,0 L8,4 L0,8" fill="none" stroke="#94a3b8" strokeWidth="1.5" />
          </marker>
        </defs>
        {/* node mesin */}
        <g>
          <rect x={mx - 110} y={my - 40} width={220} height={80} rx={12} fill="#1e40af" />
          <text x={mx} y={my - 8} textAnchor="middle" fill="#fff" fontWeight="700" fontSize={15}>
            {(machine.mesin || 'Mesin').substring(0, 22)}
          </text>
          <text x={mx} y={my + 14} textAnchor="middle" fill="#bfdbfe" fontSize={12}>
            {machine.kodeBM || '-'}
          </text>
          <text x={mx} y={my + 30} textAnchor="middle" fill="#bfdbfe" fontSize={11}>
            {machine.status || ''}
          </text>
        </g>
        {parts.map((p: any, i: number) => {
          const px = 560, py = 60 + i * 90;
          return (
            <g key={p.id || i}>
              <line x1={mx + 110} y1={my} x2={px - 90} y2={py}
                stroke="#94a3b8" strokeWidth={1.5} markerEnd="url(#arr)" />
              {/* node sparepart */}
              <rect x={px - 90} y={py - 34} width={300} height={68} rx={10}
                fill="#fff" stroke="#cbd5e1" strokeWidth={1.5} />
              {p.photo_url ? (
                <image href={p.photo_url} x={px - 82} y={py - 26} width={52} height={52}
                  clipPath="inset(0 round 6px)" preserveAspectRatio="xMidYMid slice" />
              ) : (
                <rect x={px - 82} y={py - 26} width={52} height={52} rx={6} fill="#e2e8f0" />
              )}
              <text x={px - 20} y={py - 8} fontWeight="600" fontSize={13} fill="#0f172a">
                {(p.name || `Part #${p.id}`).substring(0, 28)}
              </text>
              <text x={px - 20} y={py + 10} fontSize={11} fill="#64748b">
                {`Stok: ${p.quantity ?? '-'} ${p.unit || ''} • ${p.category || 'tanpa kategori'}`.substring(0, 40)}
              </text>
              <text x={px - 20} y={py + 26} fontSize={11} fill="#64748b">
                {(p.description || p.notes || 'tanpa spek').substring(0, 42)}
              </text>
            </g>
          );
        })}
        {parts.length === 0 && (
          <text x={W / 2} y={H / 2} textAnchor="middle" fill="#94a3b8" fontSize={14}>
            Belum ada sparepart yang terhubung ke mesin ini.
          </text>
        )}
      </svg>
    </Box>
  );
}

interface MachineryStatusProps {
  /** Mode embedded: dipakai di dalam tab Machine pada Asset Hub. */
  embedded?: boolean;
}

export default function MachineryStatus({ embedded }: MachineryStatusProps = {}) {
  const { setTitle } = useContext(TitleContext);
  useEffect(() => {
    if (!embedded) setTitle('Status Mesin');
  }, [embedded]);
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [openId, setOpenId] = useState<number | null>(null);
  const [parts, setParts] = useState<any[]>([]);
  const [partsLoading, setPartsLoading] = useState(false);
  const [partsError, setPartsError] = useState('');

  useEffect(() => {
    (async () => {
      try {
        const d: any = await api.get('maintenance/machinery-status');
        setItems(d || []);
      } finally { setLoading(false); }
    })();
  }, []);

  const toggle = async (r: any) => {
    if (openId === r.id) { setOpenId(null); return; }
    setOpenId(r.id);
    setParts([]); setPartsError(''); setPartsLoading(true);
    try {
      // Endpoint kebutuhan backend: GET /assets/:id/parts (sparepart per mesin).
      // Fallback: coba via relasi part_asset yang sudah ada.
      let list: any[] = [];
      try {
        const d: any = await api.get(`assets/${r.id}/parts`);
        list = Array.isArray(d) ? d : d.content || [];
      } catch (e: any) {
        // Fallback: ambil semua part lalu filter yang terhubung ke asset ini
        // via GET /parts/:id/assets (bisa lambat bila part banyak).
        setPartsError('Endpoint /assets/:id/parts belum tersedia — hubungkan part ke mesin dulu via halaman Sparepart.');
      }
      setParts(list);
    } finally { setPartsLoading(false); }
  };

  return (
    <Box sx={{ p: { xs: 2, md: 3 } }}>
      <Typography variant="h4" sx={{ fontWeight: 700, mb: 2 }}>Machinary Status</Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
        Klik baris mesin untuk melihat diagram rangkaian sparepart yang terhubung.
      </Typography>
      <Card>
        <CardContent sx={{ p: 0 }}>
          {loading ? <Box sx={{ p: 4, textAlign: 'center' }}><CircularProgress /></Box> : (
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Mesin</TableCell>
                  <TableCell>Kode BM</TableCell>
                  <TableCell>Issue</TableCell>
                  <TableCell>Action Plan</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell />
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((r: any) => (
                  <>
                    <TableRow key={r.id} hover onClick={() => toggle(r)}
                      sx={{ cursor: 'pointer', bgcolor: openId === r.id ? 'action.selected' : 'inherit' }}>
                      <TableCell sx={{ fontWeight: 600 }}>{r.mesin}</TableCell>
                      <TableCell>{r.kodeBM || '-'}</TableCell>
                      <TableCell>{r.issue || '-'}</TableCell>
                      <TableCell>{r.actionPlan || '-'}</TableCell>
                      <TableCell>
                        <Chip label={r.status} color={r.status === 'OK' ? 'success' : 'error'} size="small" />
                      </TableCell>
                      <TableCell>
                        <AccountTreeIcon fontSize="small" color={openId === r.id ? 'primary' : 'disabled'} />
                      </TableCell>
                    </TableRow>
                    <TableRow key={`d-${r.id}`}>
                      <TableCell colSpan={6} sx={{ p: 0, border: 0 }}>
                        <Collapse in={openId === r.id} timeout="auto" unmountOnExit>
                          <Box sx={{ p: 2, bgcolor: 'grey.50' }}>
                            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
                              <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                                Rangkaian Sparepart — {r.mesin}
                              </Typography>
                              <IconButton size="small" onClick={() => setOpenId(null)}><CloseIcon fontSize="small" /></IconButton>
                            </Box>
                            {partsLoading ? (
                              <Box sx={{ p: 3, textAlign: 'center' }}><CircularProgress size={28} /></Box>
                            ) : partsError ? (
                              <Alert severity="info">{partsError}</Alert>
                            ) : (
                              <PartsDiagram machine={r} parts={parts} />
                            )}
                          </Box>
                        </Collapse>
                      </TableCell>
                    </TableRow>
                  </>
                ))}
                {items.length === 0 && <TableRow><TableCell colSpan={6} align="center">Belum ada data mesin.</TableCell></TableRow>}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </Box>
  );
}
