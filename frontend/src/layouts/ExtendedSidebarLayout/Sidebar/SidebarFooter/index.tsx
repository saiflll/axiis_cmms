import { useContext } from 'react';
import {
  Box,
  IconButton,
  Tooltip,
  tooltipClasses,
  TooltipProps,
  styled,
  useTheme
} from '@mui/material';
import { useTranslation } from 'react-i18next';
import EventTwoToneIcon from '@mui/icons-material/EventTwoTone';
import { Link as RouterLink } from 'react-router-dom';
import useAuth from 'src/hooks/useAuth';
import { SidebarContext } from 'src/contexts/SidebarContext';

const FooterTooltip = styled(({ className, ...props }: TooltipProps) => (
  <Tooltip {...props} classes={{ popper: className }} />
))(({ theme }) => ({
  [`& .${tooltipClasses.tooltip}`]: {
    backgroundColor:
      theme.palette.mode === 'dark' ? 'rgba(35,36,39,0.96)' : 'rgba(15,15,15,0.92)',
    color: '#fff',
    fontWeight: 600,
    fontSize: theme.typography.pxToRem(12)
  },
  [`& .${tooltipClasses.arrow}`]: {
    color:
      theme.palette.mode === 'dark' ? 'rgba(35,36,39,0.96)' : 'rgba(15,15,15,0.92)'
  }
}));

function SidebarFooter() {
  const { t }: { t: any } = useTranslation();
  const theme = useTheme();
  const { user } = useAuth();
  const { miniSidebar } = useContext(SidebarContext);

  const buttonSx = {
    color: '#ffffff',
    transition: theme.transitions.create(['all']),
    '&:hover': {
      background: 'rgba(255, 255, 255, 0.12)',
      color: '#38bdf8'
    }
  };

  if (user?.superAccountRelations?.length > 0) {
    return null;
  }

  return (
    <Box
      sx={{
        height: 52,
        gap: 0.5,
        px: 1.25,
        justifyContent: miniSidebar ? 'center' : 'flex-start'
      }}
      display="flex"
      alignItems="center"
    >
      <FooterTooltip placement="top" arrow title={t('wo_calendar')}>
        <IconButton
          sx={buttonSx}
          to="/app/todos"
          component={RouterLink}
        >
          <EventTwoToneIcon fontSize="small" />
        </IconButton>
      </FooterTooltip>
    </Box>
  );
}

export default SidebarFooter;
