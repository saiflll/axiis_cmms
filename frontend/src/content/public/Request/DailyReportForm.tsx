import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import api from 'src/utils/api';

/**
 * Formulir publik Laporan Harian — diakses tanpa login via
 * /request/daily-report (link/QR di meja teknisi). Halaman internal
 * /app/daily-reports hanya menampilkan riwayat.
 *
 * Polanya mengikuti RequestForm (CSS murni, panel kiri form + panel
 * kanan live preview dokumen). Payload dibentuk agar sama dengan yang
 * dipakai halaman internal: satu laporan per teknisi berisi beberapa
 * item pekerjaan di kolom `isi` (JSON { items, followUps }).
 */

type Tipe = 'BREAKDOWN' | 'ACTIVITY' | 'PM';
type Status = 'OPEN' | 'PENDING' | 'CLOSE';

type Item = {
  tipe: Tipe;
  mesin: string;
  timeStart: string;
  timeEnd: string;
  problem: string;
  action: string;
  sparepart: string;
  status: Status;
};

const emptyItem = (): Item => ({
  tipe: 'BREAKDOWN',
  mesin: '',
  timeStart: '',
  timeEnd: '',
  problem: '',
  action: '',
  sparepart: '',
  status: 'OPEN'
});

const TIPE_KETERANGAN: Record<Tipe, { label: string; warna: string }> = {
  BREAKDOWN: { label: 'Kerusakan', warna: '#d32f2f' },
  ACTIVITY: { label: 'Pekerjaan', warna: '#1565c0' },
  PM: { label: 'Perawatan', warna: '#2e7d32' }
};

const STATUS_KETERANGAN: Record<Status, { label: string; warna: string }> = {
  OPEN: { label: 'Belum Selesai', warna: '#d32f2f' },
  PENDING: { label: 'Menunggu', warna: '#e65100' },
  CLOSE: { label: 'Selesai', warna: '#2e7d32' }
};

const SHIFT_LABEL: Record<string, string> = {
  '1': 'Shift 1 (Pagi)',
  '2': 'Shift 2 (Siang)',
  '3': 'Shift 3 (Malam)'
};

