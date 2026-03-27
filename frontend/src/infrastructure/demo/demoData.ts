import type { LoginResponse } from '@/core/entities/auth';
import type {
  DashboardResumen,
  DashboardComparativa,
  VentaGrafico,
  ProductoMasVendido,
  ClienteTop,
  VentaPorCategoria,
  VentaPorMetodoPago,
  VentaPorHora,
  Venta,
  Pedido,
  Cliente,
  Proveedor,
  MovimientoInventario,
  MetodoPago,
  Sede,
  CierreCaja,
} from '@/core/entities';
import type {
  ResumenPlataforma,
  IngresoGrafico,
  CrecimientoTenants,
  TenantsPorPlan,
  Plan,
  Tenant,
  FacturaPlataforma,
} from '@/core/entities/superadmin';
import type { Producto, Categoria, Marca, UnidadMedida, Impuesto } from '@/core/entities/catalogo';
import type { Empleado, IngresoMercaderia } from '@/core/entities/personal';

// ═══════════════════════════════════════════════════════════
// Demo Mode — Mock data for portfolio demonstration
// When backend is unavailable, provides realistic mock responses
// ═══════════════════════════════════════════════════════════

export const DEMO_MODE = true;

// ── Helper ──
const delay = (ms = 300) => new Promise(r => setTimeout(r, ms));

// ════════════════════════════════════════════════════════════
//  AUTH
// ════════════════════════════════════════════════════════════

const TENANT_CREDENTIALS = { email: 'tienda@gmail.com', password: 'tienda123' };
const VENDEDOR_CREDENTIALS = { email: 'vendedor@gmail.com', password: 'vendedor123' };
const ALMACENERO_CREDENTIALS = { email: 'almacen@gmail.com', password: 'almacen123' };
const SUPERADMIN_CREDENTIALS = { email: 'adminsaas123@gmail.com', password: 'adminsaas123' };

const TENANT_RESPONSE: LoginResponse = {
  usuario: { id: 1, nombre: 'Juan Pérez', email: 'tienda@gmail.com', rol: 'ADMIN', sede_id: 1, sede_nombre: 'Sede Principal' },
  tenant: { id: 'demo-tenant-001', nombre: 'Mi Tienda Demo', slug: 'mi-tienda-demo', logo_url: null },
  access_token: 'demo-jwt-token-tenant',
  refresh_token: 'demo-refresh-token-tenant',
};

const VENDEDOR_RESPONSE: LoginResponse = {
  usuario: { id: 2, nombre: 'Ana Martínez', email: 'vendedor@gmail.com', rol: 'VENDEDOR', sede_id: 1, sede_nombre: 'Sede Principal' },
  tenant: { id: 'demo-tenant-001', nombre: 'Mi Tienda Demo', slug: 'mi-tienda-demo', logo_url: null },
  access_token: 'demo-jwt-token-vendedor',
  refresh_token: 'demo-refresh-token-vendedor',
};

const ALMACENERO_RESPONSE: LoginResponse = {
  usuario: { id: 3, nombre: 'Carlos López', email: 'almacen@gmail.com', rol: 'ALMACENERO', sede_id: 1, sede_nombre: 'Sede Principal' },
  tenant: { id: 'demo-tenant-001', nombre: 'Mi Tienda Demo', slug: 'mi-tienda-demo', logo_url: null },
  access_token: 'demo-jwt-token-almacenero',
  refresh_token: 'demo-refresh-token-almacenero',
};

const SUPERADMIN_RESPONSE: LoginResponse = {
  usuario: { id: 99, nombre: 'Admin ShopFlow', email: 'adminsaas123@gmail.com', rol: 'SUPERADMIN', sede_id: null, sede_nombre: null, is_superadmin: true },
  tenant: { id: 'superadmin', nombre: 'ShopFlow Admin', slug: 'superadmin', logo_url: null },
  access_token: 'demo-jwt-token-superadmin',
  refresh_token: 'demo-refresh-token-superadmin',
};

export function demoLogin(data: { email: string; contrasena: string }): LoginResponse | null {
  if (data.email === TENANT_CREDENTIALS.email && data.contrasena === TENANT_CREDENTIALS.password) return TENANT_RESPONSE;
  if (data.email === VENDEDOR_CREDENTIALS.email && data.contrasena === VENDEDOR_CREDENTIALS.password) return VENDEDOR_RESPONSE;
  if (data.email === ALMACENERO_CREDENTIALS.email && data.contrasena === ALMACENERO_CREDENTIALS.password) return ALMACENERO_RESPONSE;
  return null;
}

export function demoLoginSuperAdmin(data: { email?: string; correo?: string; contrasena: string }): LoginResponse | null {
  const email = data.email || data.correo;
  if (email === SUPERADMIN_CREDENTIALS.email && data.contrasena === SUPERADMIN_CREDENTIALS.password) return SUPERADMIN_RESPONSE;
  return null;
}

// ════════════════════════════════════════════════════════════
//  TENANT DASHBOARD
// ════════════════════════════════════════════════════════════

