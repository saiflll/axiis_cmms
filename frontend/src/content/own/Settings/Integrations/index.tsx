import { Box, Grid } from '@mui/material';
import {
  FolderTab,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';
import { useTranslation } from 'react-i18next';
import { ChangeEvent, useState } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import KeyIcon from '@mui/icons-material/Key';
import LeakAddIcon from '@mui/icons-material/LeakAdd';
import Connectors from './Connectors';
import { PlanFeature } from '../../../../models/owns/subscriptionPlan';
import FeatureErrorMessage from '../../components/feedback/FeatureErrorMessage';
import useAuth from '../../../../hooks/useAuth';
import { useLicenseEntitlement } from '../../../../hooks/useLicenseEntitlement';

function IntegrationsLayout() {
  const { t }: { t: any } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const { hasFeature } = useAuth();
  const hasAPIEntitlement = useLicenseEntitlement('API_ACCESS');

  const tabs = [
    {
      value: 'api-keys',
      label: t('api_keys'),
      icon: <KeyIcon />
    }
  ];

  // Determine active tab from URL
  const pathSegments = location.pathname.split('/');
  const currentTab = pathSegments[pathSegments.length - 1] || 'api-keys';
  const isValidTab = tabs.some((tab) => tab.value === currentTab);
  const activeTab = isValidTab ? currentTab : 'api-keys';

  const handleTabsChange = (_event: ChangeEvent<{}>, value: string): void => {
    navigate(`/app/settings/integrations/${value}`);
  };

  if (!hasFeature(PlanFeature.API_ACCESS) || !hasAPIEntitlement) {
    return <FeatureErrorMessage message={'upgrade_api'} />;
  }

  return (
    <Grid item xs={12}>
      <Box p={2.5}>
        <Box>
          <FolderTabsContainer sx={{ mb: 2 }}>
            <FolderTabs
              onChange={handleTabsChange}
              value={activeTab}
              variant="scrollable"
              scrollButtons="auto"
            >
              {tabs.map((tab) => (
                <FolderTab
                  key={tab.value}
                  icon={tab.icon}
                  iconPosition="start"
                  label={tab.label}
                  value={tab.value}
                />
              ))}
            </FolderTabs>
          </FolderTabsContainer>
          <Box>
            <Outlet />
          </Box>
        </Box>
      </Box>
    </Grid>
  );
}

export default IntegrationsLayout;
