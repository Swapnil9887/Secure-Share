import axiosInstance from './axiosInstance';
import { extractErrorMessage } from '../utils/errorHandler';

const API_BASE = 'http://localhost:8085';

/**
 * Public file metadata returned by the API
 */
export interface PublicFile {
  id: string;
  original_name: string;
  mime_type: string;
  download_count: number;
  uploaded_at: string;
  uploader_name: string;
}

/**
 * Fetch all public files.
 * @returns Promise resolving to an array of public files
 * @throws Error if the request fails
 */
export const getPublicFiles = async (): Promise<PublicFile[]> => {
  try {
    const response = await axiosInstance.get<PublicFile[]>(`${API_BASE}/public-files`);
    return response.data;
  } catch (error: any) {
    throw new Error(`Failed to load public files: ${extractErrorMessage(error)}`);
  }
};
