import { useState, useRef, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import PersonOutlineTwoToneIcon from '@mui/icons-material/PersonOutlineTwoTone';
import QrCodeScannerTwoToneIcon from '@mui/icons-material/QrCodeScannerTwoTone';
import FiberManualRecordIcon from '@mui/icons-material/FiberManualRecord';
import EditTwoToneIcon from '@mui/icons-material/EditTwoTone';
import CheckCircleTwoToneIcon from '@mui/icons-material/CheckCircleTwoTone';
import CheckCircleOutlineTwoToneIcon from '@mui/icons-material/CheckCircleOutlineTwoTone';
import ErrorOutlineTwoToneIcon from '@mui/icons-material/ErrorOutlineTwoTone';
import PrintTwoToneIcon from '@mui/icons-material/PrintTwoTone';
import ArrowForwardTwoToneIcon from '@mui/icons-material/ArrowForwardTwoTone';
import KeyboardArrowDownTwoToneIcon from '@mui/icons-material/KeyboardArrowDownTwoTone';
import CloseTwoToneIcon from '@mui/icons-material/CloseTwoTone';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import DownloadTwoToneIcon from '@mui/icons-material/DownloadTwoTone';
import DescriptionTwoToneIcon from '@mui/icons-material/DescriptionTwoTone';

import api from 'src/utils/api';
import DailyReportForm from './DailyReportForm';
import DocumentSheet, {
  DOC_INFO,
  toDocModel,
  variantForType
} from './DocumentSheet';
import { pillarColor } from 'src/utils/pillars';

const DOC_TYPES = [
  {
    code: 'CORRECTIVE',
    no: 'FRM/ENG/005',
    title: 'Request Corrective Maintenance',
    tagline: 'Perbaikan Mesin & Improvisasi',
    desc: 'Untuk kerusakan mesin, breakdown line, gangguan operasional, perbaikan darurat, serta usulan improvisasi proses produksi.',
    includes: ['Corrective Maintenance', 'Improvisasi Proses', 'Line Breakdown']
  },
  {
    code: 'SUPPORT',
    no: 'FRM/ENG/006',
    title: 'Request Support Technical',
    tagline: 'Bantuan Teknis & Fabrikasi',
    desc: 'Untuk permintaan bantuan teknisi, modifikasi mekanik/elektrik ringan, pembuatan alat bantu, serta fabrikasi komponen.',
    includes: ['Technical Support', 'Fabrikasi Komponen', 'Bantuan Modifikasi']
  }
];

const css = `
.pf-page{background:#f1f3f7;min-height:100vh;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;color:#1e293b;}
.pf-topbar{display:flex;align-items:center;justify-content:space-between;padding:10px 20px;background:#ffffff;border-bottom:1px solid #e2e8f0;position:sticky;top:0;z-index:30;}
.pf-topbar-left{display:flex;align-items:center;gap:12px;}
.pf-topbar img{height:34px;}
.pf-topbar .title{font-weight:700;font-size:15px;color:#0f172a;}
.pf-topbar .sub{font-size:12px;color:#64748b;}
.pf-topbar-right{display:flex;align-items:center;gap:8px;}

.pf-icon-btn{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:8px;border:1px solid #cbd5e1;background:#fff;color:#334155;cursor:pointer;transition:all .15s;}
.pf-icon-btn:hover{background:#f8fafc;border-color:#94a3b8;color:#0f172a;}
.pf-change-btn{font-size:12px;font-weight:600;padding:8px 12px;border-radius:8px;border:1px solid #cbd5e1;background:#fff;color:#334155;cursor:pointer;}
.pf-change-btn:hover{background:#f8fafc;}

.pf-wrap{display:grid;grid-template-columns:390px 1fr;gap:20px;padding:20px;max-width:1300px;margin:0 auto;box-sizing:border-box;}
@media (max-width:960px){.pf-wrap{grid-template-columns:1fr;}}

.pf-panel{background:#fff;border:1px solid #e2e8f0;border-radius:12px;padding:18px;box-shadow:0 1px 3px rgba(0,0,0,0.04);}
.pf-panel-header{display:flex;align-items:center;justify-content:space-between;margin-bottom:14px;padding-bottom:8px;border-bottom:1px solid #f1f5f9;}
.pf-panel-header h2{margin:0;font-size:14px;color:#475569;text-transform:uppercase;letter-spacing:.05em;font-weight:700;}
.pf-doc-badge{display:inline-flex;align-items:center;gap:6px;font-size:11px;font-weight:700;color:#0f172a;background:#f1f5f9;padding:3px 8px;border-radius:6px;}
.pf-doc-dot{width:8px;height:8px;border-radius:50%;}

/* Collapsible Section */
.pf-section{border:1px solid #e2e8f0;border-radius:10px;margin-bottom:14px;background:#ffffff;overflow:hidden;transition:border-color .15s;}
.pf-section.open{border-color:#cbd5e1;}
.pf-section-head{display:flex;align-items:center;justify-content:space-between;padding:10px 12px;background:#f8fafc;cursor:pointer;user-select:none;}
.pf-section-head:hover{background:#f1f5f9;}
.pf-section-title{display:flex;align-items:center;gap:8px;font-size:13px;font-weight:700;color:#1e293b;}
.pf-section-badge{font-size:11px;padding:2px 6px;border-radius:4px;background:#e2e8f0;color:#475569;font-weight:500;}
.pf-section-body{padding:12px;border-top:1px solid #e2e8f0;background:#fff;}

/* Form Grids & Inputs */
.pf-row-2{display:grid;grid-template-columns:1fr 1fr;gap:10px;}
.pf-field{margin-bottom:10px;}
.pf-field label{display:block;font-size:12px;font-weight:600;color:#475569;margin-bottom:4px;}
.pf-field input[type=text],.pf-field textarea,.pf-field select{width:100%;padding:7px 9px;border:1px solid #cbd5e1;border-radius:6px;background:#f8fafc;font-size:13px;font-family:inherit;box-sizing:border-box;color:#0f172a;}
.pf-field input:focus,.pf-field textarea:focus,.pf-field select:focus{outline:none;border-color:#2563eb;background:#fff;box-shadow:0 0 0 2px rgba(37,99,235,0.15);}
.pf-field textarea{resize:vertical;min-height:68px;}

/* Segmented Switch */
.pf-seg{display:flex;background:#e2e8f0;border-radius:6px;padding:2px;gap:2px;margin-bottom:8px;}
.pf-seg-btn{flex:1;border:none;background:transparent;padding:5px 8px;font-size:11px;font-weight:600;color:#64748b;border-radius:5px;cursor:pointer;transition:all .15s;}
.pf-seg-btn.active{background:#fff;color:#0f172a;box-shadow:0 1px 2px rgba(0,0,0,0.06);}

/* Urgency Pills */
.pf-urgency-row{display:grid;grid-template-columns:repeat(3,1fr);gap:6px;margin-top:4px;}
.pf-urgency-pill{border:1px solid #cbd5e1;background:#fff;border-radius:6px;padding:6px 4px;font-size:11px;font-weight:600;text-align:center;cursor:pointer;color:#475569;display:flex;align-items:center;justify-content:center;gap:4px;}
.pf-urgency-pill.active-NORMAL{border-color:#3b82f6;background:#eff6ff;color:#1d4ed8;}
.pf-urgency-pill.active-MENDESAK{border-color:#f59e0b;background:#fef3c7;color:#b45309;}
.pf-urgency-pill.active-KRITIS{border-color:#ef4444;background:#fee2e2;color:#b91c1c;}

/* Signature Trigger */
.pf-sign-box{display:flex;align-items:center;justify-content:space-between;padding:8px 12px;border:1px dashed #cbd5e1;border-radius:8px;background:#f8fafc;cursor:pointer;margin-top:6px;}
.pf-sign-box:hover{background:#f1f5f9;border-color:#94a3b8;}
.pf-sign-preview{max-height:36px;max-width:120px;}

.pf-actions{display:flex;gap:8px;margin-top:16px;}
.pf-btn-submit{flex:1;cursor:pointer;border:none;border-radius:8px;padding:11px 16px;font-size:14px;font-weight:700;background:#16a34a;color:#fff;transition:background .15s;}
.pf-btn-submit:hover{background:#15803d;}
.pf-btn-submit:disabled{opacity:0.6;cursor:not-allowed;}

/* Fullscreen Chooser Overlay */
.pf-overlay{position:fixed;inset:0;background:rgba(15,23,42,0.85);backdrop-filter:blur(20px);-webkit-backdrop-filter:blur(20px);display:none;align-items:center;justify-content:center;z-index:9999;padding:24px;box-sizing:border-box;}
.pf-overlay.open{display:flex;}
.pf-chooser-wrap{max-width:1120px;width:100%;text-align:center;animation:pfFadeIn .2s ease-out;}
@keyframes pfFadeIn{from{opacity:0;transform:scale(0.97);}to{opacity:1;transform:scale(1);}}
.pf-chooser-head{color:#fff;margin-bottom:28px;}
.pf-chooser-head h1{font-size:28px;font-weight:800;margin:0 0 8px;letter-spacing:-.02em;}
.pf-chooser-head p{font-size:15px;color:#94a3b8;margin:0;max-width:600px;margin:0 auto;}
.pf-cards-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:18px;}
@media (max-width:860px){.pf-cards-grid{grid-template-columns:1fr;}}
.pf-card{background:#ffffff;border-radius:16px;padding:24px;text-align:left;cursor:pointer;border:2px solid transparent;transition:all .2s ease;box-shadow:0 20px 40px rgba(0,0,0,0.3);display:flex;flex-direction:column;justify-content:space-between;position:relative;}
.pf-card:hover{transform:translateY(-6px);border-color:#38bdf8;box-shadow:0 24px 50px rgba(0,0,0,0.4);}
.pf-card-top{border-top:6px solid #2563eb;margin:-24px -24px 20px;border-top-left-radius:16px;border-top-right-radius:16px;}
.pf-card-no{display:inline-block;font-size:12px;font-weight:800;letter-spacing:.05em;color:#64748b;background:#f1f5f9;padding:4px 8px;border-radius:6px;margin-bottom:12px;}
.pf-card-title{font-size:18px;font-weight:800;color:#0f172a;line-height:1.25;margin:0 0 6px;}
.pf-card-tagline{font-size:12px;font-weight:700;color:#2563eb;margin-bottom:12px;}
.pf-card-desc{font-size:13px;color:#64748b;line-height:1.45;margin-bottom:16px;flex:1;}
.pf-card-tags{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:20px;}
.pf-card-tag{font-size:11px;background:#f8fafc;border:1px solid #e2e8f0;padding:3px 7px;border-radius:4px;color:#475569;}
.pf-card-cta{display:flex;align-items:center;justify-content:space-between;font-size:13px;font-weight:700;color:#2563eb;padding-top:12px;border-top:1px solid #f1f5f9;}

/* Signature Modal */
.pf-modal{position:fixed;inset:0;background:rgba(0,0,0,0.6);backdrop-filter:blur(4px);display:none;align-items:center;justify-content:center;z-index:10000;}
.pf-modal.open{display:flex;}
.pf-modal-box{background:#fff;border-radius:14px;padding:20px;width:360px;box-shadow:0 20px 40px rgba(0,0,0,0.25);}
.pf-modal-box h3{margin:0 0 10px;font-size:16px;}
.pf-modal-box canvas{border:1px solid #cbd5e1;border-radius:8px;background:#fff;touch-action:none;display:block;}

/* Floating Download / Print Action Button */
.pf-floating-btn{position:fixed;bottom:24px;right:24px;z-index:90;display:flex;align-items:center;gap:8px;padding:12px 20px;border-radius:50px;background:#16a34a;color:#fff;border:none;font-weight:700;font-size:14px;box-shadow:0 10px 25px rgba(22,163,74,0.4);cursor:pointer;transition:all .2s ease;}
.pf-floating-btn:hover{background:#15803d;transform:translateY(-2px);box-shadow:0 14px 28px rgba(22,163,74,0.5);}

/* Success Page */
.pf-success{background:#fff;border-radius:16px;padding:40px;text-align:center;max-width:540px;margin:60px auto;box-shadow:0 10px 30px rgba(0,0,0,0.08);}
.pf-success .code{font-size:16px;font-family:monospace;background:#f8fafc;border:1px dashed #2563eb;border-radius:8px;padding:12px;margin:18px 0;word-break:break-all;color:#1e40af;font-weight:700;}

/* PRINT PERFECTION: Menjaga Format Presisi 796px, Skala Pas 1 Halaman A4, Tanpa Header Browser */
@media print{
  @page{
    size:A4 portrait;
    margin:0;
  }
  html,body{
    width:100% !important;
    height:auto !important;
    margin:0 !important;
    padding:0 !important;
    background:#fff !important;
    overflow:visible !important;
    -webkit-print-color-adjust:exact !important;
    print-color-adjust:exact !important;
  }
  .pf-topbar,.pf-panel:first-child,.pf-actions,.pf-modal,.pf-overlay,.ds-noprint{
    display:none !important;
  }
  .pf-page{
    background:#fff !important;
    min-height:auto !important;
    padding:0 !important;
    margin:0 !important;
  }
  .pf-wrap{
    display:block !important;
    padding:0 !important;
    margin:0 !important;
    max-width:none !important;
  }
  .pf-panel{
    display:block !important;
    border:none !important;
    padding:0 !important;
    margin:0 !important;
    box-shadow:none !important;
  }
  .ds-sheet{
    display:block !important;
    width:796px !important;
    max-width:796px !important;
    margin:6mm auto !important;
    box-shadow:none !important;
    zoom:0.92 !important;
  }
}
`;

export default function RequestForm() {
  const { type } = useParams();
  const urlKey = (type || '').toLowerCase();
  const isDailyReport = urlKey === 'daily-report';

  // Halaman unified: saat buka pertama kali selalu tampil popup pilih 3 dokumen (full screen & kuat blur).
  const [docType, setDocType] = useState<string>('CORRECTIVE');
  const [chooserOpen, setChooserOpen] = useState<boolean>(true);

  // Dropdown collapsible data pemohon (default buka agar jelas, tapi bisa di-collapse untuk ringkas)
  const [requesterOpen, setRequesterOpen] = useState<boolean>(true);

  // Toggle mesin: 'SELECT' atau 'MANUAL'
  const [assetMode, setAssetMode] = useState<'SELECT' | 'MANUAL'>('SELECT');

  const upperType = docType;
  const docVariant = variantForType(upperType);
  const docInfo = DOC_INFO[docVariant];
  const selected = DOC_TYPES.find((t) => t.code === upperType) ?? DOC_TYPES[0];

  const [form, setForm] = useState({
    requesterName: '',
    requesterContact: '',
    requesterPosition: '',
    requesterDept: '',
    description: '',
    suggestedAction: '',
    urgency: 'NORMAL',
    assetId: '',
    assetName: '',
    location: '',
    line: '',
    product: '',
    machineNo: '',
    requesterBossName: '',
    requesterBossPosition: ''
  });

  const [assets, setAssets] = useState<any[]>([]);
  const [scanning, setScanning] = useState(false);
  const videoRef = useRef<HTMLVideoElement>(null);
  const [signImg, setSignImg] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [previewOpen, setPreviewOpen] = useState(false);
  const [sending, setSending] = useState(false);
  const [done, setDone] = useState('');
  const [error, setError] = useState('');
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const drawing = useRef(false);

  const set = (k: string) => (e: any) =>
    setForm({ ...form, [k]: e.target.value });

  const saveSign = () => {
    const canvas = canvasRef.current;
    if (canvas) setSignImg(canvas.toDataURL('image/png'));
    setModalOpen(false);
  };

  useEffect(() => {
    if (!modalOpen) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d')!;
    ctx.lineWidth = 2;
    ctx.lineCap = 'round';
    ctx.strokeStyle = '#0f172a';
    const pos = (e: any) => {
      const r = canvas.getBoundingClientRect();
      const t = e.touches ? e.touches[0] : e;
      return { x: t.clientX - r.left, y: t.clientY - r.top };
    };
    const start = (e: any) => {
      drawing.current = true;
      const p = pos(e);
      ctx.beginPath();
      ctx.moveTo(p.x, p.y);
      e.preventDefault();
    };
    const move = (e: any) => {
      if (!drawing.current) return;
      const p = pos(e);
      ctx.lineTo(p.x, p.y);
      ctx.stroke();
      e.preventDefault();
    };
    const end = () => {
      drawing.current = false;
    };
    const evs: [string, any][] = [
      ['mousedown', start],
      ['touchstart', start],
      ['mousemove', move],
      ['touchmove', move],
      ['mouseup', end],
      ['mouseleave', end],
      ['touchend', end]
    ];
    evs.forEach(([ev, fn]) => canvas.addEventListener(ev, fn));
    return () => evs.forEach(([ev, fn]) => canvas.removeEventListener(ev, fn));
  }, [modalOpen]);

  // Muat daftar mesin publik untuk select & scan
  useEffect(() => {
    if (isDailyReport) return;
    api
      .get('assets/public/list')
      .then((d: any) => {
        const list = Array.isArray(d) ? d : d.content || [];
        setAssets(list);
      })
      .catch(() => {});
  }, [isDailyReport]);

  if (isDailyReport) return <DailyReportForm />;

  const pickAsset = (id: string) => {
    const a = assets.find((x: any) => String(x.id) === id);
    setForm({
      ...form,
      assetId: id,
      assetName: a ? a.name || a.code || '' : form.assetName
    });
  };

  const startScan = async () => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: 'environment' }
      });
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        videoRef.current.play();
      }
      setScanning(true);
      const tick = async () => {
        const v = videoRef.current;
        if (!v || !v.srcObject) return;
        try {
          const det: any = (window as any).BarcodeDetector;
          if (det) {
            const bd = new det({ formats: ['qr_code'] });
            const codes = await bd.detect(videoRef.current);
            if (codes && codes.length) {
              const raw = codes[0].rawValue || '';
              const m = raw.match(/AXIIS:ASSET:(\\d+)/);
              let found = m ? assets.find((x: any) => String(x.id) === m[1]) : null;
              if (!found)
                found = assets.find(
                  (x: any) =>
                    (x.name && raw.includes(x.name)) ||
                    (x.code && raw.includes(x.code))
                );
              if (found) {
                pickAsset(String(found.id));
                stopScan();
                return;
              }
              setForm({ ...form, assetName: raw });
              stopScan();
              return;
            }
          }
        } catch {}
        requestAnimationFrame(tick);
      };
      tick();
    } catch {
      setError('Kamera tidak bisa diakses.');
    }
  };

  const stopScan = () => {
    const v = videoRef.current;
    if (v && v.srcObject) {
      (v.srcObject as MediaStream).getTracks().forEach((t) => t.stop());
      v.srcObject = null;
    }
    setScanning(false);
  };

  const chooseType = (code: string) => {
    setDocType(code);
    setChooserOpen(false);
    setError('');
  };

  const submit = async () => {
    if (!form.requesterName.trim() || !form.description.trim()) {
      setError('Nama pemohon dan uraian deskripsi wajib diisi.');
      return;
    }
    if (upperType === 'PREVENTIVE' && !form.suggestedAction.trim()) {
      setError('Saran Preventive Action wajib diisi.');
      return;
    }
    if (!signImg) {
      setError('Tanda tangan pemohon wajib diisi sebelum mengirim pengajuan.');
      return;
    }
    setSending(true);
    setError('');
    try {
      const payload: any = {
        type: upperType,
        requesterName: form.requesterName,
        requesterContact: form.requesterContact,
        requesterPosition: form.requesterPosition,
        requesterDept: form.requesterDept,
        description: form.description,
        urgency: form.urgency,
        requesterSign: signImg,
        requesterBossName: form.requesterBossName,
        requesterBossPosition: form.requesterBossPosition
      };
      if (form.assetId && assetMode === 'SELECT') payload.assetId = Number(form.assetId);
      if (form.assetName) payload.assetName = form.assetName;
      if (form.machineNo) payload.machineNo = form.machineNo;
      if (form.location) payload.location = form.location;
      if (upperType === 'CORRECTIVE') {
        payload.lineName = form.line;
        payload.product = form.product;
      }
      if (upperType === 'PREVENTIVE') {
        payload.suggestedAction = form.suggestedAction;
      }
      const data: any = await api.post('public/requests', payload);
      setDone(data.uuid);
    } catch (e: any) {
      setError(e.message || 'Gagal mengirim pengajuan.');
    } finally {
      setSending(false);
    }
  };

  const today = new Date().toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'long',
    year: 'numeric'
  });

  const previewDoc = toDocModel(
    {
      ...form,
      type: upperType,
      createdAt: new Date().toISOString(),
      lineName: form.line,
      requesterSign: signImg || undefined
    },
    { validDate: today }
  );

  if (done) {
    return (
      <>
        <style>{css}</style>
        <div className="pf-page" style={{ padding: 20 }}>
          <div className="pf-success">
            <CheckCircleOutlineTwoToneIcon sx={{ fontSize: 56, color: '#16a34a', mb: 1 }} />
            <h2 style={{ color: '#16a34a', margin: '0 0 10px', fontSize: 22 }}>
              Pengajuan Berhasil Terkirim
            </h2>
            <p style={{ color: '#64748b', fontSize: 14 }}>
              Pengajuan Anda telah tercatat di sistem AXIIS. Simpan kode tracking di bawah untuk melihat perkembangan:
            </p>
            <div className="code">{done}</div>
            <div style={{ display: 'flex', gap: 12, justifyContent: 'center', flexWrap: 'wrap', marginTop: 18 }}>
              <button
                type="button"
                onClick={() => setPreviewOpen(true)}
                title="Lihat Pratinjau Dokumen"
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 8,
                  padding: '11px 20px',
                  borderRadius: 10,
                  background: '#f8fafc',
                  color: '#1e293b',
                  border: '1px solid #cbd5e1',
                  fontWeight: 700,
                  fontSize: 14,
                  cursor: 'pointer'
                }}
              >
                <DescriptionTwoToneIcon fontSize="small" sx={{ color: '#2563eb' }} />
                <span>Lihat Dokumen</span>
              </button>
              <Link to={`/request/track/${done}`} style={{ textDecoration: 'none' }}>
                <button
                  type="button"
                  title="Tracking Status"
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 8,
                    padding: '11px 20px',
                    borderRadius: 10,
                    background: '#2563eb',
                    color: '#fff',
                    border: 'none',
                    fontWeight: 700,
                    fontSize: 14,
                    cursor: 'pointer',
                    boxShadow: '0 2px 4px rgba(37, 99, 235, 0.25)'
                  }}
                >
                  <SearchTwoToneIcon fontSize="small" />
                  <span>Tracking Status</span>
                </button>
              </Link>
            </div>
            <div style={{ marginTop: 22 }}>
              <button
                type="button"
                onClick={() => window.location.reload()}
                style={{
                  background: 'none',
                  border: 'none',
                  color: '#64748b',
                  fontSize: 13,
                  fontWeight: 600,
                  cursor: 'pointer',
                  textDecoration: 'underline'
                }}
              >
                Buat pengajuan baru lainnya
              </button>
            </div>
          </div>

          {/* Floating Action Button Download/Print di pojok kanan bawah */}
          <button
            type="button"
            className="pf-floating-btn ds-noprint"
            onClick={() => window.print()}
            title="Download / Cetak Dokumen"
          >
            <DownloadTwoToneIcon />
            <span>Download / Cetak Dokumen</span>
          </button>
          {previewOpen && (
            <div className="pf-preview-modal" onClick={() => setPreviewOpen(false)}>
              <div className="pf-preview-card" onClick={(e) => e.stopPropagation()}>
                <div className="pf-preview-head ds-noprint">
                  <div>
                    <strong style={{ fontSize: 16 }}>Pratinjau Dokumen Pengajuan</strong>
                    <div style={{ fontSize: 12, color: '#64748b' }}>
                      Silakan cetak atau simpan ke PDF untuk ditandatangani atasan
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 8 }}>
                    <button
                      type="button"
                      className="pf-btn pf-btn-print"
                      onClick={() => window.print()}
                    >
                      <PrintTwoToneIcon fontSize="small" />
                      <span>Cetak / Simpan PDF</span>
                    </button>
                    <button
                      type="button"
                      className="pf-btn"
                      onClick={() => setPreviewOpen(false)}
                    >
                      <CloseTwoToneIcon fontSize="small" />
                      <span>Tutup</span>
                    </button>
                  </div>
                </div>
                <div className="pf-preview-body">
                  <DocumentSheet doc={previewDoc} showPrint={false} />
                </div>
              </div>
            </div>
          )}
        </div>
      </>
    );
  }

  const showMachine = upperType !== 'SUPPORT';
  const descriptionLabel =
    upperType === 'PREVENTIVE'
      ? 'Deskripsi Kondisi & Kronologi *'
      : upperType === 'SUPPORT'
      ? 'Deskripsi Request *'
      : 'Deskripsi Trouble & Kronologi *';

  const requesterSummary = form.requesterName
    ? `${form.requesterName}${form.requesterDept ? ` (${form.requesterDept})` : ''}`
    : 'Belum diisi';

  return (
    <>
      <style>{css}</style>
      <div className="pf-page">
        {/* Topbar Header */}
        <div className="pf-topbar">
          <div className="pf-topbar-left">
            <img
              src="/static/images/logo/axiis-icon.svg"
              alt="AXIIS"
              onError={(e: any) => {
                e.target.style.display = 'none';
              }}
            />
            <div>
              <div className="title">AXIIS — {selected.title}</div>
              <div className="sub">{docInfo.no} • Valid: {docInfo.valid}</div>
            </div>
          </div>

          <div className="pf-topbar-right">
            <button
              className="pf-change-btn"
              type="button"
              onClick={() => setChooserOpen(true)}
            >
              Ganti Jenis Dokumen
            </button>
            <button
              className="pf-icon-btn"
              type="button"
              title="Cetak Dokumen (PDF)"
              onClick={() => window.print()}
            >
              <PrintTwoToneIcon fontSize="small" />
            </button>
          </div>
        </div>

        {/* Content Wrap */}
        <div className="pf-wrap">
          {/* Panel Kiri: Form Input Compact */}
          <div className="pf-panel">
            <div className="pf-panel-header">
              <h2>Formulir Pengajuan</h2>
              <div className="pf-doc-badge">
                <span
                  className="pf-doc-dot"
                  style={{ background: pillarColor(upperType) }}
                />
                {docInfo.no}
              </div>
            </div>

            {/* Collapsible Dropdown: Data Pemohon & Atasan */}
            <div className={`pf-section ${requesterOpen ? 'open' : ''}`}>
              <div
                className="pf-section-head"
                onClick={() => setRequesterOpen(!requesterOpen)}
              >
                <div className="pf-section-title">
                  <PersonOutlineTwoToneIcon fontSize="small" sx={{ color: '#2563eb' }} />
                  <span>Data Pemohon &amp; Atasan</span>
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  <span className="pf-section-badge">{requesterSummary}</span>
                  <KeyboardArrowDownTwoToneIcon
                    fontSize="small"
                    sx={{
                      transform: requesterOpen ? 'rotate(180deg)' : 'none',
                      transition: 'transform .2s'
                    }}
                  />
                </div>
              </div>

              {requesterOpen && (
                <div className="pf-section-body">
                  <div className="pf-row-2">
                    <div className="pf-field">
                      <label>Nama Pemohon *</label>
                      <input
                        type="text"
                        placeholder="Nama lengkap"
                        value={form.requesterName}
                        onChange={set('requesterName')}
                      />
                    </div>
                    <div className="pf-field">
                      <label>Kontak (WA/HP)</label>
                      <input
                        type="text"
                        placeholder="08xx..."
                        value={form.requesterContact}
                        onChange={set('requesterContact')}
                      />
                    </div>
                  </div>

                  <div className="pf-row-2">
                    <div className="pf-field">
                      <label>Posisi / Jabatan</label>
                      <input
                        type="text"
                        placeholder="Operator / Teknisi"
                        value={form.requesterPosition}
                        onChange={set('requesterPosition')}
                      />
                    </div>
                    <div className="pf-field">
                      <label>Departemen</label>
                      <input
                        type="text"
                        placeholder="Produksi / QA"
                        value={form.requesterDept}
                        onChange={set('requesterDept')}
                      />
                    </div>
                  </div>

                  <div className="pf-row-2">
                    <div className="pf-field">
                      <label>Atasan Pemohon (opsional)</label>
                      <input
                        type="text"
                        placeholder="Nama atasan"
                        value={form.requesterBossName}
                        onChange={set('requesterBossName')}
                      />
                    </div>
                    <div className="pf-field">
                      <label>Posisi Atasan (opsional)</label>
                      <input
                        type="text"
                        placeholder="Supervisor / Ka. Regu"
                        value={form.requesterBossPosition}
                        onChange={set('requesterBossPosition')}
                      />
                    </div>
                  </div>
                </div>
              )}
            </div>

            {/* Bagian Mesin & Lokasi (Compact Slide / Mode) */}
            {showMachine && (
              <div className="pf-field">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4 }}>
                  <label style={{ margin: 0 }}>Nama Mesin / Asset</label>
                  <div className="pf-seg" style={{ margin: 0 }}>
                    <button
                      type="button"
                      className={`pf-seg-btn ${assetMode === 'SELECT' ? 'active' : ''}`}
                      onClick={() => setAssetMode('SELECT')}
                    >
                      Pilih Daftar
                    </button>
                    <button
                      type="button"
                      className={`pf-seg-btn ${assetMode === 'MANUAL' ? 'active' : ''}`}
                      onClick={() => setAssetMode('MANUAL')}
                    >
                      Manual
                    </button>
                  </div>
                </div>

                {assetMode === 'SELECT' ? (
                  <div style={{ display: 'flex', gap: 6 }}>
                    <select
                      value={form.assetId}
                      onChange={(e) => pickAsset(e.target.value)}
                      style={{ flex: 1 }}
                    >
                      <option value="">— Pilih dari database mesin —</option>
                      {assets.map((a: any) => (
                        <option key={a.id} value={a.id}>
                          {a.name || a.code || `Mesin #${a.id}`}
                        </option>
                      ))}
                    </select>
                    <button
                      className="pf-icon-btn"
                      onClick={scanning ? stopScan : startScan}
                      type="button"
                      title="Scan QR Mesin"
                    >
                      <QrCodeScannerTwoToneIcon fontSize="small" />
                    </button>
                  </div>
                ) : (
                  <input
                    type="text"
                    placeholder="Ketik nama mesin..."
                    value={form.assetName}
                    onChange={set('assetName')}
                  />
                )}

                {scanning && (
                  <video
                    ref={videoRef}
                    style={{ width: '100%', marginTop: 6, borderRadius: 8 }}
                    playsInline
                    muted
                  />
                )}

                <div className="pf-row-2" style={{ marginTop: 8 }}>
                  <div className="pf-field" style={{ margin: 0 }}>
                    <label>Nomor Mesin (opsional)</label>
                    <input
                      type="text"
                      placeholder="cth: CNV-01"
                      value={form.machineNo}
                      onChange={set('machineNo')}
                    />
                  </div>
                  <div className="pf-field" style={{ margin: 0 }}>
                    <label>Lokasi / Area</label>
                    <input
                      type="text"
                      placeholder="cth: CP3 / Hall A"
                      value={form.location}
                      onChange={set('location')}
                    />
                  </div>
                </div>
              </div>
            )}

            {/* Field Khusus Corrective (Line & Product) */}
            {upperType === 'CORRECTIVE' && (
              <div className="pf-row-2">
                <div className="pf-field">
                  <label>Line</label>
                  <input
                    type="text"
                    placeholder="cth: Line 1 / CP3"
                    value={form.line}
                    onChange={set('line')}
                  />
                </div>
                <div className="pf-field">
                  <label>Product</label>
                  <input
                    type="text"
                    placeholder="cth: Shumai"
                    value={form.product}
                    onChange={set('product')}
                  />
                </div>
              </div>
            )}

            {/* Uraian Deskripsi */}
            <div className="pf-field">
              <label>{descriptionLabel}</label>
              <textarea
                placeholder="Jelaskan kondisi, kronologi kejadian atau rincian bantuan..."
                value={form.description}
                onChange={set('description')}
                style={{ minHeight: 74 }}
              />
            </div>

            {/* Field Khusus Preventive */}
            {upperType === 'PREVENTIVE' && (
              <div className="pf-field">
                <label>Saran Preventive Action *</label>
                <textarea
                  placeholder="cth: inspeksi bearing, ganti pelumas tiap 3 bulan..."
                  value={form.suggestedAction}
                  onChange={set('suggestedAction')}
                  style={{ minHeight: 56 }}
                />
              </div>
            )}

            {/* Urgensi */}
            <div className="pf-field">
              <label>Tingkat Urgensi</label>
              <div className="pf-urgency-row">
                <div
                  className={`pf-urgency-pill ${form.urgency === 'NORMAL' ? 'active-NORMAL' : ''}`}
                  onClick={() => setForm({ ...form, urgency: 'NORMAL' })}
                >
                  <FiberManualRecordIcon sx={{ fontSize: 10, color: '#2563eb' }} />
                  <span>Normal</span>
                </div>
                <div
                  className={`pf-urgency-pill ${form.urgency === 'MENDESAK' ? 'active-MENDESAK' : ''}`}
                  onClick={() => setForm({ ...form, urgency: 'MENDESAK' })}
                >
                  <FiberManualRecordIcon sx={{ fontSize: 10, color: '#f59e0b' }} />
                  <span>Mendesak</span>
                </div>
                <div
                  className={`pf-urgency-pill ${form.urgency === 'KRITIS' ? 'active-KRITIS' : ''}`}
                  onClick={() => setForm({ ...form, urgency: 'KRITIS' })}
                >
                  <FiberManualRecordIcon sx={{ fontSize: 10, color: '#ef4444' }} />
                  <span>Kritis</span>
                </div>
              </div>
            </div>

            {/* Tanda Tangan */}
            <div className="pf-field">
              <label>Tanda Tangan Pemohon *</label>
              <div className="pf-sign-box" onClick={() => setModalOpen(true)}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  {signImg ? (
                    <>
                      <CheckCircleTwoToneIcon fontSize="small" sx={{ color: '#16a34a' }} />
                      <span style={{ fontSize: 13, color: '#16a34a', fontWeight: 600 }}>
                        Tanda tangan tersimpan (klik untuk ubah)
                      </span>
                    </>
                  ) : (
                    <>
                      <EditTwoToneIcon fontSize="small" sx={{ color: '#64748b' }} />
                      <span style={{ fontSize: 13, color: '#64748b', fontWeight: 600 }}>
                        Klik untuk menandatangani
                      </span>
                    </>
                  )}
                </div>
                {signImg && <img src={signImg} alt="Preview Sign" className="pf-sign-preview" />}
              </div>
            </div>

            {error && (
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, color: '#dc2626', fontSize: 13, marginTop: 10, fontWeight: 600 }}>
                <ErrorOutlineTwoToneIcon fontSize="small" />
                <span>{error}</span>
              </div>
            )}

            <div className="pf-actions">
              <button
                className="pf-btn-submit"
                onClick={submit}
                disabled={sending}
                type="button"
              >
                {sending ? 'Mengirim Data...' : 'Kirim Pengajuan'}
              </button>
            </div>
          </div>

          {/* Panel Kanan: Live Preview Dokumen Standar A4 */}
          <div className="pf-panel" style={{ padding: '16px 20px', display: 'flex', justifyContent: 'center' }}>
            <DocumentSheet doc={previewDoc} showPrint={false} />
          </div>
        </div>
      </div>

      {/* Signature Modal */}
      <div className={`pf-modal ${modalOpen ? 'open' : ''}`}>
        <div className="pf-modal-box">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 10 }}>
            <h3 style={{ margin: 0, fontSize: 16 }}>Tanda Tangan Digital</h3>
            <button
              type="button"
              onClick={() => setModalOpen(false)}
              style={{ background: 'transparent', border: 'none', cursor: 'pointer', color: '#64748b' }}
            >
              <CloseTwoToneIcon fontSize="small" />
            </button>
          </div>
          <canvas ref={canvasRef} width={320} height={160} />
          <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 12 }}>
            <button
              type="button"
              style={{
                padding: '7px 12px',
                borderRadius: 6,
                border: '1px solid #cbd5e1',
                background: '#fff',
                fontSize: 13,
                cursor: 'pointer'
              }}
              onClick={() => {
                const c = canvasRef.current;
                c?.getContext('2d')?.clearRect(0, 0, c.width, c.height);
              }}
            >
              Hapus
            </button>
            <button
              type="button"
              style={{
                padding: '7px 12px',
                borderRadius: 6,
                border: '1px solid #cbd5e1',
                background: '#f1f5f9',
                fontSize: 13,
                cursor: 'pointer'
              }}
              onClick={() => setModalOpen(false)}
            >
              Batal
            </button>
            <button
              type="button"
              style={{
                padding: '7px 14px',
                borderRadius: 6,
                border: 'none',
                background: '#2563eb',
                color: '#fff',
                fontWeight: 700,
                fontSize: 13,
                cursor: 'pointer'
              }}
              onClick={saveSign}
            >
              Simpan
            </button>
          </div>
        </div>
      </div>

      {/* Full-screen Chooser Overlay dengan Blur Kuat */}
      <div className={`pf-overlay ${chooserOpen ? 'open' : ''}`}>
        <div className="pf-chooser-wrap">
          <div className="pf-chooser-head">
            <h1>Pilih Jenis Pengajuan Dokumen</h1>
            <p>
              Pilih salah satu dari 3 format formulir resmi AXIIS Engineering. Dokumen disiapkan sesuai standar CP3 dan siap dicetak satu halaman penuh.
            </p>
          </div>

          <div className="pf-cards-grid">
            {DOC_TYPES.map((t) => (
              <div
                key={t.code}
                className="pf-card"
                onClick={() => chooseType(t.code)}
              >
                <div>
                  <div
                    className="pf-card-top"
                    style={{ borderTopColor: pillarColor(t.code) }}
                  />
                  <span className="pf-card-no">{t.no}</span>
                  <div className="pf-card-title">{t.title}</div>
                  <div
                    className="pf-card-tagline"
                    style={{ color: pillarColor(t.code) }}
                  >
                    {t.tagline}
                  </div>
                  <div className="pf-card-desc">{t.desc}</div>
                  <div className="pf-card-tags">
                    {t.includes.map((tag) => (
                      <span key={tag} className="pf-card-tag">
                        • {tag}
                      </span>
                    ))}
                  </div>
                </div>

                <div className="pf-card-cta">
                  <span>Isi Formulir</span>
                  <ArrowForwardTwoToneIcon fontSize="small" />
                </div>
              </div>
            ))}
          </div>

          {/* Tombol tutup jika user hanya ingin kembali melihat dokumen saat ini */}
          <div style={{ marginTop: 24 }}>
            <button
              type="button"
              onClick={() => setChooserOpen(false)}
              style={{
                background: 'transparent',
                border: '1px solid rgba(255,255,255,0.3)',
                color: '#cbd5e1',
                padding: '8px 20px',
                borderRadius: 8,
                cursor: 'pointer',
                fontSize: 13
              }}
            >
              Tutup &amp; Lanjutkan Form Sebelumnya
            </button>
          </div>
        </div>
      </div>
    </>
  );
}
