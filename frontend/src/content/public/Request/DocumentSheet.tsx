import React, { useLayoutEffect, useRef, useState } from 'react';

export type DocVariant = '005' | '006' | '007';

export type DocPart = {
  item: string;
  spec: string;
  qty: string;
  partNumber: string;
  note: string;
};

export type DocModel = {
  variant: DocVariant;
  documentNo: string;
  title: string;
  validDate: string;
  area: string;
  workNo: string;
  date: string;
  time: string;
  line: string;
  product: string;
  machine: string;
  machineNo: string;
  description: string;
  requesterName: string;
  requesterPosition: string;
  requesterBossName: string;
  requesterBossPosition: string;
  startedDate: string;
  startedTime: string;
  issue: string;
  rootCause: string;
  action: string;
  parts: DocPart[];
  completedDate: string;
  completedTime: string;
  closedDate: string;
  closedTime: string;
  executorName: string;
  executorPosition: string;
  executorBossName: string;
  executorBossPosition: string;
  requesterSign?: string;
  requesterBossSign?: string;
  executorSign?: string;
  executorBossSign?: string;
  requesterNote: string;
  executorNote: string;
  isDraft?: boolean;
  // FRM/ENG07/00 (Request Preventive Activity) — bagian RESPONS & VERIFIKASI
  suggestedAction: string;
  actionPlan: string;
  planDate: string;
  planTime: string;
  workResult: string;
  duration: string;
  openClose: 'OPEN' | 'CLOSE';
};

export const DOC_INFO: Record<
  DocVariant,
  { no: string; title: string; valid: string }
> = {
  '005': {
    no: 'FRM/ENG/005',
    title: 'REQUEST CORRECTIVE MAINTENANCE',
    valid: '18 November 2027'
  },
  '006': {
    no: 'FRM/ENG/006',
    title: 'REQUEST SUPPORT TECHNICAL',
    valid: '18 November 2027'
  },
  '007': {
    no: 'FRM/ENG07/00',
    title: 'REQUEST PREVENTIVE ACTIVITY',
    valid: '18 November 2026'
  }
};

export const DOC_VALID_DATE = '18 November 2027';
export const DOC_AREA = 'CP3';

/** Pilih varian berdasarkan tipe pengajuan. */
export function variantForType(type?: string): DocVariant {
  const t = String(type || '').toUpperCase();
  // 6 pilar dilebur menjadi 3 dokumen:
  // CORRECTIVE = corrective + improvisasi
  // SUPPORT    = support + fabrikasi
  // PREVENTIVE = preventive + inspeksi
  if (t === 'PREVENTIVE' || t === 'PM' || t === 'INSPECTION' || t === 'INSPEKSI') {
    return '007';
  }
  if (
    t === 'SUPPORT' ||
    t === 'FABRICATION' ||
    t === 'FABRIKASI' ||
    t === 'TECHSUPPORT'
  ) {
    return '006';
  }
  if (
    t === 'CORRECTIVE' ||
    t === 'WO' ||
    t === 'IMPROVISASI' ||
    t === 'IMPROVEMENT'
  ) {
    return '005';
  }
  return '006';
}

const pad = (n: number) => String(n).padStart(2, '0');

function splitDateTime(value?: string | null): { date: string; time: string } {
  if (!value) return { date: '', time: '' };
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return { date: String(value), time: '' };
  return {
    date: `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()}`,
    time: `${pad(d.getHours())}:${pad(d.getMinutes())}`
  };
}

function plainDateTime(value?: string | null): { date: string; time: string } {
  const r = splitDateTime(value);
  if (!r.date) return r;
  return {
    date: new Date(value as string).toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'long',
      year: 'numeric'
    }),
    time: r.time
  };
}

const s = (v: any): string => (v === null || v === undefined ? '' : String(v));

/**
 * toDocModel memetakan data pengajuan (flat JSON dari API) ke DocModel.
 * `overrides` dipakai halaman WO publik untuk menambal data dari Work Order.
 */
