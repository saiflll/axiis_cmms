/**
 * AXIIS tidak memakai sistem lisensi/subscription: seluruh fitur terbuka.
 * Hook tetap dipertahankan (dan selalu mengembalikan true) agar call site
 * tidak perlu diubah.
 */
export const useLicenseEntitlement = (_entitlement: string): boolean => {
  return true;
};
