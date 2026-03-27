-- Migración 015: Índices Especializados para Rendimiento
-- ShopFlow SaaS Multi-Tenant

-- Índices base por tenant_id
CREATE INDEX IF NOT EXISTS idx_usuarios_tenant ON usuarios(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sedes_tenant ON sedes(tenant_id);
CREATE INDEX IF NOT EXISTS idx_categorias_tenant ON categorias(tenant_id);
CREATE INDEX IF NOT EXISTS idx_marcas_tenant ON marcas(tenant_id);
CREATE INDEX IF NOT EXISTS idx_productos_tenant ON productos(tenant_id);
CREATE INDEX IF NOT EXISTS idx_proveedores_tenant ON proveedores(tenant_id);
CREATE INDEX IF NOT EXISTS idx_clientes_tenant ON clientes(tenant_id);
CREATE INDEX IF NOT EXISTS idx_pedidos_tenant ON pedidos(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ventas_tenant ON ventas(tenant_id);
CREATE INDEX IF NOT EXISTS idx_movimientos_tenant ON movimientos_inventario(tenant_id);

-- Índices parciales (solo registros activos)
CREATE INDEX IF NOT EXISTS idx_productos_activos ON productos(tenant_id, categoria_id) WHERE eliminado = false AND activo = true;
CREATE INDEX IF NOT EXISTS idx_clientes_activos ON clientes(tenant_id) WHERE eliminado = false;
CREATE INDEX IF NOT EXISTS idx_pedidos_activos ON pedidos(tenant_id, estado) WHERE eliminado = false;
CREATE INDEX IF NOT EXISTS idx_ventas_activas ON ventas(tenant_id) WHERE eliminado = false;

-- Búsqueda por código de barras (POS)
CREATE INDEX IF NOT EXISTS idx_productos_barcode ON productos(tenant_id, codigo_barras) WHERE codigo_barras IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_variantes_barcode ON variantes_producto(tenant_id, codigo_barras) WHERE codigo_barras IS NOT NULL;

-- Búsqueda por documento cifrado (exacta)
CREATE INDEX IF NOT EXISTS idx_clientes_documento ON clientes(tenant_id, tipo_documento, numero_documento);

-- Full-text search en nombres de productos
CREATE INDEX IF NOT EXISTS idx_productos_fts ON productos USING gin(to_tsvector('spanish', nombre)) WHERE eliminado = false;

-- Ventas por fecha (dashboard)
CREATE INDEX IF NOT EXISTS idx_ventas_fecha ON ventas(tenant_id, created_at DESC) WHERE eliminado = false;
CREATE INDEX IF NOT EXISTS idx_ventas_fecha_sede ON ventas(tenant_id, sede_id, created_at DESC) WHERE eliminado = false;

-- Pedidos por estado
CREATE INDEX IF NOT EXISTS idx_pedidos_estado ON pedidos(tenant_id, estado, created_at DESC) WHERE eliminado = false;

-- Movimientos por producto y fecha
CREATE INDEX IF NOT EXISTS idx_mov_producto ON movimientos_inventario(tenant_id, producto_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_mov_fecha ON movimientos_inventario(tenant_id, created_at DESC);

-- Resumen diario dashboard
CREATE INDEX IF NOT EXISTS idx_resumen_fecha ON resumen_ventas_diario(tenant_id, fecha DESC);

-- Relaciones frecuentes
CREATE INDEX IF NOT EXISTS idx_detalle_ventas_venta ON detalle_ventas(venta_id);
CREATE INDEX IF NOT EXISTS idx_detalle_pedidos_pedido ON detalle_pedidos(pedido_id);
CREATE INDEX IF NOT EXISTS idx_pagos_venta ON pagos_venta(venta_id);
CREATE INDEX IF NOT EXISTS idx_pagos_pedido ON pagos_pedido(pedido_id);
CREATE INDEX IF NOT EXISTS idx_historial_pedido ON historial_estados_pedido(pedido_id);
CREATE INDEX IF NOT EXISTS idx_mov_referencia ON movimientos_inventario(referencia_tipo, referencia_id);

-- Plataforma (superadmin)
CREATE INDEX IF NOT EXISTS idx_suscripciones_tenant ON suscripciones(tenant_id);
CREATE INDEX IF NOT EXISTS idx_suscripciones_estado ON suscripciones(estado, fecha_vencimiento);
CREATE INDEX IF NOT EXISTS idx_facturas_tenant ON facturas_plataforma(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenants_estado ON tenants(estado);
