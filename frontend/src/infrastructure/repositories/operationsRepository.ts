import { apiGet, apiPost, apiPut, apiDelete } from '../api/httpClient';
import { DEMO_MODE, demoVentas, demoPedidos, demoClientes, demoProveedores, demoMovimientos, demoMetodosPago, demoSedes, demoCierreCaja, demoEmpleados, demoIngresosMercaderia, paginate } from '../demo/demoData';
import type { PaginatedResponse, PaginationParams } from '@/core/entities/auth';
import type {
  Venta,
  VentaDirectaRequest,
  Pedido,
  Cliente,
  ClienteRequest,
  Proveedor,
  MovimientoInventario,
  OrdenCompra,
  MetodoPago,
  Sede,
  CierreCaja,
} from '@/core/entities';
import type { Empleado, EmpleadoRequest, IngresoMercaderia, IngresoMercaderiaRequest } from '@/core/entities/personal';

const delay = (ms = 250) => new Promise(r => setTimeout(r, ms));

// ═══════════════════════════════════════════════════════════
// Sales Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const ventaRepository = {
  listar: async (params?: PaginationParams & { fecha_inicio?: string; fecha_fin?: string }) => {
    if (DEMO_MODE) { await delay(); return paginate(demoVentas, params?.page, params?.per_page) as PaginatedResponse<Venta>; }
    return apiGet<PaginatedResponse<Venta>>('/ventas', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoVentas.find(v => v.id === id)!; }
    return apiGet<Venta>(`/ventas/${id}`);
  },

  crearDirecta: async (data: VentaDirectaRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), ...data, numero: `V-${Date.now()}`, estado: 'completada' } as unknown as Venta; }
    return apiPost<Venta>('/ventas', data);
  },

  anular: async (id: number, motivo: string) => {
    if (DEMO_MODE) { await delay(); const v = demoVentas.find(v => v.id === id); return { ...v, estado: 'ANULADA' as const, notas: motivo } as Venta; }
    return apiPut<Venta>(`/ventas/${id}/anular`, { motivo });
  },
};

// ═══════════════════════════════════════════════════════════
// Orders Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const pedidoRepository = {
  listar: async (params?: PaginationParams & { estado?: string }) => {
    if (DEMO_MODE) { await delay(); const items = params?.estado ? demoPedidos.filter(p => p.estado === params.estado) : demoPedidos; return paginate(items, params?.page, params?.per_page) as PaginatedResponse<Pedido>; }
    return apiGet<PaginatedResponse<Pedido>>('/pedidos', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoPedidos.find(p => p.id === id)!; }
    return apiGet<Pedido>(`/pedidos/${id}`);
  },

  crear: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), numero: `PED-${Date.now()}`, estado: 'pendiente', ...data as object } as unknown as Pedido; }
    return apiPost<Pedido>('/pedidos', data);
  },

  cambiarEstado: async (id: number, estado: string) => {
    if (DEMO_MODE) { await delay(); const p = demoPedidos.find(p => p.id === id); return { ...p, estado } as Pedido; }
    return apiPut<Pedido>(`/pedidos/${id}/estado`, { estado });
  },

  registrarPago: async (id: number, data: unknown) => {
    if (DEMO_MODE) { await delay(); return; }
    return apiPost<void>(`/pedidos/${id}/pagos`, data);
  },

  convertirAVenta: async (id: number) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), numero: `V-${Date.now()}`, estado: 'completada' } as unknown as Venta; }
    return apiPost<Venta>(`/pedidos/${id}/convertir-venta`);
  },
};

