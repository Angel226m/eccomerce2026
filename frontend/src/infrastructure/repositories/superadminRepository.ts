import { apiGet, apiPost, apiPut, apiDelete } from '../api/httpClient';
import { DEMO_MODE, demoAdmin, paginate } from '../demo/demoData';
import type { PaginatedResponse, PaginationParams } from '@/core/entities/auth';
import type {
  Plan,
  NuevoPlanRequest,
  ActualizarPlanRequest,
  Tenant,
  NuevoTenantRequest,
  ActualizarTenantRequest,
  FacturaPlataforma,
  ResumenPlataforma,
  CrecimientoTenants,
  TenantsPorPlan,
  IngresoGrafico,
  MetricaChurn,
} from '@/core/entities/superadmin';

// ═══════════════════════════════════════════════════════════
// SuperAdmin Repository — Platform management (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const superadminRepository = {
  // ── Planes ──
  planes: {
    list: async (params?: { solo_activos?: boolean }) => {
      if (DEMO_MODE) return demoAdmin.planes();
      return apiGet<Plan[]>('/superadmin/planes', params as Record<string, unknown>);
    },

    getById: async (id: number) => {
      if (DEMO_MODE) { const planes = await demoAdmin.planes(); return planes.find(p => p.id === id)!; }
      return apiGet<Plan>(`/superadmin/planes/${id}`);
    },

    create: async (data: NuevoPlanRequest) => {
      if (DEMO_MODE) return { id: Date.now(), ...data, activo: true } as Plan;
      return apiPost<Plan>('/superadmin/planes', data);
    },

    update: async (id: number, data: ActualizarPlanRequest) => {
      if (DEMO_MODE) { const planes = await demoAdmin.planes(); return { ...planes.find(p => p.id === id)!, ...data } as Plan; }
      return apiPut<Plan>(`/superadmin/planes/${id}`, data);
    },

    delete: async (id: number) => {
      if (DEMO_MODE) return;
      return apiDelete(`/superadmin/planes/${id}`);
    },
  },

  // ── Tenants ──
  tenants: {
    list: async (params?: PaginationParams & { estado?: string }) => {
      if (DEMO_MODE) {
        const { items } = await demoAdmin.tenants();
        const filtered = params?.estado ? items.filter(t => t.estado === params.estado) : items;
        return paginate<Tenant>(filtered, params?.page, params?.per_page) as PaginatedResponse<Tenant>;
      }
      return apiGet<PaginatedResponse<Tenant>>('/superadmin/tenants', params as Record<string, unknown>);
    },

    getById: async (id: string) => {
      if (DEMO_MODE) { const { items } = await demoAdmin.tenants(); return items.find(t => t.id === id)!; }
      return apiGet<Tenant>(`/superadmin/tenants/${id}`);
    },

    create: async (data: NuevoTenantRequest) => {
      if (DEMO_MODE) return { id: `ten-${Date.now()}`, ...data, estado: 'activo' as const, logo_url: null, color_primario: '#3B82F6', color_secundario: '#0EA5E9', dias_trial: 14, created_at: new Date().toISOString(), updated_at: new Date().toISOString() } as Tenant;
      return apiPost<Tenant>('/superadmin/tenants', data);
    },

    update: async (id: string, data: ActualizarTenantRequest) => {
      if (DEMO_MODE) { const { items } = await demoAdmin.tenants(); return { ...items.find(t => t.id === id)!, ...data } as Tenant; }
      return apiPut<Tenant>(`/superadmin/tenants/${id}`, data);
    },

    suspend: async (id: string) => {
      if (DEMO_MODE) return;
      return apiDelete(`/superadmin/tenants/${id}`);
    },
  },

  // ── Facturación ──
  facturacion: {
    list: async (params?: PaginationParams & { tenant_id?: string; estado?: string }) => {
      if (DEMO_MODE) {
        const { items } = await demoAdmin.facturas();
        return paginate<FacturaPlataforma>(items, params?.page, params?.per_page) as PaginatedResponse<FacturaPlataforma>;
      }
      return apiGet<PaginatedResponse<FacturaPlataforma>>('/superadmin/facturacion', params as Record<string, unknown>);
    },

    markPaid: async (id: number) => {
      if (DEMO_MODE) return;
      return apiPut<void>(`/superadmin/facturacion/${id}/marcar-pagada`);
    },
  },

  // ── Dashboard ──
  dashboard: {
    resumen: () =>
      DEMO_MODE ? demoAdmin.resumen() : apiGet<ResumenPlataforma>('/superadmin/dashboard/resumen'),

    ingresos: (params?: { meses?: number }) =>
      DEMO_MODE ? demoAdmin.ingresos() : apiGet<IngresoGrafico[]>('/superadmin/dashboard/ingresos', params as Record<string, unknown>),

    tenantsPorPeriodo: (params?: { meses?: number }) =>
      DEMO_MODE ? demoAdmin.crecimiento() : apiGet<CrecimientoTenants[]>('/superadmin/dashboard/tenants-por-periodo', params as Record<string, unknown>),

    tenantsPorPlan: () =>
      DEMO_MODE ? demoAdmin.tenantsPorPlan() : apiGet<TenantsPorPlan[]>('/superadmin/dashboard/tenants-por-plan'),

    suscripcionesPorVencer: (params?: { dias?: number }) =>
      DEMO_MODE
        ? Promise.resolve([] as MetricaChurn[])
        : apiGet<MetricaChurn[]>('/superadmin/dashboard/suscripciones-por-vencer', params as Record<string, unknown>),

    actividadReciente: () =>
      DEMO_MODE ? demoAdmin.actividad() : apiGet<CrecimientoTenants[]>('/superadmin/dashboard/actividad-reciente'),
  },
};