export function toDocModel(
  data: any,
  overrides?: Partial<DocModel>
): DocModel {
  if (!data) {
    const base: DocModel = {
      variant: '006' as DocVariant,
      documentNo: DOC_INFO['006'].no,
      title: DOC_INFO['006'].title,
      validDate: DOC_VALID_DATE,
      area: DOC_AREA,
      workNo: '',
      date: '',
      time: '',
      line: '',
      product: '',
      machine: '',
      machineNo: '',
      description: '',
      requesterName: '',
      requesterPosition: '',
      requesterBossName: '',
      requesterBossPosition: '',
      startedDate: '',
      startedTime: '',
      issue: '',
      rootCause: '',
      action: '',
      parts: [] as DocPart[],
      completedDate: '',
      completedTime: '',
      closedDate: '',
      closedTime: '',
      executorName: '',
      executorPosition: '',
      executorBossName: '',
      executorBossPosition: '',
      requesterNote: '',
      executorNote: '',
      suggestedAction: '',
      actionPlan: '',
      planDate: '',
      planTime: '',
      workResult: '',
      duration: '',
      openClose: 'OPEN'
    };
    return overrides ? { ...base, ...overrides } : base;
  }

  const variant = variantForType(data.type);
  const info = DOC_INFO[variant];
  const created = plainDateTime(data.createdAt);
  const started = splitDateTime(data.startedAt);
  const completed = splitDateTime(data.completedAt || data.woCompletedOn);
  const closed = splitDateTime(data.closedAt);

  const description =
    data.symptoms && !data.description
      ? s(data.symptoms)
      : data.symptoms
      ? `${s(data.description)}\n\n${s(data.symptoms)}`
      : s(data.description);

  const parts: DocPart[] = (data.materialParts || []).map((p: any) => ({
    item: s(p.name),
    spec: s(p.spec),
    qty: `${s(p.quantity)}${p.unit ? ` ${s(p.unit)}` : ''}`,
    partNumber: s(p.partNumber),
    note: s(p.note)
  }));
  if (data.materialNeeds) {
    parts.push({
      item: 'Material lain',
      spec: s(data.materialNeeds),
      qty: '',
      partNumber: '',
      note: 'di luar stok'
    });
  }

  const workNo =
    s(data.workOrderNo) ||
    (data.workOrderId ? `WO-${data.workOrderId}` : '') ||
    s(data.customId);

  return {
    variant,
    documentNo: info.no,
    title: info.title,
    validDate: info.valid,
    area: DOC_AREA,
    workNo,
    date: created.date,
    time: created.time,
    line: s(data.lineName),
    product: s(data.product),
    machine: s(data.assetName),
    machineNo: s(data.machineNo),
    description,
    requesterName: s(data.requesterName),
    requesterPosition: s(data.requesterPosition || data.requesterDept),
    requesterBossName: s(data.requesterBossName),
    requesterBossPosition: s(data.requesterBossPosition),
    startedDate: started.date,
    startedTime: started.time,
    issue: s(data.issue),
    rootCause: s(data.rootCause),
    action: s(data.actionTaken || data.actionPlan || data.completionNotes),
    parts,
    completedDate: completed.date,
    completedTime: completed.time,
    closedDate: closed.date,
    closedTime: closed.time,
    executorName: s(data.executorName),
    executorPosition: s(data.executorPosition),
    executorBossName: s(data.executorBossName),
    executorBossPosition: s(data.executorBossPosition),
    requesterSign: data.requesterSign || undefined,
    requesterBossSign: data.requesterBossSign || undefined,
    executorSign: data.executorSign || data.woSignature || undefined,
    executorBossSign: data.executorBossSign || undefined,
    requesterNote: s(data.note),
    executorNote: s(data.feedback),
    isDraft: data.status === 'DIAJUKAN' || data.status === 'DIVERIFIKASI',
    suggestedAction: s(data.suggestedAction),
    actionPlan: s(data.actionPlan),
    planDate: plainDateTime(data.estimateDate).date || s(data.estimateDate),
    planTime: s(data.planTime),
    workResult: s(data.completionNotes || data.actionTaken),
    duration:
      data.workTimeMinutes != null
        ? `${data.workTimeMinutes} menit`
        : data.estimateDuration != null
        ? `${data.estimateDuration} menit`
        : '',
    openClose:
      data.status === 'DITUTUP' || data.status === 'SELESAI'
        ? 'CLOSE'
        : 'OPEN',
    ...overrides
  };
}

