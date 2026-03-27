-- Migracion 007: Proveedores, Ordenes de Compra, Transferencias y Stock por Sede
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS proveedores (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    razon_social VARCHAR(300) NOT NULL,
    ruc TEXT NOT NULL,
    correo TEXT,
    telefono TEXT,
    direccion TEXT,
    distrito VARCHAR(100),
    ciudad VARCHAR(100),
    contacto_nombre VARCHAR(200),
    contacto_cargo VARCHAR(100),
    condicion_pago VARCHAR(50) DEFAULT 'contado' CHECK(condicion_pago IN ('contado','7_dias','15_dias','30_dias','60_dias','90_dias')),
    cuenta_bancaria TEXT,
    banco VARCHAR(100),
    notas TEXT,
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ordenes_compra (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    proveedor_id INT REFERENCES proveedores(id),
    sede_id INT REFERENCES sedes(id),
    usuario_creador_id INT NOT NULL REFERENCES usuarios(id),
    usuario_receptor_id INT REFERENCES usuarios(id),
    numero_orden VARCHAR(50) UNIQUE NOT NULL,
    estado VARCHAR(30) DEFAULT 'borrador' CHECK(estado IN ('borrador','enviada','confirmada','en_transito','recibida_parcial','recibida','cancelada')),
    fecha_emision TIMESTAMPTZ DEFAULT NOW(),
    fecha_esperada TIMESTAMPTZ,
    fecha_recepcion TIMESTAMPTZ,
    subtotal NUMERIC(12,2) DEFAULT 0,
    igv NUMERIC(12,2) DEFAULT 0,
    otros_cargos NUMERIC(12,2) DEFAULT 0,
    total NUMERIC(12,2) DEFAULT 0,
    notas TEXT,
    documento_referencia VARCHAR(100),
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS detalle_ordenes_compra (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    orden_id BIGINT NOT NULL REFERENCES ordenes_compra(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    cantidad_pedida NUMERIC(12,3) NOT NULL,
    cantidad_recibida NUMERIC(12,3) DEFAULT 0,
    precio_unitario NUMERIC(12,2) NOT NULL,
    descuento_porcentaje NUMERIC(5,2) DEFAULT 0,
    subtotal NUMERIC(12,2) NOT NULL,
    notas TEXT
);

CREATE TABLE IF NOT EXISTS transferencias_stock (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sede_origen_id INT NOT NULL REFERENCES sedes(id),
    sede_destino_id INT NOT NULL REFERENCES sedes(id),
    usuario_id INT NOT NULL REFERENCES usuarios(id),
    numero_transferencia VARCHAR(50) UNIQUE,
    estado VARCHAR(20) DEFAULT 'pendiente' CHECK(estado IN ('pendiente','en_transito','recibida','cancelada')),
    notas TEXT,
    fecha_envio TIMESTAMPTZ,
    fecha_recepcion TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS detalle_transferencias_stock (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    transferencia_id BIGINT NOT NULL REFERENCES transferencias_stock(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    cantidad NUMERIC(12,3) NOT NULL
);

-- Tabla de stock por sede: se usa un indice unico con COALESCE
-- en lugar de UNIQUE en la definicion de tabla, ya que COALESCE
-- dentro de restricciones UNIQUE no es SQL estandar
CREATE TABLE IF NOT EXISTS stock_por_sede (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    sede_id INT NOT NULL REFERENCES sedes(id),
    stock_actual NUMERIC(12,3) DEFAULT 0,
    stock_minimo NUMERIC(12,3) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indice unico funcional para evitar duplicados de stock por sede,
-- producto y variante (tratando NULL como 0 para la comparacion)
CREATE UNIQUE INDEX idx_stock_sede_unique ON stock_por_sede(tenant_id, producto_id, COALESCE(variante_id, 0::bigint), sede_id);
