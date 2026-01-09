import React from 'react';
import { Outlet, NavLink, useLocation } from 'react-router-dom';
import {
  Box, Drawer, List, ListItem, ListItemButton, ListItemIcon, ListItemText,
  AppBar, Toolbar, Typography, CssBaseline, IconButton, useMediaQuery, type Theme
} from '@mui/material';
import DashboardIcon from '@mui/icons-material/Dashboard';
import PeopleIcon from '@mui/icons-material/People';
import FolderIcon from '@mui/icons-material/Folder';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import MenuIcon from '@mui/icons-material/Menu';

/** Width constants for responsive drawer layout */
const DRAWER_WIDTH = 240;
const MOBILE_DRAWER_WIDTH = 280;

/** Navigation item configuration */
interface NavItem {
  text: string;
  icon: React.ReactElement;
  path: string;
}

/**
 * AdminLayout component providing responsive navigation structure for admin panel
 * Features mobile-friendly drawer with toggle and active route highlighting
 */
const AdminLayout: React.FC = () => {
  const location = useLocation();
  const isMobile = useMediaQuery((theme: Theme) => theme.breakpoints.down('md'));
  const [mobileOpen, setMobileOpen] = React.useState(false);

  /** Navigation configuration for admin panel sections */
  const navItems: NavItem[] = [
    { text: 'Dashboard', icon: <DashboardIcon />, path: '/admin' },
    { text: 'Users', icon: <PeopleIcon />, path: '/admin/users' },
    { text: 'Files', icon: <FolderIcon />, path: '/admin/files' },
  ];

  /** Toggle mobile drawer visibility */
  const handleDrawerToggle = (): void => {
    setMobileOpen(!mobileOpen);
  };

  /** Render navigation drawer content with active route highlighting */
  const drawer = (
    <Box>
      <Toolbar>
        <Typography variant="h6">Secure Share</Typography>
        {/* Show back button in mobile view to close drawer */}
        {isMobile && (
          <IconButton onClick={handleDrawerToggle} sx={{ ml: 'auto' }}>
            <ArrowBackIcon />
          </IconButton>
        )}
      </Toolbar>
      
      <List>
        {/* Map navigation items with active state detection */}
        {navItems.map((item) => {
          const isActive = location.pathname === item.path || 
                          (item.path !== '/admin' && location.pathname.startsWith(item.path));
          
          return (
            <ListItem key={item.text} disablePadding>
              <ListItemButton
                component={NavLink}
                to={item.path}
                onClick={() => isMobile && setMobileOpen(false)}
                sx={{
                  backgroundColor: isActive ? 'action.selected' : 'transparent',
                  '&:hover': { backgroundColor: 'action.hover' },
                }}
              >
                <ListItemIcon>{item.icon}</ListItemIcon>
                <ListItemText primary={item.text} />
              </ListItemButton>
            </ListItem>
          );
        })}
        
        {/* Return to main application navigation */}
        <ListItem disablePadding>
          <ListItemButton 
            component={NavLink} 
            to="/dashboard" 
            onClick={() => isMobile && setMobileOpen(false)}
          >
            <ListItemIcon><ArrowBackIcon /></ListItemIcon>
            <ListItemText primary="Back to App" />
          </ListItemButton>
        </ListItem>
      </List>
    </Box>
  );

  return (
    <Box sx={{ display: 'flex' }}>
      <CssBaseline />
      
      {/* App bar with responsive positioning */}
      <AppBar
        position="fixed"
        sx={{
          width: { md: `calc(100% - ${DRAWER_WIDTH}px)` },
          ml: { md: `${DRAWER_WIDTH}px` },
        }}
      >
        <Toolbar>
          {/* Mobile menu toggle button */}
          {isMobile && (
            <IconButton
              color="inherit"
              edge="start"
              onClick={handleDrawerToggle}
              sx={{ mr: 2 }}
            >
              <MenuIcon />
            </IconButton>
          )}
          <Typography variant="h6" noWrap component="div">
            Admin Panel
          </Typography>
        </Toolbar>
      </AppBar>
      
      {/* Navigation drawer with responsive behavior */}
      <Box component="nav" sx={{ width: { md: DRAWER_WIDTH }, flexShrink: { md: 0 } }}>
        {isMobile ? (
          // Mobile temporary drawer
          <Drawer
            variant="temporary"
            open={mobileOpen}
            onClose={handleDrawerToggle}
            ModalProps={{ keepMounted: true }} // Better mobile performance
            sx={{
              '& .MuiDrawer-paper': {
                boxSizing: 'border-box',
                width: MOBILE_DRAWER_WIDTH,
              },
            }}
          >
            {drawer}
          </Drawer>
        ) : (
          // Desktop permanent drawer
          <Drawer
            variant="permanent"
            sx={{
              '& .MuiDrawer-paper': {
                boxSizing: 'border-box',
                width: DRAWER_WIDTH,
              },
            }}
            open
          >
            {drawer}
          </Drawer>
        )}
      </Box>

      {/* Main content area with responsive spacing */}
      <Box
        component="main"
        sx={{
          flexGrow: 1,
          p: 3,
          width: { md: `calc(100% - ${DRAWER_WIDTH}px)` },
          mt: { xs: '56px', sm: '64px' } // Account for app bar height
        }}
      >
        <Toolbar /> {/* Spacer for fixed app bar */}
        <Outlet /> {/* Nested route content */}
      </Box>
    </Box>
  );
};

export default AdminLayout;