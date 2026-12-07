import { ChangeEvent, ReactNode } from 'react';
import { Helmet } from 'react-helmet-async';
import AddTwoToneIcon from '@mui/icons-material/AddTwoTone';
import { Box, Button, Stack } from '@mui/material';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { compactButtonSx } from 'src/theme/compactControls';
import EditTwoToneIcon from '@mui/icons-material/EditTwoTone';
import {
  FolderTab,
  FolderTabCard,
  FolderTabs,
  FolderTabsContainer
} from 'src/components/FolderTabs';

interface SettingsLayoutProps {
  children?: ReactNode;
  tabs: { value: string; label: string }[];
  basePath: string;
  title: string;
  tabIndex: number;
  action?: () => void;
  secondAction?: () => void;
  actionTitle?: string;
  secondActionTitle?: string;
  secondActionIcon?: ReactNode;
  editAction?: boolean;
  rawAction?: ReactNode;
  rightSlot?: ReactNode;
  withoutCard?: boolean;
}

function MultipleTabsLayout(props: SettingsLayoutProps) {
  const {
    children,
    tabIndex,
    title,
    tabs,
    basePath,
    action,
    actionTitle,
    withoutCard,
    editAction,
    secondAction,
    secondActionTitle,
    secondActionIcon,
    rawAction,
    rightSlot
  } = props;
  const { t }: { t: any } = useTranslation();
  const navigate = useNavigate();
  const currentTab = tabs[tabIndex].value;

  const handleTabsChange = (_event: ChangeEvent<{}>, value: string): void => {
    navigate(`${basePath}/${value}`);
  };

  return (
    <Box mt={1}>
      <Helmet>
        <title>{title}</title>
      </Helmet>
      <Box sx={{ px: { xs: 2, md: 3 } }}>
        <FolderTabsContainer sx={{ mb: 0, flexWrap: 'wrap', rowGap: 1 }}>
          <FolderTabs
            onChange={handleTabsChange}
            value={currentTab}
            variant="scrollable"
            scrollButtons="auto"
          >
            {tabs.map((tab) => (
              <FolderTab key={tab.value} label={tab.label} value={tab.value} />
            ))}
          </FolderTabs>
          <Stack
            direction="row"
            spacing={1}
            alignItems="center"
            flexWrap="wrap"
            sx={{ pb: 0.75, width: { xs: '100%', md: 'auto' }, justifyContent: { xs: 'flex-start', md: 'flex-end' } }}
          >
            {rightSlot}
            {(action || secondAction || rawAction) && (
              <>
                {action && (
                  <Button
                    startIcon={
                      editAction ? <EditTwoToneIcon /> : <AddTwoToneIcon />
                    }
                    variant="contained"
                    size="small"
                    onClick={action}
                    sx={compactButtonSx}
                  >
                    {actionTitle}
                  </Button>
                )}
                {secondAction && secondActionTitle && (
                  <Button
                    startIcon={secondActionIcon}
                    variant="outlined"
                    size="small"
                    onClick={secondAction}
                    sx={compactButtonSx}
                  >
                    {secondActionTitle}
                  </Button>
                )}
                {rawAction}
              </>
            )}
          </Stack>
        </FolderTabsContainer>
      </Box>
      {withoutCard ? (
        children
      ) : (
        <FolderTabCard
          variant="outlined"
          sx={{
            mx: { xs: 2, md: 3 },
            borderRadius: '0 0 12px 12px'
          }}
        >
          {children}
        </FolderTabCard>
      )}
    </Box>
  );
}

export default MultipleTabsLayout;
