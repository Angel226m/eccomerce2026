import { apiPost, apiGet, apiPut } from '../api/httpClient';
import type {
  LoginRequest,
  LoginResponse,
  Perfil,
  CambiarContrasenaRequest,
  RegisterTenantRequest,
  ForgotPasswordRequest,
  ResetPasswordRequest,
} from '@/core/entities/auth';

// ═══════════════════════════════════════════════════════════
// Auth Repository — Implements auth API calls
// ═══════════════════════════════════════════════════════════

export const authRepository = {
  login: (data: LoginRequest) => apiPost<LoginResponse>('/auth/login', data),

  loginSuperAdmin: (data: { email: string; contrasena: string }) =>
    apiPost<LoginResponse>('/auth/superadmin/login', data),

  register: (data: RegisterTenantRequest) =>
    apiPost<LoginResponse>('/auth/register', data),

  forgotPassword: (data: ForgotPasswordRequest) =>
    apiPost<{ message: string }>('/auth/forgot-password', data),

  resetPassword: (data: ResetPasswordRequest) =>
    apiPost<void>('/auth/reset-password', data),

  refresh: () => apiPost<void>('/auth/refresh'),

  logout: () => apiPost<void>('/auth/logout'),

  getPerfil: () => apiGet<Perfil>('/auth/perfil'),

  cambiarContrasena: (data: CambiarContrasenaRequest) =>
    apiPut<void>('/auth/cambiar-contrasena', data),
};
