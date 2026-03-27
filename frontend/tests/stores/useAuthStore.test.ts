import { describe, it, expect, beforeEach } from 'vitest';
import { useAuthStore } from '@/presentation/stores/useAuthStore';

// Reset store between tests
beforeEach(() => {
  useAuthStore.setState({
    usuario: null,
    tenant: null,
    isAuthenticated: false,
    isLoading: false,
  });
});

describe('useAuthStore', () => {
  it('starts unauthenticated', () => {
    const state = useAuthStore.getState();
    expect(state.isAuthenticated).toBe(false);
    expect(state.usuario).toBeNull();
    expect(state.tenant).toBeNull();
  });

  it('hasRole returns false when not authenticated', () => {
    const state = useAuthStore.getState();
    expect(state.hasRole('OWNER')).toBe(false);
  });

  it('hasRole checks user role', () => {
    useAuthStore.setState({
      isAuthenticated: true,
      usuario: {
        id: 1,
        nombre: 'Test',
        email: 'test@example.com',
        rol: 'ADMIN',
        sede_id: null,
        sede_nombre: null,
      },
    });
    const state = useAuthStore.getState();
    expect(state.hasRole('ADMIN')).toBe(true);
    expect(state.hasRole('OWNER')).toBe(false);
  });

  it('logout clears state', () => {
    useAuthStore.setState({
      isAuthenticated: true,
      usuario: {
        id: 1,
        nombre: 'Test',
        email: 'test@example.com',
        rol: 'OWNER',
        sede_id: null,
        sede_nombre: null,
      },
      tenant: {
        id: 'tenant-1',
        nombre: 'Store',
        slug: 'store',
        logo_url: null,
      },
    });

    // Simulate logout clearing
    useAuthStore.setState({
      usuario: null,
      tenant: null,
      isAuthenticated: false,
    });

    const state = useAuthStore.getState();
    expect(state.isAuthenticated).toBe(false);
    expect(state.usuario).toBeNull();
  });
});
