import DocumentSheet, { toDocModel } from 'src/content/public/Request/DocumentSheet';

// Preview dokumen pengajuan memakai template kertas yang sama dengan
// halaman publik:
//   CORRECTIVE -> FRM/ENG/005 (Request Corrective Maintenance)
//   lainnya    -> FRM/ENG/006 (Request Support Technical)
// Semua tanda tangan yang tersimpan ikut ditampilkan.
export default function DocumentPreview({ data }: { data: any }) {
  return <DocumentSheet doc={toDocModel(data)} />;
}