// ═══════════════════════════════════════════════════════════
// Customers Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const clienteRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) {
      await delay();
      let filtered = demoClientes;
      if (params?.search) {
        const q = params.search.toLowerCase();
        filtered = demoClientes.filter(c =>
          c.nombres.toLowerCase().includes(q) ||
          c.apellidos?.toLowerCase().includes(q) ||
          c.numero_documento.includes(q) ||
          c.email?.toLowerCase().includes(q)
        );
      }
      return paginate(filtered, params?.page, params?.per_page) as PaginatedResponse<Cliente>;
    }
    return apiGet<PaginatedResponse<Cliente>>('/clientes', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoClientes.find(c => c.id === id)!; }
    return apiGet<Cliente>(`/clientes/${id}`);
  },

  buscarPorDocumento: async (numero: string) => {
    if (DEMO_MODE) { await delay(); return demoClientes.find(c => c.numero_documento === numero)!; }
    return apiGet<Cliente>(`/clientes/documento/${numero}`);
  },

  crear: async (data: ClienteRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', puntos_acumulados: 0, activo: true, created_at: new Date().toISOString(), updated_at: new Date().toISOString(), ...data } as unknown as Cliente; }
    return apiPost<Cliente>('/clientes', data);
  },

  actualizar: async (id: number, data: ClienteRequest) => {
    if (DEMO_MODE) { await delay(); const c = demoClientes.find(c => c.id === id); return { ...c, ...data } as Cliente; }
    return apiPut<Cliente>(`/clientes/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/clientes/${id}`);
  },
};

// ═══════════════════════════════════════════════════════════
// Inventory Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const proveedorRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoProveedores, params?.page, params?.per_page) as PaginatedResponse<Proveedor>; }
    return apiGet<PaginatedResponse<Proveedor>>('/proveedores', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoProveedores.find(p => p.id === id)!; }
    return apiGet<Proveedor>(`/proveedores/${id}`);
  },

  crear: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', activo: true, created_at: new Date().toISOString(), ...data as object } as Proveedor; }
    return apiPost<Proveedor>('/proveedores', data);
  },

  actualizar: async (id: number, data: unknown) => {
    if (DEMO_MODE) { await delay(); const p = demoProveedores.find(p => p.id === id); return { ...p, ...data as object } as Proveedor; }
    return apiPut<Proveedor>(`/proveedores/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/proveedores/${id}`);
  },
};

export const movimientoRepository = {
  listar: async (params?: PaginationParams & { fecha_inicio?: string; fecha_fin?: string }) => {
    if (DEMO_MODE) { await delay(); return paginate(demoMovimientos, params?.page, params?.per_page) as PaginatedResponse<MovimientoInventario>; }
    return apiGet<PaginatedResponse<MovimientoInventario>>('/movimientos-inventario', params as Record<string, unknown>);
  },

  listarPorProducto: async (productoId: number) => {
    if (DEMO_MODE) { await delay(); return demoMovimientos.filter(m => m.producto_id === productoId); }
    return apiGet<MovimientoInventario[]>(`/movimientos-inventario/producto/${productoId}`);
  },

  registrar: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), ...data as object } as MovimientoInventario; }
    return apiPost<MovimientoInventario>('/movimientos-inventario', data);
  },
};

export const ordenCompraRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate<OrdenCompra>([], params?.page, params?.per_page) as PaginatedResponse<OrdenCompra>; }
    return apiGet<PaginatedResponse<OrdenCompra>>('/ordenes-compra', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return { id, numero: 'OC-001', estado: 'BORRADOR' } as OrdenCompra; }
    return apiGet<OrdenCompra>(`/ordenes-compra/${id}`);
  },

  crear: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), ...data as object } as OrdenCompra; }
    return apiPost<OrdenCompra>('/ordenes-compra', data);
  },

  cambiarEstado: async (id: number, estado: string) => {
    if (DEMO_MODE) { await delay(); return { id, estado } as OrdenCompra; }
    return apiPut<OrdenCompra>(`/ordenes-compra/${id}/estado`, { estado });
  },
};

// ═══════════════════════════════════════════════════════════
// Config Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const metodoPagoRepository = {
  listar: async () => {
    if (DEMO_MODE) { await delay(); return demoMetodosPago; }
    return apiGet<MetodoPago[]>('/metodos-pago');
  },

  crear: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', activo: true, ...data as object } as MetodoPago; }
    return apiPost<MetodoPago>('/metodos-pago', data);
  },

  actualizar: async (id: number, data: unknown) => {
    if (DEMO_MODE) { await delay(); return { ...demoMetodosPago.find(m => m.id === id), ...data as object } as MetodoPago; }
    return apiPut<MetodoPago>(`/metodos-pago/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/metodos-pago/${id}`);
  },
};

