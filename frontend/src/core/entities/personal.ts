// ═══════════════════════════════════════════════════════════
// Domain Entities — Staff / Personal Module
// ═══════════════════════════════════════════════════════════

import type { UserRole } from './auth';

export interface Empleado {
  id: number;
  tenant_id: string;
  nombre: string;
  apellidos: string;
  email: string;
  telefono: string | null;
  dni: string;
  rol: UserRole;
  sede_id: number | null;
  sede_nombre: string | null;
  activo: boolean;
  fecha_ingreso: string;
  salario: number | null;
  turno: 'MAÑANA' | 'TARDE' | 'NOCHE' | 'COMPLETO';
  avatar_url: string | null;
  ultimo_acceso: string | null;
  created_at: string;
  updated_at: string;
}

export interface EmpleadoRequest {
  nombre: string;
  apellidos: string;
  email: string;
  telefono?: string;
  dni: string;
  rol: UserRole;
  sede_id?: number | null;
  contrasena?: string;
  salario?: number | null;
  turno?: 'MAÑANA' | 'TARDE' | 'NOCHE' | 'COMPLETO';
}

export interface IngresoMercaderia {
  id: number;
  tenant_id: string;
  numero: string;
  proveedor_id: number;
  proveedor_nombre: string;
  sede_id: number;
  sede_nombre: string;
  usuario_id: number;
  usuario_nombre: string;
  fecha_recepcion: string;
  estado: 'PENDIENTE' | 'RECIBIDO' | 'PARCIAL' | 'RECHAZADO';
  tipo_documento: string;
  numero_documento: string | null;
  subtotal: number;
  impuesto_total: number;
  total: number;
  notas: string | null;
  items: IngresoMercaderiaItem[];
  created_at: string;
  updated_at: string;
}

export interface IngresoMercaderiaItem {
  id: number;
  producto_id: number;
  producto_nombre: string;
  cantidad_esperada: number;
  cantidad_recibida: number;
  precio_unitario: number;
  subtotal: number;
}

export interface IngresoMercaderiaRequest {
  proveedor_id: number;
  sede_id: number;
  tipo_documento: string;
  numero_documento?: string;
  fecha_recepcion: string;
  notas?: string;
  items: {
    producto_id: number;
    cantidad_esperada: number;
    precio_unitario: number;
  }[];
}
