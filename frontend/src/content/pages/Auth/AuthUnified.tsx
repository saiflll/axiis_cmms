import * as Yup from 'yup';
import { useState, useCallback, useContext, useMemo } from 'react';
import { Formik } from 'formik';
import {
  Link as RouterLink,
  useSearchParams,
  useNavigate,
  useLocation
} from 'react-router-dom';

import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Divider,
  Grid,
  IconButton,
  InputAdornment,
  Link,
  TextField,
  Typography,
  keyframes,
  styled
} from '@mui/material';
import { Helmet } from 'react-helmet-async';
import useAuth from 'src/hooks/useAuth';
import useRefMounted from 'src/hooks/useRefMounted';
import { useTranslation } from 'react-i18next';
import VisibilityIcon from '@mui/icons-material/Visibility';
import VisibilityOffIcon from '@mui/icons-material/VisibilityOff';
import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import PersonOutlinedIcon from '@mui/icons-material/PersonOutlined';
import PhoneIphoneIcon from '@mui/icons-material/PhoneIphone';
import BusinessIcon from '@mui/icons-material/Business';
import EmailIcon from '@mui/icons-material/Email';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import { getErrorMessage, isNetworkError } from '../../../utils/api';
import {
  apiUrl,
  isSSOEnabled,
  ldapEnabled,
  oauth2Provider
} from '../../../config';
import { phoneRegExp } from '../../../utils/validators';
import { CustomSnackBarContext } from '../../../contexts/CustomSnackBarContext';
import { verify } from '../../../utils/jwt';
import { getLocalizedHomeUrl } from '../../../utils/urlPaths';
import countries from '../../../i18n/countries';

type AuthMode = 'login' | 'register' | 'forgot';

/* ------------------------------------------------------------------ */
/* Animations                                                          */
/* ------------------------------------------------------------------ */
const EASE = 'cubic-bezier(0.22, 1, 0.36, 1)';

const fadeUp = keyframes`
  from { opacity: 0; transform: translateY(18px); }
  to   { opacity: 1; transform: translateY(0); }
`;



/* ------------------------------------------------------------------ */
/* Styled building blocks                                              */
/* ------------------------------------------------------------------ */
const Root = styled(Box)(({ theme }) => ({
  minHeight: '100vh',
  display: 'flex',
  position: 'relative',
  overflow: 'hidden',
  background:
    theme.palette.mode === 'dark'
      ? theme.palette.background.default
      : '#ffffff',
  [theme.breakpoints.down('md')]: {
    flexDirection: 'column'
  }
}));

const BrandPanel = styled(Box)(({ theme }) => ({
  position: 'relative',
  overflow: 'hidden',
  display: 'none',
  color: '#172b43',
  background: 'linear-gradient(180deg, #f7faff 0%, #eaf1fb 100%)',
  [theme.breakpoints.up('md')]: {
    display: 'flex',
    position: 'absolute',
    top: 0,
    bottom: 0,
    left: 0,
    width: '56%',
    height: '100%',
    alignItems: 'center',
    justifyContent: 'center',
    padding: theme.spacing(8),
    transition: `left 0.7s ${EASE}`,
    willChange: 'left',
    '&.is-flipped': {
      left: '44%'
    }
  },
  '@media (prefers-reduced-motion: reduce)': { animation: 'none' }
}));

const BrandContent = styled(Box)({
  position: 'relative',
  zIndex: 1,
  maxWidth: 440,
  width: '100%',
  display: 'flex',
  flexDirection: 'column',
  alignItems: 'center',
  textAlign: 'center',
  animation: `${fadeUp} 0.7s ${EASE} both`
});

const FormPanel = styled(Box)(({ theme }) => ({
  flex: 1,
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
  padding: theme.spacing(3),
  width: '100%',
  [theme.breakpoints.up('md')]: {
    position: 'absolute',
    top: 0,
    bottom: 0,
    left: '56%',
    width: '44%',
    height: '100%',
    padding: theme.spacing(6),
    transition: `left 0.7s ${EASE}`,
    willChange: 'left',
    '&.is-flipped': {
      left: 0
    }
  }
}));

const FormCard = styled(Box)({
  width: '100%',
  maxWidth: 360,
  padding: 0
});

/* Each mode re-mounts this wrapper (via key) => smooth enter animation */
const Stage = styled(Box)({
  animation: `${fadeUp} 0.55s ${EASE} both`,
  '@media (prefers-reduced-motion: reduce)': { animation: 'none' }
});

