import {
  Box,
  debounce,
  Grid,
  MenuItem,
  Select,
  TextField,
  Typography,
  InputAdornment
} from '@mui/material';
import { useTranslation } from 'react-i18next';
import { Field, Formik } from 'formik';
import * as Yup from 'yup';
import useAuth from '../../../../hooks/useAuth';
import internationalization, {
  loadLanguage,
  supportedLanguages
} from '../../../../i18n/i18n';
import { useContext, useMemo } from 'react';
import { CustomSnackBarContext } from '../../../../contexts/CustomSnackBarContext';

function GeneralSettings() {
  const { t }: { t: any } = useTranslation();
  const switchLanguage = async ({ lng }: { lng: any }) => {
    await loadLanguage(lng);
    internationalization.changeLanguage(lng);
  };
  const { showSnackBar } = useContext(CustomSnackBarContext);
  const { patchGeneralPreferences, companySettings } = useAuth();
  const { generalPreferences } = companySettings;

  const onDaysBeforePMNotifChange = (event) =>
    patchGeneralPreferences({
      daysBeforePrevMaintNotification: Number(event.target.value)
    }).then(() => showSnackBar(t('changes_saved_success'), 'success'));
  const debouncedPMNotifChange = useMemo(
    () => debounce(onDaysBeforePMNotifChange, 1300),
    []
  );
  const onCsvSeparatorChange = (event) =>
    patchGeneralPreferences({
      csvSeparator: event.target.value
    }).then(() => showSnackBar(t('changes_saved_success'), 'success'));
  const debouncedCsvSeparatorChange = useMemo(
    () => debounce(onCsvSeparatorChange, 1300),
    []
  );
  const onBrandColorChange = (event) =>
    patchGeneralPreferences({
      color: event.target.value
    }).then(() => showSnackBar(t('changes_saved_success'), 'success'));
  const debouncedBrandColorChange = useMemo(
    () => debounce(onBrandColorChange, 1300),
    []
  );
  const onSubmit = async (
    _values,
    { resetForm, setErrors, setStatus, setSubmitting }
  ) => {};

  const timezones = useMemo(() => {
    const supported = (Intl as any).supportedValuesOf('timeZone');
    const current = generalPreferences.timeZone;
    return current && !supported.includes(current)
      ? [current, ...supported]
      : supported;
  }, [generalPreferences.timeZone]);
  return (
    <Grid item xs={12}>
      <Box p={2.5}>
        <Formik
          initialValues={generalPreferences}
          validationSchema={Yup.object().shape({
            language: Yup.string(),
            dateFormat: Yup.string(),
            timeZone: Yup.string(),
            currency: Yup.string(),
            businessType: Yup.string()
          })}
          onSubmit={onSubmit}
        >
          {({
            errors,
            handleBlur,
            handleChange,
            handleSubmit,
            isSubmitting,
            touched,
            values
          }) => (
            <form onSubmit={handleSubmit}>
              <Grid container spacing={3}>
                <Grid item xs={12}>
                  <Grid container spacing={2}>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('language')}
                      </Typography>
                      <Field
                        onChange={(event) => {
                          patchGeneralPreferences({
                            language: event.target.value
                          });
                          switchLanguage({
                            lng: event.target.value.toLowerCase()
                          });
                        }}
                        value={generalPreferences.language}
                        as={Select}
                        name="language"
                      >
                        {supportedLanguages.map((language) => (
                          <MenuItem
                            key={language.code}
                            value={language.code.toUpperCase()}
                          >
                            {language.label}
                          </MenuItem>
                        ))}
                      </Field>
                    </Grid>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('date_format')}
                      </Typography>
                      <Field
                        onChange={(event) =>
                          patchGeneralPreferences({
                            dateFormat: event.target.value
                          })
                        }
                        value={generalPreferences.dateFormat}
                        as={Select}
                        name="dateFormat"
                      >
                        <MenuItem value="MMDDYY">MM/DD/YY</MenuItem>
                        <MenuItem value="DDMMYY">DD/MM/YY</MenuItem>
                      </Field>
                    </Grid>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('time_zone')}
                      </Typography>
                      <Field
                        onChange={(event) =>
                          patchGeneralPreferences({
                            timeZone: event.target.value
                          })
                        }
                        value={generalPreferences.timeZone}
                        as={Select}
                        name="timeZone"
                      >
                        {timezones.map((timezone) => (
                          <MenuItem key={timezone} value={timezone}>
                            {timezone}
                          </MenuItem>
                        ))}
                      </Field>
                    </Grid>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('days_before_pm_notification')}
                      </Typography>
                      <TextField
                        onChange={debouncedPMNotifChange}
                        type={'number'}
                        defaultValue={
                          generalPreferences.daysBeforePrevMaintNotification
                        }
                        name="daysBeforePrevMaintNotification"
                        InputProps={{
                          endAdornment: <Typography>{t('day')}</Typography>
                        }}
                      />
                    </Grid>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('csv_separator')}
                      </Typography>
                      <TextField
                        onChange={debouncedCsvSeparatorChange}
                        type={'text'}
                        defaultValue={generalPreferences.csvSeparator}
                        name="csvSeparator"
                        sx={{ maxWidth: '50px' }}
                      />
                    </Grid>
                    <Grid item xs={12}>
                      <Typography variant="h6" sx={{ mb: 0.5 }}>
                        {t('brand_color')}
                      </Typography>
                      <TextField
                        onChange={debouncedBrandColorChange}
                        type={'text'}
                        defaultValue={generalPreferences.color || ''}
                        name="color"
                        placeholder="#1975ff"
                        InputProps={{
                          startAdornment: (
                            <InputAdornment position="start">
                              <input
                                type="color"
                                defaultValue={
                                  generalPreferences.color || '#5569ff'
                                }
                                onChange={debounce(
                                  (e) =>
                                    patchGeneralPreferences({
                                      color: e.target.value
                                    }).then(() =>
                                      showSnackBar(
                                        t('changes_saved_success'),
                                        'success'
                                      )
                                    ),
                                  2000
                                )}
                                style={{
                                  width: 32,
                                  height: 32,
                                  padding: 0,
                                  border: 'none',
                                  cursor: 'pointer',
                                  background: 'none'
                                }}
                              />
                            </InputAdornment>
                          )
                        }}
                      />
                    </Grid>
                    {/*<Grid item xs={12}>
                        <Typography variant="h6" sx={{ mb: 0.5 }}>
                          {t('business_type')}
                        </Typography>
                        <Field
                          onChange={(event) =>
                            patchGeneralPreferences({
                              businessType: event.target.value
                            })
                          }
                          value={generalPreferences.businessType}
                          as={Select}
                          name="businessType"
                        >
                          <MenuItem value="GENERAL_ASSET_MANAGEMENT">
                            {t('general_asset_management')}
                          </MenuItem>
                          <MenuItem value="PHYSICAL_ASSET_MANAGEMENT">
                            {t('physical_asset_management')}
                          </MenuItem>
                        </Field>
                      </Grid>*/}
                  </Grid>
                </Grid>
              </Grid>
            </form>
          )}
        </Formik>
      </Box>
    </Grid>
  );
}

export default GeneralSettings;
