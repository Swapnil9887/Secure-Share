import React, { createContext, useState, useContext, useEffect } from "react";
import type { ReactNode } from "react";
import { useNavigate } from "react-router-dom";
import * as authService from "../api/authService";
import type { LoginCredentials, User as AuthUser } from "../api/authService";

// --- TYPE DEFINITIONS ---
interface AuthContextType {
  isAuthenticated: boolean; // true if user is logged in
  user: AuthUser | null;    // current user info
  token: string | null;     // JWT token
  login: (credentials: LoginCredentials) => Promise<void>;
  logout: () => void;
  isLoading: boolean;       // loading state while checking session
}
// --- END OF TYPE DEFINITIONS ---

const AuthContext = createContext<AuthContextType | undefined>(undefined);

/**
 * AuthProvider Component
 * - Provides authentication state and helpers to the app
 * - Handles login, logout, and session initialization
 */
export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [token, setToken] = useState<string | null>(
    localStorage.getItem("token")
  );
  const [isLoading, setIsLoading] = useState(true);
  const navigate = useNavigate();

  /**
   * Initialize authentication on app load
   * - Checks if token exists in localStorage
   * - Validates token and fetches current user
   */
  useEffect(() => {
    const initializeAuth = async () => {
      if (token) {
        try {
          const currentUser = await authService.getCurrentUser();
          setUser(currentUser);
        } catch (error) {
          console.error("Session expired or token is invalid. Logging out.");
          localStorage.removeItem("token");
          setToken(null);
          setUser(null);
        }
      }
      setIsLoading(false);
    };

    initializeAuth();
  }, [token]);

  /**
   * Listen for global auth errors (custom event)
   * - Can be triggered when API returns 401 or token expires
   */
  useEffect(() => {
    const handleAuthError = () => logout();
    window.addEventListener("auth-error", handleAuthError);
    return () => {
      window.removeEventListener("auth-error", handleAuthError);
    };
  }, []);

  /**
   * Login function
   * - Calls API to authenticate user
   * - Saves token to localStorage and state
   * - Redirects user based on role
   */
  const login = async (credentials: LoginCredentials): Promise<void> => {
    const { token: newToken, user: newUser } = await authService.login(credentials);

    localStorage.setItem("token", newToken);
    setToken(newToken);
    setUser(newUser);

    // Redirect based on role
    if (newUser.role === "admin") {
      navigate("/admin");
    } else {
      navigate("/dashboard");
    }
  };

  /**
   * Logout function
   * - Clears localStorage, resets state, redirects to login page
   */
  const logout = () => {
    localStorage.removeItem("token");
    setToken(null);
    setUser(null);
    navigate("/login");
  };

  // Context value to be provided to children components
  const value: AuthContextType = {
    isAuthenticated: !!token,
    user,
    token,
    login,
    logout,
    isLoading,
  };

  // Show loading screen while auth state initializes
  if (isLoading) {
    return <div>Loading Application...</div>;
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

/**
 * useAuth Hook
 * - Provides easy access to AuthContext
 * - Throws error if used outside AuthProvider
 */
export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
};
