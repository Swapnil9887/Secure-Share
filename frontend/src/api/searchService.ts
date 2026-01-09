import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8083/api/search';

/**
 * Represents a file in the search index
 */
export interface FileDocument {
  id: string;
  user_id: string;
  filename: string;
  original_name: string;
  mime_type: string;
  size: number;
  uploaded_at: string; // ISO 8601 string
  is_public: boolean;
  uploader_name?: string;
  tags?: string[];
  content?: string;
}

/**
 * Filters for searching files
 */
export interface SearchFilters {
  query?: string;
  mime_type?: string;
  uploader?: string;
  min_size?: number;
  max_size?: number;
  start_date?: string;
  end_date?: string;
  page?: number;
  tags?: string[];
}

/**
 * Response returned by the search API
 */
export interface SearchResponse {
  results: FileDocument[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
}

/**
 * Available filter options for the search
 */
export interface FilterOptions {
  mime_types: string[];
  uploaders: string[];
  size_ranges: string[];
}

/**
 * Search files using provided filters
 * @param filters - Search criteria
 * @returns Promise resolving to search results
 * @throws Error if the request fails
 */
export const searchFiles = async (filters: SearchFilters): Promise<SearchResponse> => {
  try {
    const params: Record<string, any> = {};

    if (filters.query) params.q = filters.query;
    if (filters.mime_type) params.type = filters.mime_type;
    if (filters.uploader) params.uploader = filters.uploader;
    if (filters.min_size !== undefined) params.min_size = filters.min_size;
    if (filters.max_size !== undefined) params.max_size = filters.max_size;
    if (filters.start_date) params.start_date = filters.start_date;
    if (filters.end_date) params.end_date = filters.end_date;
    if (filters.page) params.page = filters.page;
    if (filters.tags) params.tags = filters.tags.join(',');

    const { data } = await axiosInstance.get(API_BASE, { params });
    return data;
  } catch (error: any) {
    throw error;
  }
};

/**
 * Fetch filter options for files
 * @returns Promise resolving to available MIME types, uploaders, and size ranges
 * @throws Error if the request fails
 */
export const getFilterOptions = async (): Promise<FilterOptions> => {
  try {
    const { data } = await axiosInstance.get(`${API_BASE}/filters`);
    return data;
  } catch (error: any) {
    throw error;
  }
};
