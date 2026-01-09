/**
 * @file HomePage.tsx
 * @description Landing page for the Secure Share application.
 *              Displays hero section, public files, and handles API errors and rate limits.
 */

import React, { useState, useEffect } from "react";
import {
  Box,
  Container,
  Typography,
  Button,
  Paper,
  Chip,
  Avatar,
  Divider,
  CircularProgress,
  Alert,
  Tooltip,
  useTheme,
  useMediaQuery,
} from "@mui/material";
import {
  LockOpen as LockOpenIcon,
  CloudUpload as CloudUploadIcon,
  Download as DownloadIcon,
  Person as PersonIcon,
  InsertDriveFile as InsertDriveFileIcon,
} from "@mui/icons-material";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import axios from "axios";

import { useAuth } from "../context/AuthContext";
import { useAppTheme } from "../context/ThemeContext";
import RateLimitToast from "../components/RateLimitToast";
import { getPublicFiles, type PublicFile } from "../api/fileService";

/**
 * Get file icon based on MIME type
 */
const getFileIcon = (mimeType: string): string => {
  if (mimeType.includes("image")) return "🖼️";
  if (mimeType.includes("audio")) return "🎵";
  if (mimeType.includes("video")) return "🎬";
  if (mimeType.includes("pdf")) return "📄";
  if (mimeType.includes("text")) return "📝";
  if (mimeType.includes("zip")) return "📦";
  return "📁";
};

/**
 * Generate download link for public files
 */
const getDownloadLink = (fileId: string) =>
  `http://localhost:8080/public/download/${fileId}`;

/**
 * HomePage component
 */
