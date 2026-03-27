-- Migración 001: Plataforma - Planes y Características
-- ShopFlow SaaS Multi-Tenant

CREATE TABLE IF NOT EXISTS planes (
    id SERIAL PRIMARY KEY,
    nombre VARCHAR(50) NOT NULL,
    descripcion TEXT,
    precio_mensual NUMERIC(10,2) NOT NULL,
    precio_anual NUMERIC(10,2),
    max_usuarios INT,
    max_productos INT,
    max_sedes INT DEFAULT 1,
    max_storage_mb INT DEFAULT 500,
    tiene_reportes_avanzados BOOLEAN DEFAULT false,
    tiene_websockets BOOLEAN DEFAULT false,
    tiene_api_access BOOLEAN DEFAULT false,
    tiene_importacion_csv BOOLEAN DEFAULT false,
    tiene_puntos_fidelidad BOOLEAN DEFAULT false,
    tiene_multi_sede BOOLEAN DEFAULT false,
    tiene_soporte_prioritario BOOLEAN DEFAULT false,
    tiene_facturacion_sunat BOOLEAN DEFAULT false,
    orden_display INT DEFAULT 0,
    es_popular BOOLEAN DEFAULT false,
    activo BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS caracteristicas_plan (
    id SERIAL PRIMARY KEY,
    plan_id INT NOT NULL REFERENCES planes(id) ON DELETE CASCADE,
    descripcion VARCHAR(200) NOT NULL,
    incluido BOOLEAN DEFAULT true,
    orden INT DEFAULT 0
);

-- Datos iniciales: planes por defecto
INSERT INTO planes (nombre, descripcion, precio_mensual, precio_anual, max_usuarios, max_productos, max_sedes, tiene_reportes_avanzados, tiene_websockets, tiene_api_access, tiene_importacion_csv, tiene_puntos_fidelidad, tiene_multi_sede, tiene_soporte_prioritario, tiene_facturacion_sunat, orden_display, es_popular) VALUES
('Básico', 'Ideal para tiendas pequeñas que inician', 29.90, 299.00, 3, 500, 1, false, false, false, false, false, false, false, false, 1, false),
('Profesional', 'Para tiendas en crecimiento con más necesidades', 79.90, 799.00, 10, 5000, 3, true, true, false, true, true, true, false, false, 2, true),
('Business', 'Para cadenas de tiendas con operaciones avanzadas', 149.90, 1499.00, NULL, NULL, NULL, true, true, true, true, true, true, true, true, 3, false);
