package jobs

import (
	"database/sql"
	"log"
)

// EjecutarVencimientoPuntos expira los puntos de fidelidad que tienen mas de 365 dias.
// Se ejecuta semanalmente los domingos a la 01:00 AM.
//
// Logica:
// 1. Busca registros de puntos no canjeados con mas de un anio de antiguedad
// 2. Marca los puntos como vencidos
// 3. Actualiza el saldo de puntos del cliente correspondiente
//
// Los puntos vencidos no pueden ser canjeados pero se mantienen en el historico
// para auditoria y reportes.
func EjecutarVencimientoPuntos(db *sql.DB) error {
	// Obtener todos los tenants activos que tienen sistema de puntos habilitado
	rows, err := db.Query(`
		SELECT t.id
		FROM tenants t
		JOIN configuracion_tienda ct ON ct.tenant_id = t.id
		WHERE t.estado = 'activo'
			AND ct.puntos_por_sol > 0
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var tenantID string
		if err := rows.Scan(&tenantID); err != nil {
			log.Printf("[JOB] Error al leer tenant para vencimiento de puntos: %v", err)
			continue
		}

		// Marcar como vencidos los puntos que superan los 365 dias sin canjear
		resultado, err := db.Exec(`
			UPDATE puntos_fidelidad
			SET estado = 'vencido', updated_at = NOW()
			WHERE tenant_id = $1
				AND estado = 'activo'
				AND created_at < NOW() - INTERVAL '365 days'
		`, tenantID)
		if err != nil {
			log.Printf("[JOB] Error al vencer puntos del tenant %s: %v", tenantID, err)
			continue
		}

		// Registrar cuantos registros se afectaron
		afectados, _ := resultado.RowsAffected()
		if afectados > 0 {
			log.Printf("[JOB] Tenant %s: %d registros de puntos vencidos", tenantID, afectados)

			// Actualizar saldo de puntos de los clientes afectados
			_, err = db.Exec(`
				UPDATE clientes c
				SET puntos_acumulados = (
					SELECT COALESCE(SUM(puntos), 0)
					FROM puntos_fidelidad
					WHERE cliente_id = c.id AND tenant_id = $1 AND estado = 'activo'
				), updated_at = NOW()
				WHERE c.tenant_id = $1
					AND c.eliminado = false
			`, tenantID)
			if err != nil {
				log.Printf("[JOB] Error al actualizar saldo de puntos del tenant %s: %v", tenantID, err)
			}
		}
	}

	return rows.Err()
}
