import axios, { type AxiosResponse } from 'axios';

/**
 * Base URL for the admin API.
 */
const API_BASE_URL = 'http://localhost:8084/api/admin';

/**
 * System-wide statistics.
 */
export interface SystemStats {
  users: {
    total_users: number;
    active_users: number;
    inactive_users: number;
    admin_users: number;
    regular_users: number;
  };
  files: {
    total_files: number;
    total_size: number;
    unique_files: number;
    storage_saved_percent: number;
  };
  storage: {
    total_storage_used: number;
    total_storage_saved: number;
    deduplication_rate: number;
    average_file_size: number;
  };
  last_updated: string;
}

/**
 * Represents a user in the admin panel.
 */
export interface AdminUser {
  id: string;
  email: string;
  name: string;
  role: string;
  created_at: string;
  updated_at: string;
  is_active: boolean;
}

/**
 * Represents a file stored in the system.
 */
export interface FileInfo {
  id: string;
  user_id: string;
  user_email: string;
  filename: string;
  original_name: string;
  mime_type: string;
  size: number;
  uploaded_at: string;
  is_public: boolean;
  reference_count: number;
}

/**
 * Generic paginated response type.
 */
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

/**
 * Generic API response wrapper.
 */
export interface AdminResponse<T = any> {
  success: boolean;
  message: string;
  data?: T;
}

/**
 * Axios instance preconfigured with admin API base URL and token interceptor.
 */
const adminApi = axios.create({
  baseURL: API_BASE_URL,
});

adminApi.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

adminApi.interceptors.response.use(
  (response: AxiosResponse<AdminResponse>) => {
    if (response.data && response.data.success === false) {
      return Promise.reject(new Error(response.data.message || 'An API error occurred'));
    }

    if (response.data && response.data.data !== undefined) {
      return response.data.data;
    }

    return response.data;
  },
  (error) => Promise.reject(error)
);

/**
 * Fetches system statistics.
 * @returns {Promise<SystemStats>} System-wide statistics
 */
export const getSystemStats = (): Promise<SystemStats> => {
  return adminApi.get('/stats');
};

/**
 * Fetch paginated list of users.
 * @param {number} page - Page number (default: 1)
 * @param {number} pageSize - Number of users per page (default: 20)
 * @returns {Promise<PaginatedResponse<AdminUser>>} Paginated users
 */
export const getUsers = (page = 1, pageSize = 20): Promise<PaginatedResponse<AdminUser>> => {
  return adminApi.get('/users', { params: { page, page_size: pageSize } });
};

/**
 * Fetch a single user by ID.
 * @param {string} userId - User ID
 * @returns {Promise<AdminUser>} User details
 */
export const getUser = (userId: string): Promise<AdminUser> => {
  return adminApi.get(`/users/${userId}`);
};

/**
 * Create a new user.
 * @param {{ email: string; password: string; name: string; role: string }} userData - User data
 * @returns {Promise<AdminUser>} Created user
 */
export const createUser = (userData: { email: string; password: string; name: string; role: string }): Promise<AdminUser> => {
  return adminApi.post('/users', userData);
};

/**
 * Update an existing user.
 * @param {string} userId - User ID
 * @param {Partial<{ name: string; role: string; is_active: boolean }>} userData - Fields to update
 * @returns {Promise<void>}
 */
export const updateUser = (userId: string, userData: Partial<{ name: string; role: string; is_active: boolean }>): Promise<void> => {
  return adminApi.put(`/users/${userId}`, userData);
};

/**
 * Delete a user by ID.
 * @param {string} userId - User ID
 * @returns {Promise<void>}
 */
export const deleteUser = (userId: string): Promise<void> => {
  return adminApi.delete(`/users/${userId}`);
};

/**
 * Fetch paginated list of files.
 * @param {number} page - Page number (default: 1)
 * @param {number} pageSize - Number of files per page (default: 20)
 * @returns {Promise<PaginatedResponse<FileInfo>>} Paginated files
 */
export const getFiles = (page = 1, pageSize = 20): Promise<PaginatedResponse<FileInfo>> => {
  return adminApi.get('/files', { params: { page, page_size: pageSize } });
};

/**
 * Delete a file by ID.
 * @param {string} fileId - File ID
 * @param {string} reason - Reason for deletion
 * @returns {Promise<void>}
 */
export const deleteFile = (fileId: string, reason: string): Promise<void> => {
  return adminApi.delete(`/files/${fileId}`, { data: { reason } });
};

/**
 * Fetch a user's quota information.
 * @param {string} userId - User ID
 * @returns {Promise<{ max_storage_bytes: number; used_storage_bytes: number; available_bytes: number; usage_percentage: number }>} Quota info
 */
export const getUserQuota = (userId: string): Promise<{ max_storage_bytes: number; used_storage_bytes: number; available_bytes: number; usage_percentage: number }> => {
  return adminApi.get(`/users/${userId}/quota`);
};

/**
 * Update a user's storage quota.
 * @param {string} userId - User ID
 * @param {number} maxStorageBytes - New max storage in bytes
 * @returns {Promise<void>}
 */
export const updateUserQuota = (userId: string, maxStorageBytes: number): Promise<void> => {
  return adminApi.put(`/users/${userId}/quota`, { max_storage_bytes: maxStorageBytes });
};
