import { useState } from 'react';
import { Box, Stack, Typography } from '@mui/material';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import PrecisionManufacturingTwoToneIcon from '@mui/icons-material/PrecisionManufacturingTwoTone';
import HandymanTwoToneIcon from '@mui/icons-material/HandymanTwoTone';
import Inventory2TwoToneIcon from '@mui/icons-material/Inventory2TwoTone';
import { useTranslation } from 'react-i18next';
import Assets from './index';
import Parts from '../Inventory/Parts';
import MachineryStatus from '../MachineryStatus';

/**
 * Asset Hub — satu halaman untuk tiga jenis inventaris:
 *   1. Machine  — mesin (dulu /app/assets) + status mesin (Machinery Status)
 *   2. Tool     — alat/peralatan (aset dengan jenis TOOL)
 *   3. Sparepart— sparepart (dipakai di mesin & tool)
 *
 * Toolkit, machine, maupun sparepart sama-sama punya relasi sparepart,
 * sehingga ketiganya bisa dipantau dari satu tempat.
 */
export default function AssetHub() {
  const { t }: { t: any } = useTranslation();
  const [tab, setTab] = useState(0);
  const [headerSlot, setHeaderSlot] = useState<HTMLElement | null>(null);

  return (
    <Box sx={{ px: { xs: 2, md: 3 }, pt: { xs: 2, md: 2.5 }, maxWidth: 1800, mx: 'auto' }}>
      <FolderTabsContainer
        sx={{ mb: tab === 2 ? 2 : 0, flexWrap: 'wrap', rowGap: 1 }}
      >
        <FolderTabs
          value={tab}
          onChange={(_, v) => setTab(v)}
          variant="scrollable"
          scrollButtons="auto"
          allowScrollButtonsMobile
        >
          <FolderTab
            icon={<PrecisionManufacturingTwoToneIcon sx={{ fontSize: 18, mr: 0.75 }} />}
            iconPosition="start"
            label={t('machines') || 'Machine'}
            value={0}
          />
          <FolderTab
            icon={<HandymanTwoToneIcon sx={{ fontSize: 18, mr: 0.75 }} />}
            iconPosition="start"
            label={t('tools') || 'Tool'}
            value={1}
          />
          <FolderTab
            icon={<Inventory2TwoToneIcon sx={{ fontSize: 18, mr: 0.75 }} />}
            iconPosition="start"
            label={t('spareparts') || 'Sparepart'}
            value={2}
          />
        </FolderTabs>
        {tab !== 2 && (
          <Box
            ref={setHeaderSlot}
            sx={{
              display: 'flex',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: 1,
              pb: 0.75,
              width: { xs: '100%', md: 'auto' },
              justifyContent: { xs: 'flex-start', md: 'flex-end' }
            }}
          />
        )}
      </FolderTabsContainer>

      {tab === 0 && <Assets assetType="MACHINE" headerSlot={headerSlot} />}
      {tab === 1 && <Assets assetType="TOOL" headerSlot={headerSlot} />}
      {tab === 2 && <Parts embedded setAction={() => () => {}} />}
    </Box>
  );
}