const cssDailyReport = `
.dr-wrap{display:grid;grid-template-columns:340px 1fr;gap:16px;padding:16px;max-width:1200px;margin:0 auto;min-height:100vh;background:#f4f5f7;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;}
@media (max-width:900px){.dr-wrap{grid-template-columns:1fr;}}
.dr-panel{background:#fff;border:1px solid #e2e4e8;border-radius:12px;padding:16px;align-self:start;}
.dr-panel h2{margin:0 0 12px;font-size:15px;color:#6b7280;text-transform:uppercase;letter-spacing:.05em;}
.dr-panel label{display:block;font-size:13px;color:#6b7280;margin:10px 0 4px;}
.dr-panel input[type=text],.dr-panel input[type=date],.dr-panel input[type=time],.dr-panel textarea,.dr-panel select{width:100%;padding:9px 10px;border:1px solid #e2e4e8;border-radius:8px;background:#fafbfc;font-size:15px;font-family:inherit;box-sizing:border-box;}
.dr-panel input:focus,.dr-panel textarea:focus,.dr-panel select:focus{outline:2px solid #2563eb33;border-color:#2563eb;background:#fff;}
.dr-panel textarea{resize:vertical;min-height:64px;}
.dr-choices{display:flex;gap:8px;}
.dr-choices button{flex:1;cursor:pointer;border:1.5px solid #e2e4e8;border-radius:10px;padding:12px 8px;font-size:13px;font-weight:700;background:#fafbfc;color:#374151;text-align:center;line-height:1.3;}
.dr-item{border:1px solid #e2e4e8;border-radius:10px;padding:12px;margin:12px 0;background:#fff;}
.dr-item-head{display:flex;justify-content:space-between;align-items:center;margin-bottom:4px;}
.dr-item-head b{font-size:13px;color:#374151;}
.dr-hapus{cursor:pointer;border:none;background:#fee2e2;color:#b91c1c;border-radius:8px;padding:6px 10px;font-size:12px;font-weight:700;}
.dr-actions{display:flex;gap:8px;margin-top:16px;flex-wrap:wrap;}
.dr-actions button{cursor:pointer;border:none;border-radius:8px;padding:11px 14px;font-size:14px;font-weight:700;}
.dr-btn-primary{background:#2563eb;color:#fff;}
.dr-btn-secondary{background:#f4f5f7;color:#1a1c20;border:1px solid #e2e4e8;}
.dr-btn-outline{background:#fff;color:#2563eb;border:1.5px dashed #93b4f7;}
.dr-paper{background:#fff;color:#111827;border-radius:8px;padding:32px 36px;max-width:760px;margin:0 auto;box-shadow:0 2px 10px rgba(0,0,0,.15);}
.dr-paper h1{font-size:19px;text-align:center;margin:0 0 2px;color:#0f172a;}
.dr-paper .sub{text-align:center;font-size:12px;color:#555;margin-bottom:14px;border-bottom:2.5px solid #111827;padding-bottom:12px;}
.dr-meta{display:grid;grid-template-columns:repeat(3,1fr);gap:8px;margin:12px 0;}
.dr-meta div{border:1px solid #e5e7eb;border-radius:8px;padding:8px 10px;font-size:12px;}
.dr-meta b{display:block;font-size:11px;color:#6b7280;font-weight:700;margin-bottom:2px;}
.dr-meta span{font-size:14px;font-weight:800;color:#111827;}
.dr-table{width:100%;border-collapse:collapse;font-size:12.5px;margin-top:8px;}
.dr-table th,.dr-table td{border:1px solid #d1d5db;padding:7px 8px;vertical-align:top;}
.dr-table th{background:#f3f4f6;font-size:11.5px;text-transform:uppercase;letter-spacing:.03em;color:#374151;}
.dr-badge{display:inline-block;padding:2px 8px;border-radius:20px;font-size:10.5px;font-weight:700;color:#fff;}
.dr-follow{margin-top:14px;border:1px solid #d1d5db;border-radius:6px;padding:10px 12px;font-size:13px;}
.dr-sign-area{display:flex;justify-content:space-between;margin-top:36px;font-size:13px;}
.dr-sign-box{text-align:center;width:180px;}
.dr-sign-box .line{border-top:1px solid #333;margin-top:56px;padding-top:4px;}
.dr-topbar{display:flex;align-items:center;gap:12px;padding:12px 16px;background:#fff;border-bottom:1px solid #e2e4e8;}
.dr-topbar img{height:36px;}
.dr-topbar .t{font-weight:700;font-size:16px;}
.dr-success{background:#fff;border-radius:12px;padding:40px;text-align:center;max-width:560px;margin:40px auto;}
.dr-hint{font-size:12px;color:#6b7280;margin-top:4px;}
@media print{
  .dr-topbar,.dr-panel:first-child,.dr-actions,.dr-hint{display:none !important;}
  .dr-wrap{display:block;padding:0;background:#fff;}
  .dr-paper{box-shadow:none;max-width:100%;padding:24px 28px;}
}
`;