/* ------------------------------------------------------------------ */
/* Gaya — disalin dari HTML FRM/ENG/005                                */
/* ------------------------------------------------------------------ */

const css = `
.ds-sheet{width:796px;background:#fff;color:#000;
  font-family:Calibri,Carlito,Arial,sans-serif;font-size:13px;box-sizing:border-box}
.ds-sheet *{box-sizing:border-box}
.ds-f{border-top:1px solid #000;border-left:1px solid #000}
.ds-r{display:grid}
.ds-c{border-right:1px solid #000;border-bottom:1px solid #000;min-width:0;min-height:22px;
  display:flex;align-items:center;justify-content:center;text-align:center;line-height:1.1;
  word-break:break-word}
.ds-l{background:#ececec}
.ds-bar{background:#d9d9d9;font-weight:700}
.ds-b{font-weight:700}
.ds-ul{text-decoration:underline}
.ds-v{justify-content:flex-start;text-align:left;padding:0 4px;font-weight:600;white-space:pre-wrap}
.ds-top{align-items:flex-start;justify-content:flex-start;text-align:left;padding:1px 3px;flex-direction:column}
.ds-top .ds-body{flex:1;width:100%;padding:2px 3px 2px 0;font-weight:600;white-space:pre-wrap;text-align:left}
.ds-note{font-style:italic;font-weight:700;background:#d9d9d9}
.ds-empty{color:#999;font-style:italic;font-weight:400}
.ds-logo{flex-direction:column;color:#7a1f24;font-family:Georgia,"Times New Roman",serif;line-height:.95}
.ds-logo .box{border:1px solid #7a1f24;padding:4px 8px;letter-spacing:1px;font-size:15px;text-align:center;position:relative}
.ds-logo .pt{position:absolute;left:3px;top:-1px;font:700 6px Arial}
.ds-logo b{font-weight:400;font-size:19px;display:block}
.ds-sign img{max-height:60px;max-width:100%;display:block}
.ds-print-btn{display:inline-flex;align-items:center;gap:6px;margin:0 0 12px;
  padding:9px 14px;border:0;border-radius:8px;background:#2563eb;color:#fff;
  font-weight:600;font-size:14px;cursor:pointer}
@media print{
  @page{size:A4 portrait;margin:0}
  html,body{margin:0 !important;padding:0 !important;background:#fff !important}
  .ds-noprint{display:none !important}
  .ds-sheet{
    width:796px !important;
    max-width:796px !important;
    margin:6mm auto !important;
    zoom:0.92 !important;
    box-shadow:none !important;
  }
  .ds-bar,.ds-l,.ds-note{-webkit-print-color-adjust:exact;print-color-adjust:exact}
}
`;

/* ------------------------------------------------------------------ */
/* Potongan kecil                                                      */
/* ------------------------------------------------------------------ */

type CProps = { cls?: string; sx?: React.CSSProperties; children?: React.ReactNode };

function C({ cls = '', sx, children }: CProps) {
  return (
    <div className={`ds-c ${cls}`} style={sx}>
      {children}
    </div>
  );
}

function Row({ cols, rows, children }: { cols: string; rows?: string; children?: React.ReactNode }) {
  return (
    <div className="ds-r" style={{ gridTemplateColumns: cols, gridTemplateRows: rows }}>
      {children}
    </div>
  );
}

/** Baris: label (116px) + isi. */
function Field({ label, value }: { label: string; value: string }) {
  return (
    <Row cols="116px 1fr">
      <C cls="ds-l">{label}</C>
      <C cls="ds-v">{value}</C>
    </Row>
  );
}

