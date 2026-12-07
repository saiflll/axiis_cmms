import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import SearchTwoToneIcon from '@mui/icons-material/SearchTwoTone';
import PrintTwoToneIcon from '@mui/icons-material/PrintTwoTone';
import CancelTwoToneIcon from '@mui/icons-material/CancelTwoTone';
import DescriptionTwoToneIcon from '@mui/icons-material/DescriptionTwoTone';
import ArrowBackTwoToneIcon from '@mui/icons-material/ArrowBackTwoTone';
import CheckCircleTwoToneIcon from '@mui/icons-material/CheckCircleTwoTone';
import ErrorOutlineTwoToneIcon from '@mui/icons-material/ErrorOutlineTwoTone';
import OpenInNewTwoToneIcon from '@mui/icons-material/OpenInNewTwoTone';
import FiberManualRecordIcon from '@mui/icons-material/FiberManualRecord';
import CloudUploadTwoToneIcon from '@mui/icons-material/CloudUploadTwoTone';
import CheckTwoToneIcon from '@mui/icons-material/CheckTwoTone';
import InsertDriveFileTwoToneIcon from '@mui/icons-material/InsertDriveFileTwoTone';
import DownloadTwoToneIcon from '@mui/icons-material/DownloadTwoTone';

import api from 'src/utils/api';
import DocumentSheet, {
  DOC_INFO,
  toDocModel,
  variantForType
} from './DocumentSheet';
import { pillarColor } from 'src/utils/pillars';

const STATUS_STEPS = [
  { key: 'DIAJUKAN', label: 'Diajukan' },
  { key: 'DIVERIFIKASI', label: 'Diverifikasi' },
  { key: 'DIRENCANAKAN', label: 'Direncanakan' },
  { key: 'DIKONVERSI', label: 'Dikerjakan' },
  { key: 'SELESAI', label: 'Selesai' }
];

const PREVENTIVE_STATUS_INFO: Record<
  string,
  { label: string; color: string; bg: string }
> = {
  DIPROSES: { label: 'Diproses', color: '#0284c7', bg: '#e0f2fe' },
  DITINJAU: { label: 'Ditinjau', color: '#d97706', bg: '#fef3c7' },
  DISETUJUI: { label: 'Disetujui', color: '#16a34a', bg: '#dcfce7' },
  DIBATALKAN: { label: 'Dibatalkan', color: '#dc2626', bg: '#fee2e2' }
};

const CANCELLABLE = ['DIAJUKAN', 'DIVERIFIKASI', 'DIRENCANAKAN'];
const SHOW_ALL_SIGNS = ['DIKONVERSI', 'SELESAI', 'DITUTUP'];

