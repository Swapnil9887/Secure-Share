import axios from 'axios';

/**
 * Axios instance preconfigured with base URL and automatic auth header.
 */
const axiosInstance = axios.create({
  baseURL: 'http://localhost:8080/api',
});

// Attach JWT token from localStorage to every request
axiosInstance.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export default axiosInstance;
