-- Migracion 008: Movimientos de Inventario (INMUTABLE)
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS movimientos_inventario (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    producto_id BIGINT NOT NULL REFERENCES productos(id),
    variante_id BIGINT REFERENCES variantes_producto(id),
    sede_id INT REFERENCES sedes(id),
    tipo VARCHAR(30) NOT NULL CHECK(tipo IN (
        'entrada_compra','salida_venta','salida_pedido',
        'ajuste_positivo','ajuste_negativo',
        'transferencia_entrada','transferencia_salida',
        'devolucion_cliente','devolucion_proveedor',
        'merma','produccion_entrada','inventario_inicial'
    )),
    cantidad NUMERIC(12,3) NOT NULL,
    stock_anterior NUMERIC(12,3) NOT NULL,
    stock_resultante NUMERIC(12,3) NOT NULL,
    referencia_tipo VARCHAR(30),
    referencia_id BIGINT,
    motivo TEXT,
    usuario_id INT NOT NULL REFERENCES usuarios(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- SIN eliminado, SIN updated_at — tabla INMUTABLE por diseno
