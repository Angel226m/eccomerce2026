import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { UsuarioAuth, TenantInfo, LoginRequest, SuperAdminLoginRequest, UserRole } from '@/core/entities/auth';
import { authRepository } from '@/infrastructure/repositories/authRepository';
import { DEMO_MODE, demoLogin, demoLoginSuperAdmin } from '@/infrastructure/demo/demoData';

// ═══════════════════════════════════════════════════════════
// Auth Store — Zustand with persistence + Demo Mode
// ═══════════════════════════════════════════════════════════

interface AuthState {
  usuario: UsuarioAuth | null;
  tenant: TenantInfo | null;
  isAuthenticated: boolean;
  isSuperAdmin: boolean;
  isLoading: boolean;

  // Actions
  login: (data: LoginRequest) => Promise<void>;
  loginSuperAdmin: (data: SuperAdminLoginRequest) => Promise<void>;
  logout: () => Promise<void>;
  checkAuth: () => Promise<void>;
  hasRole: (...roles: UserRole[]) => boolean;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      usuario: null,
      tenant: null,
      isAuthenticated: false,
      isSuperAdmin: false,
      isLoading: false,

      login: async (data: LoginRequest) => {
        set({ isLoading: true });
        try {
          // Demo mode — validate locally without backend
          if (DEMO_MODE) {
            const response = demoLogin(data);
            if (!response) {
              set({ isLoading: false });
              throw new Error('Credenciales incorrectas. Usa las credenciales de demostración.');
            }
            set({
              usuario: response.usuario,
              tenant: response.tenant,
              isAuthenticated: true,
              isSuperAdmin: false,
              isLoading: false,
            });
            return;
          }

          const response = await authRepository.login(data);
          set({
            usuario: response.usuario,
            tenant: response.tenant,
            isAuthenticated: true,
            isSuperAdmin: false,
            isLoading: false,
          });
        } catch (error) {
          set({ isLoading: false });
          if (error instanceof Error) throw error;
          throw new Error('Credenciales incorrectas');
        }
      },

      loginSuperAdmin: async (data: SuperAdminLoginRequest) => {
        set({ isLoading: true });
        try {
          // Demo mode — validate locally without backend
          if (DEMO_MODE) {
            const response = demoLoginSuperAdmin(data);
            if (!response) {
              set({ isLoading: false });
              throw new Error('Credenciales incorrectas. Usa las credenciales de demostración.');
            }
            set({
              usuario: { ...response.usuario, is_superadmin: true, rol: 'SUPERADMIN' as const },
              tenant: response.tenant ?? { id: 'superadmin', nombre: 'ShopFlow Admin', slug: 'superadmin', logo_url: null },
              isAuthenticated: true,
              isSuperAdmin: true,
              isLoading: false,
            });
            return;
          }

          const response = await authRepository.loginSuperAdmin({
            email: data.correo,
            contrasena: data.contrasena,
          });
          set({
            usuario: { ...response.usuario, is_superadmin: true, rol: 'SUPERADMIN' },
            tenant: response.tenant ?? { id: 'superadmin', nombre: 'ShopFlow Admin', slug: 'superadmin', logo_url: null },
            isAuthenticated: true,
            isSuperAdmin: true,
            isLoading: false,
          });
        } catch (error) {
          set({ isLoading: false });
          if (error instanceof Error) throw error;
          throw new Error('Credenciales de administrador incorrectas');
        }
      },

      logout: async () => {
        try {
          if (!DEMO_MODE) {
            await authRepository.logout();
          }
        } finally {
          set({
            usuario: null,
            tenant: null,
            isAuthenticated: false,
            isSuperAdmin: false,
          });
        }
      },

      checkAuth: async () => {
        // In demo mode, trust persisted state
        if (DEMO_MODE) return;
        try {
          const perfil = await authRepository.getPerfil();
          const state = get();
          if (state.usuario) {
            set({
              usuario: { ...state.usuario, rol: perfil.rol },
              isAuthenticated: true,
            });
          }
        } catch {
          set({
            usuario: null,
            tenant: null,
            isAuthenticated: false,
            isSuperAdmin: false,
          });
        }
      },

      hasRole: (...roles: UserRole[]) => {
        const { usuario } = get();
        if (!usuario) return false;
        return roles.includes(usuario.rol);
      },
    }),
    {
      name: 'shopflow-auth',
      partialize: (state) => ({
        usuario: state.usuario,
        tenant: state.tenant,
        isAuthenticated: state.isAuthenticated,
        isSuperAdmin: state.isSuperAdmin,
      }),
    },
  ),
);
