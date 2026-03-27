import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios';
import type { ApiResponse } from '@/core/entities/auth';

// ═══════════════════════════════════════════════════════════
// HTTP Client — Axios with JWT interceptors
// Follows Single Responsibility & Open/Closed principles
// ═══════════════════════════════════════════════════════════

const API_URL = import.meta.env.VITE_API_URL || '/api';

export const httpClient = axios.create({
  baseURL: API_URL,
  timeout: 15000,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
  },
});

// ── Request interceptor ──
httpClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    return config;
  },
  (error: AxiosError) => Promise.reject(error),
);

// ── Response interceptor with token refresh ──
let isRefreshing = false;
let failedQueue: Array<{
  resolve: (value?: unknown) => void;
  reject: (reason?: unknown) => void;
}> = [];

const processQueue = (error: AxiosError | null) => {
  failedQueue.forEach((promise) => {
    if (error) {
      promise.reject(error);
    } else {
      promise.resolve();
    }
  });
  failedQueue = [];
};

httpClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<ApiResponse>) => {
    const originalRequest = error.config as InternalAxiosRequestConfig & { _retry?: boolean };

    // If 401 and not a retry, attempt token refresh
    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        }).then(() => httpClient(originalRequest));
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        await httpClient.post('/auth/refresh');
        processQueue(null);
        return httpClient(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError as AxiosError);
        // Redirect to login on refresh failure
        window.location.href = '/login';
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  },
);

// ── Helper to extract data from API response ──
export async function apiGet<T>(url: string, params?: Record<string, unknown>): Promise<T> {
  const response = await httpClient.get<ApiResponse<T>>(url, { params });
  return response.data.data;
}

export async function apiPost<T>(url: string, data?: unknown): Promise<T> {
  const response = await httpClient.post<ApiResponse<T>>(url, data);
  return response.data.data;
}

export async function apiPut<T>(url: string, data?: unknown): Promise<T> {
  const response = await httpClient.put<ApiResponse<T>>(url, data);
  return response.data.data;
}

export async function apiDelete<T = void>(url: string): Promise<T> {
  const response = await httpClient.delete<ApiResponse<T>>(url);
  return response.data.data;
}