const css = `
.pt-page{background:#f1f3f7;min-height:100vh;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;color:#1e293b;}
.pt-topbar{display:flex;align-items:center;justify-content:space-between;padding:12px 24px;background:#ffffff;border-bottom:1px solid #e2e8f0;position:sticky;top:0;z-index:30;}
.pt-topbar-left{display:flex;align-items:center;gap:12px;}
.pt-topbar img{height:34px;}
.pt-topbar .title{font-weight:700;font-size:15px;color:#0f172a;}
.pt-topbar .sub{font-size:12px;color:#64748b;}

.pt-wrap{max-width:960px;margin:0 auto;padding:24px 16px;}
.pt-card{background:#ffffff;border:1px solid #e2e8f0;border-radius:14px;padding:22px;margin-bottom:20px;box-shadow:0 1px 3px rgba(0,0,0,0.04);}

/* Search Bar Hero */
.pt-search-bar{display:flex;gap:8px;margin-top:12px;}
.pt-search-input{flex:1;padding:11px 14px;border:1px solid #cbd5e1;border-radius:8px;font-size:14px;background:#f8fafc;outline:none;font-family:inherit;}
.pt-search-input:focus{border-color:#2563eb;background:#fff;box-shadow:0 0 0 3px rgba(37,99,235,0.12);}
.pt-btn-search{display:inline-flex;align-items:center;gap:6px;padding:11px 20px;background:#2563eb;color:#fff;border:none;border-radius:8px;font-weight:700;font-size:14px;cursor:pointer;transition:background .15s;}
.pt-btn-search:hover{background:#1d4ed8;}
.pt-btn-search:disabled{opacity:0.6;cursor:not-allowed;}

/* Stepper Timeline */
.pt-stepper{display:flex;align-items:center;justify-content:space-between;margin:24px 0 16px;position:relative;}
.pt-stepper::before{content:"";position:absolute;top:14px;left:24px;right:24px;height:2px;background:#e2e8f0;z-index:1;}
.pt-step{display:flex;flex-direction:column;align-items:center;position:relative;z-index:2;background:#fff;padding:0 8px;}
.pt-step-circle{width:28px;height:28px;border-radius:50%;display:flex;align-items:center;justify-content:center;font-size:12px;font-weight:700;color:#64748b;background:#f1f5f9;border:2px solid #cbd5e1;transition:all .2s;}
.pt-step.active .pt-step-circle{border-color:#2563eb;background:#2563eb;color:#fff;}
.pt-step.passed .pt-step-circle{border-color:#16a34a;background:#16a34a;color:#fff;}
.pt-step-label{font-size:11px;font-weight:600;color:#64748b;margin-top:6px;text-align:center;}
.pt-step.active .pt-step-label{color:#0f172a;font-weight:700;}
.pt-step.passed .pt-step-label{color:#16a34a;}

/* Info Grid */
.pt-grid{display:grid;grid-template-columns:repeat(2,1fr);gap:14px;}
@media (max-width:640px){.pt-grid{grid-template-columns:1fr;}}
.pt-info-item{background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;padding:10px 14px;}
.pt-info-label{font-size:11px;font-weight:600;color:#64748b;text-transform:uppercase;letter-spacing:.04em;margin-bottom:2px;}
.pt-info-val{font-size:14px;font-weight:600;color:#0f172a;word-break:break-word;}

/* Badge & Tag */
.pt-badge{display:inline-flex;align-items:center;gap:6px;font-size:11px;font-weight:700;padding:4px 8px;border-radius:6px;}

.pt-btn-action{display:inline-flex;align-items:center;gap:6px;padding:9px 14px;border-radius:8px;font-size:13px;font-weight:600;border:1px solid #cbd5e1;background:#fff;color:#334155;cursor:pointer;transition:all .15s;}
.pt-btn-action:hover{background:#f8fafc;border-color:#94a3b8;}
.pt-btn-danger{border-color:#fca5a5;background:#fff;color:#dc2626;}
.pt-btn-danger:hover{background:#fef2f2;}

/* Floating Download / Print Button */
.pt-floating-btn{position:fixed;bottom:24px;right:24px;z-index:90;display:flex;align-items:center;gap:8px;padding:12px 20px;border-radius:50px;background:#16a34a;color:#fff;border:none;font-weight:700;font-size:14px;box-shadow:0 10px 25px rgba(22,163,74,0.4);cursor:pointer;transition:all .2s ease;}
.pt-floating-btn:hover{background:#15803d;transform:translateY(-2px);box-shadow:0 14px 28px rgba(22,163,74,0.5);}

/* PRINT STYLES */
@media print{
  @page{
    size:A4 portrait;
    margin:0;
  }
  html,body{
    margin:0 !important;
    padding:0 !important;
    background:#fff !important;
  }
  .pt-topbar,.pt-card:not(.pt-doc-preview),.pt-search-box,.ds-noprint,.pt-actions-row{
    display:none !important;
  }
  .pt-wrap{
    max-width:none !important;
    padding:0 !important;
    margin:0 !important;
  }
  .pt-doc-preview{
    border:none !important;
    box-shadow:none !important;
    padding:0 !important;
  }
  .ds-sheet{
    width:796px !important;
    max-width:796px !important;
    margin:6mm auto !important;
    zoom:0.92 !important;
    box-shadow:none !important;
  }
}
`;

