-- Migración 002: Tenants, Suscripciones, Facturas de Plataforma
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre VARCHAR(200) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    ruc TEXT,
    correo_contacto TEXT NOT NULL,
    telefono TEXT,
    direccion TEXT,
    logo_url TEXT,
    color_primario VARCHAR(7) DEFAULT '#3B82F6',
    color_secundario VARCHAR(7) DEFAULT '#1E40AF',
    estado VARCHAR(20) DEFAULT 'activo' CHECK(estado IN ('activo','suspendido','cancelado','trial')),
    dias_trial INT DEFAULT 14,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS suscripciones (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plan_id INT NOT NULL REFERENCES planes(id),
    estado VARCHAR(20) DEFAULT 'activa' CHECK(estado IN ('activa','vencida','cancelada','trial','pausada')),
    tipo_facturacion VARCHAR(10) DEFAULT 'mensual' CHECK(tipo_facturacion IN ('mensual','anual')),
    fecha_inicio TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    fecha_vencimiento TIMESTAMPTZ NOT NULL,
    fecha_cancelacion TIMESTAMPTZ,
    precio_pagado NUMERIC(10,2),
    mercadopago_subscription_id VARCHAR(200),
    renovacion_automatica BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS facturas_plataforma (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    suscripcion_id BIGINT REFERENCES suscripciones(id),
    numero_factura VARCHAR(50) UNIQUE,
    concepto TEXT NOT NULL,
    monto NUMERIC(10,2) NOT NULL,
    estado VARCHAR(20) DEFAULT 'pendiente' CHECK(estado IN ('pendiente','pagada','vencida','anulada')),
    fecha_emision TIMESTAMPTZ DEFAULT NOW(),
    fecha_vencimiento TIMESTAMPTZ,
    fecha_pago TIMESTAMPTZ,
    mercadopago_payment_id VARCHAR(200),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS historial_cambios_plan (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    suscripcion_id BIGINT REFERENCES suscripciones(id),
    plan_anterior_id INT REFERENCES planes(id),
    plan_nuevo_id INT NOT NULL REFERENCES planes(id),
    motivo VARCHAR(300),
    realizado_por VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
