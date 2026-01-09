import React from 'react';
import { Snackbar, Alert, AlertTitle, useMediaQuery, useTheme } from '@mui/material';

interface Props {
  open: boolean;
  onClose: () => void;
  retryAfter: number | null;
}

const RateLimitToast: React.FC<Props> = ({ open, onClose, retryAfter }) => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  return (
    <Snackbar
      open={open}
      autoHideDuration={6000}
      onClose={onClose}
      anchorOrigin={{ vertical: "top", horizontal: "center" }}
      sx={{
        '& .MuiSnackbarContent-root': {
          flexWrap: 'nowrap',
        }
      }}
    >
      <Alert severity="warning" onClose={onClose} sx={{ width: '100%', maxWidth: isMobile ? '90vw' : '400px' }}>
        <AlertTitle sx={{ fontSize: isMobile ? '0.875rem' : '1rem', mb: 0.5 }}>Rate Limit Reached</AlertTitle>
        Too many requests.
        {retryAfter ? ` Please try again in ${retryAfter} seconds.` : ' Please try again later.'}
      </Alert>
    </Snackbar>
  );
};

export default RateLimitToast;