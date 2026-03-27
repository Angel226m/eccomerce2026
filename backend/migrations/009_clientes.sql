-- Migracion 009: Clientes, Direcciones y Movimientos de Puntos
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS clientes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tipo_documento VARCHAR(20) NOT NULL CHECK(tipo_documento IN ('DNI','CE','Pasaporte','RUC')),
    numero_documento TEXT NOT NULL,
    nombres VARCHAR(200),
    apellidos VARCHAR(200),
    razon_social VARCHAR(300),
    correo TEXT,
    numero_celular TEXT,
    fecha_nacimiento DATE,
    sexo VARCHAR(10) CHECK(sexo IN ('M','F','otro')),
    contrasena VARCHAR(200),
    tiene_cuenta_portal BOOLEAN DEFAULT false,
    puntos_fidelidad INT DEFAULT 0,
    total_compras NUMERIC(14,2) DEFAULT 0,
    numero_compras INT DEFAULT 0,
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, tipo_documento, numero_documento)
);

CREATE TABLE IF NOT EXISTS direcciones_cliente (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id) ON DELETE CASCADE,
    alias VARCHAR(50) DEFAULT 'Mi direccion',
    direccion TEXT NOT NULL,
    referencia TEXT,
    distrito VARCHAR(100),
    provincia VARCHAR(100),
    departamento VARCHAR(100),
    codigo_postal VARCHAR(10),
    latitud NUMERIC(10,6),
    longitud NUMERIC(10,6),
    es_principal BOOLEAN DEFAULT false,
    activo BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS movimientos_puntos (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    tipo VARCHAR(20) NOT NULL CHECK(tipo IN ('acumulacion','canje','ajuste_positivo','ajuste_negativo','vencimiento','bienvenida')),
    puntos INT NOT NULL,
    puntos_anteriores INT NOT NULL,
    puntos_resultantes INT NOT NULL,
    referencia_tipo VARCHAR(30),
    referencia_id BIGINT,
    motivo TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Tabla INMUTABLE — sin eliminado, sin updated_at
