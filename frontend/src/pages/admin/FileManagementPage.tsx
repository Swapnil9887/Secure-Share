/**
 * @file FileManagementPage.tsx
 * @description Admin interface for managing uploaded files.
 *              Supports pagination, search, deletion with reason,
 *              and responsive layout.
 */

import React, { useState, useMemo } from "react";
import { useQuery, useMutation, useQueryClient, keepPreviousData } from "@tanstack/react-query";
import { getFiles, deleteFile } from "../../api/adminService";
import type { PaginatedResponse, FileInfo } from "../../api/adminService";
import {
  Box,
  Typography,
  CircularProgress,
  Alert,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  IconButton,
  TablePagination,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Snackbar,
  useMediaQuery,
  type Theme,
} from "@mui/material";
import DeleteIcon from "@mui/icons-material/Delete";
import { formatFileSize } from "../../utils/formatSize";

/**
 * @component FileManagementPage
 * @description Admin page to view, search, and delete user files.
 *              Supports responsive layout, pagination, and notifications.
 */
const FileManagementPage: React.FC = () => {
  const queryClient = useQueryClient();
  const isMobile = useMediaQuery((theme: Theme) => theme.breakpoints.down("sm"));

  // Pagination state
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(10);

  // Deletion dialog state
  const [deleteDialog, setDeleteDialog] = useState<{
    open: boolean;
    fileId: string;
    fileName: string;
  }>({ open: false, fileId: "", fileName: "" });
  const [reason, setReason] = useState("");

  // Search state
  const [searchTerm, setSearchTerm] = useState("");

  // Notification state
  const [notification, setNotification] = useState<{
    open: boolean;
    message: string;
    severity: "success" | "error";
  }>({ open: false, message: "", severity: "success" });

  /**
   * Fetch paginated files from the backend.
   */
  const { data, isLoading, isError, error } = useQuery<PaginatedResponse<FileInfo>>({
    queryKey: ["adminFiles", page, rowsPerPage],
    queryFn: () => getFiles(page + 1, rowsPerPage),
    placeholderData: keepPreviousData,
  });

  /**
   * Filter files by search term (filename or uploader email).
   */
  const filteredFiles = useMemo(() => {
    if (!data?.data) return [];
    return data.data.filter(
      (file) =>
        file.original_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
        file.user_email.toLowerCase().includes(searchTerm.toLowerCase())
    );
  }, [data, searchTerm]);

  /**
   * Mutation for deleting a file.
   */
  const deleteFileMutation = useMutation({
    mutationFn: ({ fileId, reason }: { fileId: string; reason: string }) => deleteFile(fileId, reason),
    onSuccess: () => {
      setNotification({ open: true, message: "File deleted successfully", severity: "success" });
      queryClient.invalidateQueries({ queryKey: ["adminFiles"] });
      setDeleteDialog({ open: false, fileId: "", fileName: "" });
      setReason("");
    },
    onError: (err: Error) =>
      setNotification({ open: true, message: err.message, severity: "error" }),
  });

  /**
   * Open deletion confirmation dialog.
   */
  const handleDeleteClick = (fileId: string, fileName: string) => {
    setDeleteDialog({ open: true, fileId, fileName });
  };

  /**
   * Confirm deletion with provided reason.
   */
  const handleDeleteConfirm = () => {
    if (reason.trim()) {
      deleteFileMutation.mutate({ fileId: deleteDialog.fileId, reason });
    }
  };

  if (isLoading && !data) return <Box display="flex" justifyContent="center" mt={5}><CircularProgress /></Box>;
  if (isError) return <Alert severity="error">{(error as Error).message}</Alert>;

  return (
    <Box mt={-10}>
      <Typography variant="h4" gutterBottom sx={{ fontSize: { xs: "1.75rem", sm: "2.125rem" } }}>
        File Management
      </Typography>

      {/* Search Field */}
      <Paper sx={{ overflow: "hidden" }}>
        <Box p={2}>
          <TextField
            fullWidth
            label="Search by filename or uploader email..."
            variant="outlined"
            onChange={(e) => setSearchTerm(e.target.value)}
            size="small"
          />
        </Box>

        {/* Files Table */}
        <TableContainer sx={{ maxHeight: 440 }}>
          <Table stickyHeader size={isMobile ? "small" : "medium"}>
            <TableHead>
              <TableRow>
                <TableCell>File Name</TableCell>
                {!isMobile && <TableCell>Uploader Email</TableCell>}
                <TableCell>Size</TableCell>
                {!isMobile && <TableCell>Uploaded At</TableCell>}
                <TableCell>Public</TableCell>
                <TableCell align="right">Actions</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filteredFiles.map((file) => (
                <TableRow key={file.id} hover>
                  <TableCell
                    sx={{
                      maxWidth: isMobile ? 120 : "auto",
                      overflow: "hidden",
                      textOverflow: "ellipsis",
                    }}
                  >
                    {file.original_name}
                  </TableCell>
                  {!isMobile && <TableCell>{file.user_email}</TableCell>}
                  <TableCell>{formatFileSize(file.size)}</TableCell>
                  {!isMobile && <TableCell>{new Date(file.uploaded_at).toLocaleString()}</TableCell>}
                  <TableCell>{file.is_public ? "Yes" : "No"}</TableCell>
                  <TableCell align="right">
                    <IconButton
                      size="small"
                      onClick={() => handleDeleteClick(file.id, file.original_name)}
                      color="error"
                    >
                      <DeleteIcon fontSize={isMobile ? "small" : "medium"} />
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
          onRowsPerPageChange={(e) => {
            setRowsPerPage(parseInt(e.target.value, 10));
            setPage(0);
          }}
          labelRowsPerPage="Rows:"
        />
      </Paper>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={deleteDialog.open}
        onClose={() => setDeleteDialog({ open: false, fileId: "", fileName: "" })}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>Delete File</DialogTitle>
        <DialogContent>
          <Typography variant="body2" gutterBottom>
            Are you sure you want to delete "{deleteDialog.fileName}"?
          </Typography>
          <TextField
            autoFocus
            margin="dense"
            label="Reason for deletion"
            type="text"
            fullWidth
            required
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            size="small"
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteDialog({ open: false, fileId: "", fileName: "" })}>Cancel</Button>
          <Button
            onClick={handleDeleteConfirm}
            color="error"
            disabled={!reason.trim() || deleteFileMutation.isPending}
          >
            {deleteFileMutation.isPending ? <CircularProgress size={24} /> : "Delete"}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Snackbar Notification */}
      <Snackbar
        open={notification.open}
        autoHideDuration={6000}
        onClose={() => setNotification({ ...notification, open: false })}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      >
        <Alert severity={notification.severity} sx={{ width: "100%" }}>
          {notification.message}
        </Alert>
      </Snackbar>
    </Box>
  );
};

export default FileManagementPage;
