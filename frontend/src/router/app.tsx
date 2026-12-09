import { lazy, Suspense } from 'react';
import { Navigate } from 'react-router-dom';

import SuspenseLoader from 'src/components/SuspenseLoader';
import analyticsRoutes from './analytics';

const Loader = (Component) => (props) =>
  (
    <Suspense fallback={<SuspenseLoader />}>
      <Component {...props} />
    </Suspense>
  );

const LoaderWithAuth = (Component) => Loader(Component);

const LoaderNoAuth = Loader;

const PublicRequests = Loader(lazy(() => import('../content/own/PublicRequests')));
const Dashboard = Loader(lazy(() => import('../content/own/Dashboard')));
const DailyReports = Loader(lazy(() => import('../content/own/DailyReports')));
const Todos = Loader(lazy(() => import('../content/own/Todos')));
const MachineryStatus = Loader(lazy(() => import('../content/own/MachineryStatus')));
const PublicRequestDetail = Loader(lazy(() => import('../content/own/PublicRequests/Detail')));
const AccessQR = Loader(lazy(() => import('../content/own/AccessQR')));
const ManualPRForm = Loader(lazy(() => import('../content/own/Inventory/PurchaseRequest/ManualPRForm')));
const StockOutCard = Loader(lazy(() => import('../content/own/Inventory/StockOut/StockOutCard')));
const StockOutProof = Loader(lazy(() => import('../content/own/Inventory/StockOut/StockOutProof')));
const StockInOutPanel = Loader(lazy(() => import('../content/own/PartTransactions/StockInOutPanel')));

const SettingsLayout = Loader(
  lazy(() => import('../content/own/Settings/SettingsLayout'))
);
const GeneralSettings = Loader(
  lazy(() => import('../content/own/Settings/General'))
);
const FeaturesSettings = Loader(
  lazy(() => import('../content/own/Settings/Features'))
);
const WorkOrderSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/WorkOrder'))
);
const ConfigureFields = Loader(
  lazy(
    () => import('../content/own/Settings/Features/WorkOrder/ConfigureFields')
  )
);
const RequestConfigureFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Request/ConfigureFields'))
);
const WorkOrderCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/WorkOrder/CustomFields'))
);

const RequestSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Request'))
);
const AssetSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Asset'))
);
const AssetCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Asset/CustomFields'))
);
const LocationSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Location'))
);
const LocationCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Location/CustomFields'))
);
const PartsSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Parts'))
);
const PartsCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Parts/CustomFields'))
);
const MetersSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Meters'))
);
const MetersCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Meters/CustomFields'))
);
const ContractorsSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Contractors'))
);
const ContractorsCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Contractors/CustomFields'))
);
const VendorsSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/Vendors'))
);
const VendorsCustomFields = Loader(
  lazy(() => import('../content/own/Settings/Features/Vendors/CustomFields'))
);
const RolesSettings = Loader(
  lazy(() => import('../content/own/Settings/Roles'))
);
const ChecklistsSettings = Loader(
  lazy(() => import('../content/own/Settings/Checklists'))
);

const RequestPortalSettings = Loader(
  lazy(() => import('../content/own/Settings/Features/RequestPortal'))
);
const IntegrationsSettings = Loader(
  lazy(() => import('../content/own/Settings/Integrations'))
);
const ApiKeysPage = Loader(
  lazy(() => import('../content/own/Settings/Integrations/ApiKeysPage'))
);
const Connectors = Loader(
  lazy(() => import('../content/own/Settings/Integrations/Connectors'))
);

const UserProfile = Loader(lazy(() => import('../content/own/UserProfile')));
const CompanyProfile = Loader(
  lazy(() => import('../content/own/CompanyProfile'))
);
const About = Loader(lazy(() => import('../content/own/About')));
const WorkOrderCategories = Loader(
  lazy(() => import('../content/own/Categories/WorkOrder'))
);
const PartCategories = Loader(
  lazy(() => import('../content/own/Categories/Part'))
);
const AssetCategories = Loader(
  lazy(() => import('../content/own/Categories/Asset'))
);
const PurchaseOrderCategories = Loader(
  lazy(() => import('../content/own/Categories/PurchaseOrder'))
);
const MeterCategories = Loader(
  lazy(() => import('../content/own/Categories/Meter'))
);
const TimeCategories = Loader(
  lazy(() => import('../content/own/Categories/Timer'))
);
const CostCategories = Loader(
  lazy(() => import('../content/own/Categories/Cost'))
);
const Files = Loader(lazy(() => import('../content/own/Files')));
const Meters = Loader(lazy(() => import('../content/own/Meters')));
const PurchaseOrders = Loader(
  lazy(() => import('../content/own/PurchaseOrders'))
);
const CreatePurchaseOrders = Loader(
  lazy(() => import('../content/own/PurchaseOrders/Create'))
);
const Locations = Loader(lazy(() => import('../content/own/Locations')));
const WorkOrders = Loader(lazy(() => import('../content/own/WorkOrders')));

