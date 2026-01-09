import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8080/api';

/**
 * Represents an uploaded file
 */
export interface UploadedFile {
  id: string;
  user_id: string;
  original_name: string;
  mime_type: string;
  uploaded_at: string;
  download_count: number;
  content: {
    size: number;
  };
  is_public?: boolean;
}

/**
 * Storage statistics for a user
 */
export interface StorageStats {
  total_storage_used: number;
  original_storage: number;
  storage_saved: number;
  storage_saved_percent: number;
}

/**
 * Upload one or more files
 * @param files - FileList from input element
 * @returns Uploaded file info
 * @throws Error if no files are provided or request fails
 */
export const uploadFiles = async (files: FileList): Promise<UploadedFile[]> => {
  if (!files || files.length === 0) {
    return Promise.reject(new Error("No files selected."));
  }

  const formData = new FormData();
  Array.from(files).forEach(file => formData.append("files", file));

  const { data } = await axiosInstance.post(`${API_BASE}/files`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
};

/**
 * Fetch all files for the current user
 */
export const getUserFiles = async (): Promise<UploadedFile[]> => {
  const { data } = await axiosInstance.get<UploadedFile[]>(`${API_BASE}/files`);
  return data;
};

/**
 * Get storage statistics for the current user
 */
export const getStorageStats = async (): Promise<StorageStats> => {
  const { data } = await axiosInstance.get<StorageStats>(`${API_BASE}/stats`);
  return data;
};

/**
 * Delete a file by ID
 * @param fileId - ID of the file to delete
 */
export const deleteFile = async (fileId: string): Promise<void> => {
  await axiosInstance.delete(`${API_BASE}/files/${fileId}`);
};

/**
 * Update a file's sharing status (public/private)
 * @param fileId - ID of the file
 * @param isPublic - true to make public, false to make private
 */
export const updateFileSharing = async ({
  fileId,
  isPublic
}: { fileId: string; isPublic: boolean }): Promise<UploadedFile> => {
  const { data } = await axiosInstance.patch<UploadedFile>(
    `${API_BASE}/files/${fileId}/share`,
    { is_public: isPublic }
  );
  return data;
};

/**
 * Download a file
 * @param fileId - ID of the file
 * @param fileName - Filename to save as
 */
export const downloadFile = async (fileId: string, fileName: string): Promise<void> => {
  const response = await axiosInstance.get(`${API_BASE}/files/${fileId}/download`, {
    responseType: 'blob',
  });

  const url = window.URL.createObjectURL(new Blob([response.data]));
  const link = document.createElement("a");
  link.href = url;
  link.setAttribute("download", fileName);
  document.body.appendChild(link);
  link.click();
  link.remove();
};
