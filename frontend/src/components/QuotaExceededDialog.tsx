import React from 'react';
import { Dialog, DialogTitle, DialogContent, Typography, Box, LinearProgress, DialogActions, Button, useMediaQuery, useTheme } from '@mui/material';

interface QuotaDetails {
  used_storage_bytes: number;
  max_storage_bytes: number;
  usage_percentage: number;
  used_human_readable: string;
  max_human_readable: string;
}

interface Props {
  open: boolean;
  onClose: () => void;
  quota: QuotaDetails | null;
}

const QuotaExceededDialog: React.FC<Props> = ({ open, onClose, quota }) => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));

  if (!quota) return null;

  return (
    <Dialog 
      open={open} 
      onClose={onClose}
      fullScreen={isMobile}
      PaperProps={{
        sx: {
          m: isMobile ? 0 : 2,
          width: isMobile ? '100%' : 'auto',
          maxWidth: isMobile ? '100%' : '500px'
        }
      }}
    >
      <DialogTitle sx={{ fontSize: isMobile ? '1.1rem' : '1.25rem' }}>Storage Quota Exceeded</DialogTitle>
      <DialogContent>
        <Typography gutterBottom variant={isMobile ? 'body2' : 'body1'}>
          You don't have enough space to complete this action.
        </Typography>
        <Box sx={{ mt: 2 }}>
          <Box display="flex" justifyContent="space-between">
            <Typography variant="body2" fontSize={isMobile ? '0.75rem' : '0.875rem'}>{quota.used_human_readable} used</Typography>
            <Typography variant="body2" fontSize={isMobile ? '0.75rem' : '0.875rem'}>Limit: {quota.max_human_readable}</Typography>
          </Box>
          <LinearProgress variant="determinate" value={quota.usage_percentage} color="error" sx={{ my: 1, height: 8, borderRadius: 4 }} />
          <Typography variant="caption" color="text.secondary" fontSize={isMobile ? '0.7rem' : '0.75rem'}>{quota.usage_percentage.toFixed(1)}% full</Typography>
        </Box>
      </DialogContent>
      <DialogActions sx={{ px: isMobile ? 2 : 3, pb: isMobile ? 2 : 1 }}>
        <Button onClick={onClose} color="primary" autoFocus size={isMobile ? 'small' : 'medium'}>
          OK
        </Button>
      </DialogActions>
    </Dialog>
  );
};

export default QuotaExceededDialog;