package jobs

import (
	"database/sql"
	"log"
)

// EjecutarCleanup realiza la limpieza periodica de datos antiguos del sistema.
// Se ejecuta semanalmente los domingos a las 03:00 AM.
//
// Tareas de limpieza:
// 1. Eliminar registros de audit_log con mas de 90 dias
// 2. Eliminar tokens de recuperacion expirados
// 3. Eliminar alertas de stock leidas con mas de 30 dias
func EjecutarCleanup(db *sql.DB) error {
	// 1. Limpiar registros antiguos del audit_log (mas de 90 dias)
	resultado, err := db.Exec(`
		DELETE FROM audit_log
		WHERE created_at < NOW() - INTERVAL '90 days'
	`)
	if err != nil {
		log.Printf("[JOB CLEANUP] Error al limpiar audit_log: %v", err)
	} else {
		afectados, _ := resultado.RowsAffected()
		if afectados > 0 {
			log.Printf("[JOB CLEANUP] %d registros eliminados de audit_log", afectados)
		}
	}

	// 2. Eliminar tokens de recuperacion de contrasena expirados
	resultado, err = db.Exec(`
		DELETE FROM tokens_recuperacion
		WHERE expira_en < NOW()
	`)
	if err != nil {
		log.Printf("[JOB CLEANUP] Error al limpiar tokens de recuperacion: %v", err)
	} else {
		afectados, _ := resultado.RowsAffected()
		if afectados > 0 {
			log.Printf("[JOB CLEANUP] %d tokens de recuperacion expirados eliminados", afectados)
		}
	}

	// 3. Eliminar alertas de stock leidas con mas de 30 dias
	resultado, err = db.Exec(`
		DELETE FROM alertas_stock
		WHERE leida = true AND created_at < NOW() - INTERVAL '30 days'
	`)
	if err != nil {
		log.Printf("[JOB CLEANUP] Error al limpiar alertas de stock leidas: %v", err)
	} else {
		afectados, _ := resultado.RowsAffected()
		if afectados > 0 {
			log.Printf("[JOB CLEANUP] %d alertas de stock leidas eliminadas", afectados)
		}
	}

	log.Println("[JOB CLEANUP] Limpieza de datos completada")
	return nil
}
