import React, { useCallback, useMemo, useState } from "react";
import { useDropzone } from "react-dropzone";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { uploadFiles } from "../api/uploadService";
import {
  Box,
  Button,
  CircularProgress,
  Typography,
  Alert,
  List,
  ListItem,
  ListItemText,
  IconButton,
  Paper,
  useTheme,
  useMediaQuery,
} from "@mui/material";
import UploadFileIcon from "@mui/icons-material/UploadFile";
import DeleteIcon from "@mui/icons-material/Delete";
import { formatFileSize } from "../utils/formatSize";

/**
 * FileUpload component
 * - Drag-and-drop or file picker upload
 * - Preview selected files
 * - Upload with progress state
 * - Remove individual files before upload
 */
const FileUpload: React.FC = () => {
  const queryClient = useQueryClient();
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down("sm"));
  const [acceptedFiles, setAcceptedFiles] = useState<File[]>([]);

  const onDrop = useCallback((files: File[]) => setAcceptedFiles(files), []);

  const { getRootProps, getInputProps, isDragActive } = useDropzone({ onDrop, noClick: true });

  const baseStyle: React.CSSProperties = {
    flex: 1,
    display: "flex",
    flexDirection: "column",
    alignItems: "center",
    justifyContent: "center",
    padding: isMobile ? "16px" : "20px",
    borderWidth: 2,
    borderRadius: theme.shape.borderRadius,
    borderColor: theme.palette.divider,
    borderStyle: "dashed",
    backgroundColor: theme.palette.background.default,
    color: theme.palette.text.secondary,
    outline: "none",
    transition: "border .24s ease-in-out",
    textAlign: "center",
    minHeight: isMobile ? "120px" : "150px",
  };

  const style = useMemo(
    () => ({ ...baseStyle, ...(isDragActive ? { borderColor: theme.palette.primary.main } : {}) }),
    [isDragActive, baseStyle, theme.palette.primary.main]
  );

  const uploadMutation = useMutation({
    mutationFn: (files: File[]) => {
      const dataTransfer = new DataTransfer();
      files.forEach((file) => dataTransfer.items.add(file));
      return uploadFiles(dataTransfer.files);
    },
    onSuccess: () => {
      queryClient.invalidateQueries();
      setAcceptedFiles([]);
    },
    onError: (error: any) => console.error("Upload failed:", error),
  });

  const removeFile = (file: File) => setAcceptedFiles((prev) => prev.filter((f) => f !== file));
  const handleUpload = () => acceptedFiles.length > 0 && uploadMutation.mutate(acceptedFiles);

  return (
    <Paper elevation={2} sx={{ p: { xs: 2, sm: 3 } }}>
      <Typography variant="h6" mb={2} fontSize={{ xs: "1.1rem", sm: "1.25rem" }}>
        Upload New Files
      </Typography>

      <Box {...getRootProps({ style })}>
        <input {...getInputProps()} />
        <UploadFileIcon sx={{ fontSize: isMobile ? 30 : 40, mb: 1 }} />
        <Typography variant={isMobile ? "body2" : "body1"}>
          Drag & drop files here, or click to select files
        </Typography>
        <Button
          variant="outlined"
          component="label"
          sx={{ mt: 2 }}
          disabled={uploadMutation.isPending}
          size={isMobile ? "small" : "medium"}
        >
          Choose Files
          <input
            type="file"
            hidden
            multiple
            onChange={(e) => onDrop(Array.from(e.target.files || []))}
          />
        </Button>
      </Box>

      {acceptedFiles.length > 0 && (
        <Box mt={2}>
          <Typography variant="subtitle1" fontSize={{ xs: "0.875rem", sm: "1rem" }}>
            Files to upload:
          </Typography>
          <List dense sx={{ maxHeight: "200px", overflow: "auto" }}>
            {acceptedFiles.map((file) => (
              <ListItem
                key={file.path}
                secondaryAction={
                  <IconButton edge="end" onClick={() => removeFile(file)} size="small">
                    <DeleteIcon fontSize={isMobile ? "small" : "medium"} />
                  </IconButton>
                }
                sx={{ px: { xs: 0.5, sm: 1 } }}
              >
                <ListItemText
                  primary={file.name}
                  secondary={formatFileSize(file.size)}
                  primaryTypographyProps={{
                    fontSize: isMobile ? "0.875rem" : "1rem",
                    noWrap: true,
                    textOverflow: "ellipsis",
                    maxWidth: isMobile ? "200px" : "none",
                  }}
                  secondaryTypographyProps={{ fontSize: isMobile ? "0.75rem" : "0.875rem" }}
                />
              </ListItem>
            ))}
          </List>

          <Button
            variant="contained"
            fullWidth
            onClick={handleUpload}
            disabled={uploadMutation.isPending}
            startIcon={uploadMutation.isPending ? <CircularProgress size={20} color="inherit" /> : null}
            sx={{ mt: 1 }}
            size={isMobile ? "small" : "medium"}
          >
            {uploadMutation.isPending
              ? "Uploading..."
              : `Upload ${acceptedFiles.length} File(s)`}
          </Button>
        </Box>
      )}

      {uploadMutation.isError && (
        <Alert severity="error" sx={{ mt: 2 }}>
          Upload failed: {uploadMutation.error.message}
        </Alert>
      )}
    </Paper>
  );
};

export default FileUpload;
