-- Migración 012: Alertas de Stock y Resumen de Ventas Diario
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS alertas_stock (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    sede_id INT REFERENCES sedes(id),
    stock_actual NUMERIC(12,3) NOT NULL,
    stock_minimo NUMERIC(12,3) NOT NULL,
    leida BOOLEAN DEFAULT false,
    enviada_por_email BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS resumen_ventas_diario (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sede_id INT REFERENCES sedes(id),
    fecha DATE NOT NULL,
    total_ventas NUMERIC(14,2) DEFAULT 0,
    numero_ventas INT DEFAULT 0,
    ticket_promedio NUMERIC(12,2) DEFAULT 0,
    total_pedidos INT DEFAULT 0,
    pedidos_completados INT DEFAULT 0,
    clientes_nuevos INT DEFAULT 0,
    productos_vendidos INT DEFAULT 0,
    margen_bruto NUMERIC(14,2) DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, sede_id, fecha)
);
