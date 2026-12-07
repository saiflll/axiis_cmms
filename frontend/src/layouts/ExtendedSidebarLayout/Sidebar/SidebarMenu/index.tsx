import {
  alpha,
  Box,
  Divider,
  Link,
  List,
  ListSubheader,
  styled,
  Typography
} from '@mui/material';
import { matchPath, useLocation } from 'react-router-dom';
import SidebarMenuItem from './item';
import menuItems, { MenuItem, MenuItems } from './items';
import { useTranslation } from 'react-i18next';
import useAuth from '../../../../hooks/useAuth';
import { useEffect, useState, useContext } from 'react';
import { SidebarContext } from 'src/contexts/SidebarContext';
import { getUrgentWorkOrdersCount } from '../../../../slices/workOrder';
import { useDispatch, useSelector } from '../../../../store';
import { getPendingRequestsCount } from '../../../../slices/request';

/**
 * Notion-style menu:
 * - Section heading kecil, huruf biasa (tidak uppercase), warna muted.
 * - Item aktif: background abu tipis + garis aksen 3px di kiri (ciri khas).
 * - Hover: abu sangat tipis, tanpa efek menyala.
 */
const MenuWrapper = styled(Box)(({ theme }) => `
  .MuiList-root {
    padding: ${theme.spacing(0.5, 1)};

    & > .MuiList-root {
      padding: 0 0 ${theme.spacing(0.5)};
    }
  }

  .MuiListSubheader-root {
    text-transform: uppercase;
    font-weight: 700;
    font-size: ${theme.typography.pxToRem(11)};
    letter-spacing: 0.6px;
    color: rgba(255, 255, 255, 0.55);
    padding: ${theme.spacing(1.25, 1.5, 0.5)};
    line-height: 1.4;
    background: transparent !important;
  }
`);

const SubMenuWrapper = styled(Box)(({ theme }) => `
  .MuiList-root {
    .MuiListItem-root {
      padding: 2px 0;

      .MuiButton-root {
        display: flex;
        color: rgba(255, 255, 255, 0.88);
        background-color: transparent;
        width: 100%;
        justify-content: flex-start;
        padding: ${theme.spacing(0.75, 1.25)};
        border-radius: 8px;
        font-size: ${theme.typography.pxToRem(13.5)};
        font-weight: 500;
        position: relative;
        transition: all 0.18s ease-in-out;

        .MuiButton-startIcon,
        .MuiButton-endIcon {
          transition: ${theme.transitions.create(['color'])};

          .MuiSvgIcon-root {
            font-size: 22px;
            color: #ffffff;
            transition: color 0.18s ease;
          }
        }

        .MuiButton-startIcon {
          color: #ffffff;
          font-size: ${theme.typography.pxToRem(22)};
          margin-right: ${theme.spacing(1.25)};
        }

        .MuiButton-endIcon {
          color: rgba(255, 255, 255, 0.65);
          margin-left: auto;
          font-size: ${theme.typography.pxToRem(16)};

          .MuiSvgIcon-root {
            font-size: 16px;
            color: rgba(255, 255, 255, 0.65);
          }
        }

        &:hover {
          color: #ffffff;
          background-color: rgba(255, 255, 255, 0.1);

          .MuiButton-startIcon .MuiSvgIcon-root {
            color: #ffffff;
          }

          .MuiButton-endIcon .MuiSvgIcon-root {
            color: #ffffff;
          }
        }

        /* Active: White background, Dark Navy text, Ocean Blue accent, Crimson icon */
        &.active {
          color: #0b1a30 !important;
          background-color: #ffffff !important;
          font-weight: 700;
          box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);

          .MuiButton-startIcon .MuiSvgIcon-root {
            color: #dc143c !important; /* Crimson */
          }

          .MuiButton-endIcon {
            color: #0284c7 !important; /* Ocean Blue */

            .MuiSvgIcon-root {
              color: #0284c7 !important;
            }
          }

          &::before {
            content: '';
            position: absolute;
            left: 0;
            top: 4px;
            bottom: 4px;
            width: 4px;
            border-radius: 0 4px 4px 0;
            background: #0284c7; /* Ocean Blue */
          }

          &:hover {
            background-color: #ffffff !important;
            color: #0b1a30 !important;

            .MuiButton-startIcon .MuiSvgIcon-root {
              color: #dc143c !important;
            }
          }
        }
      }

      &.Mui-children {
        flex-direction: column;
      }

      .MuiCollapse-root {
        width: 100%;

        .MuiList-root {
          padding: ${theme.spacing(0.25, 0, 0.5)};
        }

        .MuiListItem-root {
          padding: 1.5px 0;

          .MuiButton-root {
            padding: ${theme.spacing(0.6, 1.25, 0.6, 2.75)};
            font-size: ${theme.typography.pxToRem(13)};

            &.active::before {
              left: 8px;
              top: 4px;
              bottom: 4px;
              width: 4px;
              border-radius: 0 4px 4px 0;
              background: #0284c7;
            }
          }
        }
      }
    }
  }
`);

// itemMatchesPath: item (atau anaknya) menunjuk rute yang sedang aktif.
const itemMatchesPath = (item: MenuItem, path: string): boolean =>
  (item.link
    ? !!matchPath({ path: item.link, end: false }, path)
    : false) ||
  (item.items ? item.items.some((child) => itemMatchesPath(child, path)) : false);

