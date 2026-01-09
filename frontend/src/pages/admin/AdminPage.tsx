import React from "react";
import { useQuery } from "@tanstack/react-query";
import { getSystemStats } from "../../api/adminService";
import { Box, Typography, Card, CircularProgress, Alert } from "@mui/material";
import PeopleIcon from "@mui/icons-material/People";
import FolderIcon from "@mui/icons-material/Folder";
import StorageIcon from "@mui/icons-material/Storage";
import SpeedIcon from "@mui/icons-material/Speed";
import { formatFileSize } from "../../utils/formatSize";

/** Props interface for StatCard component */
interface StatCardProps {
  title: string;
  value: string | number;
  icon: React.ReactNode;
}

/** System statistics data structure from API */
interface SystemStats {
  users?: {
    total_users: number;
    active_users: number;
    admin_users: number;
    regular_users: number;
  };
  files?: {
    total_files: number;
    unique_files: number;
  };
  storage?: {
    total_storage_used: number;
    total_storage_saved: number;
    deduplication_rate: number;
    average_file_size: number;
  };
}

/**
 * Reusable card component for displaying individual statistics
 * Responsive design with icon and value display
 */
const StatCard: React.FC<StatCardProps> = ({ title, value, icon }) => (
  <Card sx={{ display: "flex", alignItems: "center", p: 2, height: "100%", minHeight: 120 }}>
    <Box sx={{ mr: 2, display: { xs: 'none', sm: 'block' } }}>{icon}</Box>
    <Box sx={{ flexGrow: 1 }}>
      <Typography color="text.secondary" noWrap variant="body2">
        {title}
      </Typography>
      <Typography variant="h5" component="div" fontWeight="bold" 
                  sx={{ fontSize: { xs: '1.25rem', sm: '1.5rem' } }}>
        {value}
      </Typography>
    </Box>
  </Card>
);

/**
 * Format deduplication rate for display with appropriate precision
 */
const formatDeduplicationRate = (rate: number): string => {
  if (rate === 0) return "0%";
  if (rate < 0.01) return "< 0.01%";
  if (rate < 1) return `${rate.toFixed(2)}%`;
  return `${Math.round(rate)}%`;
};

/**
 * Admin Dashboard Page displaying system-wide statistics and metrics
 * Uses React Query for data fetching with loading and error states
 */
const AdminDashboardPage: React.FC = () => {
  const { data: stats, isLoading, isError, error } = useQuery({
    queryKey: ["systemStats"],
    queryFn: getSystemStats,
    retry: 2,
    refetchOnWindowFocus: false,
  });

  // Show loading indicator while fetching data
  if (isLoading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" height="50vh">
        <CircularProgress />
      </Box>
    );
  }

  // Show error message if data fetching fails
  if (isError) {
    return (
      <Alert severity="error" sx={{ mt: 2 }}>
        Error loading system stats: {(error as Error).message}
      </Alert>
    );
  }

  // Default values for undefined stats to prevent runtime errors
  const userStats = stats?.users || {
    total_users: 0,
    active_users: 0,
    admin_users: 0,
    regular_users: 0,
  };

  const fileStats = stats?.files || {
    total_files: 0,
    unique_files: 0,
  };

  const storageStats = stats?.storage || {
    total_storage_used: 0,
    total_storage_saved: 0,
    deduplication_rate: 0,
    average_file_size: 0,
  };

  return (
    <Box mt={-10}>
      <Typography variant="h4" gutterBottom 
                  sx={{ fontSize: { xs: '1.75rem', sm: '2.125rem' } }}>
        System Statistics
      </Typography>

      {/* Responsive grid layout for statistic cards */}
      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 2 }}>
        
        {/* User Statistics Section */}
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Total Users"
            value={userStats.total_users}
            icon={<PeopleIcon fontSize="large" color="primary" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Active Users"
            value={userStats.active_users}
            icon={<PeopleIcon fontSize="large" color="success" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Admin Users"
            value={userStats.admin_users}
            icon={<PeopleIcon fontSize="large" color="secondary" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Regular Users"
            value={userStats.regular_users}
            icon={<PeopleIcon fontSize="large" color="info" />}
          />
        </Box>

        {/* File Statistics Section */}
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Total Files"
            value={fileStats.total_files.toLocaleString()}
            icon={<FolderIcon fontSize="large" color="secondary" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Unique Files"
            value={fileStats.unique_files.toLocaleString()}
            icon={<FolderIcon fontSize="large" color="info" />}
          />
        </Box>

        {/* Storage Statistics Section */}
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Storage Used"
            value={formatFileSize(storageStats.total_storage_used)}
            icon={<StorageIcon fontSize="large" color="warning" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Storage Saved"
            value={formatFileSize(storageStats.total_storage_saved)}
            icon={<StorageIcon fontSize="large" color="success" />}
          />
        </Box>

        {/* Performance Metrics Section */}
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Deduplication"
            value={formatDeduplicationRate(storageStats.deduplication_rate)}
            icon={<SpeedIcon fontSize="large" color="error" />}
          />
        </Box>
        <Box sx={{ width: { xs: '100%', sm: 'calc(50% - 16px)', md: 'calc(25% - 16px)' } }}>
          <StatCard
            title="Avg. File Size"
            value={formatFileSize(storageStats.average_file_size)}
            icon={<StorageIcon fontSize="large" color="info" />}
          />
        </Box>
      </Box>
    </Box>
  );
};

export default AdminDashboardPage;