-- Migración 004: Sedes, Configuración de Tienda, Métodos de Pago e Impuestos
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS sedes (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    nombre VARCHAR(200) NOT NULL,
    direccion TEXT NOT NULL,
    distrito VARCHAR(100),
    provincia VARCHAR(100),
    departamento VARCHAR(100),
    telefono TEXT,
    correo TEXT,
    es_principal BOOLEAN DEFAULT false,
    latitud NUMERIC(10,6),
    longitud NUMERIC(10,6),
    activo BOOLEAN DEFAULT true,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Agregar FK de sede_id en usuarios después de crear sedes
ALTER TABLE usuarios ADD CONSTRAINT fk_usuarios_sede FOREIGN KEY (sede_id) REFERENCES sedes(id);

CREATE TABLE IF NOT EXISTS configuracion_tienda (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL UNIQUE REFERENCES tenants(id) ON DELETE CASCADE,
    moneda VARCHAR(3) DEFAULT 'PEN',
    simbolo_moneda VARCHAR(5) DEFAULT 'S/.',
    formato_fecha VARCHAR(20) DEFAULT 'DD/MM/YYYY',
    zona_horaria VARCHAR(50) DEFAULT 'America/Lima',
    igv_porcentaje NUMERIC(5,2) DEFAULT 18.00,
    precio_incluye_igv BOOLEAN DEFAULT true,
    permite_venta_sin_stock BOOLEAN DEFAULT false,
    requiere_cliente_venta BOOLEAN DEFAULT false,
    dias_devolucion INT DEFAULT 7,
    mensaje_ticket TEXT,
    correo_notificaciones TEXT,
    enviar_email_venta BOOLEAN DEFAULT false,
    enviar_email_pedido BOOLEAN DEFAULT true,
    puntos_por_sol NUMERIC(5,2) DEFAULT 1.00,
    soles_por_punto NUMERIC(5,2) DEFAULT 0.10,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS metodos_pago (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    nombre VARCHAR(100) NOT NULL,
    tipo VARCHAR(30) NOT NULL CHECK(tipo IN ('efectivo','yape','plin','tarjeta_credito','tarjeta_debito','transferencia','mercadopago','credito_tienda','otro')),
    requiere_referencia BOOLEAN DEFAULT false,
    numero_cuenta TEXT,
    activo BOOLEAN DEFAULT true,
    orden_display INT DEFAULT 0,
    UNIQUE(tenant_id, nombre)
);

CREATE TABLE IF NOT EXISTS impuestos (
    id SERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    nombre VARCHAR(50) NOT NULL,
    codigo VARCHAR(10),
    porcentaje NUMERIC(5,2) NOT NULL,
    es_default BOOLEAN DEFAULT false,
    activo BOOLEAN DEFAULT true,
    UNIQUE(tenant_id, nombre)
);
