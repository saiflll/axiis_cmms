import { useContext, useEffect } from 'react';
import { TitleContext } from 'src/contexts/TitleContext';

/**
 * Set judul halaman sekali saat mount.
 *
 * Sebelumnya tiap halaman menulis:
 *   const { setTitle } = useContext(TitleContext);
 *   useEffect(() => { setTitle('...'); }, []);
 *
 * Pakai:
 *   useTitle('Laporan Harian');
 */
export function useTitle(title: string): void {
  const { setTitle } = useContext(TitleContext);

  useEffect(() => {
    setTitle(title);
  }, [setTitle, title]);
}

export default useTitle;
