import axios from 'axios';
import type { AxiosError, InternalAxiosRequestConfig } from 'axios';
import { extractErrorMessage } from '../utils/errorHandler';

/**
 * Global error handler for all Axios API responses.
 * Handles HTTP errors, network errors, rate-limiting, and authentication failures.
 *
 * @param {AxiosError} error - Axios error object
 * @returns {Promise<never>} Rejects with a standardized Error object
 */
const errorHandler = (error: AxiosError): Promise<never> => {
  const defaultError = new Error('An unexpected error occurred. Please try again.');

  if (error.response) {
    // Server responded with status code outside 2xx
    const data: any = error.response.data;

    // Handle rate limiting (HTTP 429)
    if (error.response.status === 429) {
      const retryAfter = data?.retry_after || error.response.headers['retry-after'] || 60;
      const rateLimitEvent = new CustomEvent('rate-limit-error', {
        detail: { retryAfter: parseInt(String(retryAfter), 10) },
      });
      window.dispatchEvent(rateLimitEvent);
    }

    const message = extractErrorMessage(error);
    const customError = new Error(message) as any;

    // Attach extra details for further handling
    customError.details = data?.details;
    customError.status = error.response.status;
    customError.data = data;

    // Trigger global auth event for 401 Unauthorized
    if (error.response.status === 401) {
      window.dispatchEvent(new Event('auth-error'));
    }

    return Promise.reject(customError);
  } else if (error.request) {
    // Network error
    return Promise.reject(new Error('Network error. Please check your internet connection.'));
  }

  return Promise.reject(defaultError);
};

/**
 * Axios request interceptor.
 * Automatically adds the Authorization header with Bearer token from localStorage.
 *
 * @param {InternalAxiosRequestConfig} config - Axios request configuration
 * @returns {InternalAxiosRequestConfig} Modified config with Authorization header
 */
const requestInterceptor = (config: InternalAxiosRequestConfig): InternalAxiosRequestConfig => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
};

/**
 * Creates a new Axios API client instance with request and response interceptors.
 *
 * @param {string} baseURL - Base URL for the API client
 * @returns {import('axios').AxiosInstance} Configured Axios instance
 */
const createApiClient = (baseURL: string) => {
  const client = axios.create({ baseURL });
  client.interceptors.request.use(requestInterceptor);
  client.interceptors.response.use(
    response => response.data, // Only return data property
    errorHandler
  );
  return client;
};

// --- Exported API Clients for Each Microservice ---

/** Axios client for Authentication service */
export const authApiClient = createApiClient('http://localhost:8081/api/auth');

/** Axios client for User service */
export const userApiClient = createApiClient('http://localhost:8082/api/users');

/** Axios client for File Upload service */
export const uploadApiClient = createApiClient('http://localhost:8080/api/files');

/** Axios client for Admin service */
export const adminApiClient = createApiClient('http://localhost:8084/api/admin');

/** Axios client for Public Files service */
export const publicFilesApiClient = createApiClient('http://localhost:8085');
