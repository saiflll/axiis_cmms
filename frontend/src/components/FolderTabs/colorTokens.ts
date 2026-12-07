import { Theme } from '@mui/material';

/**
 * Palet Warna Terpadu untuk Folder-Style Tabs (Connected / Attached Tabs).
 * Seluruh nama variabel warna konsisten, deskriptif, dan tanpa static/hardcoded style yang tersebar.
 */
export interface FolderTabColorPalette {
  /** Warna latar belakang tab aktif (harus menyatu dengan kartu konten di bawahnya) */
  activeTabBackground: string;
  /** Warna teks tab aktif */
  activeTabText: string;
  /** Warna border tab aktif (kiri, atas, kanan) */
  activeTabBorder: string;
  /** Garis aksen di bagian atas tab aktif */
  activeTabAccent: string;

  /** Warna latar belakang tab tidak aktif (sedikit tenggelam / recessed) */
  inactiveTabBackground: string;
  /** Warna latar belakang tab tidak aktif saat di-hover */
  inactiveTabBackgroundHover: string;
  /** Warna teks tab tidak aktif */
  inactiveTabText: string;
  /** Warna teks tab tidak aktif saat di-hover */
  inactiveTabTextHover: string;
  /** Warna border tab tidak aktif */
  inactiveTabBorder: string;

  /** Garis pembatas horizontal dasar tempat tab melekat ke kartu/konten */
  baselineBorderColor: string;
  /** Latar belakang area konten/kartu yang tersambung dengan tab */
  connectedContentBackground: string;

  /** Warna latar tab yang disabled */
  disabledTabBackground: string;
  /** Warna teks tab yang disabled */
  disabledTabText: string;
}

/**
 * Menghasilkan palet warna Folder-Style Tabs secara dinamis berdasarkan Theme MUI.
 * Mendukung penuh Light Mode dan Dark Mode.
 */
export const getFolderTabColors = (theme: Theme): FolderTabColorPalette => {
  const isDark = theme.palette.mode === 'dark';

  if (isDark) {
    return {
      activeTabBackground: theme.palette.background.paper || '#1f2023',
      activeTabText: theme.palette.text.primary || '#ffffff',
      activeTabBorder: 'rgba(255, 255, 255, 0.12)',
      activeTabAccent: theme.palette.primary.main || '#5569ff',

      inactiveTabBackground: 'rgba(255, 255, 255, 0.04)',
      inactiveTabBackgroundHover: 'rgba(255, 255, 255, 0.08)',
      inactiveTabText: theme.palette.text.secondary || 'rgba(255, 255, 255, 0.65)',
      inactiveTabTextHover: theme.palette.text.primary || '#ffffff',
      inactiveTabBorder: 'rgba(255, 255, 255, 0.08)',

      baselineBorderColor: 'rgba(255, 255, 255, 0.12)',
      connectedContentBackground: theme.palette.background.paper || '#1f2023',

      disabledTabBackground: 'rgba(255, 255, 255, 0.02)',
      disabledTabText: 'rgba(255, 255, 255, 0.3)'
    };
  }

  // Light Mode
  return {
    activeTabBackground: '#ffffff',
    activeTabText: theme.palette.primary.main || '#172b43',
    activeTabBorder: 'rgba(15, 23, 42, 0.12)',
    activeTabAccent: theme.palette.primary.main || '#2962ff',

    inactiveTabBackground: '#f1f4f8',
    inactiveTabBackgroundHover: '#e6ebf2',
    inactiveTabText: '#5c6a79',
    inactiveTabTextHover: '#172b43',
    inactiveTabBorder: 'rgba(15, 23, 42, 0.08)',

    baselineBorderColor: 'rgba(15, 23, 42, 0.12)',
    connectedContentBackground: '#ffffff',

    disabledTabBackground: '#f8fafc',
    disabledTabText: 'rgba(15, 23, 42, 0.3)'
  };
};
