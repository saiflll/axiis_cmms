import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import api from 'src/utils/api';
import DocumentSheet, { toDocModel } from 'src/content/public/Request/DocumentSheet';

/** Halaman dokumen Work Order publik.
 *  Route: /t/:token
 *  Token = work_order.public_token (UUID) atau public_request.uuid.
 *  Tidak butuh login.
 */
export default function PublicWorkOrderPage() {
  const { token } = useParams<{ token: string }>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [doc, setDoc] = useState<any>(null);

  useEffect(() => {
    if (!token) return;
    api
      .get(`public/work-orders/${token}`)
      .then((d: any) => {
        setDoc(d);
      })
      .catch((e: any) => {
        setError(e.message || 'Dokumen tidak ditemukan.');
      })
      .finally(() => setLoading(false));
  }, [token]);

  if (loading) {
    return (
      <div style={{ textAlign: 'center', marginTop: 80, fontFamily: 'sans-serif' }}>
        <p>Memuat dokumen…</p>
      </div>
    );
  }

  if (error || !doc) {
    return (
      <div style={{ textAlign: 'center', marginTop: 80, fontFamily: 'sans-serif', color: '#dc2626' }}>
        <p>{error || 'Dokumen tidak ditemukan.'}</p>
      </div>
    );
  }

  // Dokumen WO: data Work Order + data Request (bila ada).
  // toDocModel menerima data request, lalu kita tambal info WO dari root.
  const requestData = doc.request || {};
  const docModel = toDocModel(
    { ...requestData, type: doc.type || requestData.type },
    {
      workNo: doc.woNo,
      executorName: doc.executorName || requestData.executorName,
      executorPosition: doc.executorPosition || requestData.executorPosition,
      executorSign: doc.woSignature || requestData.executorSign
    }
  );

  return (
    <div style={{ background: '#f4f5f7', minHeight: '100vh', padding: '20px 0' }}>
      <div style={{ maxWidth: 860, margin: '0 auto' }}>
        <DocumentSheet doc={docModel} showPrint />
      </div>
    </div>
  );
}