/** Kotak teks berjudul bergaris bawah (Deskripsi, Issue, dst). */
function TextBox({ title, value, minHeight }: { title: string; value: string; minHeight: number }) {
  return (
    <C cls="ds-top" sx={{ minHeight, alignItems: 'stretch' }}>
      <span className="ds-ul">{title}</span>
      <div className="ds-body">{value}</div>
    </C>
  );
}

function Bar({ children }: { children?: React.ReactNode }) {
  return <C cls="ds-bar" sx={{ display: 'flex' }}>{children}</C>;
}

function PartsTable({ parts }: { parts: DocPart[] }) {
  const rows = [...parts];
  while (rows.length < 5) rows.push({ item: '', spec: '', qty: '', partNumber: '', note: '' });
  const cols = '40px 232px 153px 53px 158px 160px';
  return (
    <>
      <C cls="ds-top" sx={{ height: 20, justifyContent: 'center', alignItems: 'center' }}>
        <span className="ds-ul">Sparepart &amp; Material :</span>
      </C>
      <Row cols={cols} rows="22px">
        <C sx={{ justifyContent: 'flex-start', paddingLeft: 3 }}>No</C>
        <C>Item</C>
        <C>Spesifikasi</C>
        <C>Qty</C>
        <C>Nomor Part</C>
        <C>Keterangan</C>
      </Row>
      {rows.slice(0, 8).map((p, i) => (
        <Row key={i} cols={cols}>
          <C sx={{ justifyContent: 'flex-start', paddingLeft: 3 }}>{i + 1}</C>
          <C cls="ds-v">{p.item}</C>
          <C cls="ds-v">{p.spec}</C>
          <C cls="ds-v" sx={{ justifyContent: 'center', textAlign: 'center' }}>{p.qty}</C>
          <C cls="ds-v">{p.partNumber}</C>
          <C cls="ds-v">{p.note}</C>
        </Row>
      ))}
    </>
  );
}

/** Blok tanda tangan: Pemohon/Atasan Pemohon atau Pelaksana/Atasan Pelaksana. */
function SignBlock(props: {
  left: string;
  right: string;
  leftName: string;
  rightName: string;
  leftPos: string;
  rightPos: string;
  leftSign?: string;
  rightSign?: string;
  note: string;
}) {
  return (
    <Row cols="61px 158px 51px 153px 373px" rows="22px 66px 22px 22px">
      <C cls="ds-bar" sx={{ gridColumn: '1/3', fontWeight: 400 }}>{props.left}</C>
      <C cls="ds-bar" sx={{ gridColumn: '3/5', fontWeight: 400 }}>{props.right}</C>
      <C cls="ds-top" sx={{ gridColumn: 5, gridRow: '1/5', alignItems: 'stretch' }}>
        <span className="ds-ul">Catatan :</span>
        <div className="ds-body">{props.note}</div>
      </C>
      <C cls="ds-sign" sx={{ gridColumn: '1/3' }}>
        {props.leftSign ? <img src={props.leftSign} alt="Tanda tangan" /> : null}
      </C>
      <C cls="ds-sign" sx={{ gridColumn: '3/5' }}>
        {props.rightSign ? <img src={props.rightSign} alt="Tanda tangan" /> : null}
      </C>
      <C cls="ds-l">Nama</C>
      <C cls="ds-v">{props.leftName}</C>
      <C cls="ds-l">Nama</C>
      <C cls="ds-v">{props.rightName}</C>
      <C cls="ds-l">Posisi</C>
      <C cls="ds-v">{props.leftPos}</C>
      <C cls="ds-l">Posisi</C>
      <C cls="ds-v">{props.rightPos}</C>
    </Row>
  );
}

function RequesterBlock({ doc }: { doc: DocModel }) {
  return (
    <SignBlock
      left="Pemohon"
      right="Atasan Pemohon"
      leftName={doc.requesterName}
      rightName={doc.requesterBossName}
      leftPos={doc.requesterPosition}
      rightPos={doc.requesterBossPosition}
      leftSign={doc.requesterSign}
      rightSign={doc.requesterBossSign}
      note={doc.requesterNote}
    />
  );
}

