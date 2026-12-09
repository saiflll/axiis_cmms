import { lazy, Suspense } from 'react';

import SuspenseLoader from 'src/components/SuspenseLoader';
import Guest from 'src/components/Guest';

const Loader = (Component) => (props) =>
  (
    <Suspense fallback={<SuspenseLoader />}>
      <Component {...props} />
    </Suspense>
  );

// Account

const AccountDeleted = Loader(
  lazy(() => import('../content/pages/Account/Deleted'))
);

const AuthUnified = Loader(
  lazy(() => import('../content/pages/Auth/AuthUnified'))
);

const VerifyEmail = Loader(
  lazy(() => import('../content/pages/Auth/VerifyEmail'))
);
const OauthSuccess = Loader(
  lazy(() => import('../content/pages/Oauth/OauthSuccess'))
);

const accountRoutes = [
  {
    path: 'deleted',
    element: <AccountDeleted />
  },
  {
    path: 'login',
    element: (
      <Guest>
        <AuthUnified />
      </Guest>
    )
  },
  {
    path: 'recover-password',
    element: (
      <Guest>
        <AuthUnified />
      </Guest>
    )
  },
  {
    path: 'verify',
    element: <VerifyEmail />
  },
  {
    path: 'register',
    element: (
      <Guest>
        <AuthUnified />
      </Guest>
    )
  }
];

export default accountRoutes;
