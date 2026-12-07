import { useCallback, useEffect, useState } from 'react';
import api from 'src/utils/api';

export interface SearchParams {
  page?: number;
  pageSize?: number;
  [key: string]: unknown;
}

export interface SearchResult<T> {
  rows: T[];
  total: number;
  loading: boolean;
  reload: () => Promise<void>;
  setRows: React.Dispatch<React.SetStateAction<T[]>>;
}

/**
 * Hook generik untuk endpoint `POST <resource>/search`.
 *
 * Menggantikan pola berulang di ~19 halaman:
 *   const [rows, setRows] = useState([]);
 *   const [loading, setLoading] = useState(false);
 *   const load = useCallback(async () => {
 *     setLoading(true);
 *     try {
 *       const d = await api.post('x/search', body);
 *       setRows(d.content || []);
 *     } catch { setRows([]); }
 *     finally { setLoading(false); }
 *   }, [deps]);
 *   useEffect(() => { load(); }, [load]);
 *
 * Pakai:
 *   const { rows, loading, reload } = useSearch<Report>('maintenance/daily-reports', { pageSize: 200 });
 */
export function useSearch<T = any>(
  resource: string,
  params?: SearchParams,
  options?: { enabled?: boolean; initialRows?: T[] }
): SearchResult<T> {
  const [rows, setRows] = useState<T[]>(options?.initialRows ?? []);
  const [loading, setLoading] = useState(false);

  const serialize = JSON.stringify(params ?? {});

  const load = useCallback(async () => {
    if (options?.enabled === false) return;
    setLoading(true);
    try {
      const body: SearchParams = {
        page: 1,
        pageSize: 500,
        ...JSON.parse(serialize)
      };
      const d: any = await api.post(`${resource}/search`, body);
      setRows(d?.content ?? []);
    } catch {
      setRows([]);
    } finally {
      setLoading(false);
    }
  }, [resource, serialize, options?.enabled]);

  useEffect(() => {
    load();
  }, [load]);

  return {
    rows,
    total: rows.length,
    loading,
    reload: load,
    setRows
  };
}

export default useSearch;
