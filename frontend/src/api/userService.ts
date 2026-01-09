import axios from 'axios';
import type { Profile, Quota, Settings } from '../types';

const API_BASE = 'http://localhost:8082/api/users';

/**
 * Helper to get auth header from localStorage
 * @throws Error if no token found
 */
const getAuthHeader = (): Record<string, string> => {
  const token = localStorage.getItem('token');
  if (!token) throw new Error('No auth token found');
  return { Authorization: `Bearer ${token}` };
};

/**
 * Get current user's profile
 * @returns User profile object
 */
export const getUserProfile = async (): Promise<Profile> => {
  const { data } = await axios.get<Profile>(`${API_BASE}/profile`, {
    headers: getAuthHeader(),
  });
  return data;
};

/**
 * Get current user's storage quota
 * @returns Quota object
 */
export const getUserQuota = async (): Promise<Quota> => {
  const { data } = await axios.get<Quota>(`${API_BASE}/quota`, {
    headers: getAuthHeader(),
  });
  return data;
};

/**
 * Update current user's settings
 * @param settings - Settings object to update
 * @returns Updated settings response
 */
export const updateUserSettings = async (settings: Settings) => {
  const { data } = await axios.put(`${API_BASE}/settings`, settings, {
    headers: getAuthHeader(),
  });
  return data;
};
