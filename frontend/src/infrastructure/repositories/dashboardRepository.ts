import { apiGet } from '../api/httpClient';
import { DEMO_MODE, demoDashboard } from '../demo/demoData';
import type {
  DashboardResumen,
  DashboardComparativa,
  VentaGrafico,
  ProductoMasVendido,
  ClienteTop,
  VentaPorCategoria,
  VentaPorMetodoPago,
  VentaPorHora,
} from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Dashboard Repository (with Demo Mode support)
// ═══════════════════════════════════════════════════════════

interface DashboardParams {
  fecha_inicio?: string;
  fecha_fin?: string;
  sede_id?: number;
}

export const dashboardRepository = {
  resumen: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.resumen() : apiGet<DashboardResumen>('/dashboard/resumen', params as Record<string, unknown>),

  comparativa: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.comparativa() : apiGet<DashboardComparativa>('/dashboard/comparativa', params as Record<string, unknown>),

  ventasGrafico: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.ventasGrafico() : apiGet<VentaGrafico[]>('/dashboard/ventas-grafico', params as Record<string, unknown>),

  ventasPorHora: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.ventasPorHora() : apiGet<VentaPorHora[]>('/dashboard/ventas-por-hora', params as Record<string, unknown>),

  ventasPorMetodoPago: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.ventasPorMetodoPago() : apiGet<VentaPorMetodoPago[]>('/dashboard/ventas-por-metodo-pago', params as Record<string, unknown>),

  ventasPorCategoria: (params?: DashboardParams) =>
    DEMO_MODE ? demoDashboard.ventasPorCategoria() : apiGet<VentaPorCategoria[]>('/dashboard/ventas-por-categoria', params as Record<string, unknown>),

  productosMasVendidos: (params?: DashboardParams & { limit?: number }) =>
    DEMO_MODE ? demoDashboard.productosMasVendidos() : apiGet<ProductoMasVendido[]>('/dashboard/productos-mas-vendidos', params as Record<string, unknown>),

  clientesTop: (params?: DashboardParams & { limit?: number }) =>
    DEMO_MODE ? demoDashboard.clientesTop() : apiGet<ClienteTop[]>('/dashboard/clientes-top', params as Record<string, unknown>),
};
