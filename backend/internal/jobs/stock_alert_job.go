package jobs

import "database/sql"

// EjecutarAlertaStock verifica productos con stock critico e inserta alertas.
// Se ejecuta cada hora y crea una alerta para cada producto cuyo stock actual
// esta por debajo del stock minimo configurado.
// Evita duplicados comprobando que no exista una alerta reciente (ultimas 24h)
// para el mismo producto y tenant.
func EjecutarAlertaStock(db *sql.DB) error {
	_, err := db.Exec(`
		INSERT INTO alertas_stock (tenant_id, producto_id, variante_id, sede_id, stock_actual, stock_minimo)
		SELECT p.tenant_id, p.id, NULL, NULL, p.stock_actual, p.stock_minimo
		FROM productos p
		JOIN tenants t ON t.id = p.tenant_id AND t.estado = 'activo'
		WHERE p.eliminado = false AND p.activo = true
			AND p.stock_actual <= p.stock_minimo AND p.stock_minimo > 0
			AND NOT EXISTS (
				SELECT 1 FROM alertas_stock a
				WHERE a.producto_id = p.id AND a.tenant_id = p.tenant_id
				AND a.created_at > NOW() - INTERVAL '24 hours'
			)
	`)
	return err
}