const HomePage: React.FC = () => {
  const { isAuthenticated } = useAuth();
  const { mode } = useAppTheme();
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down("sm"));

  // --- STATE ---
  const [rateLimitError, setRateLimitError] = useState<{ open: boolean; retryAfter: number | null }>({ open: false, retryAfter: null });

  // --- API ERROR HANDLER ---
  const handleApiError = (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 429) {
      setRateLimitError({ open: true, retryAfter: error.response.data.retry_after || null });
    } else {
      console.error("An API error occurred:", error);
    }
  };

  // --- QUERIES ---
  const {
    data: publicFiles = [],
    isLoading,
    isError,
    error,
  } = useQuery<PublicFile[], Error>({
    queryKey: ["publicFiles"],
    queryFn: getPublicFiles,
    staleTime: 5 * 60 * 1000,
  });

  useEffect(() => {
    if (error) handleApiError(error);
  }, [error]);

  return (
    <Box sx={{ display: "flex", flexDirection: "column", minHeight: "100vh", bgcolor: "background.default", color: "text.primary" }}>
      <RateLimitToast
        open={rateLimitError.open}
        onClose={() => setRateLimitError({ open: false, retryAfter: null })}
        retryAfter={rateLimitError.retryAfter}
      />

      {/* Hero Section */}
      <Box
        sx={{
          bgcolor: "primary.main",
          color: "white",
          py: { xs: 6, sm: 8 },
          textAlign: "center",
          background: mode === "light"
            ? "linear-gradient(135deg, #6a11cb 0%, #2575fc 100%)"
            : "linear-gradient(135deg, #4dabf5 0%, #1a77c2 100%)",
          boxShadow: "0px 4px 20px rgba(0, 0, 0, 0.2)",
        }}
      >
        <Container maxWidth="md">
          <LockOpenIcon sx={{ fontSize: { xs: 60, sm: 80 }, mb: 2 }} />
          <Typography
            variant={isMobile ? "h3" : "h2"}
            component="h1"
            gutterBottom
            sx={{ fontWeight: 700, textShadow: "2px 2px 4px rgba(0,0,0,0.3)" }}
          >
            Secure Share
          </Typography>
          <Typography variant={isMobile ? "h6" : "h5"} sx={{ mb: 4, opacity: 0.9 }}>
            Your secure and efficient storage vault solution. Store, share, and manage your files with ease.
          </Typography>

          {!isAuthenticated ? (
            <Box sx={{ display: "flex", flexDirection: { xs: "column", sm: "row" }, justifyContent: "center", gap: 2 }}>
              <Button
                variant="contained"
                color="secondary"
                size={isMobile ? "medium" : "large"}
                component={Link}
                to="/register"
                startIcon={<CloudUploadIcon />}
                sx={{ px: 4, py: 1.5, borderRadius: 50, fontWeight: 700, "&:hover": { transform: "translateY(-2px)" }, transition: "transform 0.2s ease-in-out" }}
              >
                Get Started - It's Free!
              </Button>
              <Button
                variant="outlined"
                color="inherit"
                size={isMobile ? "medium" : "large"}
                component={Link}
                to="/login"
                sx={{ px: 4, py: 1.5, borderRadius: 50, fontWeight: 700, borderColor: "white", color: "white", "&:hover": { bgcolor: "rgba(255,255,255,0.1)" }, transition: "background-color 0.2s ease-in-out" }}
              >
                Login
              </Button>
            </Box>
          ) : (
            <Button
              variant="contained"
              color="secondary"
              size={isMobile ? "medium" : "large"}
              component={Link}
              to="/dashboard"
              startIcon={<CloudUploadIcon />}
              sx={{ px: 4, py: 1.5, borderRadius: 50, fontWeight: 700, "&:hover": { transform: "translateY(-2px)" }, transition: "transform 0.2s ease-in-out" }}
            >
              Go to Dashboard
            </Button>
          )}
        </Container>
      </Box>

      {/* Public Files Section */}
      <Container maxWidth="xl" sx={{ my: { xs: 4, sm: 6 }, px: { xs: 2, sm: 3 } }}>
        <Typography variant={isMobile ? "h5" : "h4"} component="h2" align="center" gutterBottom sx={{ fontWeight: 600, color: "primary.dark", mb: 2 }}>
          Explore Public Files
        </Typography>
        <Typography variant={isMobile ? "body1" : "h6"} align="center" color="text.secondary" sx={{ mb: 4 }}>
          See what others are sharing publicly.
        </Typography>

        {/* Loading */}
        {isLoading && <Box sx={{ display: "flex", justifyContent: "center", py: 8 }}><CircularProgress size={60} /></Box>}

        {/* Error */}
        {isError && <Alert severity="error" sx={{ my: 2 }}>Error loading public files: {error?.message || "Unknown error"}</Alert>}

        {/* No Files */}
        {!isLoading && !isError && publicFiles.length === 0 && (
          <Paper elevation={2} sx={{ p: { xs: 4, sm: 6 }, borderRadius: 3, textAlign: "center", bgcolor: "background.paper" }}>
            <InsertDriveFileIcon sx={{ fontSize: 60, color: "text.secondary", mb: 2 }} />
            <Typography variant="h6" color="text.secondary" gutterBottom>No public files available yet</Typography>
            <Typography variant="body2" color="text.secondary">Be the first to share a file publicly!</Typography>
          </Paper>
        )}

        {/* Files Grid */}
        {!isLoading && !isError && publicFiles.length > 0 && (
          <Box sx={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))", gap: 4 }}>
            {publicFiles.map((file) => (
              <Paper
                key={file.id}
                elevation={2}
                sx={{ display: "flex", flexDirection: "column", transition: "transform 0.2s ease-in-out, box-shadow 0.2s ease-in-out", "&:hover": { transform: "translateY(-4px)", boxShadow: 6 } }}
              >
                <Box sx={{ p: { xs: 2, sm: 3 }, flexGrow: 1, display: "flex", flexDirection: "column" }}>
                  {/* Uploader Info */}
                  <Box sx={{ display: "flex", alignItems: "center", mb: 2 }}>
                    <Avatar sx={{ bgcolor: "primary.light", mr: 2, width: 40, height: 40, flexShrink: 0 }}><PersonIcon /></Avatar>
                    <Box sx={{ minWidth: 0, flexGrow: 1 }}>
                      <Typography variant="body2" fontWeight="medium" noWrap>{file.uploader_name || "Anonymous"}</Typography>
                      <Typography variant="caption" color="text.secondary">Uploaded {file.uploaded_at ? new Date(file.uploaded_at).toLocaleDateString() : "recently"}</Typography>
                    </Box>
                  </Box>

                  {/* File Info */}
                  <Box sx={{ mb: 2, flexGrow: 1 }}>
                    <Box sx={{ display: "flex", alignItems: "center", mb: 1 }}>
                      <Typography variant="h4" sx={{ mr: 1, fontSize: "2rem", flexShrink: 0 }}>{getFileIcon(file.mime_type)}</Typography>
                      <Tooltip title={file.original_name} placement="top">
                        <Typography variant="h6" component="h3" sx={{ fontWeight: 600, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", fontSize: { xs: "1rem", sm: "1.25rem" } }}>
                          {file.original_name}
                        </Typography>
                      </Tooltip>
                    </Box>
                    <Chip label={file.mime_type} size="small" variant="outlined" sx={{ width: "fit-content" }} />
                  </Box>

                  <Divider sx={{ my: 2 }} />

                  {/* Download Section */}
                  <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", mt: "auto" }}>
                    <Box sx={{ display: "flex", alignItems: "center" }}>
                      <DownloadIcon fontSize="small" color="action" sx={{ mr: 0.5 }} />
                      <Typography variant="body2" color="text.secondary">{file.download_count || 0}</Typography>
                    </Box>
                    <Button
                      variant="contained"
                      size="small"
                      startIcon={<DownloadIcon />}
                      href={getDownloadLink(file.id)}
                      target="_blank"
                      rel="noopener noreferrer"
                      sx={{ borderRadius: 2, textTransform: "none", fontWeight: 600, whiteSpace: "nowrap" }}
                    >
                      Download
                    </Button>
                  </Box>
                </Box>
              </Paper>
            ))}
          </Box>
        )}
      </Container>
    </Box>
  );
};

export default HomePage;
