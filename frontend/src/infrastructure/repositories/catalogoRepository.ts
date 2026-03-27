import { apiGet, apiPost, apiPut, apiDelete } from '../api/httpClient';
import { DEMO_MODE, demoProductos, demoCategorias, demoMarcas, demoUnidadesMedida, demoImpuestos, paginate } from '../demo/demoData';
import type { PaginatedResponse, PaginationParams } from '@/core/entities/auth';
import type {
  Producto,
  ProductoRequest,
  Categoria,
  CategoriaRequest,
  Marca,
  MarcaRequest,
  UnidadMedida,
  Impuesto,
} from '@/core/entities/catalogo';

// ═══════════════════════════════════════════════════════════
// Catalog Repository (with Demo Mode)
// ═══════════════════════════════════════════════════════════

const delay = (ms = 250) => new Promise(r => setTimeout(r, ms));

export const productoRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoProductos, params?.page, params?.per_page) as PaginatedResponse<Producto>; }
    return apiGet<PaginatedResponse<Producto>>('/productos', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoProductos.find(p => p.id === id)!; }
    return apiGet<Producto>(`/productos/${id}`);
  },

  crear: async (data: ProductoRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', stock_actual: 0, activo: true, es_servicio: false, permite_venta_sin_stock: false, created_at: new Date().toISOString(), updated_at: new Date().toISOString(), ...data } as unknown as Producto; }
    return apiPost<Producto>('/productos', data);
  },

  actualizar: async (id: number, data: ProductoRequest) => {
    if (DEMO_MODE) { await delay(); const p = demoProductos.find(p => p.id === id); return { ...p, ...data } as Producto; }
    return apiPut<Producto>(`/productos/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) { await delay(); return; }
    return apiDelete(`/productos/${id}`);
  },
};

export const categoriaRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoCategorias, params?.page, params?.per_page) as PaginatedResponse<Categoria>; }
    return apiGet<PaginatedResponse<Categoria>>('/categorias', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoCategorias.find(c => c.id === id)!; }
    return apiGet<Categoria>(`/categorias/${id}`);
  },

  crear: async (data: CategoriaRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', activo: true, categoria_padre_id: null, created_at: new Date().toISOString(), updated_at: new Date().toISOString(), ...data } as unknown as Categoria; }
    return apiPost<Categoria>('/categorias', data);
  },

  actualizar: async (id: number, data: CategoriaRequest) => {
    if (DEMO_MODE) { await delay(); const c = demoCategorias.find(c => c.id === id); return { ...c, ...data } as Categoria; }
    return apiPut<Categoria>(`/categorias/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/categorias/${id}`);
  },
};

export const marcaRepository = {
  listar: async (params?: PaginationParams) => {
    if (DEMO_MODE) { await delay(); return paginate(demoMarcas, params?.page, params?.per_page) as PaginatedResponse<Marca>; }
    return apiGet<PaginatedResponse<Marca>>('/marcas', params as Record<string, unknown>);
  },

  obtenerPorId: async (id: number) => {
    if (DEMO_MODE) { await delay(); return demoMarcas.find(m => m.id === id)!; }
    return apiGet<Marca>(`/marcas/${id}`);
  },

  crear: async (data: MarcaRequest) => {
    if (DEMO_MODE) { await delay(); return { id: Date.now(), tenant_id: 'demo', activo: true, logo_url: null, created_at: new Date().toISOString(), updated_at: new Date().toISOString(), ...data } as unknown as Marca; }
    return apiPost<Marca>('/marcas', data);
  },

  actualizar: async (id: number, data: MarcaRequest) => {
    if (DEMO_MODE) { await delay(); const m = demoMarcas.find(m => m.id === id); return { ...m, ...data } as Marca; }
    return apiPut<Marca>(`/marcas/${id}`, data);
  },

  eliminar: async (id: number) => {
    if (DEMO_MODE) return;
    return apiDelete(`/marcas/${id}`);
  },
};

export const unidadMedidaRepository = {
  listar: async () => {
    if (DEMO_MODE) { await delay(); return demoUnidadesMedida; }
    return apiGet<UnidadMedida[]>('/unidades-medida');
  },
};

export const impuestoRepository = {
  listar: async () => {
    if (DEMO_MODE) { await delay(); return demoImpuestos; }
    return apiGet<Impuesto[]>('/impuestos');
  },
};
