package jobs

import (
	"database/sql"
	"log"

	"github.com/robfig/cron/v3"
	"github.com/shopflow/backend/internal/config"
)

// IniciarJobs configura e inicia todos los jobs automaticos del sistema.
// Utiliza cron con soporte de segundos para programar tareas periodicas.
func IniciarJobs(db *sql.DB, cfg *config.Config) {
	// Crear instancia de cron con soporte de segundos
	c := cron.New(cron.WithSeconds())

	// Resumen diario — cada medianoche (00:00:00)
	_, err := c.AddFunc("0 0 0 * * *", func() {
		log.Println("[JOB] Ejecutando resumen diario de ventas...")
		if err := EjecutarResumenDiario(db); err != nil {
			log.Printf("[JOB ERROR] Resumen diario: %v", err)
		}
	})
	if err != nil {
		log.Printf("[JOB ERROR] No se pudo registrar resumen diario: %v", err)
	}

	// Alertas de stock — cada hora (minuto 0)
	_, err = c.AddFunc("0 0 * * * *", func() {
		log.Println("[JOB] Verificando alertas de stock...")
		if err := EjecutarAlertaStock(db); err != nil {
			log.Printf("[JOB ERROR] Alerta stock: %v", err)
		}
	})
	if err != nil {
		log.Printf("[JOB ERROR] No se pudo registrar alerta stock: %v", err)
	}

	// Facturacion — cada dia a las 02:00
	_, err = c.AddFunc("0 0 2 * * *", func() {
		log.Println("[JOB] Ejecutando verificacion de facturacion...")
		if err := EjecutarBilling(db); err != nil {
			log.Printf("[JOB ERROR] Billing: %v", err)
		}
	})
	if err != nil {
		log.Printf("[JOB ERROR] No se pudo registrar billing: %v", err)
	}

	// Vencimiento de puntos — cada domingo a las 01:00
	_, err = c.AddFunc("0 0 1 * * 0", func() {
		log.Println("[JOB] Ejecutando vencimiento de puntos...")
		if err := EjecutarVencimientoPuntos(db); err != nil {
			log.Printf("[JOB ERROR] Vencimiento puntos: %v", err)
		}
	})
	if err != nil {
		log.Printf("[JOB ERROR] No se pudo registrar vencimiento puntos: %v", err)
	}

	// Limpieza — cada domingo a las 03:00
	_, err = c.AddFunc("0 0 3 * * 0", func() {
		log.Println("[JOB] Ejecutando limpieza de datos antiguos...")
		if err := EjecutarCleanup(db); err != nil {
			log.Printf("[JOB ERROR] Cleanup: %v", err)
		}
	})
	if err != nil {
		log.Printf("[JOB ERROR] No se pudo registrar cleanup: %v", err)
	}

	// Iniciar el scheduler de cron en segundo plano
	c.Start()
	log.Println("[SHOPFLOW] Jobs automaticos iniciados correctamente")
}
