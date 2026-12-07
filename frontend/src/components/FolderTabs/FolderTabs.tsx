import {
  Box,
  BoxProps,
  Card,
  CardProps,
  styled,
  Tab,
  TabProps,
  Tabs,
  TabsProps
} from '@mui/material';
import { getFolderTabColors } from './colorTokens';

/**
 * Container pembungkus deretan Folder Tabs dan tombol aksi pendukung.
 * Menjamin koneksi border bawah presisi dengan Card konten di bawahnya.
 */
export const FolderTabsContainer = styled(Box)<BoxProps>(({ theme }) => {
  const colors = getFolderTabColors(theme);

  return {
    position: 'relative',
    display: 'flex',
    alignItems: 'flex-end',
    justifyContent: 'space-between',
    width: '100%',
    borderBottom: `1px solid ${colors.baselineBorderColor}`,
    zIndex: 2,
    marginBottom: '-1px'
  };
});

/**
 * Komponen Tabs bergaya Folder / Attached Tabs.
 * Menghilangkan indikator garis standar MUI dan menyesuaikan tinggi agar presisi.
 */
export const FolderTabs = styled(Tabs)<TabsProps>(({ theme }) => ({
  minHeight: 40,
  height: 40,
  overflow: 'visible',
  '& .MuiTabs-scroller': {
    overflow: 'visible !important'
  },
  '& .MuiTabs-flexContainer': {
    alignItems: 'flex-end'
  },
  '& .MuiTabs-indicator': {
    display: 'none'
  }
}));

/**
 * Item Tab individual dengan gaya Folder / Connected Tab.
 * Tab aktif menyatu langsung ke panel/kartu di bawahnya dengan border bawah terbuka,
 * aksen garis di atas, dan latar belakang yang identik dengan kartu konten.
 */
export const FolderTab = styled(Tab)<TabProps>(({ theme }) => {
  const colors = getFolderTabColors(theme);

  return {
    minHeight: 38,
    height: 38,
    padding: '8px 18px',
    marginRight: 4,
    borderRadius: '8px 8px 0 0',
    fontSize: '0.875rem',
    fontWeight: 500,
    textTransform: 'none',
    letterSpacing: '0.01em',
    position: 'relative',
    bottom: -1,
    transition: 'all 0.15s ease-in-out',

    // Inactive state
    backgroundColor: colors.inactiveTabBackground,
    color: colors.inactiveTabText,
    border: `1px solid ${colors.inactiveTabBorder}`,
    borderBottom: `1px solid ${colors.baselineBorderColor}`,

    '&:hover:not(.Mui-selected):not(.Mui-disabled)': {
      backgroundColor: colors.inactiveTabBackgroundHover,
      color: colors.inactiveTabTextHover,
      borderColor: colors.inactiveTabBorder,
      borderBottomColor: colors.baselineBorderColor
    },

    // Active / Selected state (Connected Folder Tab)
    '&.Mui-selected': {
      backgroundColor: colors.activeTabBackground,
      color: colors.activeTabText,
      fontWeight: 600,
      borderColor: colors.activeTabBorder,
      borderBottom: `1px solid ${colors.activeTabBackground}`,
      zIndex: 3,

      // Top accent bar
      '&::before': {
        content: '""',
        position: 'absolute',
        top: 0,
        left: 0,
        right: 0,
        height: 3,
        backgroundColor: colors.activeTabAccent,
        borderRadius: '8px 8px 0 0'
      }
    },

    // Disabled state
    '&.Mui-disabled': {
      backgroundColor: colors.disabledTabBackground,
      color: colors.disabledTabText,
      borderColor: colors.inactiveTabBorder,
      borderBottomColor: colors.baselineBorderColor,
      cursor: 'not-allowed',
      pointerEvents: 'auto'
    }
  };
});

/**
 * Kartu Konten yang menyambung secara visual dengan FolderTabs di atasnya.
 */
export const FolderTabCard = styled(Card)<CardProps>(({ theme }) => {
  const colors = getFolderTabColors(theme);

  return {
    position: 'relative',
    zIndex: 1,
    backgroundColor: colors.connectedContentBackground,
    border: `1px solid ${colors.baselineBorderColor}`,
    borderRadius: '0 0 8px 8px',
    boxShadow: 'none'
  };
});