export const demoDashboard = {
  resumen: async (): Promise<DashboardResumen> => {
    await delay();
    return { total_ventas: 45680.50, total_transacciones: 342, ticket_promedio: 133.57, total_clientes: 189 };
  },
  comparativa: async (): Promise<DashboardComparativa> => {
    await delay();
    return {
      actual: { total_ventas: 45680.50, total_transacciones: 342, ticket_promedio: 133.57, total_clientes: 189 },
      anterior: { total_ventas: 40600, total_transacciones: 316, ticket_promedio: 128.48, total_clientes: 172 },
      variacion_ventas: 12.5, variacion_transacciones: 8.2, variacion_ticket: 3.96,
    };
  },
  ventasGrafico: async (): Promise<VentaGrafico[]> => {
    await delay();
    return Array.from({ length: 30 }, (_, i) => {
      const d = new Date(); d.setDate(d.getDate() - (29 - i));
      return { fecha: d.toISOString().slice(0, 10), total: Math.round((Math.random() * 3000 + 800) * 100) / 100, cantidad: Math.round(Math.random() * 25 + 5) };
    });
  },
  ventasPorHora: async (): Promise<VentaPorHora[]> => {
    await delay();
    return Array.from({ length: 12 }, (_, i) => ({ hora: i + 8, total: Math.round(Math.random() * 2000 + 200), cantidad: Math.round(Math.random() * 20 + 2) }));
  },
  ventasPorMetodoPago: async (): Promise<VentaPorMetodoPago[]> => {
    await delay();
    return [
      { metodo_pago_id: 1, nombre: 'Efectivo', total: 18500, porcentaje: 40.5 },
      { metodo_pago_id: 2, nombre: 'Tarjeta', total: 15200, porcentaje: 33.3 },
      { metodo_pago_id: 3, nombre: 'Yape', total: 8400, porcentaje: 18.4 },
      { metodo_pago_id: 4, nombre: 'Transferencia', total: 3580, porcentaje: 7.8 },
    ];
  },
  ventasPorCategoria: async (): Promise<VentaPorCategoria[]> => {
    await delay();
    return [
      { categoria_id: 1, nombre: 'Electrónicos', total: 18500, porcentaje: 40.5 },
      { categoria_id: 2, nombre: 'Accesorios', total: 12300, porcentaje: 26.9 },
      { categoria_id: 3, nombre: 'Ropa', total: 8400, porcentaje: 18.4 },
      { categoria_id: 4, nombre: 'Hogar', total: 6480, porcentaje: 14.2 },
    ];
  },
  productosMasVendidos: async (): Promise<ProductoMasVendido[]> => {
    await delay();
    return [
      { producto_id: 1, nombre: 'iPhone 15 Pro', cantidad_total: 45, total_vendido: 67500 },
      { producto_id: 2, nombre: 'AirPods Pro 2', cantidad_total: 38, total_vendido: 11400 },
      { producto_id: 3, nombre: 'MacBook Air M3', cantidad_total: 22, total_vendido: 33000 },
      { producto_id: 4, nombre: 'Samsung Galaxy S24', cantidad_total: 31, total_vendido: 27900 },
      { producto_id: 5, nombre: 'Mouse Logitech MX', cantidad_total: 56, total_vendido: 5600 },
    ];
  },
  clientesTop: async (): Promise<ClienteTop[]> => {
    await delay();
    return [
      { cliente_id: 1, nombre: 'María García', total_compras: 12500, cantidad_compras: 15 },
      { cliente_id: 2, nombre: 'Carlos Mendoza', total_compras: 9800, cantidad_compras: 12 },
      { cliente_id: 3, nombre: 'Ana López', total_compras: 8200, cantidad_compras: 10 },
      { cliente_id: 4, nombre: 'Pedro Ramírez', total_compras: 6300, cantidad_compras: 8 },
      { cliente_id: 5, nombre: 'Laura Torres', total_compras: 5100, cantidad_compras: 7 },
    ];
  },
};

// ════════════════════════════════════════════════════════════
//  SUPERADMIN DASHBOARD
// ════════════════════════════════════════════════════════════