function ExecutorBlock({ doc }: { doc: DocModel }) {
  return (
    <SignBlock
      left="Pelaksana"
      right="Atasan Pelaksana"
      leftName={doc.executorName}
      rightName={doc.executorBossName}
      leftPos={doc.executorPosition}
      rightPos={doc.executorBossPosition}
      leftSign={doc.executorSign}
      rightSign={doc.executorBossSign}
      note={doc.executorNote}
    />
  );
}

/** Blok tanda tangan FRM/ENG07/00: Pelaksana | Atasan Pelaksana | Pemohon | Catatan. */
function TripleSignBlock({ doc }: { doc: DocModel }) {
  return (
    <Row
      cols="61px 143px 51px 143px 51px 143px 204px"
      rows="22px 66px 22px 22px"
    >
      <C cls="ds-bar" sx={{ gridColumn: '1/3', gridRow: 1, fontWeight: 400 }}>
        Pelaksana
      </C>
      <C cls="ds-bar" sx={{ gridColumn: '3/5', gridRow: 1, fontWeight: 400 }}>
        Atasan Pelaksana
      </C>
      <C cls="ds-bar" sx={{ gridColumn: '5/7', gridRow: 1, fontWeight: 400 }}>
        Pemohon
      </C>
      <C cls="ds-top" sx={{ gridColumn: 7, gridRow: '1/5', alignItems: 'stretch' }}>
        <span className="ds-ul">Catatan :</span>
        <div className="ds-body">{doc.executorNote}</div>
      </C>
      <C cls="ds-sign" sx={{ gridColumn: '1/3', gridRow: 2 }}>
        {doc.executorSign ? <img src={doc.executorSign} alt="Tanda tangan" /> : null}
      </C>
      <C cls="ds-sign" sx={{ gridColumn: '3/5', gridRow: 2 }}>
        {doc.executorBossSign ? <img src={doc.executorBossSign} alt="Tanda tangan" /> : null}
      </C>
      <C cls="ds-sign" sx={{ gridColumn: '5/7', gridRow: 2 }}>
        {doc.requesterSign ? <img src={doc.requesterSign} alt="Tanda tangan" /> : null}
      </C>
      <C cls="ds-l" sx={{ gridColumn: 1, gridRow: 3 }}>Nama</C>
      <C cls="ds-v" sx={{ gridColumn: 2, gridRow: 3 }}>{doc.executorName}</C>
      <C cls="ds-l" sx={{ gridColumn: 3, gridRow: 3 }}>Nama</C>
      <C cls="ds-v" sx={{ gridColumn: 4, gridRow: 3 }}>{doc.executorBossName}</C>
      <C cls="ds-l" sx={{ gridColumn: 5, gridRow: 3 }}>Nama</C>
      <C cls="ds-v" sx={{ gridColumn: 6, gridRow: 3 }}>{doc.requesterName}</C>
      <C cls="ds-l" sx={{ gridColumn: 1, gridRow: 4 }}>Posisi</C>
      <C cls="ds-v" sx={{ gridColumn: 2, gridRow: 4 }}>{doc.executorPosition}</C>
      <C cls="ds-l" sx={{ gridColumn: 3, gridRow: 4 }}>Posisi</C>
      <C cls="ds-v" sx={{ gridColumn: 4, gridRow: 4 }}>{doc.executorBossPosition}</C>
      <C cls="ds-l" sx={{ gridColumn: 5, gridRow: 4 }}>Posisi</C>
      <C cls="ds-v" sx={{ gridColumn: 6, gridRow: 4 }}>{doc.requesterPosition}</C>
    </Row>
  );
}

