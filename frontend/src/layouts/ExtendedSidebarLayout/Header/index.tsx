import { useContext } from 'react';

import {
  alpha,
  Box,
  Divider,
  IconButton,
  Stack,
  styled,
  Tooltip,
  Typography,
  useMediaQuery,
  useTheme
} from '@mui/material';
import MenuTwoToneIcon from '@mui/icons-material/MenuTwoTone';
import { SidebarContext } from 'src/contexts/SidebarContext';
import CloseTwoToneIcon from '@mui/icons-material/CloseTwoTone';

import HeaderUserbox from './Userbox';
import { useTranslation } from 'react-i18next';
import { TitleContext } from '../../../contexts/TitleContext';

const HeaderWrapper = styled(Box)(
  ({ theme }) => `
        height: ${theme.header.height};
        color: ${theme.header.textColor};
        padding: ${theme.spacing(0, 2)};
        right: 0;
        z-index: 6;
        background-color: ${theme.palette.mode === 'dark' ? '#1e2129' : '#ffffff'};
        position: fixed;
        justify-content: space-between;
        width: 100%;
        @media (min-width: ${theme.breakpoints.values.lg}px) {
            left: ${theme.sidebar.width};
            width: auto;
        }
`
);

function Header() {
  const { sidebarToggle, toggleSidebar, miniSidebar, toggleMiniSidebar } =
    useContext(SidebarContext);
  const { title } = useContext(TitleContext);
  const theme = useTheme();
  const { t }: { t: any } = useTranslation();
  const isMobile = useMediaQuery(theme.breakpoints.down('lg'));

  const handleLogoToggle = () => {
    if (isMobile) {
      toggleSidebar();
    } else {
      toggleMiniSidebar();
    }
  };

  return (
    <HeaderWrapper
      display="flex"
      alignItems="center"
      sx={{
        height: '60px',
        borderBottom: `1px solid ${
          theme.palette.mode === 'dark'
            ? 'rgba(255, 255, 255, 0.08)'
            : 'rgba(0, 0, 0, 0.08)'
        }`,
        boxShadow:
          theme.palette.mode === 'dark'
            ? '0 1px 2px rgba(0, 0, 0, 0.25)'
            : '0 1px 3px rgba(0, 0, 0, 0.05)',
        transition: 'left 0.25s ease',
        [theme.breakpoints.up('lg')]: {
          left: miniSidebar ? '72px' : `${theme.sidebar.width}`
        }
      }}
    >
      <Box display="flex" alignItems="center">
        <Tooltip
          arrow
          title={
            isMobile
              ? t('toggle_menu', 'Buka/Tutup Menu')
              : miniSidebar
              ? 'Perluas Sidebar'
              : 'Ciutkan Sidebar'
          }
        >
          <Box
            onClick={handleLogoToggle}
            role="button"
            tabIndex={0}
            sx={{
              display: 'flex',
              alignItems: 'center',
              cursor: 'pointer',
              userSelect: 'none',
              py: 0.5,
              px: 0.75,
              borderRadius: 1,
              transition: 'all 0.15s ease',
              '&:hover': {
                bgcolor:
                  theme.palette.mode === 'dark'
                    ? 'rgba(255, 255, 255, 0.08)'
                    : 'rgba(0, 0, 0, 0.04)',
                opacity: 0.95
              },
              '&:active': {
                transform: 'scale(0.97)'
              }
            }}
          >
            <Box
              component="img"
              src="/static/images/logo/axiis-wordmark.svg"
              alt="AXIIS"
              sx={{
                width: 120,
                height: 'auto',
                maxHeight: 52,
                display: 'block'
              }}
            />
          </Box>
        </Tooltip>
      </Box>
      <Box display="flex" alignItems="center">
        {title && (
          <>
            <Typography
              variant="h4"
              sx={{
                fontWeight: 700,
                fontSize: '0.95rem',
                color: theme.palette.mode === 'dark' ? '#ffffff' : '#111827',
                mr: 2,
                userSelect: 'none'
              }}
            >
              {title}
            </Typography>
            <Divider
              orientation="vertical"
              flexItem
              sx={{
                height: 20,
                alignSelf: 'center',
                mr: 1.5,
                borderColor:
                  theme.palette.mode === 'dark'
                    ? 'rgba(255, 255, 255, 0.12)'
                    : 'rgba(0, 0, 0, 0.1)'
              }}
            />
          </>
        )}
        <HeaderUserbox />
        <Box
          component="span"
          sx={{
            ml: 2,
            display: { lg: 'none', xs: 'inline-block' }
          }}
        >
          <Tooltip arrow title={t('toggle_menu')}>
            <IconButton color="primary" onClick={toggleSidebar}>
              {!sidebarToggle ? (
                <MenuTwoToneIcon fontSize="small" />
              ) : (
                <CloseTwoToneIcon fontSize="small" />
              )}
            </IconButton>
          </Tooltip>
        </Box>
      </Box>
    </HeaderWrapper>
  );
}

export default Header;
