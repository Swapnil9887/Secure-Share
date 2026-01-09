/**
 * @file DashboardPage.tsx
 * @description User dashboard for viewing storage stats, files, settings, and performing file operations.
 *              Includes search, upload, download, delete, public link sharing, and theme toggle.
 */

import React, { useState, useEffect } from "react";
import axios from "axios";
import {
  Box, Typography, Card, CardContent, Switch, Button, CircularProgress,
  IconButton, Snackbar, Alert, Chip,
} from "@mui/material";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "../context/AuthContext";
import { useAppTheme } from "../context/ThemeContext";
import { useNavigate } from "react-router-dom";

// API Services
import {
  getUserProfile,
  updateUserSettings,
  getUserQuota,
} from "../api/userService";
import {
  deleteFile,
  downloadFile,
  updateFileSharing,
  type UploadedFile,
  getStorageStats,
  type StorageStats,
  getUserFiles,
} from "../api/uploadService";
import { searchFiles, getFilterOptions } from "../api/searchService";
import type { SearchResponse, FilterOptions, SearchFilters, FileDocument } from "../api/searchService";

// Components
import FileUpload from "../components/FileUpload";
import RateLimitToast from "../components/RateLimitToast";
import EnhancedSearch from "../components/EnhancedSearch";

// Utils & Icons
import { formatFileSize } from "../utils/formatSize";
import FileDownloadIcon from "@mui/icons-material/FileDownload";
import LinkIcon from "@mui/icons-material/Link";
import LinkOffIcon from "@mui/icons-material/LinkOff";
import ContentCopyIcon from "@mui/icons-material/ContentCopy";
import DeleteIcon from "@mui/icons-material/Delete";

/**
 * Safely get the file size from UploadedFile or FileDocument
 */
const getFileSize = (file: UploadedFile | FileDocument): number => {
  if ("content" in file && file.content && typeof file.content === "object" && "size" in file.content) {
    return (file.content as { size: number }).size;
  } else if ("size" in file) {
    return file.size;
  }
  return 0;
};

/**
 * Check if a file belongs to the current user
 */
const isFileOwnedByUser = (file: UploadedFile | FileDocument, userId?: string): boolean => {
  return "user_id" in file && file.user_id === userId;
};

/**
 * @component DashboardPage
 * @description Main dashboard for user storage, files, settings, and admin actions.
 */
