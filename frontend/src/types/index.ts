// src/types/index.ts

export interface Settings {
  notifications: boolean;
  theme: "light" | "dark";
}

export interface Profile {
  user_id?: string;
  full_name: string;
  storage_stats: StorageStats;
  settings: Settings;
  created_at?: string;
  updated_at?: string;
}

export interface Quota {
  used_storage_bytes: number;
  max_storage_bytes: number;
  available_bytes: number;
  usage_percentage: number;
  used_human_readable?: string;
  max_human_readable?: string;
  available_human_readable?: string;
}

export interface StorageStats {
  total_used: number;
  original_size: number;
  savings: number;
  savings_percentage: number;
}

export interface QuotaValidation {
  quota: Quota;
  valid: boolean;
}

export interface User {
  id: string;
  name: string;
  email: string;
  role: "user" | "admin";
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}