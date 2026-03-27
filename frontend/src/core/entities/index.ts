// ═══════════════════════════════════════════════════════════
// Domain Entities — Ventas, Pedidos, Clientes, Inventario
// ═══════════════════════════════════════════════════════════

// ── Clientes ──
export interface Cliente {
  id: number;
  tenant_id: string;
  tipo_documento: string;
  numero_documento: string;
  nombre: string;
  email: string | null;
  telefono: string | null;
  direccion: string | null;
  puntos_acumulados: number;
  activo: boolean;
  created_at: string;
  updated_at: string;
}

export interface ClienteRequest {
  tipo_documento: string;
  numero_documento: string;
  nombre: string;
  email?: string;
  telefono?: string;
  direccion?: string;
}

// ── Ventas ──
export interface Venta {
  id: number;
  tenant_id: string;
  numero: string;
  sede_id: number;
  usuario_id: number;
  cliente_id: number | null;
  tipo_comprobante: string;
  serie_comprobante: string | null;
  numero_comprobante: string | null;
  subtotal: number;
  impuesto_total: number;
  descuento_total: number;
  total: number;
  estado: VentaEstado;
  notas: string | null;
  created_at: string;
  items?: VentaItem[];
  pagos?: VentaPago[];
  cliente_nombre?: string;
  usuario_nombre?: string;
  sede_nombre?: string;
}

export type VentaEstado = 'COMPLETADA' | 'ANULADA';

export interface VentaItem {
  id: number;
  producto_id: number;
  producto_nombre: string;
  cantidad: number;
  precio_unitario: number;
  descuento: number;
  impuesto: number;
  subtotal: number;
}

export interface VentaPago {
  id: number;
  metodo_pago_id: number;
  metodo_pago_nombre: string;
  monto: number;
  referencia: string | null;
}

export interface VentaDirectaRequest {
  sede_id: number;
  cliente_id?: number | null;
  tipo_comprobante: string;
  items: VentaItemRequest[];
  pagos: VentaPagoRequest[];
  notas?: string;
}

export interface VentaItemRequest {
  producto_id: number;
  variante_id?: number | null;
  cantidad: number;
  precio_unitario: number;
  descuento?: number;
}

export interface VentaPagoRequest {
  metodo_pago_id: number;
  monto: number;
  referencia?: string;
}

// ── Pedidos ──
export interface Pedido {
  id: number;
  tenant_id: string;
  numero: string;
  sede_id: number;
  usuario_id: number;
  cliente_id: number | null;
  estado: PedidoEstado;
  subtotal: number;
  impuesto_total: number;
  descuento_total: number;
  total: number;
  total_pagado: number;
  saldo_pendiente: number;
  notas: string | null;
  created_at: string;
  updated_at: string;
  items?: PedidoItem[];
  pagos?: PedidoPago[];
  cliente_nombre?: string;
  usuario_nombre?: string;
}

export type PedidoEstado = 'BORRADOR' | 'CONFIRMADO' | 'EN_PROCESO' | 'LISTO' | 'ENTREGADO' | 'CANCELADO';

export interface PedidoItem {
  id: number;
  producto_id: number;
  producto_nombre: string;
  cantidad: number;
  precio_unitario: number;
  descuento: number;
  impuesto: number;
  subtotal: number;
}

export interface PedidoPago {
  id: number;
  metodo_pago_id: number;
  metodo_pago_nombre: string;
  monto: number;
  referencia: string | null;
  created_at: string;
}

// ── Inventario ──
export interface Proveedor {
  id: number;
  tenant_id: string;
  nombre: string;
  ruc: string | null;
  contacto: string | null;
  telefono: string | null;
  email: string | null;
  direccion: string | null;
  activo: boolean;
  created_at: string;
}

export interface MovimientoInventario {
  id: number;
  tenant_id: string;
  producto_id: number;
  producto_nombre: string;
  sede_id: number;
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE';
  cantidad: number;
  stock_anterior: number;
  stock_posterior: number;
  motivo: string;
  referencia: string | null;
  usuario_nombre: string;
  created_at: string;
}

export interface OrdenCompra {
  id: number;
  tenant_id: string;
  numero: string;
  proveedor_id: number;
  proveedor_nombre: string;
  estado: 'BORRADOR' | 'ENVIADA' | 'RECIBIDA_PARCIAL' | 'RECIBIDA' | 'CANCELADA';
  total: number;
  notas: string | null;
  created_at: string;
}

// ── Configuración ──
export interface MetodoPago {
  id: number;
  tenant_id: string;
  nombre: string;
  tipo: string;
  activo: boolean;
}

export interface Sede {
  id: number;
  tenant_id: string;
  nombre: string;
  direccion: string | null;
  telefono: string | null;
  es_principal: boolean;
  activo: boolean;
}

export interface CierreCaja {
  id: number;
  sede_id: number;
  usuario_id: number;
  monto_apertura: number;
  monto_cierre: number | null;
  monto_sistema: number | null;
  diferencia: number | null;
  estado: 'ABIERTA' | 'CERRADA';
  abierta_at: string;
  cerrada_at: string | null;
  usuario_nombre?: string;
  sede_nombre?: string;
}

// ── Dashboard ──
export interface DashboardResumen {
  total_ventas: number;
  total_transacciones: number;
  ticket_promedio: number;
  total_clientes: number;
}

export interface DashboardComparativa {
  actual: DashboardResumen;
  anterior: DashboardResumen;
  variacion_ventas: number;
  variacion_transacciones: number;
  variacion_ticket: number;
}

export interface VentaGrafico {
  fecha: string;
  total: number;
  cantidad: number;
}

export interface ProductoMasVendido {
  producto_id: number;
  nombre: string;
  cantidad_total: number;
  total_vendido: number;
}

export interface ClienteTop {
  cliente_id: number;
  nombre: string;
  total_compras: number;
  cantidad_compras: number;
}

export interface VentaPorCategoria {
  categoria_id: number;
  nombre: string;
  total: number;
  porcentaje: number;
}

export interface VentaPorMetodoPago {
  metodo_pago_id: number;
  nombre: string;
  total: number;
  porcentaje: number;
}

export interface VentaPorHora {
  hora: number;
  total: number;
  cantidad: number;
}