const renderSidebarMenuItems = ({
  items,
  path,
  openGroup,
  onToggleGroup,
  level
}: {
  items: MenuItem[];
  path: string;
  openGroup: string;
  onToggleGroup?: (name: string) => void;
  level: number;
}): JSX.Element => (
  <SubMenuWrapper>
    <List component="div">
      {items.reduce(
        (ev, item) =>
          reduceChildRoutes({ ev, item, path, openGroup, onToggleGroup, level }),
        []
      )}
    </List>
  </SubMenuWrapper>
);

const reduceChildRoutes = ({
  ev,
  path,
  item,
  openGroup,
  onToggleGroup,
  level
}: {
  ev: JSX.Element[];
  path: string;
  item: MenuItem;
  openGroup: string;
  onToggleGroup?: (name: string) => void;
  level: number;
}): Array<JSX.Element> => {
  const key = item.name;
  const exactMatch = item.link
    ? !!matchPath(
        {
          path: item.link,
          end: true
        },
        path
      )
    : false;

  if (item.items) {
    const partialMatch = itemMatchesPath(item, path);
    const isOpen =
      level === 0 ? openGroup === item.name : !!openGroup && partialMatch;

    ev.push(
      <SidebarMenuItem
        key={key}
        active={partialMatch}
        open={isOpen}
        onToggle={
          level === 0 && onToggleGroup
            ? () => onToggleGroup(item.name)
            : undefined
        }
        name={item.name}
        icon={item.icon}
        link={item.link}
        badge={item.badge}
        badgeTooltip={item.badgeTooltip}
      >
        {renderSidebarMenuItems({
          path,
          items: item.items,
          openGroup,
          onToggleGroup,
          level: level + 1
        })}
      </SidebarMenuItem>
    );
  } else {
    ev.push(
      <SidebarMenuItem
        key={key}
        active={exactMatch}
        name={item.name}
        link={item.link}
        badge={item.badge}
        badgeTooltip={item.badgeTooltip}
        icon={item.icon}
      />
    );
  }

  return ev;
};

function SidebarMenu() {
  const location = useLocation();
  const { t }: { t: any } = useTranslation();
  const dispatch = useDispatch();
  const { hasViewPermission, hasFeature, user } = useAuth();
  const { urgentCount } = useSelector((state) => state.workOrders);
  const { pendingCount } = useSelector((state) => state.requests);
  const { miniSidebar } = useContext(SidebarContext);
  const [openGroup, setOpenGroup] = useState<string | null>(null);

  useEffect(() => {
    if (user.id) {
      dispatch(getUrgentWorkOrdersCount());
      if (user.role.code !== 'REQUESTER') dispatch(getPendingRequestsCount());
    }
  }, [user.id]);

  const filterItems = (items: MenuItem[]): MenuItem[] =>
    items
      .filter((item) => {
        const hasPermission = item.permission
          ? hasViewPermission(item.permission)
          : true;
        const featured = item.planFeature ? hasFeature(item.planFeature) : true;

        const inUiConfig: boolean = user.uiConfiguration
          ? item.uiConfigKey
            ? user.uiConfiguration[item.uiConfigKey]
            : true
          : true;

        return hasPermission && featured && inUiConfig;
      })
      .map((item) =>
        item.items ? { ...item, items: filterItems(item.items) } : item
      )
      .filter((item) => (item.items ? item.items.length > 0 : true));

  const withBadges = (items: MenuItem[]): MenuItem[] =>
    items.map((item) => ({
      ...item,
      badge:
        item.name === 'work_orders'
          ? urgentCount > 0
            ? urgentCount.toString()
            : undefined
          : item.name === 'requests'
          ? pendingCount > 0
            ? pendingCount.toString()
            : undefined
          : item.badge,
      ...(item.items ? { items: withBadges(item.items) } : {})
    }));

  const superMenuItems = [
    'work_orders',
    'Statistics',
    'requests',
    'preventive_maintenance',
    'categories'
  ];
  const baseSections: MenuItems[] = user?.superAccountRelations?.length
    ? menuItems
        .map((section) => ({
          ...section,
          items: section.items
            .map((item) =>
              item.items
                ? {
                    ...item,
                    items: item.items.filter((child) =>
                      superMenuItems.includes(child.name)
                    )
                  }
                : item
            )
            .filter((item) =>
              item.items
                ? item.items.length > 0
                : superMenuItems.includes(item.name)
            )
        }))
        .filter((section) => section.items.length > 0)
    : menuItems;

  const sections: MenuItems[] = baseSections.map((section) => ({
    ...section,
    items: withBadges(filterItems(section.items))
  }));

  const topGroups: MenuItem[] = [];
  sections.forEach((section) =>
    section.items.forEach((item) => {
      if (item.items) topGroups.push(item);
    })
  );
  const autoOpenGroup =
    topGroups.find((item) => itemMatchesPath(item, location.pathname))?.name ??
    topGroups.find((item) => item.defaultOpen)?.name ??
    '';

  const activeGroup = openGroup ?? autoOpenGroup;
  const toggleGroup = (name: string): void =>
    setOpenGroup(activeGroup === name ? '' : name);

  return (
    <>
      {sections.map((section) => (
        <MenuWrapper key={section.heading}>
          <List
            component="div"
            subheader={
              !miniSidebar ? (
                <ListSubheader component="div" disableSticky>
                  {t(section.heading)}
                </ListSubheader>
              ) : (
                <Divider
                  sx={{
                    my: 1.25,
                    mx: 1.5,
                    borderColor: 'rgba(15,15,15,0.08)'
                  }}
                />
              )
            }
          >
            {renderSidebarMenuItems({
              items: section.items,
              path: location.pathname,
              openGroup: activeGroup,
              onToggleGroup: toggleGroup,
              level: 0
            })}
          </List>
        </MenuWrapper>
      ))}
    </>
  );
}

export default SidebarMenu;
