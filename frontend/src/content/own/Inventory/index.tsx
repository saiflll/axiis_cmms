import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import MultipleTabsLayout from '../components/layout/MultipleTabsLayout';
import { useLocation, useNavigate, useParams } from 'react-router-dom';
import Parts from './Parts';
import PermissionErrorMessage from '../components/feedback/PermissionErrorMessage';
import useAuth from '../../../hooks/useAuth';
import { PermissionEntity } from '../../../models/owns/role';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import { PlanFeature } from '../../../models/owns/subscriptionPlan';
import SplitButton from '../components/controls/SplitButton';
import * as React from 'react';
import useTitle from 'src/hooks/useTitle';

/**
 * Sparepart Management.
 *
 * Halaman ini fokus pada sparepart (part) beserta stoknya. Bundel multi-part
 * ("sets") dihapus karena tidak dipakai di alur mana pun.
 */
const Inventory = () => {
  const { t }: { t: any } = useTranslation();
  const [action, setAction] = useState<() => void>();
  const location = useLocation();
  const { partId } = useParams();
  const navigate = useNavigate();
  const { hasViewPermission, hasCreatePermission, hasFeature } = useAuth();

  useTitle(t('sparepart_management') || 'Sparepart Management');

  const arr = location.pathname.split('/');
  const tabs = [{ value: 'parts', label: t('spareparts') || 'Sparepart' }];
  const minus = partId ? 2 : 1;
  const tabIndex = tabs.findIndex(
    (tab) => tab.value === arr[arr.length - minus]
  );

  if (hasViewPermission(PermissionEntity.PARTS_AND_MULTIPARTS))
    return (
      <MultipleTabsLayout
        basePath={`/app/inventory`}
        tabs={tabs}
        tabIndex={tabIndex}
        title={t('sparepart_management') || 'Sparepart Management'}
        rawAction={
          <SplitButton
            onMainClick={
              hasCreatePermission(PermissionEntity.PARTS_AND_MULTIPARTS)
                ? action
                : null
            }
            startIcon={<AddTwoToneIcon />}
            label={tabs[tabIndex].label}
            menuItems={
              tabIndex === 0 &&
              hasViewPermission(PermissionEntity.SETTINGS) &&
              hasFeature(PlanFeature.IMPORT_CSV)
                ? [
                    {
                      label: t('import_from_spreadsheet'),
                      onClick: () => navigate('/app/imports/parts')
                    }
                  ]
                : []
            }
          />
        }
      >
        {tabIndex === 0 && <Parts setAction={setAction} />}
      </MultipleTabsLayout>
    );
  else return <PermissionErrorMessage message={'no_access_inventory'} />;
};

export default Inventory;