const VendorsAndCustomers = Loader(
  lazy(() => import('../content/own/VendorsAndCustomers'))
);

const Assets = Loader(lazy(() => import('../content/own/Assets')));
const ShowAsset = Loader(lazy(() => import('../content/own/Assets/Show')));
const Inventory = Loader(lazy(() => import('../content/own/Inventory')));
const PreventiveMaintenances = Loader(
  lazy(() => import('../content/own/PreventiveMaintenance'))
);

const PeopleAndTeams = Loader(
  lazy(() => import('../content/own/PeopleAndTeams'))
);

const Imports = Loader(lazy(() => import('../content/own/Imports')));
const WorkloadView = Loader(lazy(() => import('../content/own/WorkOrders/WorkloadView')));
const AssetHub = Loader(lazy(() => import('../content/own/Assets/AssetHub')));
const SwitchAccount = Loader(
  lazy(() => import('../content/own/SwitchAccount'))
);

const appRoutes = [
  {
    path: 'settings',
    element: <SettingsLayout />,
    children: [
      {
        path: '',
        element: <GeneralSettings />
      },
      {
        path: 'features',
        children: [
          { index: true, element: <FeaturesSettings /> },
          {
            path: 'work-order',
            children: [
              { index: true, element: <WorkOrderSettings /> },
              { path: 'configure-fields', element: <ConfigureFields /> },
              { path: 'custom-fields', element: <WorkOrderCustomFields /> }
            ]
          },
          {
            path: 'request',
            children: [
              { index: true, element: <RequestSettings /> },
              { path: 'configure-fields', element: <RequestConfigureFields /> }
            ]
          },
          {
            path: 'asset',
            children: [
              { index: true, element: <AssetSettings /> },
              { path: 'custom-fields', element: <AssetCustomFields /> }
            ]
          },
          {
            path: 'location',
            children: [
              { index: true, element: <LocationSettings /> },
              { path: 'custom-fields', element: <LocationCustomFields /> }
            ]
          },
          {
            path: 'parts',
            children: [
              { index: true, element: <PartsSettings /> },
              { path: 'custom-fields', element: <PartsCustomFields /> }
            ]
          },
          {
            path: 'meters',
            children: [
              { index: true, element: <MetersSettings /> },
              { path: 'custom-fields', element: <MetersCustomFields /> }
            ]
          },
          {
            path: 'contractors',
            children: [
              { index: true, element: <ContractorsSettings /> },
              { path: 'custom-fields', element: <ContractorsCustomFields /> }
            ]
          },
          {
            path: 'vendors',
            children: [
              { index: true, element: <VendorsSettings /> },
              { path: 'custom-fields', element: <VendorsCustomFields /> }
            ]
          },
          { path: 'request-portals', element: <RequestPortalSettings /> },
          { path: 'request-portals/:id', element: <RequestPortalSettings /> }
        ]
      },
      {
        path: 'roles',
        element: <RolesSettings />
      },
      {
        path: 'checklists',
        element: <ChecklistsSettings />
      },
      {
        path: 'integrations',
        element: <IntegrationsSettings />,
        children: [
          { index: true, element: <Navigate to="api-keys" replace /> },
          { path: 'api-keys', element: <ApiKeysPage /> }
        ]
      }
    ]
  },
  {
    path: 'account',
    children: [
      {
        path: 'profile',
        element: <UserProfile />
      },
      {
        path: 'company-profile',
        element: <CompanyProfile />
      },
      {
        path: 'about',
        element: <About />
      }
    ]
  },
  {
    path: 'files',
    element: <Files />
  },
  {
    path: 'meters',
    children: [
      {
        path: '',
        element: <Meters />
      },
      {
        path: ':meterId',
        element: <Meters />
      }
    ]
  },
  {
    // Halaman Request = pengajuan (internal & eksternal) yang dikelola
    // melalui alur verifikasi -> rencana -> konversi Work Order.
    path: 'requests',
    children: [
      {
        path: '',
        element: <PublicRequests />
      },
      {
        path: ':id',
        element: <PublicRequestDetail />
      }
    ]
  },
  {
    path: 'preventive-maintenances',
    // Preventive Maintenance kini menjadi tab di halaman Planning.
    children: [
      {
        path: '',
        element: <Navigate to="/app/todos?tab=pm" replace />
      },
      {
        path: ':preventiveMaintenanceId',
        element: <PreventiveMaintenances />
      }
    ]
  },
  {
    path: 'purchase-orders',
    children: [
      {
        path: '',
        element: <PurchaseOrders />
      },
      {
        path: ':purchaseOrderId',
        element: <PurchaseOrders />
      },
      {
        path: 'create',
        element: <CreatePurchaseOrders />
      }
    ]
  },
  {
    path: 'locations',
    children: [
      { path: '', element: <Locations /> },
      { path: ':locationId', element: <Locations /> }
    ]
  },
  {
    // Workload: penjadwalan Work Order ke teknisi (drag & drop).
    path: 'workload',
    element: <WorkloadView />
  },
  {
    path: 'work-orders',
    children: [
      // Daftar WO tetap diarahkan ke halaman Request (halaman operasional
      // utama), tetapi detail WO harus membuka Work Order yang dimaksud.
      { path: '', element: <Navigate to="/app/requests" replace /> },
      { path: ':workOrderId', element: <WorkOrders /> }
    ]
  },
  {
    path: 'dashboard',
    element: <Dashboard />
  },
  {
    path: 'daily-reports',
    element: <DailyReports />
  },
  {
    path: 'todos',
    element: <Todos />
  },
  {
    path: 'machinery-status',
    element: <MachineryStatus />
  },
  {
    // Link lama diarahkan ke halaman Request.
    path: 'public-requests',
    children: [
      { path: '', element: <Navigate to="/app/requests" replace /> },
      { path: ':id', element: <PublicRequestDetail /> }
    ]
  },
  {
    path: 'access-qr',
    element: <AccessQR />
  },
  {
    path: 'part-transactions',
    element: <Navigate to="/app/stock-transactions" replace />
  },
  {
    path: 'purchase-request',
    element: <ManualPRForm />
  },
  {
    path: 'stock-out',
    // Linkstandalone (punya QR sendiri), bukan menu navbar.
    element: <Navigate to="/stock-out" replace />
  },
  {
    path: 'stock-out/proof/:id',
    element: <StockOutProof />
  },
  {
    path: 'stock-transactions',
    element: <StockInOutPanel />
  },
  {
    path: 'todo-calendar',
    element: <Navigate to="/app/todos" replace />
  },
  {
    path: 'inventory',
    children: [
      {
        path: 'parts',
        children: [
          { path: '', element: <Inventory /> },
          { path: ':partId', element: <Inventory /> }
        ]
      },
    ]
  },
  {
    path: 'assets',
    children: [
      // Asset Hub: tab Machine / Tool / Sparepart.
      { path: '', element: <AssetHub /> },
      {
        path: ':assetId',
        children: [
          { path: 'work-orders', element: <ShowAsset /> },
          { path: 'details', element: <ShowAsset /> },
          { path: 'parts', element: <ShowAsset /> },
          { path: 'files', element: <ShowAsset /> },
          { path: 'meters', element: <ShowAsset /> },
          { path: 'downtimes', element: <ShowAsset /> },
          { path: 'analytics', element: <ShowAsset /> }
        ]
      }
    ]
  },
  {
    path: 'analytics',
    children: analyticsRoutes
  },
  {
    path: 'categories',
    children: [
      {
        path: '',
        element: <WorkOrderCategories />
      },
      {
        path: 'asset',
        element: <AssetCategories />
      },
      {
        path: 'purchase-order',
        element: <PurchaseOrderCategories />
      },
      {
        path: 'meter',
        element: <MeterCategories />
      },
      {
        path: 'time',
        element: <TimeCategories />
      },
      {
        path: 'cost',
        element: <CostCategories />
      },
      {
        path: 'part',
        element: <PartCategories />
      }
    ]
  },
  {
    path: 'vendors-customers',
    children: [
      {
        path: 'vendors',
        children: [
          { path: '', element: <VendorsAndCustomers /> },
          { path: ':vendorId', element: <VendorsAndCustomers /> }
        ]
      },
      {
        path: 'customers',
        children: [
          { path: '', element: <VendorsAndCustomers /> },
          { path: ':customerId', element: <VendorsAndCustomers /> }
        ]
      }
    ]
  },
  {
    path: 'people-teams',
    children: [
      {
        path: 'people',
        children: [
          { path: '', element: <PeopleAndTeams /> },
          { path: ':peopleId', element: <PeopleAndTeams /> }
        ]
      },
      {
        path: 'teams',
        children: [
          { path: '', element: <PeopleAndTeams /> },
          { path: ':teamId', element: <PeopleAndTeams /> }
        ]
        // element: <PeopleAndTeams />
      }
    ]
  },
  {
    path: 'imports',
    children: [
      { path: 'work-orders', element: <Imports /> },
      { path: 'assets', element: <Imports /> },
      { path: 'locations', element: <Imports /> },
      { path: 'parts', element: <Imports /> },
      { path: 'meters', element: <Imports /> },
      { path: 'preventive-maintenances', element: <Imports /> }
    ]
  },
  { path: 'switch-account', element: <SwitchAccount /> },

];

export default appRoutes;