export const sedeRepository = {
  listar: async () => {
    if (DEMO_MODE) { await delay(); return demoSedes; }
    return apiGet<Sede[]>('/sedes');
  },

  crear: async (data: unknown) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', es_principal: false, activo: true, ...data as object } as Sede; }
    return apiPost<Sede>('/sedes', data);
  },

  actualizar: async (id: number, data: unknown) => {
    if (DEMO_MODE) { await delay(); return { ...demoSedes.find(s => s.id === id), ...data as object } as Sede; }
    return apiPut<Sede>(`/sedes/${id}`, data);
  },
};

export const cierreCajaRepository = {
  abrirCaja: async (data: { sede_id: number; monto_apertura: number }) => {
    if (DEMO_MODE) { await delay(); return { ...demoCierreCaja, ...data, abierta_at: new Date().toISOString() } as CierreCaja; }
    return apiPost<CierreCaja>('/cierres-caja/abrir', data);
  },

  cerrarCaja: async (data: { monto_cierre: number; notas?: string }) => {
    if (DEMO_MODE) { await delay(); return { ...demoCierreCaja, estado: 'CERRADA' as const, monto_cierre: data.monto_cierre, cerrada_at: new Date().toISOString() } as CierreCaja; }
    return apiPost<CierreCaja>('/cierres-caja/cerrar', data);
  },

  obtenerAbierta: async () => {
    if (DEMO_MODE) { await delay(); return demoCierreCaja; }
    return apiGet<CierreCaja>('/cierres-caja/abierta');
  },

  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate([demoCierreCaja], params?.page, params?.per_page) as PaginatedResponse<CierreCaja>; }
    return apiGet<PaginatedResponse<CierreCaja>>('/cierres-caja', params as Record<string, unknown>);
  },
};

// ═══════════════════════════════════════════════════════════
// Staff / Personal Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const personalRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoEmpleados, params?.page, params?.per_page) as PaginatedResponse<Empleado>; }
    return apiGet<PaginatedResponse<Empleado>>('/personal', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoEmpleados.find(e => e.id === id)!; }
    return apiGet<Empleado>(`/personal/${id}`);
  },

  crear: async (data: EmpleadoRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', sede_nombre: 'Sede Principal', activo: true, ultimo_acceso: null, created_at: new Date().toISOString(), updated_at: new Date().toISOString(), ...data } as unknown as Empleado; }
    return apiPost<Empleado>('/personal', data);
  },

  actualizar: async (id: number, data: EmpleadoRequest) => {
    if (DEMO_MODE) { await delay(); const e = demoEmpleados.find(e => e.id === id); return { ...e, ...data } as Empleado; }
    return apiPut<Empleado>(`/personal/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/personal/${id}`);
  },

  toggleActivo: async (id: number) => {
    if (DEMO_MODE) { await delay(); const e = demoEmpleados.find(e => e.id === id); return { ...e, activo: !e?.activo } as Empleado; }
    return apiPut<Empleado>(`/personal/${id}/toggle-activo`);
  },
};

// ═══════════════════════════════════════════════════════════
// Ingreso de Mercadería Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

export const ingresoMercaderiaRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoIngresosMercaderia, params?.page, params?.per_page) as PaginatedResponse<IngresoMercaderia>; }
    return apiGet<PaginatedResponse<IngresoMercaderia>>('/ingresos-mercaderia', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoIngresosMercaderia.find(i => i.id === id)!; }
    return apiGet<IngresoMercaderia>(`/ingresos-mercaderia/${id}`);
  },

  crear: async (data: IngresoMercaderiaRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', numero: `IM-${Date.now()}`, estado: 'PENDIENTE', ...data, created_at: new Date().toISOString(), updated_at: new Date().toISOString() } as unknown as IngresoMercaderia; }
    return apiPost<IngresoMercaderia>('/ingresos-mercaderia', data);
  },

  confirmar: async (id: number) => {
    if (DEMO_MODE) { await delay(); const i = demoIngresosMercaderia.find(i => i.id === id); return { ...i, estado: 'RECIBIDO' } as IngresoMercaderia; }
    return apiPut<IngresoMercaderia>(`/ingresos-mercaderia/${id}/confirmar`);
  },
};
