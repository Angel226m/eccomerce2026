// ═══════════════════════════════════════════════════════════
// Domain Entities — SuperAdmin Platform Module
// ═══════════════════════════════════════════════════════════

// ── Planes ──
export interface Plan {
  id: number;
  nombre: string;
  descripcion: string | null;
  precio_mensual: number;
  precio_anual: number | null;
  max_usuarios: number | null;
  max_productos: number | null;
  max_sedes: number;
  max_storage_mb: number;
  tiene_punto_venta: boolean;
  tiene_inventario: boolean;
  tiene_facturacion_electronica: boolean;
  tiene_reportes_avanzados: boolean;
  tiene_multi_sede: boolean;
  tiene_api_acceso: boolean;
  tiene_soporte_prioritario: boolean;
  tiene_personalizacion: boolean;
  orden_display: number;
  es_popular: boolean;
  activo: boolean;
  created_at: string;
  updated_at: string;
}

export interface NuevoPlanRequest {
  nombre: string;
  descripcion?: string;
  precio_mensual: number;
  precio_anual?: number;
  max_usuarios?: number;
  max_productos?: number;
  max_sedes?: number;
}

export interface ActualizarPlanRequest {
  nombre?: string;
  descripcion?: string;
  precio_mensual?: number;
  precio_anual?: number;
  activo?: boolean;
}

// ── Tenants ──
export interface Tenant {
  id: string;
  nombre: string;
  slug: string;
  ruc: string | null;
  correo_contacto: string;
  telefono: string | null;
  direccion: string | null;
  logo_url: string | null;
  color_primario: string;
  color_secundario: string;
  estado: TenantEstado;
  dias_trial: number;
  created_at: string;
  updated_at: string;
}

export type TenantEstado = 'activo' | 'suspendido' | 'cancelado' | 'trial';

export interface NuevoTenantRequest {
  nombre: string;
  slug: string;
  ruc?: string;
  correo_contacto: string;
  telefono?: string;
  direccion?: string;
  plan_id: number;
}

export interface ActualizarTenantRequest {
  nombre?: string;
  correo_contacto?: string;
  telefono?: string;
  direccion?: string;
  estado?: TenantEstado;
}

// ── Suscripciones ──
export interface Suscripcion {
  id: number;
  tenant_id: string;
  plan_id: number;
  estado: string;
  tipo_facturacion: string;
  fecha_inicio: string;
  fecha_vencimiento: string;
  fecha_cancelacion: string | null;
  precio_pagado: number;
  renovacion_automatica: boolean;
  created_at: string;
  updated_at: string;
}

// ── Facturación ──
export interface FacturaPlataforma {
  id: number;
  tenant_id: string;
  suscripcion_id: number;
  numero_factura: string;
  concepto: string;
  monto: number;
  estado: FacturaEstado;
  fecha_emision: string;
  fecha_vencimiento: string;
  fecha_pago: string | null;
  created_at: string;
  // Joined
  tenant_nombre?: string;
  plan_nombre?: string;
}

export type FacturaEstado = 'pendiente' | 'pagada' | 'vencida' | 'cancelada';

// ── Dashboard Metrics ──
export interface ResumenPlataforma {
  tenants_activos: number;
  tenants_trial: number;
  tenants_suspendidos: number;
  tenants_cancelados: number;
  tenants_total: number;
  mrr: number;
  arr: number;
}

export interface CrecimientoTenants {
  fecha: string;
  nuevos: number;
  total: number;
}

export interface TenantsPorPlan {
  plan_id: number;
  plan: string;
  cantidad: number;
}

export interface IngresoGrafico {
  fecha: string;
  monto: number;
}

export interface MetricaChurn {
  mes: string;
  tenants_inicio: number;
  tenants_perdidos: number;
  tasa_churn: number;
}
