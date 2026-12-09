import { Helmet } from 'react-helmet-async';

import { Box, Grid, Typography, Card, CardContent, Divider } from '@mui/material';
import { useTranslation } from 'react-i18next';
import useTitle from 'src/hooks/useTitle';
import InfoTwoToneIcon from '@mui/icons-material/InfoTwoTone';

function About() {
  const { t } = useTranslation();
  useTitle(t('about'));

  const version = '1.0.0';
  const buildDate = '2026';

  return (
    <>
      <Helmet>
        <title>{t('about')} - AXIIS CMMS</title>
      </Helmet>
      <Box sx={{ px: 4, py: 3 }}>
        <Grid container spacing={3} justifyContent="center">
          <Grid item xs={12} md={8}>
            <Card>
              <CardContent sx={{ textAlign: 'center', py: 4 }}>
                <InfoTwoToneIcon sx={{ fontSize: 64, color: 'primary.main', mb: 2 }} />
                <Typography variant="h3" component="h1" gutterBottom>
                  AXIIS CMMS
                </Typography>
                <Typography variant="h6" color="primary.main" gutterBottom>
                  Asset Excellence, Inspection Integrated System
                </Typography>
                <Divider sx={{ my: 3 }} />
                <Typography variant="body1" color="text.secondary" paragraph>
                  Created by Muhammad Saifulloh — Automation Engineer
                </Typography>
                <Typography variant="body1" color="text.secondary" paragraph>
                  Support & Design: 
                  <li>
                    Brilian Mukti al najib -- Manager of Engineer CP3
                    </li>
                  <li>
                    Diki Prasetyo -- JM of Engineer CP3
                  </li>
                </Typography>
                <Divider sx={{ my: 3 }} />
                <Typography variant="body2" color="text.secondary" paragraph>
                  Inspired by AtlasCMMS
                </Typography>
                <Box sx={{ mt: 3, mb: 2 }}>
                  <Typography variant="body2" color="text.secondary">
                    Version: {version}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    Build: {buildDate}
                  </Typography>
                </Box>
                <Typography variant="caption" color="text.disabled" paragraph>
                  © {new Date().getFullYear()} AXIIS CMMS. All rights reserved.
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </Box>
    </>
  );
}

export default About;