export const demoAdmin = {
  resumen: async (): Promise<ResumenPlataforma> => {
    await delay();
    return { tenants_activos: 156, tenants_total: 210, tenants_trial: 34, tenants_suspendidos: 8, tenants_cancelados: 12, mrr: 28450, arr: 341400 };
  },
  ingresos: async (): Promise<IngresoGrafico[]> => {
    await delay();
    return Array.from({ length: 12 }, (_, i) => {
      const d = new Date(); d.setMonth(d.getMonth() - (11 - i));
      return { fecha: d.toISOString().slice(0, 7), monto: Math.round((Math.random() * 10000 + 20000) * 100) / 100 };
    });
  },
  tenantsPorPlan: async (): Promise<TenantsPorPlan[]> => {
    await delay();
    return [
      { plan_id: 1, plan: 'Starter', cantidad: 85 },
      { plan_id: 2, plan: 'Profesional', cantidad: 98 },
      { plan_id: 3, plan: 'Enterprise', cantidad: 27 },
    ];
  },
  crecimiento: async (): Promise<CrecimientoTenants[]> => {
    await delay();
    return Array.from({ length: 12 }, (_, i) => {
      const d = new Date(); d.setMonth(d.getMonth() - (11 - i));
      return { fecha: d.toISOString().slice(0, 7), nuevos: Math.round(Math.random() * 15 + 5), total: 150 + i * 5 };
    });
  },
  actividad: async (): Promise<CrecimientoTenants[]> => {
    await delay();
    return Array.from({ length: 7 }, (_, i) => {
      const d = new Date(); d.setDate(d.getDate() - i);
      return { fecha: d.toISOString().slice(0, 10), nuevos: Math.round(Math.random() * 5 + 1), total: 200 + Math.round(Math.random() * 10) };
    });
  },
  planes: async (): Promise<Plan[]> => {
    await delay();
    return [
      { id: 1, nombre: 'Starter', descripcion: 'Para negocios que inician', precio_mensual: 49, precio_anual: 470, max_usuarios: 3, max_productos: 500, max_sedes: 1, max_storage_mb: 1024, tiene_punto_venta: true, tiene_inventario: true, tiene_facturacion_electronica: false, tiene_reportes_avanzados: false, tiene_multi_sede: false, tiene_api_acceso: false, tiene_soporte_prioritario: false, tiene_personalizacion: false, orden_display: 1, es_popular: false, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
      { id: 2, nombre: 'Profesional', descripcion: 'Para negocios en crecimiento', precio_mensual: 129, precio_anual: 1238, max_usuarios: 10, max_productos: 5000, max_sedes: 3, max_storage_mb: 5120, tiene_punto_venta: true, tiene_inventario: true, tiene_facturacion_electronica: true, tiene_reportes_avanzados: true, tiene_multi_sede: true, tiene_api_acceso: false, tiene_soporte_prioritario: true, tiene_personalizacion: false, orden_display: 2, es_popular: true, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
      { id: 3, nombre: 'Enterprise', descripcion: 'Para grandes empresas', precio_mensual: 299, precio_anual: 2870, max_usuarios: null, max_productos: null, max_sedes: 99, max_storage_mb: 51200, tiene_punto_venta: true, tiene_inventario: true, tiene_facturacion_electronica: true, tiene_reportes_avanzados: true, tiene_multi_sede: true, tiene_api_acceso: true, tiene_soporte_prioritario: true, tiene_personalizacion: true, orden_display: 3, es_popular: false, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
    ];
  },
  tenants: async (): Promise<{ items: Tenant[]; total: number; page: number; per_page: number; total_pages: number }> => {
    await delay();
    const tenants: Tenant[] = [
      { id: 'ten-001', nombre: 'Tienda TechPro', slug: 'techpro', ruc: '20512345678', correo_contacto: 'admin@techpro.pe', telefono: '987654321', direccion: 'Av. Javier Prado 1234, Lima', logo_url: null, color_primario: '#3B82F6', color_secundario: '#0EA5E9', estado: 'activo', dias_trial: 0, created_at: '2024-02-15', updated_at: '2024-06-01' },
      { id: 'ten-002', nombre: 'Moda Express', slug: 'moda-express', ruc: '20567890123', correo_contacto: 'contacto@modaexpress.pe', telefono: '912345678', direccion: 'Jr. de la Unión 456, Lima', logo_url: null, color_primario: '#EC4899', color_secundario: '#F97316', estado: 'activo', dias_trial: 0, created_at: '2024-03-10', updated_at: '2024-06-01' },
      { id: 'ten-003', nombre: 'FreshMarket', slug: 'freshmarket', ruc: '20534567890', correo_contacto: 'info@freshmarket.pe', telefono: '956789012', direccion: 'Av. Arequipa 789, Lima', logo_url: null, color_primario: '#22C55E', color_secundario: '#10B981', estado: 'activo', dias_trial: 0, created_at: '2024-04-20', updated_at: '2024-06-01' },
      { id: 'ten-004', nombre: 'ElectroWorld', slug: 'electroworld', ruc: '20545678901', correo_contacto: 'ventas@electroworld.pe', telefono: '934567890', direccion: 'Av. La Marina 321, Lima', logo_url: null, color_primario: '#8B5CF6', color_secundario: '#6366F1', estado: 'trial', dias_trial: 14, created_at: '2024-06-01', updated_at: '2024-06-01' },
      { id: 'ten-005', nombre: 'PetShop Amigos', slug: 'petshop-amigos', ruc: '20556789012', correo_contacto: 'hola@petshopamigos.pe', telefono: '945678901', direccion: 'Av. Brasil 654, Lima', logo_url: null, color_primario: '#F59E0B', color_secundario: '#EAB308', estado: 'activo', dias_trial: 0, created_at: '2024-01-15', updated_at: '2024-06-01' },
      { id: 'ten-006', nombre: 'Librería Central', slug: 'libreria-central', ruc: null, correo_contacto: 'admin@libreriacentral.pe', telefono: null, direccion: null, logo_url: null, color_primario: '#0EA5E9', color_secundario: '#06B6D4', estado: 'suspendido', dias_trial: 0, created_at: '2024-01-05', updated_at: '2024-05-15' },
    ];
    return { items: tenants, total: 6, page: 1, per_page: 10, total_pages: 1 };
  },
  facturas: async (): Promise<{ items: FacturaPlataforma[]; total: number; page: number; per_page: number; total_pages: number }> => {
    await delay();
    const facturas: FacturaPlataforma[] = [
      { id: 1, tenant_id: 'ten-001', suscripcion_id: 1, numero_factura: 'F001-0001', concepto: 'Plan Profesional — Junio 2024', monto: 129, estado: 'pagada', fecha_emision: '2024-06-01', fecha_vencimiento: '2024-06-15', fecha_pago: '2024-06-03', created_at: '2024-06-01', tenant_nombre: 'Tienda TechPro', plan_nombre: 'Profesional' },
      { id: 2, tenant_id: 'ten-002', suscripcion_id: 2, numero_factura: 'F001-0002', concepto: 'Plan Starter — Junio 2024', monto: 49, estado: 'pagada', fecha_emision: '2024-06-01', fecha_vencimiento: '2024-06-15', fecha_pago: '2024-06-02', created_at: '2024-06-01', tenant_nombre: 'Moda Express', plan_nombre: 'Starter' },
      { id: 3, tenant_id: 'ten-003', suscripcion_id: 3, numero_factura: 'F001-0003', concepto: 'Plan Enterprise — Junio 2024', monto: 299, estado: 'pendiente', fecha_emision: '2024-06-01', fecha_vencimiento: '2024-06-15', fecha_pago: null, created_at: '2024-06-01', tenant_nombre: 'FreshMarket', plan_nombre: 'Enterprise' },
      { id: 4, tenant_id: 'ten-005', suscripcion_id: 5, numero_factura: 'F001-0004', concepto: 'Plan Profesional — Junio 2024', monto: 129, estado: 'vencida', fecha_emision: '2024-05-01', fecha_vencimiento: '2024-05-15', fecha_pago: null, created_at: '2024-05-01', tenant_nombre: 'PetShop Amigos', plan_nombre: 'Profesional' },
    ];
    return { items: facturas, total: 4, page: 1, per_page: 10, total_pages: 1 };
  },
};

// ════════════════════════════════════════════════════════════
//  CATÁLOGO
// ════════════════════════════════════════════════════════════

const p = (id: number, nombre: string, sku: string, desc: string, pc: number, pv: number, catId: number | null, mId: number | null, stock: number, sMin: number, sMax: number | null, catN: string, mN: string): Producto => ({
  id, tenant_id: 'demo', nombre, sku, codigo_barras: `12345678900${id}`, descripcion: desc, precio_compra: pc, precio_venta: pv, categoria_id: catId, marca_id: mId, unidad_medida_id: 1, impuesto_id: 1, stock_actual: stock, stock_minimo: sMin, stock_maximo: sMax, imagen_url: null, activo: true, es_servicio: false, permite_venta_sin_stock: false, created_at: '2024-01-15', updated_at: '2024-06-01', categoria_nombre: catN, marca_nombre: mN, unidad_medida_nombre: 'Unidad',
});

export const demoProductos: Producto[] = [
  p(1, 'iPhone 15 Pro', 'IPH-15P', 'Smartphone Apple último modelo', 3800, 4999, 1, 1, 25, 5, 50, 'Electrónicos', 'Apple'),
  p(2, 'AirPods Pro 2da Gen', 'APD-PRO2', 'Auriculares con cancelación de ruido', 650, 899, 2, 1, 42, 10, 80, 'Accesorios', 'Apple'),
  p(3, 'MacBook Air M3', 'MBA-M3', 'Laptop ultradelgada con chip M3', 4200, 5499, 1, 1, 15, 3, 30, 'Electrónicos', 'Apple'),
  p(4, 'Samsung Galaxy S24 Ultra', 'SGS-24U', 'Smartphone Samsung premium', 3500, 4599, 1, 2, 18, 5, 40, 'Electrónicos', 'Samsung'),
  p(5, 'Mouse Logitech MX Master 3S', 'LOG-MX3S', 'Mouse ergonómico inalámbrico', 280, 399, 2, 3, 35, 10, 60, 'Accesorios', 'Logitech'),
  p(6, 'Teclado Keychron K6', 'KEY-K6', 'Teclado mecánico inalámbrico 65%', 220, 349, 2, 5, 20, 5, 40, 'Accesorios', 'Keychron'),
  p(7, 'Monitor LG UltraWide 34"', 'LG-UW34', 'Monitor curvo 34 pulgadas WQHD', 1600, 2199, 1, 4, 8, 3, 15, 'Electrónicos', 'LG'),
  p(8, 'iPad Pro 12.9" M2', 'IPD-P129', 'Tablet profesional Apple', 3300, 4299, 1, 1, 12, 3, 25, 'Electrónicos', 'Apple'),
];

export const demoCategorias: Categoria[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Electrónicos', descripcion: 'Dispositivos electrónicos y gadgets', categoria_padre_id: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 2, tenant_id: 'demo', nombre: 'Accesorios', descripcion: 'Accesorios y periféricos', categoria_padre_id: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 3, tenant_id: 'demo', nombre: 'Ropa', descripcion: 'Indumentaria y moda', categoria_padre_id: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 4, tenant_id: 'demo', nombre: 'Hogar', descripcion: 'Artículos para el hogar', categoria_padre_id: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
];

export const demoMarcas: Marca[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Apple', descripcion: null, logo_url: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 2, tenant_id: 'demo', nombre: 'Samsung', descripcion: null, logo_url: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 3, tenant_id: 'demo', nombre: 'Logitech', descripcion: null, logo_url: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 4, tenant_id: 'demo', nombre: 'LG', descripcion: null, logo_url: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
  { id: 5, tenant_id: 'demo', nombre: 'Keychron', descripcion: null, logo_url: null, activo: true, created_at: '2024-01-01', updated_at: '2024-01-01' },
];

export const demoUnidadesMedida: UnidadMedida[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Unidad', abreviatura: 'UND', activo: true },
  { id: 2, tenant_id: 'demo', nombre: 'Kilogramo', abreviatura: 'KG', activo: true },
  { id: 3, tenant_id: 'demo', nombre: 'Litro', abreviatura: 'LT', activo: true },
];

export const demoImpuestos: Impuesto[] = [
  { id: 1, tenant_id: 'demo', nombre: 'IGV', porcentaje: 18, activo: true },
  { id: 2, tenant_id: 'demo', nombre: 'Exonerado', porcentaje: 0, activo: true },
];

// ════════════════════════════════════════════════════════════
//  OPERACIONES
// ════════════════════════════════════════════════════════════

const now = new Date().toISOString();

export const demoVentas: Venta[] = [
  { id: 1, tenant_id: 'demo', numero: 'V-000001', sede_id: 1, usuario_id: 1, cliente_id: 1, tipo_comprobante: 'boleta', serie_comprobante: 'B001', numero_comprobante: '00000001', subtotal: 4236.44, impuesto_total: 762.56, descuento_total: 0, total: 4999, estado: 'COMPLETADA', notas: null, created_at: now, cliente_nombre: 'María García', usuario_nombre: 'Juan Pérez', sede_nombre: 'Sede Principal' },
  { id: 2, tenant_id: 'demo', numero: 'V-000002', sede_id: 1, usuario_id: 1, cliente_id: 2, tipo_comprobante: 'factura', serie_comprobante: 'F001', numero_comprobante: '00000001', subtotal: 1524.58, impuesto_total: 274.42, descuento_total: 0, total: 1799, estado: 'COMPLETADA', notas: null, created_at: now, cliente_nombre: 'Carlos Mendoza', usuario_nombre: 'Juan Pérez', sede_nombre: 'Sede Principal' },
  { id: 3, tenant_id: 'demo', numero: 'V-000003', sede_id: 1, usuario_id: 1, cliente_id: null, tipo_comprobante: 'boleta', serie_comprobante: 'B001', numero_comprobante: '00000002', subtotal: 338.14, impuesto_total: 60.86, descuento_total: 0, total: 399, estado: 'COMPLETADA', notas: null, created_at: now, cliente_nombre: 'Cliente General', usuario_nombre: 'Juan Pérez', sede_nombre: 'Sede Principal' },
  { id: 4, tenant_id: 'demo', numero: 'V-000004', sede_id: 1, usuario_id: 1, cliente_id: 3, tipo_comprobante: 'boleta', serie_comprobante: 'B001', numero_comprobante: '00000003', subtotal: 4660.17, impuesto_total: 838.83, descuento_total: 0, total: 5499, estado: 'ANULADA', notas: 'Cliente solicitó cambio', created_at: now, cliente_nombre: 'Ana López', usuario_nombre: 'Juan Pérez', sede_nombre: 'Sede Principal' },
];

export const demoPedidos: Pedido[] = [
  { id: 1, tenant_id: 'demo', numero: 'PED-000001', sede_id: 1, usuario_id: 1, cliente_id: 1, estado: 'ENTREGADO', subtotal: 7626.27, impuesto_total: 1372.73, descuento_total: 0, total: 8999, total_pagado: 8999, saldo_pendiente: 0, notas: null, created_at: now, updated_at: now, cliente_nombre: 'María García', usuario_nombre: 'Juan Pérez' },
  { id: 2, tenant_id: 'demo', numero: 'PED-000002', sede_id: 1, usuario_id: 1, cliente_id: 2, estado: 'CONFIRMADO', subtotal: 3897.46, impuesto_total: 701.54, descuento_total: 0, total: 4599, total_pagado: 2000, saldo_pendiente: 2599, notas: 'Entrega programada', created_at: now, updated_at: now, cliente_nombre: 'Carlos Mendoza', usuario_nombre: 'Juan Pérez' },
  { id: 3, tenant_id: 'demo', numero: 'PED-000003', sede_id: 1, usuario_id: 1, cliente_id: 4, estado: 'EN_PROCESO', subtotal: 1864.41, impuesto_total: 335.59, descuento_total: 0, total: 2199, total_pagado: 2199, saldo_pendiente: 0, notas: null, created_at: now, updated_at: now, cliente_nombre: 'Pedro Ramírez', usuario_nombre: 'Juan Pérez' },
];

export const demoClientes: Cliente[] = [
  { id: 1, tenant_id: 'demo', tipo_documento: 'DNI', numero_documento: '12345678', nombre: 'María García', email: 'maria@email.com', telefono: '987654321', direccion: 'Av. Arequipa 123, Lima', puntos_acumulados: 450, activo: true, created_at: '2024-01-15', updated_at: now },
  { id: 2, tenant_id: 'demo', tipo_documento: 'DNI', numero_documento: '87654321', nombre: 'Carlos Mendoza', email: 'carlos@email.com', telefono: '912345678', direccion: 'Jr. Cusco 456, Lima', puntos_acumulados: 320, activo: true, created_at: '2024-02-10', updated_at: now },
  { id: 3, tenant_id: 'demo', tipo_documento: 'DNI', numero_documento: '11223344', nombre: 'Ana López', email: 'ana@email.com', telefono: '956789012', direccion: 'Av. Brasil 789, Lima', puntos_acumulados: 280, activo: true, created_at: '2024-03-05', updated_at: now },
  { id: 4, tenant_id: 'demo', tipo_documento: 'DNI', numero_documento: '44332211', nombre: 'Pedro Ramírez', email: 'pedro@email.com', telefono: '934567890', direccion: 'Av. Javier Prado 321, Lima', puntos_acumulados: 190, activo: true, created_at: '2024-03-20', updated_at: now },
  { id: 5, tenant_id: 'demo', tipo_documento: 'RUC', numero_documento: '20512345678', nombre: 'Empresa TechSolutions SAC', email: 'contacto@techsolutions.pe', telefono: '016543210', direccion: 'Av. La Marina 654, San Miguel', puntos_acumulados: 850, activo: true, created_at: '2024-01-05', updated_at: now },
  { id: 6, tenant_id: 'demo', tipo_documento: 'DNI', numero_documento: '55667788', nombre: 'Laura Torres', email: 'laura@email.com', telefono: '945678901', direccion: 'Jr. Lampa 987, Lima', puntos_acumulados: 150, activo: true, created_at: '2024-04-12', updated_at: now },
];

export const demoProveedores: Proveedor[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Apple Perú Distribuidor', ruc: '20601234567', contacto: 'José Martínez', telefono: '016001234', email: 'ventas@appleperu.pe', direccion: 'Av. Paseo de la República 3220, San Isidro', activo: true, created_at: '2024-01-01' },
  { id: 2, tenant_id: 'demo', nombre: 'Samsung Electronics Peru', ruc: '20602345678', contacto: 'Patricia Flores', telefono: '016002345', email: 'distribucion@samsung.pe', direccion: 'Av. Javier Prado Este 4600, Santiago de Surco', activo: true, created_at: '2024-01-01' },
  { id: 3, tenant_id: 'demo', nombre: 'Tech Import SAC', ruc: '20603456789', contacto: 'Roberto Sánchez', telefono: '016003456', email: 'compras@techimport.pe', direccion: 'Jr. Cusco 345, Lima', activo: true, created_at: '2024-01-15' },
];

export const demoMovimientos: MovimientoInventario[] = [
  { id: 1, tenant_id: 'demo', producto_id: 1, producto_nombre: 'iPhone 15 Pro', sede_id: 1, tipo: 'ENTRADA', cantidad: 50, stock_anterior: 0, stock_posterior: 50, motivo: 'Compra inicial', referencia: 'OC-001', usuario_nombre: 'Juan Pérez', created_at: '2024-01-15' },
  { id: 2, tenant_id: 'demo', producto_id: 1, producto_nombre: 'iPhone 15 Pro', sede_id: 1, tipo: 'SALIDA', cantidad: 5, stock_anterior: 50, stock_posterior: 45, motivo: 'Venta V-000001', referencia: 'V-000001', usuario_nombre: 'Juan Pérez', created_at: '2024-02-01' },
  { id: 3, tenant_id: 'demo', producto_id: 2, producto_nombre: 'AirPods Pro 2da Gen', sede_id: 1, tipo: 'ENTRADA', cantidad: 80, stock_anterior: 0, stock_posterior: 80, motivo: 'Compra inicial', referencia: 'OC-002', usuario_nombre: 'Juan Pérez', created_at: '2024-01-15' },
];

export const demoMetodosPago: MetodoPago[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Efectivo', tipo: 'efectivo', activo: true },
  { id: 2, tenant_id: 'demo', nombre: 'Tarjeta de Crédito/Débito', tipo: 'tarjeta', activo: true },
  { id: 3, tenant_id: 'demo', nombre: 'Yape', tipo: 'digital', activo: true },
  { id: 4, tenant_id: 'demo', nombre: 'Plin', tipo: 'digital', activo: true },
  { id: 5, tenant_id: 'demo', nombre: 'Transferencia Bancaria', tipo: 'transferencia', activo: true },
];

export const demoSedes: Sede[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Sede Principal', direccion: 'Av. Javier Prado 1234, San Isidro', telefono: '016001234', es_principal: true, activo: true },
  { id: 2, tenant_id: 'demo', nombre: 'Sucursal Miraflores', direccion: 'Av. Larco 345, Miraflores', telefono: '016005678', es_principal: false, activo: true },
];

export const demoCierreCaja: CierreCaja = {
  id: 1,
  sede_id: 1,
  usuario_id: 1,
  monto_apertura: 500,
  monto_cierre: null,
  monto_sistema: null,
  diferencia: null,
  estado: 'ABIERTA',
  abierta_at: now,
  cerrada_at: null,
  usuario_nombre: 'Juan Pérez',
  sede_nombre: 'Sede Principal',
};

// ── Paginated helper ──
export function paginate<T>(items: T[], page = 1, perPage = 10) {
  return {
    items: items.slice((page - 1) * perPage, page * perPage),
    total: items.length,
    page,
    per_page: perPage,
    total_pages: Math.ceil(items.length / perPage),
  };
}

// ════════════════════════════════════════════════════════════
//  PERSONAL / STAFF
// ════════════════════════════════════════════════════════════

export const demoEmpleados: Empleado[] = [
  { id: 1, tenant_id: 'demo', nombre: 'Juan', apellidos: 'Pérez García', email: 'tienda@gmail.com', telefono: '987654321', dni: '12345678', rol: 'ADMIN', sede_id: 1, sede_nombre: 'Sede Principal', activo: true, fecha_ingreso: '2023-06-15', salario: 3500, turno: 'COMPLETO', avatar_url: null, ultimo_acceso: new Date().toISOString(), created_at: '2023-06-15', updated_at: new Date().toISOString() },
  { id: 2, tenant_id: 'demo', nombre: 'Ana', apellidos: 'Martínez López', email: 'vendedor@gmail.com', telefono: '912345678', dni: '87654321', rol: 'VENDEDOR', sede_id: 1, sede_nombre: 'Sede Principal', activo: true, fecha_ingreso: '2024-01-10', salario: 1800, turno: 'MAÑANA', avatar_url: null, ultimo_acceso: new Date().toISOString(), created_at: '2024-01-10', updated_at: new Date().toISOString() },
  { id: 3, tenant_id: 'demo', nombre: 'Carlos', apellidos: 'López Sánchez', email: 'almacen@gmail.com', telefono: '956789012', dni: '11223344', rol: 'ALMACENERO', sede_id: 1, sede_nombre: 'Sede Principal', activo: true, fecha_ingreso: '2024-02-20', salario: 1600, turno: 'MAÑANA', avatar_url: null, ultimo_acceso: new Date(Date.now() - 86400000).toISOString(), created_at: '2024-02-20', updated_at: new Date().toISOString() },
  { id: 4, tenant_id: 'demo', nombre: 'María', apellidos: 'Rodríguez Torres', email: 'maria.vendedora@gmail.com', telefono: '934567890', dni: '44332211', rol: 'VENDEDOR', sede_id: 2, sede_nombre: 'Sucursal Miraflores', activo: true, fecha_ingreso: '2024-03-15', salario: 1800, turno: 'TARDE', avatar_url: null, ultimo_acceso: new Date(Date.now() - 3600000).toISOString(), created_at: '2024-03-15', updated_at: new Date().toISOString() },
  { id: 5, tenant_id: 'demo', nombre: 'Pedro', apellidos: 'Ramírez Flores', email: 'pedro.almacen@gmail.com', telefono: '945678901', dni: '55667788', rol: 'ALMACENERO', sede_id: 2, sede_nombre: 'Sucursal Miraflores', activo: true, fecha_ingreso: '2024-04-01', salario: 1600, turno: 'COMPLETO', avatar_url: null, ultimo_acceso: new Date(Date.now() - 7200000).toISOString(), created_at: '2024-04-01', updated_at: new Date().toISOString() },
  { id: 6, tenant_id: 'demo', nombre: 'Laura', apellidos: 'Torres Mendoza', email: 'laura.vendedora@gmail.com', telefono: '967890123', dni: '99887766', rol: 'VENDEDOR', sede_id: 1, sede_nombre: 'Sede Principal', activo: false, fecha_ingreso: '2023-09-01', salario: 1700, turno: 'NOCHE', avatar_url: null, ultimo_acceso: new Date(Date.now() - 604800000).toISOString(), created_at: '2023-09-01', updated_at: new Date().toISOString() },
];

// ════════════════════════════════════════════════════════════
//  INGRESO DE MERCADERÍA
// ════════════════════════════════════════════════════════════

export const demoIngresosMercaderia: IngresoMercaderia[] = [
  {
    id: 1, tenant_id: 'demo', numero: 'IM-000001', proveedor_id: 1, proveedor_nombre: 'Apple Perú Distribuidor', sede_id: 1, sede_nombre: 'Sede Principal', usuario_id: 1, usuario_nombre: 'Juan Pérez',
    fecha_recepcion: '2024-06-01', estado: 'RECIBIDO', tipo_documento: 'Guía de Remisión', numero_documento: 'GR-2024-001',
    subtotal: 190000, impuesto_total: 34200, total: 224200, notas: 'Lote de iPhones y MacBooks',
    items: [
      { id: 1, producto_id: 1, producto_nombre: 'iPhone 15 Pro', cantidad_esperada: 30, cantidad_recibida: 30, precio_unitario: 3800, subtotal: 114000 },
      { id: 2, producto_id: 3, producto_nombre: 'MacBook Air M3', cantidad_esperada: 20, cantidad_recibida: 18, precio_unitario: 4200, subtotal: 75600 },
    ],
    created_at: '2024-06-01', updated_at: '2024-06-01',
  },
  {
    id: 2, tenant_id: 'demo', numero: 'IM-000002', proveedor_id: 2, proveedor_nombre: 'Samsung Electronics Peru', sede_id: 1, sede_nombre: 'Sede Principal', usuario_id: 3, usuario_nombre: 'Carlos López',
    fecha_recepcion: '2024-06-10', estado: 'RECIBIDO', tipo_documento: 'Factura', numero_documento: 'F001-0045',
    subtotal: 63000, impuesto_total: 11340, total: 74340, notas: null,
    items: [
      { id: 3, producto_id: 4, producto_nombre: 'Samsung Galaxy S24 Ultra', cantidad_esperada: 18, cantidad_recibida: 18, precio_unitario: 3500, subtotal: 63000 },
    ],
    created_at: '2024-06-10', updated_at: '2024-06-10',
  },
  {
    id: 3, tenant_id: 'demo', numero: 'IM-000003', proveedor_id: 3, proveedor_nombre: 'Tech Import SAC', sede_id: 2, sede_nombre: 'Sucursal Miraflores', usuario_id: 5, usuario_nombre: 'Pedro Ramírez',
    fecha_recepcion: '2024-06-15', estado: 'PARCIAL', tipo_documento: 'Guía de Remisión', numero_documento: 'GR-2024-089',
    subtotal: 16800, impuesto_total: 3024, total: 19824, notas: 'Faltan 10 unidades del mouse MX Master',
    items: [
      { id: 4, producto_id: 5, producto_nombre: 'Mouse Logitech MX Master 3S', cantidad_esperada: 40, cantidad_recibida: 30, precio_unitario: 280, subtotal: 8400 },
      { id: 5, producto_id: 6, producto_nombre: 'Teclado Keychron K6', cantidad_esperada: 20, cantidad_recibida: 20, precio_unitario: 220, subtotal: 4400 },
    ],
    created_at: '2024-06-15', updated_at: '2024-06-15',
  },
  {
    id: 4, tenant_id: 'demo', numero: 'IM-000004', proveedor_id: 1, proveedor_nombre: 'Apple Perú Distribuidor', sede_id: 1, sede_nombre: 'Sede Principal', usuario_id: 1, usuario_nombre: 'Juan Pérez',
    fecha_recepcion: new Date().toISOString().slice(0, 10), estado: 'PENDIENTE', tipo_documento: 'Orden de Compra', numero_documento: 'OC-2024-015',
    subtotal: 105600, impuesto_total: 19008, total: 124608, notas: 'Próxima entrega programada',
    items: [
      { id: 6, producto_id: 8, producto_nombre: 'iPad Pro 12.9" M2', cantidad_esperada: 15, cantidad_recibida: 0, precio_unitario: 3300, subtotal: 49500 },
      { id: 7, producto_id: 2, producto_nombre: 'AirPods Pro 2da Gen', cantidad_esperada: 50, cantidad_recibida: 0, precio_unitario: 650, subtotal: 32500 },
    ],
    created_at: new Date().toISOString(), updated_at: new Date().toISOString(),
  },
];

// ════════════════════════════════════════════════════════════
//  TIENDA ONLINE (STOREFRONT DATA)
// ════════════════════════════════════════════════════════════

export const demoStorefrontConfig = {
  nombre: 'TechStore Pro',
  descripcion: 'Tu tienda de tecnología favorita. Productos Apple, Samsung, Logitech y más.',
  banner_url: null,
  color_primario: '#3B82F6',
  horario: 'Lun-Sáb 9:00 - 21:00 | Dom 10:00 - 18:00',
  telefono: '(01) 600-1234',
  whatsapp: '987654321',
  email: 'ventas@techstore.pe',
  direccion: 'Av. Javier Prado 1234, San Isidro, Lima',
  redes_sociales: {
    facebook: 'https://facebook.com/techstore',
    instagram: 'https://instagram.com/techstore',
    tiktok: 'https://tiktok.com/@techstore',
  },
};