export default function RequestTrack() {
  const { uuid: paramUuid } = useParams<{ uuid: string }>();
  const [uuid, setUuid] = useState(paramUuid || '');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [data, setData] = useState<any>(null);
  const [showDoc, setShowDoc] = useState(false);
  const [uploadingDoc, setUploadingDoc] = useState(false);
  const [uploadMsg, setUploadMsg] = useState('');

  const handleUploadSignedDoc = async (file: File) => {
    if (!data?.uuid) return;
    setUploadingDoc(true);
    setUploadMsg('');
    try {
      const formData = new FormData();
      formData.append('file', file);
      const res: any = await api.post(
        `public/requests/${data.uuid}/upload-signed`,
        formData,
        { headers: {} },
        true
      );
      setData({ ...data, signedDocUrl: res.signedDocUrl });
      setUploadMsg('Dokumen fisik bertanda tangan berhasil diunggah.');
    } catch (e: any) {
      const msg =
        e?.message?.includes('message')
          ? (() => {
              try {
                return JSON.parse(e.message).message;
              } catch {
                return e.message;
              }
            })()
          : e?.message || 'Gagal mengunggah dokumen.';
      setUploadMsg(msg);
    } finally {
      setUploadingDoc(false);
    }
  };

  const lookup = async (code?: string) => {
    const c = (code || uuid).trim();
    if (!c) {
      setError('Silakan masukkan kode tracking atau nomor tiket pengajuan.');
      return;
    }
    setLoading(true);
    setError('');
    setData(null);
    setShowDoc(false);
    try {
      const d: any = await api.get(`public/requests/${c}`);
      setData(d);
    } catch (e: any) {
      setError(e?.message || 'Kode tracking tidak ditemukan.');
    } finally {
      setLoading(false);
    }
  };

  const cancelRequest = async () => {
    if (!data || !window.confirm('Yakin ingin membatalkan pengajuan ini?')) return;
    setLoading(true);
    setError('');
    try {
      const r: any = await api.post(`public/requests/${data.uuid}/cancel`, {});
      setData({ ...data, status: r.status });
    } catch (e: any) {
      setError(e?.message || 'Gagal membatalkan pengajuan.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (paramUuid) lookup(paramUuid);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [paramUuid]);

  const isTracked = data && SHOW_ALL_SIGNS.includes(data.status);

  // Batasi tanda tangan internal jika dokumen belum selesai/dikonversi
  const docData = isTracked
    ? data
    : data
    ? {
        ...data,
        requesterBossSign: undefined,
        executorSign: undefined,
        executorBossSign: undefined
      }
    : null;

  const docVariant = data ? variantForType(data.type) : '005';
  const docInfo = DOC_INFO[docVariant];

  const currentStepIdx = data
    ? STATUS_STEPS.findIndex((s) => s.key === data.status)
    : -1;

  const isTerminal =
    data && (data.status === 'DITOLAK' || data.status === 'DIBATALKAN');

  const prevStatus =
    data && data.preventiveStatus
      ? PREVENTIVE_STATUS_INFO[data.preventiveStatus.toUpperCase()] || {
          label: data.preventiveStatus,
          color: '#0284c7',
          bg: '#e0f2fe'
        }
      : null;

  return (
    <>
      <style>{css}</style>
      <div className="pt-page">
        {/* Topbar */}
        <div className="pt-topbar">
          <div className="pt-topbar-left">
            <img
              src="/static/images/logo/axiis-icon.svg"
              alt="AXIIS"
              onError={(e: any) => {
                e.target.style.display = 'none';
              }}
            />
            <div>
              <div className="title">AXIIS — Portal Pelacakan Pengajuan</div>
              <div className="sub">Engineering Request Tracking &amp; Document Sheet</div>
            </div>
          </div>
          <div>
            <Link to="/request/wo" style={{ textDecoration: 'none' }}>
              <button className="pt-btn-action" type="button">
                <ArrowBackTwoToneIcon fontSize="small" />
                <span>Buat Pengajuan Baru</span>
              </button>
            </Link>
          </div>
        </div>

        <div className="pt-wrap">
          {/* Box Pencarian */}
          <div className="pt-card pt-search-box">
            <div style={{ fontSize: 18, fontWeight: 800, color: '#0f172a' }}>
              Lacak Status Pengajuan Anda
            </div>
            <p style={{ fontSize: 13, color: '#64748b', margin: '4px 0 14px' }}>
              Masukkan kode tracking (UUID) atau nomor tiket yang Anda dapatkan saat pengajuan.
            </p>

            <form
              onSubmit={(e) => {
                e.preventDefault();
                lookup();
              }}
            >
              <div className="pt-search-bar">
                <input
                  type="text"
                  className="pt-search-input"
                  placeholder="Contoh: 2bf8b251-fe66-4a25-ba95-514544cbd649"
                  value={uuid}
                  onChange={(e) => setUuid(e.target.value)}
                />
                <button
                  type="submit"
                  className="pt-btn-search"
                  disabled={loading}
                >
                  <SearchTwoToneIcon fontSize="small" />
                  <span>{loading ? 'Mencari...' : 'Lacak Status'}</span>
                </button>
              </div>
            </form>

            {error && (
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                  color: '#dc2626',
                  fontSize: 13,
                  marginTop: 14,
                  fontWeight: 600
                }}
              >
                <ErrorOutlineTwoToneIcon fontSize="small" />
                <span>{error}</span>
              </div>
            )}
          </div>

          {/* Kartu Status Pengajuan */}
          {data && (
            <>
              <div className="pt-card">
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    flexWrap: 'wrap',
                    gap: 10,
                    paddingBottom: 14,
                    borderBottom: '1px solid #f1f5f9'
                  }}
                >
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span
                        className="pt-badge"
                        style={{
                          background: pillarColor(data.type),
                          color: '#fff'
                        }}
                      >
                        {docInfo.no}
                      </span>
                      <span style={{ fontSize: 16, fontWeight: 800, color: '#0f172a' }}>
                        {docInfo.title}
                      </span>
                    </div>
                    <div style={{ fontSize: 12, color: '#64748b', marginTop: 4 }}>
                      Nomor Tiket: <strong>{data.customId || `REQ-${data.id}`}</strong> • Dibuat pada:{' '}
                      {new Date(data.createdAt).toLocaleDateString('id-ID', {
                        day: '2-digit',
                        month: 'long',
                        year: 'numeric'
                      })}
                    </div>
                  </div>

                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    {/* Badge Khusus Preventive Status */}
                    {prevStatus && (
                      <span
                        className="pt-badge"
                        style={{
                          background: prevStatus.bg,
                          color: prevStatus.color,
                          border: `1px solid ${prevStatus.color}40`,
                          fontSize: 12
                        }}
                      >
                        <FiberManualRecordIcon sx={{ fontSize: 10 }} />
                        Status: {prevStatus.label}
                      </span>
                    )}

                    {data.urgency && data.urgency !== 'NORMAL' && (
                      <span
                        className="pt-badge"
                        style={{
                          background: data.urgency === 'KRITIS' ? '#fee2e2' : '#fef3c7',
                          color: data.urgency === 'KRITIS' ? '#b91c1c' : '#b45309'
                        }}
                      >
                        {data.urgency}
                      </span>
                    )}
                  </div>
                </div>

                {/* Progress Stepper Timeline */}
                {!isTerminal ? (
                  <div className="pt-stepper">
                    {STATUS_STEPS.map((s, idx) => {
                      const isPassed = currentStepIdx > idx;
                      const isActive = currentStepIdx === idx;
                      return (
                        <div
                          key={s.key}
                          className={`pt-step ${isPassed ? 'passed' : ''} ${
                            isActive ? 'active' : ''
                          }`}
                        >
                          <div className="pt-step-circle">
                            {isPassed ? (
                              <CheckCircleTwoToneIcon sx={{ fontSize: 16 }} />
                            ) : (
                              idx + 1
                            )}
                          </div>
                          <div className="pt-step-label">{s.label}</div>
                        </div>
                      );
                    })}
                  </div>
                ) : (
                  <div
                    style={{
                      background: '#fee2e2',
                      color: '#b91c1c',
                      padding: '12px 16px',
                      borderRadius: 8,
                      margin: '18px 0',
                      fontSize: 14,
                      fontWeight: 600,
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8
                    }}
                  >
                    <CancelTwoToneIcon fontSize="small" />
                    <span>
                      Pengajuan berstatus: <strong>{data.status}</strong>
                    </span>
                  </div>
                )}

                {/* Grid Rincian Data */}
                <div className="pt-grid" style={{ marginTop: 16 }}>
                  <div className="pt-info-item">
                    <div className="pt-info-label">Pemohon</div>
                    <div className="pt-info-val">
                      {data.requesterName}
                      {(data.requesterDept || data.requesterPosition) && (
                        <span style={{ fontSize: 12, color: '#64748b', fontWeight: 500, display: 'block' }}>
                          {[data.requesterPosition, data.requesterDept].filter(Boolean).join(' • ')}
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="pt-info-item">
                    <div className="pt-info-label">Mesin / Komponen</div>
                    <div className="pt-info-val">
                      {data.assetName || data.machineNo || '-'}
                      {data.location && (
                        <span style={{ fontSize: 12, color: '#64748b', fontWeight: 500, display: 'block' }}>
                          Lokasi: {data.location}
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="pt-info-item" style={{ gridColumn: '1 / -1' }}>
                    <div className="pt-info-label">Uraian / Deskripsi Pengajuan</div>
                    <div className="pt-info-val" style={{ whiteSpace: 'pre-wrap', fontWeight: 500, fontSize: 13 }}>
                      {data.description || '-'}
                    </div>
                  </div>

                  {data.suggestedAction && (
                    <div className="pt-info-item" style={{ gridColumn: '1 / -1', background: '#eff6ff', borderColor: '#bfdbfe' }}>
                      <div className="pt-info-label" style={{ color: '#1e40af' }}>Saran Preventive Action</div>
                      <div className="pt-info-val" style={{ color: '#1e3a8a', whiteSpace: 'pre-wrap', fontWeight: 500, fontSize: 13 }}>
                        {data.suggestedAction}
                      </div>
                    </div>
                  )}

                  {data.completionNotes && (
                    <div className="pt-info-item" style={{ gridColumn: '1 / -1', background: '#f0fdf4', borderColor: '#bbf7d0' }}>
                      <div className="pt-info-label" style={{ color: '#15803d' }}>Hasil Pengerjaan Engineering</div>
                      <div className="pt-info-val" style={{ color: '#14532d', whiteSpace: 'pre-wrap', fontWeight: 500, fontSize: 13 }}>
                        {data.completionNotes}
                      </div>
                    </div>
                  )}

                  {/* Section Upload Dokumen Bertanda Tangan Atasan */}
                  <div
                    className="pt-info-item"
                    style={{
                      gridColumn: '1 / -1',
                      background: '#fafafa',
                      border: '1px dashed #cbd5e1',
                      padding: 16
                    }}
                  >
                    <div
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        flexWrap: 'wrap',
                        gap: 12
                      }}
                    >
                      <div>
                        <div style={{ fontWeight: 700, fontSize: 14, color: '#0f172a', display: 'flex', alignItems: 'center', gap: 6 }}>
                          <InsertDriveFileTwoToneIcon fontSize="small" sx={{ color: '#2563eb' }} />
                          <span>Dokumen Bertanda Tangan Atasan</span>
                        </div>
                        <div style={{ fontSize: 12, color: '#64748b', marginTop: 2 }}>
                          {data.signedDocUrl
                            ? 'Dokumen fisik ber-TTD sudah diunggah untuk verifikasi tim engineering.'
                            : 'Cetak lembar dokumen, mintakan TTD atasan, lalu upload foto/PDF-nya di sini.'}
                        </div>
                      </div>

                      <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                        {data.signedDocUrl && (
                          <a
                            href={data.signedDocUrl}
                            target="_blank"
                            rel="noreferrer"
                            style={{ textDecoration: 'none' }}
                          >
                            <button
                              type="button"
                              className="pt-btn-action"
                              style={{ borderColor: '#16a34a', color: '#16a34a' }}
                            >
                              <CheckTwoToneIcon fontSize="small" />
                              <span>Lihat File Terunggah</span>
                            </button>
                          </a>
                        )}

                        {(data.status === 'DIAJUKAN' || data.status === 'DIVERIFIKASI') && (
                          <label style={{ margin: 0 }}>
                            <input
                              type="file"
                              accept="image/*,application/pdf"
                              style={{ display: 'none' }}
                              onChange={(e) => {
                                const f = e.target.files?.[0];
                                if (f) handleUploadSignedDoc(f);
                              }}
                              disabled={uploadingDoc}
                            />
                            <button
                              type="button"
                              className="pt-btn-action"
                              style={{
                                background: '#2563eb',
                                color: '#fff',
                                borderColor: '#2563eb'
                              }}
                              disabled={uploadingDoc}
                              onClick={(e) => {
                                const parent = e.currentTarget.parentElement;
                                const input = parent?.querySelector('input[type="file"]') as HTMLInputElement;
                                input?.click();
                              }}
                            >
                              <CloudUploadTwoToneIcon fontSize="small" />
                              <span>
                                {uploadingDoc
                                  ? 'Mengunggah...'
                                  : data.signedDocUrl
                                  ? 'Ganti File TTD'
                                  : 'Upload Dokumen TTD'}
                              </span>
                            </button>
                          </label>
                        )}
                      </div>
                    </div>

                    {uploadMsg && (
                      <div
                        style={{
                          marginTop: 10,
                          fontSize: 12,
                          fontWeight: 600,
                          color: uploadMsg.includes('berhasil') ? '#16a34a' : '#dc2626'
                        }}
                      >
                        {uploadMsg}
                      </div>
                    )}
                  </div>
                </div>

                {/* Tombol Aksi */}
                <div
                  className="pt-actions-row"
                  style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    marginTop: 20,
                    paddingTop: 14,
                    borderTop: '1px solid #f1f5f9',
                    flexWrap: 'wrap',
                    gap: 10
                  }}
                >
                  <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                    <button
                      type="button"
                      className="pt-btn-action"
                      onClick={() => setShowDoc(!showDoc)}
                    >
                      <DescriptionTwoToneIcon fontSize="small" />
                      <span>{showDoc ? 'Sembunyikan Lembar Dokumen' : 'Lihat Lembar Dokumen'}</span>
                    </button>

                    <button
                      type="button"
                      className="pt-btn-action"
                      onClick={() => {
                        setShowDoc(true);
                        setTimeout(() => window.print(), 100);
                      }}
                    >
                      <PrintTwoToneIcon fontSize="small" />
                      <span>Cetak Lembar Dokumen (PDF)</span>
                    </button>

                    {data.publicToken && (
                      <a
                        href={`/t/${data.publicToken}`}
                        target="_blank"
                        rel="noreferrer"
                        style={{ textDecoration: 'none' }}
                      >
                        <button type="button" className="pt-btn-action">
                          <OpenInNewTwoToneIcon fontSize="small" />
                          <span>Buka Lembar WO Terkait</span>
                        </button>
                      </a>
                    )}
                  </div>

                  {CANCELLABLE.includes(data.status) && (
                    <button
                      type="button"
                      className="pt-btn-action pt-btn-danger"
                      onClick={cancelRequest}
                      disabled={loading}
                    >
                      <CancelTwoToneIcon fontSize="small" />
                      <span>Batalkan Pengajuan</span>
                    </button>
                  )}
                </div>
              </div>

              {/* Lembar Dokumen Live Preview Standar A4 */}
              {showDoc && docData && (
                <div
                  className="pt-card pt-doc-preview"
                  style={{ display: 'flex', justifyContent: 'center', overflowX: 'auto', padding: '16px 8px' }}
                >
                  <DocumentSheet doc={toDocModel(docData)} showPrint={false} />
                </div>
              )}

              {/* Floating Action Button Download/Print pojok kanan bawah */}
              <button
                type="button"
                className="pt-floating-btn ds-noprint"
                onClick={() => {
                  setShowDoc(true);
                  setTimeout(() => window.print(), 100);
                }}
                title="Download / Cetak Dokumen"
              >
                <DownloadTwoToneIcon />
                <span>Download / Cetak</span>
              </button>
            </>
          )}
        </div>
      </div>
    </>
  );
}