function Header({ doc }: { doc: DocModel }) {
  return (
    <>
      <Row cols="116px 361px 159px 159px" rows="repeat(4,22px)">
        <C cls="ds-logo" sx={{ gridRow: '1/5' }}>
          <div className="box">
            <span className="pt">PT</span>
            <b>PESTA</b>
            <b>PORA</b>
            <b>ABADI</b>
          </div>
        </C>
        <C
          sx={{
            gridRow: '1/5',
            flexDirection: 'column',
            justifyContent: 'space-between',
            padding: '6px 0 14px'
          }}
        >
          <span style={{ fontSize: 14, marginTop: 6 }}>FORMULIR</span>
          <span className="ds-b" style={{ fontSize: 14 }}>{doc.title}</span>
        </C>
        <C>DEPARTEMEN</C>
        <C>ENGINEERING</C>
        <C>NOMOR DOKUMEN</C>
        <C>{doc.documentNo}</C>
        <C>TANGGAL BERLAKU</C>
        <C>{doc.validDate}</C>
        <C>AREA PENERAPAN</C>
        <C>{doc.area}</C>
      </Row>

      <Row cols="116px 361px 319px">
        <C cls="ds-b" sx={{ justifyContent: 'flex-start', paddingLeft: 3 }}>No. Pekerjaan *</C>
        <C cls="ds-v" sx={{ justifyContent: 'center', textAlign: 'center' }}>
          {doc.workNo}
        </C>
        <C cls="ds-note">* Diisi oleh Admin Engineering</C>
      </Row>
    </>
  );
}

/* ------------------------------------------------------------------ */
/* Isi per varian                                                      */
/* ------------------------------------------------------------------ */

function CorrectiveBody({ doc }: { doc: DocModel }) {
  return (
    <>
      <Bar>REQUEST</Bar>
      <Field label="Tanggal" value={doc.date} />
      <Field label="Waktu" value={doc.time} />
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Line</C>
        <C cls="ds-v">{doc.line}</C>
        <C cls="ds-l">Product</C>
        <C cls="ds-v">{doc.product}</C>
      </Row>
      <Field label="Mesin" value={doc.machine} />
      <Field label="Nomor Mesin" value={doc.machineNo} />
      <TextBox title="Deskripsi Trouble & Kronologi :" value={doc.description} minHeight={134} />

      <RequesterBlock doc={doc} />

      <Bar>RESPONS</Bar>
      <Field label="Mulai Tanggal" value={doc.startedDate} />
      <Field label="Mulai Waktu" value={doc.startedTime} />
      <TextBox title="Issue :" value={doc.issue} minHeight={44} />
      <TextBox title="Root Cause :" value={doc.rootCause} minHeight={66} />
      <TextBox title="Action :" value={doc.action} minHeight={67} />

      <PartsTable parts={doc.parts} />

      <Field label="Selesai Tanggal" value={doc.completedDate} />
      <Field label="Selesai Waktu" value={doc.completedTime} />
      <Field label="Close Tanggal" value={doc.closedDate} />
      <Field label="Close Waktu" value={doc.closedTime} />

      <ExecutorBlock doc={doc} />
    </>
  );
}

function SupportBody({ doc }: { doc: DocModel }) {
  return (
    <>
      <Bar>REQUEST</Bar>
      <Field label="Tanggal" value={doc.date} />
      <Field label="Waktu" value={doc.time} />
      <TextBox title="Deskripsi Request :" value={doc.description} minHeight={155} />

      <RequesterBlock doc={doc} />

      <Bar>RESPONS</Bar>
      <Field label="Mulai Tanggal" value={doc.startedDate} />
      <Field label="Mulai Waktu" value={doc.startedTime} />
      <TextBox title="Deskripsi Action :" value={doc.action} minHeight={110} />

      <PartsTable parts={doc.parts} />

      <Field label="Selesai Tanggal" value={doc.completedDate} />
      <Field label="Selesai Waktu" value={doc.completedTime} />

      <ExecutorBlock doc={doc} />
    </>
  );
}

