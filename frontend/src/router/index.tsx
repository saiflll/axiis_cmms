import { RouteObject } from 'react-router';

import Authenticated from 'src/components/Authenticated';
import ExtendedSidebarLayout from 'src/layouts/ExtendedSidebarLayout';
import appRoutes from './app';
import accountRoutes from './account';
import oauthRoutes from './oauth';
import { lazy, Suspense } from 'react';
import SuspenseLoader from '../components/SuspenseLoader';
import Status404 from '../content/pages/Status/Status404';
import { Navigate } from 'react-router-dom';

const Loader = (Component) => (props) =>
  (
    <Suspense fallback={<SuspenseLoader />}>
      <Component {...props} />
    </Suspense>
  );

const RequestPortalPublicPage = Loader(
  lazy(
    () =>
      import(
        '../content/own/Settings/Features/RequestPortal/PublicPage/RequestPortalPublicPage'
      )
  )
);

const PublicRequestForm = Loader(
  lazy(() => import('../content/public/Request/RequestForm'))
);

const PublicRequestTrack = Loader(
  lazy(() => import('../content/public/Request/RequestTrack'))
);

const PublicWorkOrderPage = Loader(
  lazy(() => import('../content/public/Request/PublicWorkOrderPage'))
);

// Barang Keluar: link terpisah (bukan menu navbar), diakses via QR.
const StockOutPublic = Loader(
  lazy(() => import('../content/own/Inventory/StockOut/StockOutCard'))
);

const router: RouteObject[] = [
  {
    path: 'account',
    children: accountRoutes
  },
  { path: 'oauth2', children: oauthRoutes },
  {
    path: 'request-portal/:uuid',
    element: <RequestPortalPublicPage />
  },
  {
    path: 'request/track/:uuid',
    element: <PublicRequestTrack />
  },
  {
    path: 'request/track',
    element: <PublicRequestTrack />
  },
  {
    // Dokumen Work Order publik (cetak A4, tanpa login)
    path: 't/:token',
    element: <PublicWorkOrderPage />
  },
  {
    path: 'request/:type',
    element: <PublicRequestForm />
  },
  {
    // Barang Keluar: link terpisah (bukan di navbar), diakses via QR.
    path: 'stock-out',
    element: <StockOutPublic standalone />
  },
  {
    path: 'app',
    element: (
      <Authenticated>
        <ExtendedSidebarLayout />
      </Authenticated>
    ),
    children: appRoutes
  },
  {
    path: '',
    element: <Navigate to={'/app/work-orders'} />
  },
  {
    path: '*',
    element: <Status404 />
  }
];

export default router;
