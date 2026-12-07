import { useContext } from 'react';
import Scrollbar from 'src/components/Scrollbar';
import { SidebarContext } from 'src/contexts/SidebarContext';

import { Box, Divider, Drawer, styled, useTheme } from '@mui/material';
import SidebarMenu from './SidebarMenu';
import SidebarFooter from './SidebarFooter';

const MIDNIGHT_BLUE = '#101c3d';

const SidebarWrapper = styled(Box)(
  ({ theme }) => `
        width: ${theme.sidebar.width};
        min-width: ${theme.sidebar.width};
        color: #ffffff;
        position: relative;
        z-index: 7;
        height: 100%;
        display: flex;
        flex-direction: column;
        background: ${MIDNIGHT_BLUE};
        border-right: 1px solid rgba(255, 255, 255, 0.08);
        box-shadow: 2px 0 12px rgba(0, 0, 0, 0.18);
  `
);

function Sidebar() {
  const { sidebarToggle, toggleSidebar, miniSidebar } = useContext(SidebarContext);
  const closeSidebar = () => toggleSidebar();
  const theme = useTheme();

  const isDark = theme.palette.mode === 'dark';

  const panel = (
    <>
      <Scrollbar>
        <Box sx={{ pt: 1.5 }}>
          <SidebarMenu />
        </Box>
      </Scrollbar>
      <Box sx={{ mt: 'auto' }}>
        <Divider
          sx={{
            borderColor: 'rgba(255, 255, 255, 0.08)'
          }}
        />
        <SidebarFooter />
      </Box>
    </>
  );

  return (
    <>
      {/* Panel statis untuk desktop */}
      <SidebarWrapper
        sx={{
          display: { xs: 'none', lg: 'flex' },
          width: miniSidebar ? '72px !important' : `${theme.sidebar.width}`,
          minWidth: miniSidebar ? '72px !important' : `${theme.sidebar.width}`,
          transition: 'width 0.25s ease, min-width 0.25s ease',
          overflowX: 'hidden',
          position: 'fixed',
          left: 0,
          top: 0,
          bottom: 0
        }}
      >
        {panel}
      </SidebarWrapper>

      {/* Drawer geser untuk mobile/tablet */}
      <Drawer
        sx={{
          display: { xs: 'block', lg: 'none' },
          '& .MuiDrawer-paper': {
            borderRight: '1px solid rgba(255, 255, 255, 0.08)',
            backgroundColor: MIDNIGHT_BLUE
          }
        }}
        anchor={theme.direction === 'rtl' ? 'right' : 'left'}
        open={sidebarToggle}
        onClose={closeSidebar}
        variant="temporary"
        elevation={0}
      >
        <SidebarWrapper sx={{ width: '260px', minWidth: '260px' }}>
          {panel}
        </SidebarWrapper>
      </Drawer>
    </>
  );
}

export default Sidebar;