const DashboardPage: React.FC = () => {
  const queryClient = useQueryClient();
  const { user, logout } = useAuth();
  const { mode, toggleTheme } = useAppTheme();
  const navigate = useNavigate();

  // --- STATE ---
  const [copiedFileId, setCopiedFileId] = useState<string | null>(null);
  const [snackbar, setSnackbar] = useState({ open: false, message: "", severity: "success" as "success" | "error" });
  const [rateLimitError, setRateLimitError] = useState<{ open: boolean; retryAfter: number | null }>({ open: false, retryAfter: null });
  const [searchTerm, setSearchTerm] = useState("");
  const [filters, setFilters] = useState<SearchFilters>({});
  const [isSearching, setIsSearching] = useState(false);
  const [searchResults, setSearchResults] = useState<SearchResponse | null>(null);
  const [isSearchLoading, setIsSearchLoading] = useState(false);

  // --- API ERROR HANDLER ---
  const handleApiError = (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 429) {
      const retryAfter = error.response.data.retry_after || null;
      setRateLimitError({ open: true, retryAfter });
    } else {
      console.error("API Error:", error);
    }
  };

  // --- QUERIES ---
  const { data: profile, isLoading: isProfileLoading, error: profileError } = useQuery({ queryKey: ["profile"], queryFn: getUserProfile });
  const { data: quota, isLoading: isQuotaLoading, error: quotaError } = useQuery({ queryKey: ["quota"], queryFn: getUserQuota });
  const { data: storageStats, isLoading: isStatsLoading, error: storageStatsError } = useQuery<StorageStats>({ queryKey: ["storageStats"], queryFn: getStorageStats });
  const { data: regularFiles = [], isLoading: areRegularFilesLoading, error: regularFilesError } = useQuery({ queryKey: ["files"], queryFn: getUserFiles, enabled: !isSearching });
  const { data: filterOptions, isLoading: areOptionsLoading } = useQuery({ queryKey: ["filterOptions"], queryFn: getFilterOptions });

  // --- ERROR EFFECTS ---
  useEffect(() => { if (profileError) handleApiError(profileError); }, [profileError]);
  useEffect(() => { if (quotaError) handleApiError(quotaError); }, [quotaError]);
  useEffect(() => { if (storageStatsError) handleApiError(storageStatsError); }, [storageStatsError]);
  useEffect(() => { if (regularFilesError) handleApiError(regularFilesError); }, [regularFilesError]);

  // --- MUTATIONS ---
  const settingsMutation = useMutation({ mutationFn: updateUserSettings, onSuccess: () => queryClient.invalidateQueries({ queryKey: ["profile"] }), onError: handleApiError });
  const deleteMutation = useMutation({
    mutationFn: deleteFile,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["quota"] });
      queryClient.invalidateQueries({ queryKey: ["files"] });
      queryClient.invalidateQueries({ queryKey: ["storageStats"] });
      setSearchResults(null);
      setSnackbar({ open: true, message: "File deleted successfully!", severity: "success" });
    },
    onError: (error) => {
      handleApiError(error);
      setSnackbar({ open: true, message: "Failed to delete file", severity: "error" });
    },
  });
  const togglePublicMutation = useMutation({
    mutationFn: updateFileSharing,
    onMutate: async (variables) => {
      await queryClient.cancelQueries({ queryKey: ["files"] });
      const previousFiles = queryClient.getQueryData<UploadedFile[]>(["files"]);
      queryClient.setQueryData<UploadedFile[]>(["files"], (old = []) =>
        old.map((file) => (file.id === variables.fileId ? { ...file, is_public: variables.isPublic } : file))
      );
      return { previousFiles };
    },
    onError: (err, variables, context) => {
      if (context?.previousFiles) queryClient.setQueryData(["files"], context.previousFiles);
      handleApiError(err);
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ["files"] });
      setSearchResults(null);
    },
  });

  // --- HANDLERS ---
  const handleToggleTheme = () => {
    const newTheme = mode === "light" ? "dark" : "light";
    toggleTheme();
    if (profile) settingsMutation.mutate({ ...profile.settings, theme: newTheme });
  };

  const handleSearch = async () => {
    if (!searchTerm && Object.keys(filters).length === 0) {
      setIsSearching(false);
      setSearchResults(null);
      return;
    }
    setIsSearching(true);
    setIsSearchLoading(true);
    try {
      const results = await searchFiles({ query: searchTerm, ...filters });
      setSearchResults(results);
    } catch (error) {
      console.error("Search error:", error);
      setSnackbar({ open: true, message: "Search failed", severity: "error" });
    } finally { setIsSearchLoading(false); }
  };

  const handleClearSearch = () => {
    setSearchTerm("");
    setFilters({});
    setIsSearching(false);
    setSearchResults(null);
  };

  const handleDeleteFile = async (fileId: string) => {
    if (window.confirm("Are you sure you want to delete this file permanently?")) {
      try { await deleteMutation.mutateAsync(fileId); } catch (error) { console.error(error); }
    }
  };

  const handleTogglePublic = (fileId: string, currentStatus: boolean) => {
    togglePublicMutation.mutate({ fileId, isPublic: !currentStatus });
  };

  const handleCopyLink = (fileId: string) => {
    navigator.clipboard.writeText(`http://localhost:8080/public/download/${fileId}`);
    setCopiedFileId(fileId);
    setSnackbar({ open: true, message: "Link copied to clipboard!", severity: "success" });
  };

  const handleLogout = () => logout();

  useEffect(() => {
    if (profile && profile.settings.theme !== mode) toggleTheme();
  }, [profile, mode, toggleTheme]);

  // --- DISPLAY LOGIC ---
  const displayFiles = isSearching ? searchResults?.results || [] : regularFiles || [];
  const isLoading = isSearching ? isSearchLoading : areRegularFilesLoading;
  const totalCount = isSearching ? searchResults?.total || 0 : regularFiles?.length || 0;

  // --- LOADING SCREEN ---
  if (isProfileLoading || isQuotaLoading || isStatsLoading || areOptionsLoading) {
    return <Box display="flex" justifyContent="center" alignItems="center" height="100vh"><CircularProgress /></Box>;
  }

  return (
    <Box p={3}>
      <RateLimitToast open={rateLimitError.open} onClose={() => setRateLimitError({ open: false, retryAfter: null })} retryAfter={rateLimitError.retryAfter} />

      <Typography variant="h4" mb={3}>Welcome, {profile?.full_name || user?.name}!</Typography>

      {/* Storage & Settings Cards */}
      <Box display="flex" flexDirection={{ xs: "column", md: "row" }} gap={2} mb={3}>
        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Storage Stats</Typography>
            <Typography>Total Used: {formatFileSize(quota?.used_storage_bytes || 0)}</Typography>
            <Typography>Max Storage: {formatFileSize(quota?.max_storage_bytes || 0)}</Typography>
            <Typography>Usage: {quota && quota.usage_percentage > 0 && quota.usage_percentage < 0.01 ? "< 0.01%" : ` ${quota?.usage_percentage?.toFixed(2) || 0}%`}</Typography>
          </CardContent>
        </Card>

        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Storage Savings</Typography>
            <Typography color="text.secondary">Original Size: {formatFileSize(storageStats?.original_storage || 0)}</Typography>
            <Typography color="text.secondary">Actual Used: {formatFileSize(storageStats?.total_storage_used || 0)}</Typography>
            <Typography color="success.main" sx={{ mt: 1, fontWeight: "bold" }}>You've Saved: {formatFileSize(storageStats?.storage_saved || 0)} ({storageStats?.storage_saved_percent?.toFixed(1) || 0}%)</Typography>
          </CardContent>
        </Card>

        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Settings</Typography>
            <Box display="flex" justifyContent="space-between" alignItems="center" mt={1}>
              <Typography>Dark Mode</Typography>
              <Switch checked={mode === "dark"} onChange={handleToggleTheme} disabled={settingsMutation.isPending} />
            </Box>
          </CardContent>
        </Card>
      </Box>

      <EnhancedSearch searchTerm={searchTerm} setSearchTerm={setSearchTerm} filters={filters} setFilters={setFilters} filterOptions={filterOptions} onSearch={handleSearch} onClear={handleClearSearch} isLoading={isSearchLoading} />

      <Box mt={4}><FileUpload /></Box>

      {/* Files Table */}
      <Box mt={4}>
        <Typography variant="h6" mb={2}>{isSearching ? "Search Results" : "Your Files"} ({totalCount} found)</Typography>
        {isLoading ? <CircularProgress /> : displayFiles.length > 0 ? (
          <Box overflow="auto">
            <table style={{ width: "100%", borderCollapse: "collapse" }}>
              <thead>
                <tr>
                  <th style={{ textAlign: "left", padding: "8px" }}>File Name</th>
                  <th style={{ textAlign: "right", padding: "8px" }}>Size</th>
                  <th style={{ textAlign: "left", padding: "8px" }}>Uploaded At</th>
                  <th style={{ textAlign: "center", padding: "8px" }}>Actions</th>
                </tr>
              </thead>
              <tbody>
                {displayFiles.map((file) => {
                  const isOwned = isFileOwnedByUser(file, user?.id);
                  const fileSize = getFileSize(file);
                  return (
                    <tr key={file.id} style={{ borderBottom: "1px solid #ddd" }}>
                      <td style={{ padding: "8px" }}>
                        <Box display="flex" alignItems="center" gap={1}>
                          {file.original_name}
                          {file.is_public && <Chip label="Public" color="success" size="small" variant="outlined" />}
                          {!isOwned && <Chip label="Shared with you" color="info" size="small" variant="outlined" />}
                        </Box>
                      </td>
                      <td style={{ padding: "8px", textAlign: "right" }}>{formatFileSize(fileSize)}</td>
                      <td style={{ padding: "8px" }}>{new Date(file.uploaded_at).toLocaleString()}</td>
                      <td style={{ padding: "8px", textAlign: "center" }}>
                        <IconButton size="small" title="Download" onClick={() => downloadFile(file.id, file.original_name)} disabled={!isOwned}><FileDownloadIcon /></IconButton>
                        <IconButton size="small" title={file.is_public ? "Make Private" : "Make Public"} onClick={() => handleTogglePublic(file.id, file.is_public || false)} color={file.is_public ? "primary" : "default"} disabled={!isOwned}>{file.is_public ? <LinkOffIcon /> : <LinkIcon />}</IconButton>
                        {file.is_public && <IconButton size="small" title="Copy public link" onClick={() => handleCopyLink(file.id)}><ContentCopyIcon /></IconButton>}
                        <IconButton size="small" onClick={() => handleDeleteFile(file.id)} title="Delete File" color="error" disabled={(deleteMutation.isPending && deleteMutation.variables === file.id) || !isOwned}>
                          {deleteMutation.isPending && deleteMutation.variables === file.id ? <CircularProgress size={20} /> : <DeleteIcon />}
                        </IconButton>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </Box>
        ) : <Typography>{isSearching ? "No files found matching your criteria." : "No files uploaded yet."}</Typography>}
      </Box>

      {/* Snackbar Notifications */}
      <Snackbar open={snackbar.open} autoHideDuration={2000} onClose={() => setSnackbar({ ...snackbar, open: false })}>
        <Alert severity={snackbar.severity} onClose={() => setSnackbar({ ...snackbar, open: false })}>{snackbar.message}</Alert>
      </Snackbar>

      {/* Admin + Logout Buttons */}
      <Box mt={3} display="flex" flexDirection={{ xs: "column", sm: "row" }} gap={2}>
        {user?.role === "admin" && <Button variant="contained" color="primary" onClick={() => navigate("/admin")} sx={{ flex: 1, minWidth: { xs: "100%", sm: "200px" } }}>Go to Admin Dashboard</Button>}
        <Button variant="contained" color="secondary" onClick={handleLogout} sx={{ width: { xs: "30%", sm: "150px" }, padding: "8px 20px", fontSize: "0.9rem" }}>Logout</Button>
      </Box>
    </Box>
  );
};

export default DashboardPage;