export default function DailyReportForm() {
  const todayStr = new Date().toISOString().slice(0, 10);
  const [tanggal, setTanggal] = useState(todayStr);
  const [shift, setShift] = useState('1');
  const [nama, setNama] = useState('');
  const [items, setItems] = useState<Item[]>([emptyItem()]);
  const [followText, setFollowText] = useState('');
  const [assets, setAssets] = useState<any[]>([]);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);

  useEffect(() => {
    api
      .get('assets/public/list')
      .then((d: any) => {
        const list = Array.isArray(d) ? d : d.content || [];
        setAssets(list.filter((a: any) => a.assetType !== 'TOOL'));
      })
      .catch(() => {});
  }, []);

  const updateItem = (i: number, k: keyof Item, v: string) =>
    setItems((prev) =>
      prev.map((x, j) => (j === i ? { ...x, [k]: v } : x))
    );

  const filled = useMemo(
    () => items.filter((it) => it.problem.trim() || it.mesin.trim()),
    [items]
  );

  const shiftLabel = SHIFT_LABEL[shift] || `Shift ${shift}`;

  const submit = async () => {
    if (!nama.trim()) {
      setError('Nama teknisi wajib diisi.');
      return;
    }
    if (filled.length === 0) {
      setError('Isi dulu minimal satu pekerjaan (mesin atau kejadiannya).');
      return;
    }
    setSending(true);
    setError('');
    try {
      await api.post('public/daily-reports', {
        tanggal,
        shift,
        mpp: nama.trim(),
        mesin: filled[0].mesin,
        kendala: filled[0].problem,
        action: filled[0].action,
        isi: JSON.stringify({ items: filled, followUps: followText
          .split('\n')
          .map((s) => s.trim())
          .filter(Boolean) })
      });
      setDone(true);
    } catch (e: any) {
      setError(e.message || 'Gagal mengirim laporan.');
    } finally {
      setSending(false);
    }
  };

  if (done) {
    return (
      <>
        <style>{cssDailyReport}</style>
        <div className="dr-topbar">
          <img
            src="/static/images/logo/axiis-icon.svg"
            alt="AXIIS"
            onError={(e: any) => {
              e.target.style.display = 'none';
            }}
          />
          <span className="t">AXIIS — Laporan Harian</span>
        </div>
        <div className="dr-success">
          <h2 style={{ color: '#16a34a', marginTop: 0 }}>Laporan Terkirim</h2>
          <p>
            Terima kasih, {nama}. Laporan {shiftLabel} tanggal{' '}
            {new Date(tanggal + 'T00:00').toLocaleDateString('id-ID', {
              day: 'numeric',
              month: 'long',
              year: 'numeric'
            })}{' '}
            sudah masuk ke sistem dan dapat dilihat supervisor di menu
            Laporan Harian.
          </p>
          <div className="dr-actions" style={{ justifyContent: 'center' }}>
            <button
              className="dr-btn-primary"
              onClick={() => {
                setTanggal(todayStr);
                setShift('1');
                setNama('');
                setItems([emptyItem()]);
                setFollowText('');
                setDone(false);
              }}
            >
              Isi Laporan Lagi
            </button>
            <Link to="/app/daily-reports">
              <button className="dr-btn-secondary">Buka Riwayat</button>
            </Link>
          </div>
        </div>
      </>
    );
  }

  const tampilTanggal = tanggal
    ? new Date(tanggal + 'T00:00').toLocaleDateString('id-ID', {
        day: '2-digit',
        month: 'long',
        year: 'numeric'
      })
    : '—';

  return (
    <>
      <style>{cssDailyReport}</style>
      <div className="dr-topbar">
        <img
          src="/static/images/logo/axiis-icon.svg"
          alt="AXIIS"
          onError={(e: any) => {
            e.target.style.display = 'none';
          }}
        />
        <span className="t">AXIIS — Laporan Harian Teknisi</span>
      </div>
      <div className="dr-wrap">
        {/* ===== KOLOM KIRI: FORM ===== */}
        <div className="dr-panel">
          <h2>Isi Laporan</h2>

          <label>Tanggal</label>
          <input
            type="date"
            value={tanggal}
            onChange={(e) => setTanggal(e.target.value)}
          />

          <label>Shift Kamu *</label>
          <div className="dr-choices">
            {['1', '2', '3'].map((s) => (
              <button
                key={s}
                type="button"
                onClick={() => setShift(s)}
                style={
                  shift === s
                    ? {
                        background: '#2563eb',
                        color: '#fff',
                        borderColor: '#2563eb'
                      }
                    : undefined
                }
              >
                {SHIFT_LABEL[s]}
              </button>
            ))}
          </div>

          <label>Nama Kamu *</label>
          <input
            type="text"
            placeholder="Contoh: Budi"
            value={nama}
            onChange={(e) => setNama(e.target.value)}
          />

          {items.map((item, i) => (
            <div className="dr-item" key={i}>
              <div className="dr-item-head">
                <b>Pekerjaan {i + 1}</b>
                {items.length > 1 && (
                  <button
                    type="button"
                    className="dr-hapus"
                    onClick={() =>
                      setItems((prev) => prev.filter((_, j) => j !== i))
                    }
                  >
                    Hapus
                  </button>
                )}
              </div>

              <label>Jenis Pekerjaan</label>
              <div className="dr-choices">
                {(Object.keys(TIPE_KETERANGAN) as Tipe[]).map((t) => {
                  const info = TIPE_KETERANGAN[t];
                  const aktif = item.tipe === t;
                  return (
                    <button
                      key={t}
                      type="button"
                      onClick={() => updateItem(i, 'tipe', t)}
                      style={
                        aktif
                          ? {
                              background: info.warna,
                              color: '#fff',
                              borderColor: info.warna
                            }
                          : undefined
                      }
                    >
                      {info.label}
                    </button>
                  );
                })}
              </div>

              <label>Mesin</label>
              <select
                value={item.mesin}
                onChange={(e) => updateItem(i, 'mesin', e.target.value)}
              >
                <option value="">— Pilih mesin / tulis manual di bawah —</option>
                {assets.map((a: any) => (
                  <option key={a.id} value={a.name || a.code}>
                    {a.name || a.code}
                  </option>
                ))}
              </select>
              <input
                type="text"
                placeholder="atau tulis nama mesin / area manual"
                value={item.mesin}
                onChange={(e) => updateItem(i, 'mesin', e.target.value)}
                style={{ marginTop: 6 }}
              />

              <label>Jam Mulai & Selesai</label>
              <div style={{ display: 'flex', gap: 8 }}>
                <input
                  type="time"
                  value={item.timeStart}
                  onChange={(e) => updateItem(i, 'timeStart', e.target.value)}
                  style={{ flex: 1 }}
                />
                <input
                  type="time"
                  value={item.timeEnd}
                  onChange={(e) => updateItem(i, 'timeEnd', e.target.value)}
                  style={{ flex: 1 }}
                />
              </div>

              <label>Masalah / Kebutuhan</label>
              <textarea
                placeholder={item.tipe === 'BREAKDOWN' ? 'cth: conveyor belt berhenti, motor bunyi kasar...' : 'Jelaskan pekerjaan yang dilakukan...'}
                value={item.problem}
                onChange={(e) => updateItem(i, 'problem', e.target.value)}
              />

              <label>Tindakan yang Dilakukan</label>
              <textarea
                placeholder="cth: ganti belt bawaan, tes jalan 30 menit normal..."
                value={item.action}
                onChange={(e) => updateItem(i, 'action', e.target.value)}
              />

              <label>Sparepart Terpakai (opsional)</label>
              <input
                type="text"
                placeholder="cth: belt B-120 x1"
                value={item.sparepart}
                onChange={(e) => updateItem(i, 'sparepart', e.target.value)}
              />

              <label>Status Sekarang</label>
              <div className="dr-choices">
                {(Object.keys(STATUS_KETERANGAN) as Status[]).map((st) => {
                  const info = STATUS_KETERANGAN[st];
                  const aktif = item.status === st;
                  return (
                    <button
                      key={st}
                      type="button"
                      onClick={() => updateItem(i, 'status', st)}
                      style={
                        aktif
                          ? {
                              background: info.warna,
                              color: '#fff',
                              borderColor: info.warna
                            }
                          : undefined
                      }
                    >
                      {info.label}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}

          <button
            type="button"
            className="dr-btn-outline"
            style={{ width: '100%', cursor: 'pointer' }}
            onClick={() => setItems((prev) => [...prev, emptyItem()])}
          >
            + Tambah Pekerjaan
          </button>

          <label>Catatan / Follow Up (opsional)</label>
          <textarea
            placeholder={'satu catatan per baris\ncth: tunggu sparepart seal datang besok'}
            value={followText}
            onChange={(e) => setFollowText(e.target.value)}
          />

          {error && (
            <div style={{ color: '#dc2626', fontSize: 13, marginTop: 8 }}>
              {error}
            </div>
          )}
          <div className="dr-hint">
            Laporan ini otomatis masuk ke supervisor di menu Laporan Harian.
          </div>
          <div className="dr-actions">
            <button
              className="dr-btn-secondary"
              onClick={() => window.print()}
            >
              Cetak
            </button>
            <button
              className="dr-btn-primary"
              style={{ flex: 1 }}
              onClick={submit}
              disabled={sending}
            >
              {sending ? 'Mengirim…' : `Kirim Laporan (${filled.length} pekerjaan)`}
            </button>
          </div>
        </div>

        {/* ===== KOLOM KANAN: LIVE PREVIEW ===== */}
        <div className="dr-panel">
          <h2>Live Preview — Laporan Harian</h2>
          <div className="dr-paper">
            <h1>LAPORAN HARIAN ENGINEERING</h1>
            <div className="sub">
              DEPARTEMEN ENGINEERING &nbsp;|&nbsp; AxIIS CMMS &nbsp;|&nbsp;{' '}
              {tampilTanggal}
            </div>
            <div className="dr-meta">
              <div>
                <b>Tanggal</b>
                <span>{tampilTanggal}</span>
              </div>
              <div>
                <b>Shift</b>
                <span>{shiftLabel}</span>
              </div>
              <div>
                <b>Teknisi</b>
                <span>{nama.trim() || '—'}</span>
              </div>
            </div>
            <table className="dr-table">
              <thead>
                <tr>
                  <th style={{ width: 90 }}>Jenis</th>
                  <th style={{ width: 120 }}>Mesin</th>
                  <th>Masalah</th>
                  <th>Tindakan</th>
                  <th style={{ width: 70 }}>Status</th>
                </tr>
              </thead>
              <tbody>
                {filled.length === 0 ? (
                  <tr>
                    <td
                      colSpan={5}
                      style={{
                        textAlign: 'center',
                        color: '#9ca3af',
                        padding: 18
                      }}
                    >
                      Belum ada pekerjaan diisi — isikan di panel kiri.
                    </td>
                  </tr>
                ) : (
                  filled.map((it, i) => (
                    <tr key={i}>
                      <td>
                        <span
                          className="dr-badge"
                          style={{
                            background: TIPE_KETERANGAN[it.tipe].warna
                          }}
                        >
                          {TIPE_KETERANGAN[it.tipe].label}
                        </span>
                      </td>
                      <td>{it.mesin || '—'}</td>
                      <td>
                        {it.problem || '—'}
                        {it.timeStart ? (
                          <div style={{ color: '#6b7280', fontSize: 11 }}>
                            {it.timeStart}–{it.timeEnd || '…'}
                          </div>
                        ) : null}
                      </td>
                      <td>
                        {it.action || '—'}
                        {it.sparepart ? (
                          <div style={{ color: '#6b7280', fontSize: 11 }}>
                            Sparepart: {it.sparepart}
                          </div>
                        ) : null}
                      </td>
                      <td>
                        <span
                          className="dr-badge"
                          style={{
                            background: STATUS_KETERANGAN[it.status].warna
                          }}
                        >
                          {STATUS_KETERANGAN[it.status].label}
                        </span>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
            {followText.trim() ? (
              <div className="dr-follow">
                <b>Follow Up:</b>
                <ul style={{ margin: '6px 0 0', paddingLeft: 18 }}>
                  {followText
                    .split('\n')
                    .map((s) => s.trim())
                    .filter(Boolean)
                    .map((s, i) => (
                      <li key={i}>{s}</li>
                    ))}
                </ul>
              </div>
            ) : null}
            <div className="dr-sign-area">
              <div className="dr-sign-box">
                <div style={{ height: 56 }} />
                <div className="line">Teknisi ({nama.trim() || '…'})</div>
              </div>
              <div className="dr-sign-box">
                <div style={{ height: 56 }} />
                <div className="line">Supervisor</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
