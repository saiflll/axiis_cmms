import { FC, ReactNode, useState, useEffect, useContext } from 'react';
import { NavLink as RouterLink } from 'react-router-dom';
import clsx from 'clsx';
import { SidebarContext } from 'src/contexts/SidebarContext';

import PropTypes from 'prop-types';
import {
  Button,
  Tooltip,
  Badge,
  Collapse,
  ListItem,
  TooltipProps,
  tooltipClasses,
  styled,
  useTheme
} from '@mui/material';
import { useTranslation } from 'react-i18next';
import ExpandLessTwoToneIcon from '@mui/icons-material/ExpandLessTwoTone';
import ExpandMoreTwoToneIcon from '@mui/icons-material/ExpandMoreTwoTone';

interface SidebarMenuItemProps {
  children?: ReactNode;
  link?: string;
  icon?: any;
  badge?: string;
  badgeTooltip?: string;
  open?: boolean;
  onToggle?: () => void;
  active?: boolean;
  name: string;
}

/* Tooltip netral */
const MenuTooltip = styled(({ className, ...props }: TooltipProps) => (
  <Tooltip {...props} classes={{ popper: className }} />
))(({ theme }) => ({
  [`& .${tooltipClasses.tooltip}`]: {
    backgroundColor: '#0a1329',
    color: '#fff',
    fontSize: theme.typography.pxToRem(12),
    fontWeight: 600,
    borderRadius: 6,
    padding: '6px 10px',
    boxShadow: '0 4px 12px rgba(0,0,0,0.3)',
    border: '1px solid rgba(255,255,255,0.12)'
  },
  [`& .${tooltipClasses.arrow}`]: {
    color: '#0a1329'
  }
}));

const SidebarMenuItem: FC<SidebarMenuItemProps> = ({
  children,
  link,
  icon: Icon,
  badge,
  badgeTooltip,
  open: openParent,
  onToggle,
  active,
  name,
  ...rest
}) => {
  const [menuToggle, setMenuToggle] = useState<boolean>(!!openParent);
  const { t }: { t: any } = useTranslation();
  const theme = useTheme();
  const { closeSidebar, miniSidebar } = useContext(SidebarContext);

  useEffect(() => {
    setMenuToggle(!!openParent);
  }, [openParent]);

  const toggleMenu = (): void => {
    if (onToggle) onToggle();
    else setMenuToggle((Open) => !Open);
  };

  const itemLabel = t(name);

  const iconNode = Icon ? (
    badge ? (
      <Badge
        badgeContent={badge}
        color="error"
        anchorOrigin={{
          vertical: 'top',
          horizontal: 'right'
        }}
        sx={{
          '& .MuiBadge-badge': {
            fontSize: '0.65rem',
            height: 16,
            minWidth: 16,
            px: 0.5,
            fontWeight: 700,
            borderRadius: '8px',
            top: 2,
            right: 2
          }
        }}
      >
        <Icon />
      </Badge>
    ) : (
      <Icon />
    )
  ) : null;

  if (children) {
    const parentBtn = (
      <Button
        className={clsx({ active: menuToggle || active })}
        startIcon={iconNode}
        endIcon={
          !miniSidebar ? (
            menuToggle ? (
              <ExpandLessTwoToneIcon />
            ) : (
              <ExpandMoreTwoToneIcon />
            )
          ) : null
        }
        onClick={toggleMenu}
        sx={{
          textAlign: 'start',
          justifyContent: miniSidebar ? 'center' : 'flex-start',
          px: miniSidebar ? 1 : 1.25,
          '.MuiButton-startIcon': {
            mr: miniSidebar ? 0 : 1.5
          }
        }}
      >
        {!miniSidebar && itemLabel}
      </Button>
    );

    return (
      <ListItem component="div" className="Mui-children" key={name} {...rest}>
        {miniSidebar ? (
          <MenuTooltip title={itemLabel} arrow placement="right">
            {parentBtn}
          </MenuTooltip>
        ) : (
          parentBtn
        )}
        <Collapse in={menuToggle && !miniSidebar}>{children}</Collapse>
      </ListItem>
    );
  }

  const singleBtn = (
    <Button
      disableRipple
      component={RouterLink}
      onClick={closeSidebar}
      to={link}
      className={clsx({ active })}
      startIcon={iconNode}
      sx={{
        justifyContent: miniSidebar ? 'center' : 'flex-start',
        px: miniSidebar ? 1 : 1.25,
        '.MuiButton-startIcon': {
          mr: miniSidebar ? 0 : 1.5
        }
      }}
    >
      {!miniSidebar && itemLabel}
    </Button>
  );

  return (
    <ListItem component="div" key={name} {...rest}>
      {miniSidebar ? (
        <MenuTooltip title={itemLabel} arrow placement="right">
          {singleBtn}
        </MenuTooltip>
      ) : (
        singleBtn
      )}
    </ListItem>
  );
};

SidebarMenuItem.propTypes = {
  children: PropTypes.node,
  active: PropTypes.bool,
  link: PropTypes.string,
  icon: PropTypes.elementType,
  badge: PropTypes.string,
  badgeTooltip: PropTypes.string,
  open: PropTypes.bool,
  onToggle: PropTypes.func,
  name: PropTypes.string.isRequired
};

SidebarMenuItem.defaultProps = {
  open: false,
  active: false
};

export default SidebarMenuItem;
