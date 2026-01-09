import React, { useState, useEffect } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  getUser,
  getUserQuota,
  updateUser,
  updateUserQuota,
} from "../../api/adminService";
import type { AdminUser } from "../../api/adminService";
import {
  Box,
  Typography,
  CircularProgress,
  Alert,
  Card,
  CardContent,
  CardActions,
  Button,
  Chip,
  LinearProgress,
  Snackbar,
  Dialog,
  DialogTitle,
  DialogContent,
  TextField,
  DialogActions,
  MenuItem,
  Switch,
  FormControlLabel,
} from "@mui/material";
import EditIcon from "@mui/icons-material/Edit";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import { formatFileSize } from "../../utils/formatSize";

/** Form data structure for editing user profile */
type EditFormData = Partial<Pick<AdminUser, "name" | "role" | "is_active">>;

/** Notification state interface */
interface NotificationState {
  open: boolean;
  message: string;
  severity: "success" | "error";
}

/**
 * User Detail Page for admin management of individual users
 * Provides user profile editing and quota management functionality
 */
const UserDetailPage: React.FC = () => {
  const { userId } = useParams<{ userId: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  // State management for modals and forms
  const [isEditUserModalOpen, setEditUserModalOpen] = useState(false);
  const [isEditQuotaModalOpen, setEditQuotaModalOpen] = useState(false);
  const [editFormData, setEditFormData] = useState<EditFormData>({});
  const [newQuota, setNewQuota] = useState<number>(0);
  const [notification, setNotification] = useState<NotificationState>({
    open: false,
    message: "",
    severity: "success",
  });

  // Fetch user profile data
  const {
    data: user,
    isLoading: isUserLoading,
    isError: isUserError,
    error: userError,
  } = useQuery({
    queryKey: ["adminUser", userId],
    queryFn: () => getUser(userId!),
    enabled: !!userId, // Only fetch if userId is available
  });

  // Fetch user quota information
  const { data: quota, isLoading: isQuotaLoading } = useQuery({
    queryKey: ["userQuota", userId],
    queryFn: () => getUserQuota(userId!),
    enabled: !!userId,
  });

  // Initialize form data when user or quota data is loaded
  useEffect(() => {
    if (user) {
      setEditFormData({
        name: user.name,
        role: user.role,
        is_active: user.is_active,
      });
    }
    if (quota) {
      setNewQuota(quota.max_storage_bytes);
    }
  }, [user, quota]);

  /** Mutation for updating user profile data */
  const updateUserMutation = useMutation({
    mutationFn: (userData: EditFormData) => updateUser(userId!, userData),
    onSuccess: () => {
      showNotification("User updated successfully", "success");
      queryClient.invalidateQueries({ queryKey: ["adminUser", userId] });
      queryClient.invalidateQueries({ queryKey: ["adminUsers"] });
      setEditUserModalOpen(false);
    },
    onError: (err: Error) => showNotification(err.message, "error"),
  });

  /** Mutation for updating user storage quota */
  const updateQuotaMutation = useMutation({
    mutationFn: (maxStorageBytes: number) =>
      updateUserQuota(userId!, maxStorageBytes),
    onSuccess: () => {
      showNotification("Quota updated successfully", "success");
      queryClient.invalidateQueries({ queryKey: ["userQuota", userId] });
      setEditQuotaModalOpen(false);
    },
    onError: (err: any) => {
      const errorMessage = err.response?.data?.message || err.message || "Failed to update quota";
      showNotification(errorMessage, "error");
    },
  });

  /** Helper function to display notifications */
  const showNotification = (message: string, severity: "success" | "error"): void => {
    setNotification({ open: true, message, severity });
  };

  /** Handle quota form submission with MB to bytes conversion */
  const handleQuotaSubmit = (): void => {
    updateQuotaMutation.mutate(newQuota * 1024 * 1024);
  };

  // Show loading state while fetching data
  if (isUserLoading || isQuotaLoading) {
    return (
      <Box display="flex" justifyContent="center" mt={5}>
        <CircularProgress />
      </Box>
    );
  }

  // Show error state if user data fails to load
  if (isUserError) {
    return <Alert severity="error">{(userError as Error).message}</Alert>;
  }

  return (
    <Box>
      {/* Navigation header */}
      <Button
        startIcon={<ArrowBackIcon />}
        onClick={() => navigate("/admin/users")}
        sx={{ mb: 2 }}
      >
        Back to Users
      </Button>
      
      <Typography variant="h4" gutterBottom>
        Manage User: {user?.name}
      </Typography>

      {/* Main content layout - responsive card grid */}
      <Box display="flex" flexDirection={{ xs: "column", md: "row" }} gap={3}>
        
        {/* User Profile Card */}
        <Box flex={{ md: 5 }}>
          <Card>
            <CardContent>
              <Typography variant="h6">User Profile</Typography>
              <Typography color="text.secondary" gutterBottom>
                ID: {user?.id}
              </Typography>
              
              <Typography mt={2}>
                <strong>Email:</strong> {user?.email}
              </Typography>
              
              <Typography>
                <strong>Role:</strong>{" "}
                <Chip
                  label={user?.role}
                  size="small"
                  color={user?.role === "admin" ? "secondary" : "default"}
                />
              </Typography>
              
              <Typography>
                <strong>Status:</strong>{" "}
                <Chip
                  label={user?.is_active ? "Active" : "Inactive"}
                  size="small"
                  color={user?.is_active ? "success" : "error"}
                />
              </Typography>
              
              <Typography>
                <strong>Joined:</strong>{" "}
                {new Date(user?.created_at || "").toLocaleString()}
              </Typography>
            </CardContent>
            
            <CardActions>
              <Button
                startIcon={<EditIcon />}
                onClick={() => setEditUserModalOpen(true)}
              >
                Edit Profile
              </Button>
            </CardActions>
          </Card>
        </Box>

        {/* Quota Management Card */}
        <Box flex={{ md: 7 }}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Storage Quota
              </Typography>
              
              {quota && (
                <>
                  <Box display="flex" justifyContent="space-between">
                    <Typography variant="body2">
                      {formatFileSize(quota.used_storage_bytes)} used
                    </Typography>
                    <Typography variant="body2">
                      Total: {formatFileSize(quota.max_storage_bytes)}
                    </Typography>
                  </Box>
                  
                  <LinearProgress
                    variant="determinate"
                    value={quota.usage_percentage}
                    sx={{ my: 1 }}
                  />
                  
                  <Typography variant="caption" color="text.secondary">
                    {quota.usage_percentage.toFixed(2)}% full
                  </Typography>
                </>
              )}
            </CardContent>
            
            <CardActions>
              <Button
                startIcon={<EditIcon />}
                onClick={() => setEditQuotaModalOpen(true)}
              >
                Update Quota
              </Button>
            </CardActions>
          </Card>
        </Box>
      </Box>

      {/* Edit User Profile Modal */}
      <Dialog
        open={isEditUserModalOpen}
        onClose={() => setEditUserModalOpen(false)}
      >
        <DialogTitle>Edit User Profile</DialogTitle>
        <DialogContent>
          <TextField
            margin="dense"
            label="Name"
            fullWidth
            value={editFormData.name || ""}
            onChange={(e) =>
              setEditFormData({ ...editFormData, name: e.target.value })
            }
          />
          
          <TextField
            margin="dense"
            label="Role"
            select
            fullWidth
            value={editFormData.role || "user"}
            onChange={(e) =>
              setEditFormData({ ...editFormData, role: e.target.value })
            }
          >
            <MenuItem value="user">User</MenuItem>
            <MenuItem value="admin">Admin</MenuItem>
          </TextField>
          
          <FormControlLabel
            control={
              <Switch
                checked={editFormData.is_active ?? false}
                onChange={(e) =>
                  setEditFormData({
                    ...editFormData,
                    is_active: e.target.checked,
                  })
                }
              />
            }
            label="User is Active"
          />
        </DialogContent>
        
        <DialogActions>
          <Button onClick={() => setEditUserModalOpen(false)}>Cancel</Button>
          <Button
            onClick={() => updateUserMutation.mutate(editFormData)}
            disabled={updateUserMutation.isPending}
          >
            {updateUserMutation.isPending ? (
              <CircularProgress size={24} />
            ) : (
              "Save Changes"
            )}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Edit Quota Modal */}
      <Dialog
        open={isEditQuotaModalOpen}
        onClose={() => setEditQuotaModalOpen(false)}
      >
        <DialogTitle>Update Storage Quota</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            margin="dense"
            label="New Quota (in MB)"
            type="number"
            fullWidth
            defaultValue={quota ? quota.max_storage_bytes / 1024 / 1024 : 0}
            onChange={(e) => setNewQuota(Number(e.target.value))}
            helperText={`Current max size is ${formatFileSize(
              quota?.max_storage_bytes || 0
            )}`}
          />
        </DialogContent>
        
        <DialogActions>
          <Button onClick={() => setEditQuotaModalOpen(false)}>Cancel</Button>
          <Button
            onClick={handleQuotaSubmit}
            disabled={updateQuotaMutation.isPending}
          >
            {updateQuotaMutation.isPending ? (
              <CircularProgress size={24} />
            ) : (
              "Update"
            )}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Global notification system */}
      <Snackbar
        open={notification.open}
        autoHideDuration={6000}
        onClose={() => setNotification({ ...notification, open: false })}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      >
        <Alert
          onClose={() => setNotification({ ...notification, open: false })}
          severity={notification.severity}
          sx={{ width: "100%" }}
        >
          {notification.message}
        </Alert>
      </Snackbar>
    </Box>
  );
};

export default UserDetailPage;