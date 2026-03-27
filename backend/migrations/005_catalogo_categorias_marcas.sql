-- Migración 005: Categorías, Marcas y Unidades de Medida
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS categorias (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    categoria_padre_id INT REFERENCES categorias(id),
    nombre VARCHAR(150) NOT NULL,
    descripcion TEXT,
    imagen_url TEXT,
    slug VARCHAR(200),
    orden INT DEFAULT 0,
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, nombre, categoria_padre_id)
);

CREATE TABLE IF NOT EXISTS marcas (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    nombre VARCHAR(150) NOT NULL,
    descripcion TEXT,
    logo_url TEXT,
    sitio_web VARCHAR(300),
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, nombre)
);

CREATE TABLE IF NOT EXISTS unidades_medida (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    nombre VARCHAR(50) NOT NULL,
    abreviatura VARCHAR(10) NOT NULL,
    tipo VARCHAR(20) CHECK(tipo IN ('peso','volumen','longitud','unidad','area','tiempo')),
    activo BOOLEAN DEFAULT true,
    UNIQUE(tenant_id, abreviatura)
);
