import { useLocation, useNavigate, useRoutes } from 'react-router-dom';
import router from 'src/router';

import { SnackbarProvider, SnackbarKey, useSnackbar } from 'notistack';
import AdapterDateFns from '@mui/lab/AdapterDateFns';
import LocalizationProvider from '@mui/lab/LocalizationProvider';
import { enUS } from 'date-fns/locale';
import { Locale } from 'date-fns';
import useAuth from 'src/hooks/useAuth';

import { Alert, CssBaseline, IconButton } from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';
import ThemeProvider from './theme/ThemeProvider';
import AppInit from './components/AppInit';
import { CustomSnackBarProvider } from './contexts/CustomSnackBarContext';
import ReactGA from 'react-ga4';
import {
  clarityId,
  customLogoPaths,
  googleTrackingId,
  IS_LOCALHOST,
  isCloudVersion,
  isWhiteLabeled
} from './config';
import Clarity from '@microsoft/clarity';
import { useEffect, useState } from 'react';
import { CompanySettingsProvider } from './contexts/CompanySettingsContext';
import { useBrand } from './hooks/useBrand';
import { useTranslation } from 'react-i18next';
import { UtmTrackerProvider } from '@nik0di3m/utm-tracker-hook';
import { useLicenseEntitlement } from './hooks/useLicenseEntitlement';
import { getDateLocale, loadLanguage, supportedLanguages } from './i18n/i18n';
import MobileAppDownloadDialog from './components/MobileAppDownloadDialog';
import { useMobileAppPrompt } from './hooks/useMobileAppPrompt';

if (!IS_LOCALHOST && googleTrackingId)
  ReactGA.initialize(googleTrackingId, {
    gaOptions: { allowAdPersonalizationSignals: false }
  });

if (!IS_LOCALHOST && clarityId) Clarity.init(clarityId);

/**
 * Tombol tutup (X) untuk snackbar notistack. Tanpa ini snackbar hanya bisa
 * hilang otomatis lewat timer, sehingga terasa "nyangkut" di layar.
 */
const SnackBarCloseAction = (snackbarKey: SnackbarKey) => {
  const { closeSnackbar } = useSnackbar();
  return (
    <IconButton
      size="small"
      color="inherit"
      aria-label="close"
      onClick={() => closeSnackbar(snackbarKey)}
      sx={{ ml: 1 }}
    >
      <CloseIcon fontSize="small" />
    </IconButton>
  );
};

const DemoAlert = () => {
  const [show, setShow] = useState<boolean>(true);
  const { t } = useTranslation();
  return (
    show && (
      <Alert
        onClose={() => {
          setShow(false);
        }}
        sx={{
          position: 'fixed',
          bottom: 10,
          left: '50%',
          transform: 'translateX(-50%)',
          zIndex: 1000,
          width: '50%'
        }}
        severity="error"
      >
        {t('demo_warning')}
      </Alert>
    )
  );
};

const DemoCleaningAlert = () => {
  const { isInitialized, company, isAuthenticated, user } = useAuth();
  const { t } = useTranslation();
  const userCreatedAt = new Date(user?.createdAt);
  const [show, setShow] = useState<boolean>(true);
  const sevenDaysAgo = new Date();
  sevenDaysAgo.setDate(sevenDaysAgo.getDate() - 7);

  if (
    isCloudVersion &&
    isAuthenticated &&
    user?.ownsCompany &&
    show &&
    userCreatedAt > sevenDaysAgo &&
    !localStorage.getItem('demoDataCleaningHint')
  )
    return (
      <Alert
        onClose={() => {
          setShow(false);
          localStorage.setItem('demoDataCleaningHint', 'shown');
        }}
        sx={{
          position: 'fixed',
          bottom: 10,
          left: '50%',
          transform: 'translateX(-50%)',
          zIndex: 1000,
          width: '50%'
        }}
        severity="info"
      >
        {t('You can delete demo data from General Settings')}
      </Alert>
    );
  return null;
};

function App() {
  const content = useRoutes(router);
  const navigate = useNavigate();
  const { logo } = useBrand();
  const { isInitialized, company, isAuthenticated, user } = useAuth();
  const hasBrandingEntitlement = useLicenseEntitlement('BRANDING');
  const { i18n } = useTranslation();
  let location = useLocation();
  const { shouldShowPrompt, dismissPrompt } = useMobileAppPrompt();
  const [dateFnsLocale, setDateFnsLocale] = useState<Locale>(enUS);

  useEffect(() => {
    const lang = i18n.language || 'en';
    loadLanguage(lang);
    getDateLocale(lang).then(setDateFnsLocale);
  }, [i18n.language]);

  useEffect(() => {
    if (!IS_LOCALHOST && googleTrackingId)
      ReactGA.send({
        hitType: 'pageview',
        page: location.pathname + location.search
      });
  }, [location]);

  // AXIIS: tidak ada subscription, tidak perlu redirect downgrade/upgrade

  useEffect(() => {
    const arr = location.pathname.split('/');
    if (
      !['switch-account'].includes(arr[arr.length - 1]) &&
      isInitialized &&
      isAuthenticated
    )
      if (
        user.superAccountRelations.length &&
        ![
          'work-orders',
          'analytics',
          'requests',
          'preventive-maintenances'
        ].includes(arr[2])
      ) {
        navigate('/app/switch-account');
      }
  }, [user, isInitialized, isAuthenticated, location]);

  useEffect(() => {
    if (customLogoPaths && hasBrandingEntitlement) {
      let link: HTMLLinkElement = document.querySelector("link[rel~='icon']");
      if (!link) {
        link = document.createElement('link');
        link.rel = 'icon';
        document.getElementsByTagName('head')[0].appendChild(link);
      }
      link.href = logo.dark;
    }
  }, [logo.dark, hasBrandingEntitlement]);

  useEffect(() => {
    if (isCloudVersion) {
      const referrer = document.referrer || '';
      localStorage.setItem('referrerData', referrer);
    }
  }, []);

  return (
    <UtmTrackerProvider customParams={['msclkid', 'ref']}>
      <ThemeProvider>
        <LocalizationProvider
          dateAdapter={AdapterDateFns}
          locale={dateFnsLocale}
        >
          <SnackbarProvider
            maxSnack={6}
            autoHideDuration={5000}
            // Tanpa ini timer auto-hide dijeda saat window kehilangan fokus,
            // sehingga snackbar bisa nyangkut selamanya.
            disableWindowBlurListener
            anchorOrigin={{
              vertical: 'bottom',
              horizontal: 'right'
            }}
            action={SnackBarCloseAction}
          >
            <CustomSnackBarProvider>
              <CompanySettingsProvider>
                <CssBaseline />
                {isInitialized ? content : <AppInit />}
                {user && company?.demo && <DemoAlert />}
                <DemoCleaningAlert />
                <MobileAppDownloadDialog
                  open={shouldShowPrompt}
                  onClose={dismissPrompt}
                />
              </CompanySettingsProvider>
            </CustomSnackBarProvider>
          </SnackbarProvider>
        </LocalizationProvider>
      </ThemeProvider>
    </UtmTrackerProvider>
  );
}
export default App;