function PreventiveBody({ doc }: { doc: DocModel }) {
  const strike = (active: boolean): React.CSSProperties => ({
    textDecoration: active ? 'line-through' : 'none',
    fontWeight: 700,
    padding: '0 6px'
  });
  return (
    <>
      <Bar>REQUEST</Bar>
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Tanggal</C>
        <C cls="ds-v">{doc.date}</C>
        <C cls="ds-l">Mesin</C>
        <C cls="ds-v">{doc.machine}</C>
      </Row>
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Waktu</C>
        <C cls="ds-v">{doc.time}</C>
        <C cls="ds-l">Nomor Mesin</C>
        <C cls="ds-v">{doc.machineNo}</C>
      </Row>
      <TextBox
        title="Deskripsi Kondisi & Kronologi :"
        value={doc.description}
        minHeight={66}
      />
      <TextBox
        title="Saran Preventive Action :"
        value={doc.suggestedAction}
        minHeight={44}
      />

      <RequesterBlock doc={doc} />

      <Bar>RESPONS &amp; VERIFIKASI</Bar>
      <TextBox title="Issue :" value={doc.issue} minHeight={44} />
      <TextBox title="Root Cause :" value={doc.rootCause} minHeight={66} />
      <TextBox title="Action Plan:" value={doc.actionPlan} minHeight={66} />
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Plan Tanggal</C>
        <C cls="ds-v">{doc.planDate}</C>
        <C cls="ds-l">Plan Waktu</C>
        <C cls="ds-v">{doc.planTime}</C>
      </Row>

      <PartsTable parts={doc.parts} />

      <TextBox
        title="Deskripsi Pengerjaan & Hasil :"
        value={doc.workResult}
        minHeight={88}
      />
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Mulai Tanggal</C>
        <C cls="ds-v">{doc.startedDate}</C>
        <C cls="ds-l">Selesai Tanggal</C>
        <C cls="ds-v">{doc.completedDate}</C>
      </Row>
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Mulai Waktu</C>
        <C cls="ds-v">{doc.startedTime}</C>
        <C cls="ds-l">Selesai Waktu</C>
        <C cls="ds-v">{doc.completedTime}</C>
      </Row>
      <Row cols="116px 1fr 116px 1fr">
        <C cls="ds-l">Durasi Kerja</C>
        <C cls="ds-v">{doc.duration}</C>
        <C cls="ds-l">Status (Coret Salah Satu)</C>
        <C cls="ds-v" sx={{ justifyContent: 'space-around' }}>
          <span style={strike(doc.openClose !== 'OPEN')}>OPEN</span>
          <span style={strike(doc.openClose !== 'CLOSE')}>CLOSE</span>
        </C>
      </Row>

      <TripleSignBlock doc={doc} />
    </>
  );
}

/* ------------------------------------------------------------------ */
/* Komponen utama                                                      */
/* ------------------------------------------------------------------ */

const SHEET_W = 796;

export default function DocumentSheet({
  doc,
  showPrint = false
}: {
  doc: DocModel;
  showPrint?: boolean;
}) {
  const wrap = useRef<HTMLDivElement>(null);
  const [zoom, setZoom] = useState(1);

  // Skala otomatis di layar kecil (sama seperti fit() pada HTML).
  useLayoutEffect(() => {
    const fit = () => {
      const w = wrap.current?.clientWidth || window.innerWidth;
      setZoom(Math.min(1, w / SHEET_W));
    };
    fit();
    window.addEventListener('resize', fit);
    return () => window.removeEventListener('resize', fit);
  }, []);

  return (
    <div ref={wrap}>
      <style>{css}</style>
      {showPrint && (
        <button className="ds-print-btn ds-noprint" onClick={() => window.print()}>
          🖨 Cetak / Print A4
        </button>
      )}
      <div className="ds-sheet" style={{ zoom, margin: '0 auto' }}>
        <div className="ds-f">
          <Header doc={doc} />
          {doc.variant === '005' ? (
            <CorrectiveBody doc={doc} />
          ) : doc.variant === '007' ? (
            <PreventiveBody doc={doc} />
          ) : (
            <SupportBody doc={doc} />
          )}
        </div>
      </div>
    </div>
  );
}