const Field = styled(TextField)(({ theme }) => ({
  '& .MuiOutlinedInput-root': {
    borderRadius: 14,
    background:
      theme.palette.mode === 'dark'
        ? 'rgba(255,255,255,0.03)'
        : 'rgba(15, 23, 42, 0.02)',
    transition: `box-shadow 0.3s ${EASE}, background 0.3s ${EASE}`,
    '& fieldset': {
      transition: `border-color 0.3s ${EASE}`
    },
    '&:hover fieldset': {
      borderColor: theme.palette.primary.light
    },
    '&.Mui-focused': {
      background: theme.palette.background.paper,
      boxShadow: `0 0 0 4px ${theme.palette.primary.main}22`
    }
  }
}));

const PrimaryButton = styled(Button)(({ theme }) => ({
  marginTop: theme.spacing(3),
  height: 48,
  borderRadius: 12,
  fontWeight: 600,
  textTransform: 'none',
  fontSize: '0.95rem',
  transition: `filter 0.3s ${EASE}`,
  '&:hover': {
    filter: 'brightness(1.06)'
  },
  '&.Mui-disabled': { color: '#fff', opacity: 0.7 }
}));

/* ------------------------------------------------------------------ */
/* Component                                                           */
/* ------------------------------------------------------------------ */
function AuthUnified() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const { login, register, resetPassword } = useAuth();
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const isMountedRef = useRefMounted();

  const [showPassword, setShowPassword] = useState(false);

  // Mode is derived from the URL, so browser back/forward works smoothly
  const mode: AuthMode = useMemo(() => {
    const path = location.pathname;
    if (path.includes('register')) return 'register';
    if (path.includes('recover') || path.includes('forgot')) return 'forgot';
    return 'login';
  }, [location.pathname]);

  const switchMode = useCallback(
    (newMode: AuthMode) => {
      setShowPassword(false);
      if (newMode === 'login') navigate('/account/login');
      else if (newMode === 'register') navigate('/account/register');
      else navigate('/account/recover-password');
    },
    [navigate]
  );

  const handleLogin = async (
    values: { email: string; password: string },
    formikHelpers: any
  ) => {
    formikHelpers.setSubmitting(true);
    try {
      await login(values.email, values.password, ldapEnabled);
    } catch (err: any) {
      showSnackBar(
        isNetworkError(err)
          ? t('server_not_reachable')
          : err.status === 403
          ? t('wrong_credentials')
          : getErrorMessage(err),
        'error'
      );
      formikHelpers.setStatus({ success: false });
    } finally {
      if (isMountedRef.current) formikHelpers.setSubmitting(false);
    }
  };

  const handleRegister = async (values: any, formikHelpers: any) => {
    formikHelpers.setSubmitting(true);
    const valuesClone = { ...values };
    const language = localStorage.getItem('i18nextLng') || 'en';
    valuesClone.language = language.toUpperCase();
    const cc =
      typeof values.countryCode === 'string'
        ? values.countryCode
        : values.countryCode?.phone;
    valuesClone.phone = `${cc ? `+${cc}` : ''}${values.phone}`;

    try {
      const res = await register(valuesClone, false);
      if (res && !(await verify(res.message))) {
        showSnackBar(t('verify_email'), 'success');
        navigate('/account/verify');
      }
    } catch (err: any) {
      let errorMessage = t('unknown_error');
      if (typeof err.message === 'string') {
        try {
          const parsedError = JSON.parse(err.message);
          if (parsedError?.message) errorMessage = parsedError.message;
        } catch {
          errorMessage = err.message;
        }
      }
      showSnackBar(errorMessage, 'error');
    } finally {
      if (isMountedRef.current) {
        formikHelpers.setStatus({ success: true });
        formikHelpers.setSubmitting(false);
      }
    }
  };

  const handleForgot = async (values: { email: string }, formikHelpers: any) => {
    formikHelpers.setSubmitting(true);
    try {
      const success = await resetPassword(values.email);
      if (success) formikHelpers.setStatus({ success: true });
      else showSnackBar(t('operation_failed'), 'error');
    } catch {
      showSnackBar(t('operation_failed'), 'error');
    } finally {
      formikHelpers.setSubmitting(false);
    }
  };

  const passwordAdornment = (
    <InputAdornment position="end">
      <IconButton
        onClick={() => setShowPassword((s) => !s)}
        edge="end"
        aria-label="toggle password visibility"
      >
        {showPassword ? <VisibilityOffIcon /> : <VisibilityIcon />}
      </IconButton>
    </InputAdornment>
  );

  const icon = (el: JSX.Element) => (
    <InputAdornment position="start">{el}</InputAdornment>
  );

  const loginFields = [
    {
      name: 'email',
      label: ldapEnabled ? t('id') : t('email'),
      type: ldapEnabled ? 'text' : 'email',
      icon: ldapEnabled ? (
        <PersonOutlinedIcon color="action" />
      ) : (
        <EmailIcon color="action" />
      )
    },
    {
      name: 'password',
      label: t('password'),
      type: 'password',
      icon: <LockOutlinedIcon color="action" />
    }
  ];

  const titleKey =
    mode === 'login' ? 'login' : mode === 'register' ? 'create_account' : 'recover_password';
  const subtitleKey =
    mode === 'login'
      ? 'login_description'
      : mode === 'register'
      ? 'signup_description'
      : 'recover_password_description';

  const brandTitle =
    mode === 'login'
      ? t('welcome_back')
      : mode === 'register'
      ? t('join_us')
      : t('recover_password');

  return (
    <>
      <Helmet>
        <title>
          {t(mode === 'login' ? 'login' : mode === 'register' ? 'register' : 'recover_password')}
        </title>
        <meta name="robots" content="noindex, nofollow" />
      </Helmet>

      <Root>
        {/* ---------------- Brand panel ---------------- */}
        <BrandPanel className={mode === 'register' ? 'is-flipped' : undefined}>
          <BrandContent key={mode}>
            <Box
              component="img"
              src="/static/images/logo/axiis-wordmark.svg"
              alt="AXIIS"
              sx={{ width: 250, height: 'auto', display: 'block' }}
            />
            <Box
              component="img"
              src="/static/images/auth-hero.svg"
              alt="AXIIS asset and inspection dashboard"
              sx={{ width: '100%', maxWidth: 340, height: 'auto', display: 'block', mt: 5, mb: 4 }}
            />
            <Typography variant="h5" sx={{ fontWeight: 700, color: '#172b43' }}>
              {brandTitle}
            </Typography>
            <Typography variant="body2" sx={{ color: '#5b6b82', mt: 1, maxWidth: 340 }}>
              {t(subtitleKey)}
            </Typography>
          </BrandContent>
        </BrandPanel>

        {/* ---------------- Form panel ---------------- */}
        <FormPanel className={mode === 'register' ? 'is-flipped' : undefined}>
          <FormCard>
            <Stage key={mode}>
              <Box mb={4}>
                <Box
                  component="img"
                  src="/static/images/logo/axiis-wordmark.svg"
                  alt="AXIIS"
                  sx={{ width: 150, height: 'auto', display: 'block' }}
                />
                <Typography
                  variant="h5"
                  component="h1"
                  sx={{ fontWeight: 700, mt: 2.5 }}
                >
                  {t(titleKey)}
                </Typography>
              </Box>

              {/* ---------- LOGIN ---------- */}
              {mode === 'login' && (
                <Formik
                  initialValues={{
                    email: searchParams.get('email') ?? '',
                    password: '',
                    submit: null
                  }}
                  validationSchema={Yup.object().shape({
                    email: ldapEnabled
                      ? Yup.string().required(t('required_id'))
                      : Yup.string()
                          .email(t('invalid_email'))
                          .max(255)
                          .required(t('required_email')),
                    password: Yup.string().max(255).required(t('required_password'))
                  })}
                  onSubmit={handleLogin}
                >
                  {({ errors, handleBlur, handleChange, handleSubmit, touched, isSubmitting }) => (
                    <form noValidate onSubmit={handleSubmit}>
                      {loginFields.map((field) => (
                        <Field
                          key={field.name}
                          error={Boolean((touched as any)[field.name] && (errors as any)[field.name])}
                          fullWidth
                          margin="normal"
                          helperText={(touched as any)[field.name] && (errors as any)[field.name]}
                          label={field.label}
                          name={field.name}
                          onBlur={handleBlur}
                          onChange={handleChange}
                          type={field.name === 'password' && !showPassword ? 'password' : field.type === 'password' ? 'text' : field.type}
                          autoComplete={field.name === 'email' ? 'email' : 'current-password'}
                          variant="outlined"
                          InputProps={{
                            startAdornment: icon(field.icon),
                            endAdornment: field.name === 'password' ? passwordAdornment : undefined
                          }}
                        />
                      ))}

                      <Box mt={1} textAlign="right">
                        <Link
                          component={RouterLink}
                          to="/account/recover-password"
                          underline="hover"
                          onClick={() => switchMode('forgot')}
                        >
                          <b>{t('lost_password')}</b>
                        </Link>
                      </Box>

                      <PrimaryButton
                        startIcon={isSubmitting ? <CircularProgress size="1rem" color="inherit" /> : null}
                        disabled={isSubmitting}
                        type="submit"
                        fullWidth
                        variant="contained"
                      >
                        {t('login')}
                      </PrimaryButton>

                      {isSSOEnabled && !ldapEnabled && (
                        <Box mt={3}>
                          <Box display="flex" alignItems="center" my={2}>
                            <Divider sx={{ flexGrow: 1 }} />
                            <Box px={2} color="text.secondary">
                              {t('or')}
                            </Box>
                            <Divider sx={{ flexGrow: 1 }} />
                          </Box>
                          <Button
                            onClick={() => {
                              window.location.href = `${apiUrl}oauth2/authorize/${oauth2Provider.toLowerCase()}`;
                            }}
                            fullWidth
                            variant="outlined"
                            sx={{
                              height: 52,
                              borderRadius: 3.5,
                              textTransform: 'none',
                              fontWeight: 600,
                              transition: `transform 0.3s ${EASE}`,
                              '&:hover': { transform: 'translateY(-2px)' }
                            }}
                          >
                            {t('continue_with_sso')}
                          </Button>
                        </Box>
                      )}
                    </form>
                  )}
                </Formik>
              )}

              {/* ---------- REGISTER ---------- */}
              {mode === 'register' && (
                <Formik
                  initialValues={{
                    firstName: '',
                    lastName: '',
                    email: searchParams.get('email') ?? '',
                    phone: '',
                    countryCode: '62',
                    password: '',
                    companyName: '',
                    submit: null
                  }}
                  validationSchema={Yup.object().shape({
                    firstName: Yup.string().max(255).required(t('required_firstName')),
                    lastName: Yup.string().max(255).required(t('required_lastName')),
                    email: Yup.string().email(t('invalid_email')).max(255).required(t('required_email')),
                    phone: Yup.string().matches(phoneRegExp, t('invalid_phone')),
                    countryCode: Yup.string().required(),
                    password: Yup.string().min(12).max(128).required(t('required_password')),
                    companyName: Yup.string().max(255).required(t('required_company'))
                  })}
                  onSubmit={handleRegister}
                >
                  {({ errors, handleBlur, handleChange, handleSubmit, touched, isSubmitting, values }) => (
                    <form noValidate onSubmit={handleSubmit}>
                      <Grid container spacing={2}>
                        <Grid item xs={12} sm={6}>
                          <Field
                            error={Boolean(touched.firstName && errors.firstName)}
                            fullWidth
                            margin="normal"
                            helperText={touched.firstName && errors.firstName}
                            label={t('first_name')}
                            name="firstName"
                            onBlur={handleBlur}
                            onChange={handleChange}
                            variant="outlined"
                            InputProps={{ startAdornment: icon(<PersonOutlinedIcon color="action" />) }}
                          />
                        </Grid>
                        <Grid item xs={12} sm={6}>
                          <Field
                            error={Boolean(touched.lastName && errors.lastName)}
                            fullWidth
                            margin="normal"
                            helperText={touched.lastName && errors.lastName}
                            label={t('last_name')}
                            name="lastName"
                            onBlur={handleBlur}
                            onChange={handleChange}
                            variant="outlined"
                            InputProps={{ startAdornment: icon(<PersonOutlinedIcon color="action" />) }}
                          />
                        </Grid>
                      </Grid>

                      <Field
                        error={Boolean(touched.email && errors.email)}
                        fullWidth
                        margin="normal"
                        helperText={touched.email && errors.email}
                        label={t('email')}
                        name="email"
                        onBlur={handleBlur}
                        onChange={handleChange}
                        type="email"
                        autoComplete="email"
                        variant="outlined"
                        InputProps={{ startAdornment: icon(<EmailIcon color="action" />) }}
                      />

                      <Grid container spacing={2}>
                        <Grid item xs={12} sm={5}>
                          <Field
                            fullWidth
                            margin="normal"
                            select
                            label={t('country_code')}
                            name="countryCode"
                            value={values.countryCode}
                            onChange={handleChange}
                            variant="outlined"
                            SelectProps={{ native: true }}
                          >
                            {countries.map((c) => (
                              <option key={c.code} value={c.phone}>
                                +{c.phone} {c.label}
                              </option>
                            ))}
                          </Field>
                        </Grid>
                        <Grid item xs={12} sm={7}>
                          <Field
                            error={Boolean(touched.phone && errors.phone)}
                            fullWidth
                            margin="normal"
                            helperText={touched.phone && errors.phone}
                            label={t('phone')}
                            name="phone"
                            onBlur={handleBlur}
                            onChange={handleChange}
                            type="tel"
                            variant="outlined"
                            InputProps={{ startAdornment: icon(<PhoneIphoneIcon color="action" />) }}
                          />
                        </Grid>
                      </Grid>

                      <Field
                        error={Boolean(touched.password && errors.password)}
                        fullWidth
                        margin="normal"
                        helperText={touched.password && errors.password}
                        label={t('password')}
                        name="password"
                        onBlur={handleBlur}
                        onChange={handleChange}
                        type={showPassword ? 'text' : 'password'}
                        autoComplete="new-password"
                        variant="outlined"
                        InputProps={{
                          startAdornment: icon(<LockOutlinedIcon color="action" />),
                          endAdornment: passwordAdornment
                        }}
                      />

                      <Field
                        error={Boolean(touched.companyName && errors.companyName)}
                        fullWidth
                        margin="normal"
                        helperText={touched.companyName && errors.companyName}
                        label={t('companyName')}
                        name="companyName"
                        onBlur={handleBlur}
                        onChange={handleChange}
                        variant="outlined"
                        InputProps={{ startAdornment: icon(<BusinessIcon color="action" />) }}
                      />

                      <PrimaryButton
                        startIcon={isSubmitting ? <CircularProgress size="1rem" color="inherit" /> : null}
                        disabled={isSubmitting}
                        type="submit"
                        fullWidth
                        variant="contained"
                      >
                        {t('create_your_account')}
                      </PrimaryButton>

                      <Typography mt={2} variant="body2" align="center" color="text.secondary">
                        {t('i_accept')}{' '}
                        <Link
                          color="primary"
                          underline="hover"
                          href={getLocalizedHomeUrl('terms-of-service', localStorage.getItem('i18nextLng') || 'en')}
                          target="_blank"
                          style={{ cursor: 'pointer' }}
                        >
                          {t('terms_conditions')}
                        </Link>
                        .
                      </Typography>
                    </form>
                  )}
                </Formik>
              )}

              {/* ---------- FORGOT ---------- */}
              {mode === 'forgot' && (
                <Formik
                  initialValues={{ email: searchParams.get('email') ?? '', submit: null }}
                  validationSchema={Yup.object().shape({
                    email: Yup.string()
                      .email(t('invalid_email'))
                      .max(255)
                      .required(t('required_email'))
                  })}
                  onSubmit={handleForgot}
                >
                  {({ errors, handleBlur, handleChange, handleSubmit, touched, isSubmitting, status, values }) => (
                    <form noValidate onSubmit={handleSubmit}>
                      <Field
                        error={Boolean(touched.email && errors.email)}
                        fullWidth
                        margin="normal"
                        helperText={touched.email && errors.email}
                        label={t('email')}
                        name="email"
                        value={values.email}
                        onBlur={handleBlur}
                        onChange={handleChange}
                        type="email"
                        autoComplete="email"
                        variant="outlined"
                        InputProps={{ startAdornment: icon(<EmailIcon color="action" />) }}
                      />

                      {status?.success && (
                        <Alert
                          severity="success"
                          sx={{ mt: 2, borderRadius: 3, animation: `${fadeUp} 0.4s ${EASE} both` }}
                        >
                          {t('verify_email')}
                        </Alert>
                      )}

                      <PrimaryButton
                        startIcon={isSubmitting ? <CircularProgress size="1rem" color="inherit" /> : null}
                        disabled={isSubmitting}
                        type="submit"
                        fullWidth
                        variant="contained"
                      >
                        {t('send_me_new_password')}
                      </PrimaryButton>
                    </form>
                  )}
                </Formik>
              )}

              {/* ---------- Footer link ---------- */}
              <Box mt={3} textAlign="center">
                {mode === 'forgot' ? (
                  <Link
                    component={RouterLink}
                    to="/account/login"
                    underline="hover"
                    sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.5 }}
                  >
                    <ArrowBackIcon fontSize="small" />
                    <b>{t('want_to_sign_in_again')}</b>
                  </Link>
                ) : (
                  <>
                    <Typography
                      variant="body2"
                      component="span"
                      color="text.secondary"
                      fontWeight={400}
                    >
                      {mode === 'login' ? t('no_account_yet') : t('account_already')}
                    </Typography>{' '}
                    <Link
                      component={RouterLink}
                      to={mode === 'login' ? '/account/register' : '/account/login'}
                      underline="hover"
                      onClick={() => switchMode(mode === 'login' ? 'register' : 'login')}
                    >
                      <b>{mode === 'login' ? t('signup_here') : t('signin_here')}</b>
                    </Link>
                  </>
                )}
              </Box>
            </Stage>
          </FormCard>
        </FormPanel>
      </Root>
    </>
  );
}

export default AuthUnified;
