import { Box } from '@mui/material';

// PartPriceColumn: definisi kolom "Harga" untuk datagrid list part.
// Cara pakai — di Parts.tsx, tambahkan setelah kolom 'quantity':
//
//   import { partPriceColumn } from './PartPriceColumn'; // sesuaikan path
//   const columns: CustomDatagridColumn2<Part>[] = [
//     ...kolom yang ada...,
//     partPriceColumn(columnHelper, getFormattedCurrency),
//   ];
//
// Harga diformat Rp via getFormattedCurrency (sudah ada di CompanySettingsContext).
// Warna merah muda bila harga 0 / belum diisi.

export function partPriceColumn(columnHelper: any, getFormattedCurrency: (v: any) => string) {
  return columnHelper.accessor('cost', {
    id: 'cost',
    header: () => 'Harga',
    cell: (info: any) => {
      const cost = info.getValue();
      const display = cost ? getFormattedCurrency(cost) : '-';
      return (
        <Box
          sx={{
            fontWeight: 600,
            color: !cost ? 'text.disabled' : 'inherit'
          }}
        >
          {display}
        </Box>
      );
    },
    size: 140
  });
}

// Format fallback bila getFormattedCurrency tidak tersedia (Rp id-ID).
export function formatRp(value: number | null | undefined): string {
  if (value == null || isNaN(Number(value))) return '-';
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0
  }).format(Number(value));
}
