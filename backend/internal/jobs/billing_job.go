package jobs

import (
	"database/sql"
	"log"
)

// EjecutarBilling verifica suscripciones vencidas y suspende los tenants correspondientes.
// Se ejecuta diariamente a las 02:00 AM.
//
// Logica:
// 1. Busca suscripciones activas o en trial cuya fecha de vencimiento ya paso
// 2. Cambia el estado de la suscripcion a 'vencida'
// 3. Cambia el estado del tenant a 'suspendido'
// 4. Registra un log por cada tenant suspendido
//
// Los tenants suspendidos pierden acceso al sistema hasta que renueven su suscripcion.
func EjecutarBilling(db *sql.DB) error {
	// Buscar suscripciones vencidas de tenants activos o en trial
	rows, err := db.Query(`
		SELECT s.id, s.tenant_id
		FROM suscripciones s
		JOIN tenants t ON t.id = s.tenant_id
		WHERE s.estado IN ('activa', 'trial')
			AND s.fecha_vencimiento < NOW()
			AND t.estado IN ('activo', 'trial')
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var suscripcionID int64
		var tenantID string

		if err := rows.Scan(&suscripcionID, &tenantID); err != nil {
			log.Printf("[JOB] Error al leer suscripcion vencida: %v", err)
			continue
		}

		// Iniciar transaccion para asegurar consistencia entre suscripcion y tenant
		tx, err := db.Begin()
		if err != nil {
			log.Printf("[JOB] Error al iniciar transaccion para tenant %s: %v", tenantID, err)
			continue
		}

		// Marcar la suscripcion como vencida
		_, err = tx.Exec(`
			UPDATE suscripciones SET estado = 'vencida', updated_at = NOW()
			WHERE id = $1
		`, suscripcionID)
		if err != nil {
			tx.Rollback()
			log.Printf("[JOB] Error al vencer suscripcion %d: %v", suscripcionID, err)
			continue
		}

		// Suspender el tenant
		_, err = tx.Exec(`
			UPDATE tenants SET estado = 'suspendido', updated_at = NOW()
			WHERE id = $1
		`, tenantID)
		if err != nil {
			tx.Rollback()
			log.Printf("[JOB] Error al suspender tenant %s: %v", tenantID, err)
			continue
		}

		// Confirmar la transaccion
		if err := tx.Commit(); err != nil {
			log.Printf("[JOB] Error al confirmar suspension de tenant %s: %v", tenantID, err)
			continue
		}

		log.Printf("[JOB] Tenant %s suspendido por suscripcion vencida (suscripcion ID: %d)", tenantID, suscripcionID)
	}

	return rows.Err()
}
