// ═══════════════════════════════════════════════════════════
// Domain Entities — Catalog Module
// ═══════════════════════════════════════════════════════════

export interface Categoria {
  id: number;
  tenant_id: string;
  nombre: string;
  descripcion: string | null;
  categoria_padre_id: number | null;
  activo: boolean;
  created_at: string;
  updated_at: string;
}

export interface CategoriaRequest {
  nombre: string;
  descripcion?: string;
  categoria_padre_id?: number | null;
}

export interface Marca {
  id: number;
  tenant_id: string;
  nombre: string;
  descripcion: string | null;
  logo_url: string | null;
  activo: boolean;
  created_at: string;
  updated_at: string;
}

export interface MarcaRequest {
  nombre: string;
  descripcion?: string;
  logo_url?: string;
}

export interface UnidadMedida {
  id: number;
  tenant_id: string;
  nombre: string;
  abreviatura: string;
  activo: boolean;
}

export interface Impuesto {
  id: number;
  tenant_id: string;
  nombre: string;
  porcentaje: number;
  activo: boolean;
}

export interface Producto {
  id: number;
  tenant_id: string;
  nombre: string;
  descripcion: string | null;
  sku: string;
  codigo_barras: string | null;
  categoria_id: number | null;
  marca_id: number | null;
  unidad_medida_id: number | null;
  impuesto_id: number | null;
  precio_compra: number;
  precio_venta: number;
  stock_actual: number;
  stock_minimo: number;
  stock_maximo: number | null;
  imagen_url: string | null;
  activo: boolean;
  es_servicio: boolean;
  permite_venta_sin_stock: boolean;
  created_at: string;
  updated_at: string;
  // Joined
  categoria_nombre?: string;
  marca_nombre?: string;
  unidad_medida_nombre?: string;
  impuesto_nombre?: string;
  impuesto_porcentaje?: number;
}

export interface ProductoRequest {
  nombre: string;
  descripcion?: string;
  sku: string;
  codigo_barras?: string;
  categoria_id?: number | null;
  marca_id?: number | null;
  unidad_medida_id?: number | null;
  impuesto_id?: number | null;
  precio_compra: number;
  precio_venta: number;
  stock_minimo?: number;
  stock_maximo?: number | null;
  imagen_url?: string;
  es_servicio?: boolean;
  permite_venta_sin_stock?: boolean;
}

export interface VarianteProducto {
  id: number;
  producto_id: number;
  nombre: string;
  sku: string;
  codigo_barras: string | null;
  precio_adicional: number;
  stock_actual: number;
  activo: boolean;
  atributos: Record<string, string>;
}
