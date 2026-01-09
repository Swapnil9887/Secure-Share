// src/components/Footer.tsx

import React from 'react';
import { Box, Typography, Link, Container, useMediaQuery, useTheme } from '@mui/material';

const Footer: React.FC = () => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  return (
    <Box sx={{ bgcolor: 'primary.dark', color: 'white', py: isMobile ? 2 : 3, mt: 'auto' }}>
      <Container maxWidth="lg">
        <Typography variant="body2" align="center" sx={{ mb: 1, fontSize: isMobile ? '0.75rem' : '0.875rem' }}>
          © {new Date().getFullYear()} Secure Share. All rights reserved.
        </Typography>
        <Typography variant="body2" align="center" sx={{ fontSize: isMobile ? '0.75rem' : '0.875rem' }}>
          <Link href="#" color="inherit" sx={{ mx: isMobile ? 0.5 : 1, fontSize: 'inherit' }}>Privacy Policy</Link>
          <Link href="#" color="inherit" sx={{ mx: isMobile ? 0.5 : 1, fontSize: 'inherit' }}>Terms of Service</Link>
        </Typography>
      </Container>
    </Box>
  );
};

export default Footer;