// ═══════════════════════════════════════════════════════════
// Domain Entities — Auth Module
// ═══════════════════════════════════════════════════════════

export interface LoginRequest {
  email: string;
  contrasena: string;
  remember_me?: boolean;
}

export interface SuperAdminLoginRequest {
  correo: string;
  contrasena: string;
}

export interface LoginResponse {
  usuario: UsuarioAuth;
  tenant: TenantInfo;
  access_token: string;
  refresh_token: string;
}

export interface UsuarioAuth {
  id: number;
  nombre: string;
  email: string;
  rol: UserRole;
  sede_id: number | null;
  sede_nombre: string | null;
  is_superadmin?: boolean;
}

export interface TenantInfo {
  id: string;
  nombre: string;
  slug: string;
  logo_url: string | null;
}

export interface RegisterTenantRequest {
  nombre_negocio: string;
  nombre: string;
  apellidos: string;
  email: string;
  contrasena: string;
  telefono?: string;
}

export interface ForgotPasswordRequest {
  email: string;
}

export interface ResetPasswordRequest {
  token: string;
  nueva_contrasena: string;
  confirmar_contrasena: string;
}

export interface CambiarContrasenaRequest {
  contrasena_actual: string;
  nueva_contrasena: string;
  confirmar_contrasena: string;
}

export interface Perfil {
  user_id: number;
  tenant_id: string;
  rol: UserRole;
  sede_id: number | null;
}

export type UserRole = 'OWNER' | 'ADMIN' | 'VENDEDOR' | 'ALMACENERO' | 'SUPERADMIN';

export interface ApiResponse<T = unknown> {
  success: boolean;
  message: string;
  data: T;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

export interface PaginationParams {
  page?: number;
  per_page?: number;
  search?: string;
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
}
