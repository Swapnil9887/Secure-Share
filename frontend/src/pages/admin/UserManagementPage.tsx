/**
 * @file UserManagementPage.tsx
 * @description Admin interface for managing users.
 *              Supports pagination, search, create, delete, and responsive layout.
 */

import React, { useState, useMemo } from 'react';
import { useQuery, useMutation, useQueryClient, keepPreviousData } from '@tanstack/react-query';
import { getUsers, deleteUser, createUser } from '../../api/adminService';
import type { PaginatedResponse, AdminUser } from '../../api/adminService';
import { useNavigate } from 'react-router-dom';
import {
  Box, Typography, CircularProgress, Alert, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, IconButton, Chip, TablePagination, Button, Dialog, DialogTitle,
  DialogContent, DialogActions, TextField, MenuItem, Snackbar, useMediaQuery, type Theme
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import VisibilityIcon from '@mui/icons-material/Visibility';

/**
 * @component UserManagementPage
 * @description Admin page to view, search, create, and delete users.
 *              Includes responsive table, pagination, and notifications.
 */
const UserManagementPage: React.FC = () => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const isMobile = useMediaQuery((theme: Theme) => theme.breakpoints.down('sm'));

  // Pagination state
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(10);

  // Create user dialog state
  const [createDialog, setCreateDialog] = useState(false);

  // Form data for new user
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    password: '',
    role: 'user' as 'user' | 'admin',
  });

  // Search and notification states
  const [searchTerm, setSearchTerm] = useState('');
  const [notification, setNotification] = useState<{
    open: boolean;
    message: string;
    severity: 'success' | 'error';
  }>({ open: false, message: '', severity: 'success' });

  /**
   * Fetch paginated users from backend
   */
  const { data, isLoading, isError, error } = useQuery<PaginatedResponse<AdminUser>>({
    queryKey: ['adminUsers', page, rowsPerPage],
    queryFn: () => getUsers(page + 1, rowsPerPage),
    placeholderData: keepPreviousData,
  });

  /**
   * Filter users by name or email
   */
  const filteredUsers = useMemo(() => {
    if (!data?.data) return [];
    return data.data.filter(
      (user) =>
        user.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
        user.email.toLowerCase().includes(searchTerm.toLowerCase())
    );
  }, [data, searchTerm]);

  /**
   * Mutation for deleting a user
   */
  const deleteUserMutation = useMutation({
    mutationFn: deleteUser,
    onSuccess: () => {
      setNotification({ open: true, message: 'User deleted successfully', severity: 'success' });
      queryClient.invalidateQueries({ queryKey: ['adminUsers'] });
    },
    onError: (err: Error) => setNotification({ open: true, message: err.message, severity: 'error' }),
  });

  /**
   * Mutation for creating a user
   */
  const createUserMutation = useMutation({
    mutationFn: createUser,
    onSuccess: () => {
      setNotification({ open: true, message: 'User created successfully', severity: 'success' });
      queryClient.invalidateQueries({ queryKey: ['adminUsers'] });
      setCreateDialog(false);
      setFormData({ name: '', email: '', password: '', role: 'user' });
    },
    onError: (err: Error) => setNotification({ open: true, message: err.message, severity: 'error' }),
  });

  /**
   * Confirm deletion of a user
   */
  const handleDelete = (userId: string, userName: string) => {
    if (window.confirm(`Are you sure you want to delete "${userName}"?`)) {
      deleteUserMutation.mutate(userId);
    }
  };

  /**
   * Submit create user form
   */
  const handleCreateSubmit = () => createUserMutation.mutate(formData);

  if (isLoading && !data) return <Box display="flex" justifyContent="center" mt={5}><CircularProgress /></Box>;
  if (isError) return <Alert severity="error">{(error as Error).message}</Alert>;

  return (
    <Box mt={-10}>
      {/* Header with create button */}
      <Box display="flex" flexDirection={{ xs: 'column', sm: 'row' }} justifyContent="space-between" alignItems={{ xs: 'flex-start', sm: 'center' }} mb={2} gap={1}>
        <Typography variant="h4" sx={{ fontSize: { xs: '1.75rem', sm: '2.125rem' } }}>User Management</Typography>
        <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreateDialog(true)} size={isMobile ? 'small' : 'medium'}>
          Create User
        </Button>
      </Box>

      {/* Search Field */}
      <Paper sx={{ overflow: 'hidden' }}>
        <Box p={2}>
          <TextField
            fullWidth
            label="Search by name or email..."
            variant="outlined"
            onChange={(e) => setSearchTerm(e.target.value)}
            size="small"
          />
        </Box>

        {/* Users Table */}
        <TableContainer sx={{ maxHeight: 440 }}>
          <Table stickyHeader size={isMobile ? 'small' : 'medium'}>
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                {!isMobile && <TableCell>Email</TableCell>}
                <TableCell>Role</TableCell>
                <TableCell>Status</TableCell>
                {!isMobile && <TableCell>Joined</TableCell>}
                <TableCell align="center">Actions</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filteredUsers.map((user) => (
                <TableRow key={user.id} hover>
                  <TableCell sx={{ maxWidth: isMobile ? 120 : 'auto', overflow: 'hidden', textOverflow: 'ellipsis' }}>{user.name}</TableCell>
                  {!isMobile && <TableCell>{user.email}</TableCell>}
                  <TableCell><Chip label={user.role} size="small" /></TableCell>
                  <TableCell>
                    <Chip label={user.is_active ? 'Active' : 'Inactive'} color={user.is_active ? 'success' : 'error'} size="small" />
                  </TableCell>
                  {!isMobile && <TableCell>{new Date(user.created_at).toLocaleDateString()}</TableCell>}
                  <TableCell align="center">
                    <IconButton title="View Details" color="primary" onClick={() => navigate(`/admin/users/${user.id}`)} size={isMobile ? 'small' : 'medium'}>
                      <VisibilityIcon fontSize={isMobile ? 'small' : 'medium'} />
                    </IconButton>
                    <IconButton title="Delete User" color="error" onClick={() => handleDelete(user.id, user.name)} size={isMobile ? 'small' : 'medium'}>
                      <DeleteIcon fontSize={isMobile ? 'small' : 'medium'} />
                    </IconButton>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>

        {/* Pagination */}
        <TablePagination
          rowsPerPageOptions={[5, 10, 25]}
          component="div"
          count={data?.total || 0}
          rowsPerPage={rowsPerPage}
          page={page}
          onPageChange={(e, newPage) => setPage(newPage)}
          onRowsPerPageChange={(e) => { setRowsPerPage(parseInt(e.target.value, 10)); setPage(0); }}
          labelRowsPerPage="Rows:"
        />
      </Paper>

      {/* Create User Dialog */}
      <Dialog open={createDialog} onClose={() => setCreateDialog(false)} fullWidth maxWidth="sm">
        <DialogTitle>Create New User</DialogTitle>
        <DialogContent>
          <TextField autoFocus margin="dense" label="Name" fullWidth value={formData.name} onChange={(e) => setFormData({ ...formData, name: e.target.value })} size="small" />
          <TextField margin="dense" label="Email" type="email" fullWidth value={formData.email} onChange={(e) => setFormData({ ...formData, email: e.target.value })} size="small" />
          <TextField margin="dense" label="Password" type="password" fullWidth value={formData.password} onChange={(e) => setFormData({ ...formData, password: e.target.value })} size="small" />
          <TextField margin="dense" label="Role" select fullWidth value={formData.role} onChange={(e) => setFormData({ ...formData, role: e.target.value as 'user' | 'admin' })} size="small">
            <MenuItem value="user">User</MenuItem>
            <MenuItem value="admin">Admin</MenuItem>
          </TextField>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCreateDialog(false)}>Cancel</Button>
          <Button onClick={handleCreateSubmit} disabled={createUserMutation.isPending}>
            {createUserMutation.isPending ? <CircularProgress size={24} /> : 'Create'}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Snackbar Notifications */}
      <Snackbar open={notification.open} autoHideDuration={6000} onClose={() => setNotification({ ...notification, open: false })} anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}>
        <Alert severity={notification.severity} sx={{ width: '100%' }}>{notification.message}</Alert>
      </Snackbar>
    </Box>
  );
};

export default UserManagementPage;
