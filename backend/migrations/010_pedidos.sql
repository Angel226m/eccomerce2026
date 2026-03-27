-- Migracion 010: Pedidos, Detalle, Historial de Estados y Pagos
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS pedidos (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    sede_id INT REFERENCES sedes(id),
    vendedor_id INT REFERENCES usuarios(id),
    venta_id BIGINT,
    numero_pedido VARCHAR(50) UNIQUE NOT NULL,
    origen VARCHAR(20) DEFAULT 'portal' CHECK(origen IN ('portal','presencial','telefono','whatsapp','otro')),
    estado VARCHAR(30) DEFAULT 'borrador' CHECK(estado IN ('borrador','confirmado','en_preparacion','listo','enviado','entregado','completado','cancelado','devuelto')),
    tipo_entrega VARCHAR(20) DEFAULT 'recojo_tienda' CHECK(tipo_entrega IN ('recojo_tienda','delivery','envio_courier')),
    direccion_entrega_id BIGINT REFERENCES direcciones_cliente(id),
    subtotal NUMERIC(12,2) DEFAULT 0,
    descuento_total NUMERIC(12,2) DEFAULT 0,
    costo_envio NUMERIC(12,2) DEFAULT 0,
    igv NUMERIC(12,2) DEFAULT 0,
    total NUMERIC(12,2) DEFAULT 0,
    estado_pago VARCHAR(20) DEFAULT 'pendiente' CHECK(estado_pago IN ('pendiente','parcial','pagado','devuelto')),
    monto_pagado NUMERIC(12,2) DEFAULT 0,
    notas_cliente TEXT,
    notas_internas TEXT,
    fecha_confirmacion TIMESTAMPTZ,
    fecha_despacho TIMESTAMPTZ,
    fecha_entrega TIMESTAMPTZ,
    fecha_entrega_estimada TIMESTAMPTZ,
    eliminado BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS detalle_pedidos (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    pedido_id BIGINT NOT NULL REFERENCES pedidos(id) ON DELETE CASCADE,
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    cantidad NUMERIC(12,3) NOT NULL,
    precio_unitario NUMERIC(12,2) NOT NULL,
    descuento_porcentaje NUMERIC(5,2) DEFAULT 0,
    descuento_monto NUMERIC(12,2) DEFAULT 0,
    subtotal NUMERIC(12,2) NOT NULL,
    notas TEXT
);

CREATE TABLE IF NOT EXISTS historial_estados_pedido (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    pedido_id BIGINT NOT NULL REFERENCES pedidos(id),
    estado_anterior VARCHAR(30),
    estado_nuevo VARCHAR(30) NOT NULL,
    usuario_id INT REFERENCES usuarios(id),
    motivo TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pagos_pedido (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    pedido_id BIGINT NOT NULL REFERENCES pedidos(id),
    metodo_pago_id INT REFERENCES metodos_pago(id),
    monto NUMERIC(12,2) NOT NULL,
    referencia VARCHAR(200),
    estado VARCHAR(20) DEFAULT 'aprobado' CHECK(estado IN ('pendiente','aprobado','rechazado','devuelto')),
    mercadopago_id VARCHAR(200),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
