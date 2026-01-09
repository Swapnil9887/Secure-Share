import React, { useState } from 'react';
import { 
  AppBar, Toolbar, Typography, Button, IconButton, Stack, 
  useMediaQuery, useTheme, Drawer, Box, List, ListItem, 
  ListItemButton, ListItemIcon, ListItemText 
} from '@mui/material';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import LockOpenIcon from '@mui/icons-material/LockOpen';
import HomeIcon from '@mui/icons-material/Home';
import DashboardIcon from '@mui/icons-material/Dashboard';
import LoginIcon from '@mui/icons-material/Login';
import LogoutIcon from '@mui/icons-material/Logout';
import AppRegistrationIcon from '@mui/icons-material/AppRegistration';
import MenuIcon from '@mui/icons-material/Menu';

const Navbar: React.FC = () => {
  const { isAuthenticated, logout } = useAuth();
  const navigate = useNavigate();
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const [mobileOpen, setMobileOpen] = useState(false);

  const handleDrawerToggle = () => {
    setMobileOpen(!mobileOpen);
  };

  const handleLogout = () => {
    logout();
    navigate('/');
    setMobileOpen(false);
  };

  const navButtonStyles = {
    color: 'white',
    textTransform: 'none',
    fontWeight: 600,
    '&:hover': {
      backgroundColor: 'rgba(255, 255, 255, 0.1)',
    },
  };

  const logoutButtonStyles = {
    color: 'white',
    textTransform: 'none',
    fontWeight: 600,
    '&:hover': {
      backgroundColor: 'rgba(255, 93, 93, 1)',
    },
  };

  const drawer = (
    <Box onClick={handleDrawerToggle} sx={{ textAlign: 'center', bgcolor: 'primary.main', color: 'white', height: '100%' }}>
      <Typography variant="h6" sx={{ my: 2 }}>
        Secure Share
      </Typography>
      <List>
        <ListItem disablePadding>
          <ListItemButton component={RouterLink} to="/" sx={{ color: 'white' }}>
            <ListItemIcon sx={{ color: 'white' }}><HomeIcon /></ListItemIcon>
            <ListItemText primary="Home" />
          </ListItemButton>
        </ListItem>

        {isAuthenticated ? (
          <>
            <ListItem disablePadding>
              <ListItemButton component={RouterLink} to="/dashboard" sx={{ color: 'white' }}>
                <ListItemIcon sx={{ color: 'white' }}><DashboardIcon /></ListItemIcon>
                <ListItemText primary="Dashboard" />
              </ListItemButton>
            </ListItem>
            <ListItem disablePadding>
              <ListItemButton onClick={handleLogout} sx={{ color: 'white' }}>
                <ListItemIcon sx={{ color: 'white' }}><LogoutIcon /></ListItemIcon>
                <ListItemText primary="Logout" />
              </ListItemButton>
            </ListItem>
          </>
        ) : (
          <>
            <ListItem disablePadding>
              <ListItemButton component={RouterLink} to="/login" sx={{ color: 'white' }}>
                <ListItemIcon sx={{ color: 'white' }}><LoginIcon /></ListItemIcon>
                <ListItemText primary="Login" />
              </ListItemButton>
            </ListItem>
            <ListItem disablePadding>
              <ListItemButton component={RouterLink} to="/register" sx={{ color: 'white' }}>
                <ListItemIcon sx={{ color: 'white' }}><AppRegistrationIcon /></ListItemIcon>
                <ListItemText primary="Register" />
              </ListItemButton>
            </ListItem>
          </>
        )}
      </List>
    </Box>
  );

  return (
    <>
      <AppBar 
        position="sticky" 
        sx={{ 
          backgroundColor: 'rgba(25, 118, 210, 0.8)',
          backdropFilter: 'blur(10px)',
          boxShadow: '0 4px 30px rgba(0, 0, 0, 0.1)',
          border: '1px solid rgba(255, 255, 255, 0.2)',
        }}
      >
        <Toolbar>
          <IconButton edge="start" color="inherit" aria-label="home" component={RouterLink} to="/">
            <LockOpenIcon sx={{ fontSize: { xs: 24, sm: 30 } }} />
          </IconButton>
          <Typography variant="h6" component="div" sx={{ flexGrow: 1, ml: 1, fontWeight: 700, fontSize: { xs: '1rem', sm: '1.25rem' } }}>
            Secure Share
          </Typography>

          {isMobile ? (
            <IconButton
              color="inherit"
              aria-label="open drawer"
              edge="start"
              onClick={handleDrawerToggle}
            >
              <MenuIcon />
            </IconButton>
          ) : (
            <Stack direction="row" spacing={1}>
              <Button sx={navButtonStyles} component={RouterLink} to="/" startIcon={<HomeIcon />}>
                Home
              </Button>

              {isAuthenticated ? (
                <>
                  <Button sx={navButtonStyles} component={RouterLink} to="/dashboard" startIcon={<DashboardIcon />}>
                    Dashboard
                  </Button>
                  <Button sx={logoutButtonStyles} onClick={handleLogout} startIcon={<LogoutIcon />}>
                    Logout
                  </Button>
                </>
              ) : (
                <>
                  <Button sx={navButtonStyles} component={RouterLink} to="/login" startIcon={<LoginIcon />}>
                    Login
                  </Button>
                  <Button 
                    variant="contained" 
                    color="secondary" 
                    component={RouterLink} 
                    to="/register"
                    startIcon={<AppRegistrationIcon />}
                    sx={{ 
                      fontWeight: 700,
                      borderRadius: 50,
                      fontSize: { xs: '0.75rem', sm: '0.875rem' }
                    }}
                  >
                    Register
                  </Button>
                </>
              )}
            </Stack>
          )}
        </Toolbar>
      </AppBar>

      <Drawer
        variant="temporary"
        open={mobileOpen}
        onClose={handleDrawerToggle}
        ModalProps={{
          keepMounted: true,
        }}
        sx={{
          display: { xs: 'block', md: 'none' },
          '& .MuiDrawer-paper': { boxSizing: 'border-box', width: 240 },
        }}
      >
        {drawer}
      </Drawer>
    </>
  );
};

export default Navbar;