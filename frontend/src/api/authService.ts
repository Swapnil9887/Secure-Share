import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8081/api/auth';

/**
 * Credentials used for login
 */
export interface LoginCredentials {
  /** User email */
  email: string;
  /** User password */
  password: string;
}

/**
 * Authenticated user object
 */
export interface User {
  /** Unique user ID */
  id: string;
  /** User email */
  email: string;
  /** Full name of the user */
  name: string;
  /** Role of the user (e.g., admin, user) */
  role: string;
  /** ISO timestamp of user creation */
  created_at: string;
  /** ISO timestamp of last update */
  updated_at: string;
  /** Whether the user account is active */
  is_active: boolean;
}

/**
 * Response returned after authentication (login/register)
 */
interface AuthResponse {
  /** JWT token issued by the server */
  token: string;
  /** Authenticated user information */
  user: User;
}

/**
 * Perform login with email and password.
 *
 * @param {LoginCredentials} credentials - User email and password
 * @returns {Promise<AuthResponse>} JWT token and user object
 * @throws Will throw an error if login fails (e.g., invalid credentials)
 *
 * @example
 * ```ts
 * const auth = await login({ email: 'test@example.com', password: 'secret' });
 * console.log(auth.token, auth.user);
 * ```
 */
export const login = async (credentials: LoginCredentials): Promise<AuthResponse> => {
  const response = await axiosInstance.post<AuthResponse>(`${API_BASE}/login`, credentials);
  return response.data;
};

/**
 * Get the currently authenticated user's profile.
 * Automatically includes the JWT token via Axios interceptor.
 *
 * @returns {Promise<User>} Authenticated user object
 * @throws Will throw an error if token is invalid or expired
 *
 * @example
 * ```ts
 * const user = await getCurrentUser();
 * console.log(user.email, user.name);
 * ```
 */
export const getCurrentUser = async (): Promise<User> => {
  const response = await axiosInstance.get<User>(`${API_BASE}/validate`);
  return response.data;
};

/**
 * Data required to register a new user
 */
export interface RegisterData extends LoginCredentials {
  /** Full name of the user */
  name: string;
}

/**
 * Register a new user in the system.
 *
 * @param {RegisterData} userData - Email, password, and full name of the new user
 * @returns {Promise<AuthResponse>} JWT token and newly created user object
 * @throws Will throw an error if registration fails (e.g., email already exists)
 *
 * @example
 * ```ts
 * const newUser = await register({ email: 'new@example.com', password: 'pass', name: 'John Doe' });
 * console.log(newUser.user.id, newUser.token);
 * ```
 */
export const register = async (userData: RegisterData): Promise<AuthResponse> => {
  const response = await axiosInstance.post<AuthResponse>(`${API_BASE}/register`, userData);
  return response.data;
};
