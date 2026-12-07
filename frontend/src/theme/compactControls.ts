/**
 * Design token kontrol ringkas (compact controls).
 *
 * Standar UI untuk tombol/search/filter toolbar di folder-tab header:
 * tinggi 34px, radius 1.5, font 12.5px, text-transform none.
 * Semua kontrol ringkas HARUS memakai token ini — jangan duplikasi inline `sx`.
 */

export const COMPACT_HEIGHT = 34;

export const compactButtonSx = {
  height: 34,
  borderRadius: 1.5,
  textTransform: 'none',
  fontWeight: 600,
  fontSize: 12.5,
  whiteSpace: 'nowrap'
} as const;

export const compactIconButtonSx = {
  height: 34,
  width: 34,
  borderRadius: 1.5,
  border: 1,
  borderColor: 'divider'
} as const;

export const compactTextFieldSx = {
  '& .MuiInputBase-root': {
    height: 34,
    fontSize: 13,
    borderRadius: 1.5,
    bgcolor: 'background.paper'
  }
} as const;

export const compactIconButtonSxNoBorder = {
  height: 34,
  borderRadius: 1.5
} as const;

export default {
  COMPACT_HEIGHT,
  compactButtonSx,
  compactIconButtonSx,
  compactIconButtonSxNoBorder,
  compactTextFieldSx
};
