import type { ReactNode } from 'react';

import DashboardTwoToneIcon from '@mui/icons-material/DashboardTwoTone';
import AssignmentTwoToneIcon from '@mui/icons-material/AssignmentTwoTone';
import PendingActionsTwoToneIcon from '@mui/icons-material/PendingActionsTwoTone';
import BuildTwoToneIcon from '@mui/icons-material/BuildTwoTone';
import CalendarMonthTwoToneIcon from '@mui/icons-material/CalendarMonthTwoTone';
import FactCheckTwoToneIcon from '@mui/icons-material/FactCheckTwoTone';
import QrCode2TwoToneIcon from '@mui/icons-material/QrCode2TwoTone';
import SwapHorizTwoToneIcon from '@mui/icons-material/SwapHorizTwoTone';
import Inventory2TwoToneIcon from '@mui/icons-material/Inventory2TwoTone';
import ReceiptTwoToneIcon from '@mui/icons-material/ReceiptTwoTone';
import { GroupsTwoTone, People } from '@mui/icons-material';
import CategoryTwoToneIcon from '@mui/icons-material/CategoryTwoTone';
import PrecisionManufacturingTwoToneIcon from '@mui/icons-material/PrecisionManufacturingTwoTone';
import HandymanTwoToneIcon from '@mui/icons-material/HandymanTwoTone';
import LocationOnTwoToneIcon from '@mui/icons-material/LocationOnTwoTone';
import SpeedTwoToneIcon from '@mui/icons-material/SpeedTwoTone';
import SettingsTwoToneIcon from '@mui/icons-material/SettingsTwoTone';
import AssessmentTwoToneIcon from '@mui/icons-material/AssessmentTwoTone';
import ManageAccountsTwoToneIcon from '@mui/icons-material/ManageAccountsTwoTone';
import FolderTwoToneIcon from '@mui/icons-material/FolderTwoTone';
import InsightsTwoToneIcon from '@mui/icons-material/InsightsTwoTone';
import FolderOpenTwoToneIcon from '@mui/icons-material/FolderOpenTwoTone';
import { PermissionEntity } from '../../../../models/owns/role';
import { PlanFeature } from '../../../../models/owns/subscriptionPlan';
import { UiConfiguration } from '../../../../models/owns/uiConfiguration';

export interface MenuItem {
  link?: string;
  icon?: ReactNode;
  badge?: string;
  badgeTooltip?: string;
  permission?: PermissionEntity;
  planFeature?: PlanFeature;
  uiConfigKey?: keyof Omit<UiConfiguration, 'id'>;
  disabled?: boolean;
  comingSoon?: boolean;
  /** Grup yang dibuka saat pertama kali (hanya bila tidak ada grup lain yang cocok dengan rute aktif). */
  defaultOpen?: boolean;

  items?: MenuItem[];
  name: string;
}

export interface MenuItems {
  items: MenuItem[];
  heading: string;
  hidden?: PermissionEntity;
}

const ownMenuItems: MenuItems[] = [
  {
    heading: 'Dashboard',
    items: [
      {
        name: 'dashboard',
        link: '/app/dashboard',
        icon: DashboardTwoToneIcon
      }
    ]
  },
  {
    heading: 'Operasional',
    items: [
      {
        // Work Order & Pengajuan — pusat form 005/006/007 & eksekusi pengerjaan.
        name: 'requests',
        link: '/app/requests',
        icon: AssignmentTwoToneIcon
      },
      {
        // Planning — kalender agenda PM & agenda internal.
        name: 'planning',
        link: '/app/todos',
        icon: PendingActionsTwoToneIcon
      },
      {
        // Workload — beban & keaktifan teknisi (heat map 6 bulan).
        name: 'workload',
        link: '/app/workload',
        icon: CalendarMonthTwoToneIcon
      },
      {
        // Daily Reports — laporan rekapan teknisi per hari & shift.
        name: 'daily_reports',
        link: '/app/daily-reports',
        icon: FactCheckTwoToneIcon
      },
      {
        // Access & QR — cetak QR code form publik & lacak pengajuan.
        name: 'access_qr',
        link: '/app/access-qr',
        icon: QrCode2TwoToneIcon
      }
    ]
  },
  {
    heading: 'Aset',
    items: [
      {
        // Satu halaman: tab Machine / Tool / Sparepart (+ status mesin).
        name: 'assets_sparepart',
        link: '/app/assets',
        icon: PrecisionManufacturingTwoToneIcon
      },
      {
        name: 'meters',
        link: '/app/meters',
        icon: SpeedTwoToneIcon,
        permission: PermissionEntity.METERS,
        planFeature: PlanFeature.METER,
        uiConfigKey: 'meters'
      },
      {
        // Kategori (work order, asset, part, meter, waktu, biaya, PO).
        name: 'categories',
        link: '/app/categories',
        icon: CategoryTwoToneIcon,
        permission: PermissionEntity.CATEGORIES
      }
    ]
  },
  {
    heading: 'Inventaris',
    items: [
      {
        name: 'stock_transactions',
        link: '/app/stock-transactions',
        icon: SwapHorizTwoToneIcon
      },
      {
        // Barang Keluar: diakses lewat link terpisah + QR (bukan menu).
        name: 'purchase_request',
        link: '/app/purchase-request',
        icon: ReceiptTwoToneIcon
      },
      {
        name: 'vendors',
        link: '/app/vendors-customers/vendors',
        icon: GroupsTwoTone,
        permission: PermissionEntity.VENDORS_AND_CUSTOMERS,
        uiConfigKey: 'vendorsAndCustomers'
      },
      {
        name: 'customers',
        link: '/app/vendors-customers/customers',
        icon: GroupsTwoTone,
        permission: PermissionEntity.VENDORS_AND_CUSTOMERS,
        uiConfigKey: 'vendorsAndCustomers'
      }
    ]
  },
  {
    heading: 'Laporan',
    items: [
      {
        name: 'analytics',
        link: '/app/analytics',
        icon: InsightsTwoToneIcon
      }
    ]
  },
  {
    heading: 'Kelola',
    items: [
      {
        name: 'people_teams',
        link: '/app/people-teams/people',
        icon: People,
        permission: PermissionEntity.PEOPLE_AND_TEAMS
      },
      {
        name: 'locations',
        link: '/app/locations',
        icon: LocationOnTwoToneIcon,
        permission: PermissionEntity.LOCATIONS,
        uiConfigKey: 'locations'
      },
      {
        name: 'files',
        link: '/app/files',
        icon: FolderOpenTwoToneIcon
      },
      {
        name: 'settings',
        link: '/app/settings',
        icon: SettingsTwoToneIcon,
        permission: PermissionEntity.SETTINGS
      }
    ]
  }
];

export default ownMenuItems;
