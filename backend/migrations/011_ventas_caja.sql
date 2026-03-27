-- Migración 011: Cierres de Caja, Ventas, Detalle, Pagos y Devoluciones
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS cierres_caja (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sede_id INT NOT NULL REFERENCES sedes(id),
    usuario_id INT NOT NULL REFERENCES usuarios(id),
    estado VARCHAR(20) DEFAULT 'abierto' CHECK(estado IN ('abierto','cerrado')),
    fecha_apertura TIMESTAMPTZ DEFAULT NOW(),
    fecha_cierre TIMESTAMPTZ,
    monto_inicial NUMERIC(12,2) DEFAULT 0,
    monto_final_declarado NUMERIC(12,2),
    monto_final_sistema NUMERIC(12,2),
    diferencia NUMERIC(12,2),
    total_ventas NUMERIC(12,2) DEFAULT 0,
    numero_ventas INT DEFAULT 0,
    notas TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ventas (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    cierre_caja_id BIGINT REFERENCES cierres_caja(id),
    pedido_id BIGINT REFERENCES pedidos(id),
    cliente_id BIGINT REFERENCES clientes(id),
    usuario_id INT NOT NULL REFERENCES usuarios(id),
    sede_id INT NOT NULL REFERENCES sedes(id),
    numero_venta VARCHAR(50) UNIQUE NOT NULL,
    tipo_comprobante VARCHAR(20) DEFAULT 'ticket' CHECK(tipo_comprobante IN ('ticket','boleta','factura','nota_venta')),
    serie_comprobante VARCHAR(10),
    numero_comprobante VARCHAR(20),
    subtotal NUMERIC(12,2) NOT NULL,
    descuento_total NUMERIC(12,2) DEFAULT 0,
    igv NUMERIC(12,2) NOT NULL,
    total NUMERIC(12,2) NOT NULL,
    estado VARCHAR(20) DEFAULT 'completada' CHECK(estado IN ('completada','anulada','devuelta_parcial','devuelta_total')),
    motivo_anulacion TEXT,
    notas TEXT,
    puntos_acumulados INT DEFAULT 0,
    puntos_canjeados INT DEFAULT 0,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Agregar FK de venta_id en pedidos
ALTER TABLE pedidos ADD CONSTRAINT fk_pedidos_venta FOREIGN KEY (venta_id) REFERENCES ventas(id);

CREATE TABLE IF NOT EXISTS detalle_ventas (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    venta_id BIGINT NOT NULL REFERENCES ventas(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    cantidad NUMERIC(12,3) NOT NULL,
    precio_unitario NUMERIC(12,2) NOT NULL,
    descuento_porcentaje NUMERIC(5,2) DEFAULT 0,
    descuento_monto NUMERIC(12,2) DEFAULT 0,
    subtotal NUMERIC(12,2) NOT NULL,
    costo_unitario NUMERIC(12,2) DEFAULT 0,
    igv_item NUMERIC(12,2) DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pagos_venta (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    venta_id BIGINT NOT NULL REFERENCES ventas(id),
    metodo_pago_id INT NOT NULL REFERENCES metodos_pago(id),
    monto NUMERIC(12,2) NOT NULL,
    referencia VARCHAR(200),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS devoluciones (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    venta_id BIGINT NOT NULL REFERENCES ventas(id),
    usuario_id INT NOT NULL REFERENCES usuarios(id),
    tipo VARCHAR(20) DEFAULT 'total' CHECK(tipo IN ('total','parcial')),
    motivo TEXT NOT NULL,
    monto_devuelto NUMERIC(12,2) NOT NULL,
    metodo_devolucion VARCHAR(30),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS detalle_devoluciones (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    devolucion_id BIGINT NOT NULL REFERENCES devoluciones(id) ON DELETE CASCADE,
    detalle_venta_id BIGINT NOT NULL REFERENCES detalle_ventas(id),
    cantidad NUMERIC(12,3) NOT NULL,
    reingresa_stock BOOLEAN DEFAULT true
);
