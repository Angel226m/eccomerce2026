package jobs

import (
	"database/sql"
	"log"
)

// EjecutarResumenDiario genera el resumen de ventas diario para cada tenant activo.
// Se ejecuta a medianoche y consolida las ventas del dia anterior por sede.
// Utiliza UPSERT para evitar duplicados si se re-ejecuta el job.
func EjecutarResumenDiario(db *sql.DB) error {
	// Obtener todos los tenants activos del sistema
	rows, err := db.Query("SELECT id FROM tenants WHERE estado = 'activo'")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var tenantID string
		if err := rows.Scan(&tenantID); err != nil {
			log.Printf("[JOB] Error al leer tenant: %v", err)
			continue
		}

		// UPSERT resumen de ventas del dia anterior para todas las sedes del tenant.
		// Calcula metricas clave: total ventas, ticket promedio, pedidos, clientes nuevos,
		// productos vendidos y margen bruto.
		_, err := db.Exec(`
			INSERT INTO resumen_ventas_diario (tenant_id, sede_id, fecha, total_ventas, numero_ventas,
				ticket_promedio, total_pedidos, pedidos_completados, clientes_nuevos, productos_vendidos, margen_bruto)
			SELECT
				v.tenant_id,
				v.sede_id,
				CURRENT_DATE - INTERVAL '1 day',
				COALESCE(SUM(v.total), 0),
				COUNT(v.id),
				CASE WHEN COUNT(v.id) > 0 THEN COALESCE(SUM(v.total), 0) / COUNT(v.id) ELSE 0 END,
				(SELECT COUNT(*) FROM pedidos p WHERE p.tenant_id = $1
					AND p.created_at::date = CURRENT_DATE - INTERVAL '1 day' AND p.eliminado = false),
				(SELECT COUNT(*) FROM pedidos p WHERE p.tenant_id = $1
					AND p.estado = 'completado' AND p.created_at::date = CURRENT_DATE - INTERVAL '1 day'),
				(SELECT COUNT(*) FROM clientes c WHERE c.tenant_id = $1
					AND c.created_at::date = CURRENT_DATE - INTERVAL '1 day' AND c.eliminado = false),
				COALESCE(SUM(dv.cantidad), 0)::int,
				COALESCE(SUM(dv.subtotal - (dv.costo_unitario * dv.cantidad)), 0)
			FROM ventas v
			LEFT JOIN detalle_ventas dv ON dv.venta_id = v.id
			WHERE v.tenant_id = $1
				AND v.created_at::date = CURRENT_DATE - INTERVAL '1 day'
				AND v.eliminado = false
				AND v.estado = 'completada'
			GROUP BY v.tenant_id, v.sede_id
			ON CONFLICT (tenant_id, sede_id, fecha)
			DO UPDATE SET
				total_ventas = EXCLUDED.total_ventas,
				numero_ventas = EXCLUDED.numero_ventas,
				ticket_promedio = EXCLUDED.ticket_promedio,
				total_pedidos = EXCLUDED.total_pedidos,
				pedidos_completados = EXCLUDED.pedidos_completados,
				clientes_nuevos = EXCLUDED.clientes_nuevos,
				productos_vendidos = EXCLUDED.productos_vendidos,
				margen_bruto = EXCLUDED.margen_bruto,
				updated_at = NOW()
		`, tenantID)
		if err != nil {
			log.Printf("[JOB] Error en resumen para tenant %s: %v", tenantID, err)
		}
	}
	return nil
}
