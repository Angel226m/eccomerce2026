-- Migracion 006: Productos, Imagenes, Variantes, Etiquetas y Relacionados
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS productos (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    categoria_id INT REFERENCES categorias(id),
    marca_id INT REFERENCES marcas(id),
    unidad_medida_id INT REFERENCES unidades_medida(id),
    impuesto_id INT REFERENCES impuestos(id),
    nombre VARCHAR(300) NOT NULL,
    descripcion TEXT,
    descripcion_corta VARCHAR(500),
    codigo_barras VARCHAR(50),
    codigo_interno VARCHAR(50),
    codigo_proveedor VARCHAR(100),
    precio_costo NUMERIC(12,2) DEFAULT 0,
    precio_venta NUMERIC(12,2) NOT NULL,
    precio_mayoreo NUMERIC(12,2),
    cantidad_minima_mayoreo NUMERIC(12,3),
    stock_actual NUMERIC(12,3) DEFAULT 0,
    stock_minimo NUMERIC(12,3) DEFAULT 0,
    stock_maximo NUMERIC(12,3),
    imagen_principal_url TEXT,
    permite_venta_sin_stock BOOLEAN DEFAULT false,
    es_servicio BOOLEAN DEFAULT false,
    tiene_variantes BOOLEAN DEFAULT false,
    destacado BOOLEAN DEFAULT false,
    visible_portal BOOLEAN DEFAULT true,
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indices unicos parciales para codigos
CREATE UNIQUE INDEX idx_productos_barcode_unique ON productos(tenant_id, codigo_barras) WHERE codigo_barras IS NOT NULL;
CREATE UNIQUE INDEX idx_productos_codigo_interno_unique ON productos(tenant_id, codigo_interno) WHERE codigo_interno IS NOT NULL;

CREATE TABLE IF NOT EXISTS producto_imagenes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    alt_text VARCHAR(200),
    es_principal BOOLEAN DEFAULT false,
    orden INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS variantes_producto (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE CASCADE,
    nombre VARCHAR(100) NOT NULL,
    tipo_variante VARCHAR(50),
    valor VARCHAR(100) NOT NULL,
    codigo_barras VARCHAR(50),
    codigo_interno VARCHAR(50),
    precio_adicional NUMERIC(12,2) DEFAULT 0,
    stock_actual NUMERIC(12,3) DEFAULT 0,
    stock_minimo NUMERIC(12,3) DEFAULT 0,
    imagen_url TEXT,
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, producto_id, tipo_variante, valor)
);

CREATE TABLE IF NOT EXISTS producto_etiquetas (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE CASCADE,
    etiqueta VARCHAR(100) NOT NULL,
    UNIQUE(tenant_id, producto_id, etiqueta)
);

CREATE TABLE IF NOT EXISTS productos_relacionados (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE CASCADE,
    producto_related_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE CASCADE,
    tipo VARCHAR(30) DEFAULT 'sugerido' CHECK(tipo IN ('sugerido','complementario','alternativo')),
    UNIQUE(tenant_id, producto_id, producto_related_id)
);
