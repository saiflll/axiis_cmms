import { apiUrl } from 'src/config';

/**
 * Backend menyimpan URL file sebagai path relatif (mis. "/files/12/download").
 * Path tersebut harus diprefix dengan base URL backend, kalau tidak akan
 *menunjuk ke origin frontend dan menghasilkan 404.
 */
export const absoluteFileUrl = (url?: string | null): string => {
  if (!url) return '';
  const trimmed = String(url).trim();
  if (!trimmed) return '';
  if (/^(https?:)?\/\//i.test(trimmed) || trimmed.startsWith('data:')) {
    return trimmed;
  }
  if (trimmed.startsWith('/')) {
    return `${apiUrl}${trimmed.replace(/^\//, '')}`;
  }
  return `${apiUrl}${trimmed}`;
};

/** Sama seperti absoluteFileUrl, tapi untuk thumbnail. */
export const absoluteThumbnailUrl = (url?: string | null): string =>
  absoluteFileUrl(url);
