// src/utils/errorHandler.ts
export interface ApiError extends Error {
  status?: number;
  details?: any;
  data?: any;
}

export const extractErrorMessage = (error: any): string => {
  console.error('Full error object:', error);
  
  // Handle rate limit errors (429 status code)
  if (error?.response?.status === 429) {
    const rateLimitMessage = error.response.data?.message || error.response.data?.error;
    if (rateLimitMessage) {
      return rateLimitMessage; // Use the backend's rate limit message
    }
    
    // Default rate limit message if backend doesn't provide one
    const retryAfter = error.response.headers?.['retry-after'];
    if (retryAfter) {
      return `Too many requests. Please try again in ${retryAfter} seconds.`;
    }
    
    return 'Too many requests. Please slow down and try again later.';
  }
  
  // Handle Axios errors with response data
  if (error?.response?.data) {
    const data = error.response.data;
    
    // Handle different error response formats
    if (typeof data === 'string') {
      return data;
    }
    if (data.message) {
      return data.message;
    }
    if (data.error) {
      return data.error;
    }
    if (data.details) {
      return typeof data.details === 'string' ? data.details : JSON.stringify(data.details);
    }
  }
  
  // Handle our custom ApiError format
  if (error?.message) {
    return error.message;
  }
  
  // Handle network errors
  if (error?.request && !error?.response) {
    return 'Network error. Please check your internet connection.';
  }
  
  // Handle generic errors
  if (typeof error === 'string') {
    return error;
  }
  
  return 'An unexpected error occurred. Please try again.';
};

export const extractErrorDetails = (error: any): any => {
  if (error?.response?.data?.details) {
    return error.response.data.details;
  }
  if (error?.details) {
    return error.details;
  }
  return null;
};

export const getErrorStatus = (error: any): number | undefined => {
  return error?.response?.status || error?.status;
};

// Helper to determine if we should show details to the user
export const shouldShowErrorDetails = (error: any): boolean => {
  const status = getErrorStatus(error);
  // Show details for client errors (4xx) but not server errors (5xx)
  return status !== undefined && status >= 400 && status < 500;
};

// Add a helper function to check if it's a rate limit error
export const isRateLimitError = (error: any): boolean => {
  return error?.response?.status === 429;
};

// Add a helper to get retry-after time
export const getRetryAfterTime = (error: any): number | null => {
  if (error?.response?.status === 429) {
    const retryAfter = error.response.headers?.['retry-after'];
    return retryAfter ? parseInt(retryAfter, 10) : null;
  }
  return null;
};