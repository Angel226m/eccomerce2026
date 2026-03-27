package middleware

import (
	"database/sql"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// AuditMiddleware registra las acciones en la tabla audit_log.
// La inserción se ejecuta en una goroutine para no bloquear la respuesta al cliente.
func AuditMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()

		// Procesar request
		c.Next()

		// Capturar valores antes de la goroutine para evitar problemas de concurrencia
		duracion := time.Since(inicio).Milliseconds()
		metodo := c.Request.Method
		ruta := c.Request.URL.Path
		ip := c.ClientIP()
		userAgent := c.Request.UserAgent()
		statusCode := c.Writer.Status()

		var tenantID *string
		if tid, exists := c.Get("tenant_id"); exists {
			tidStr := tid.(string)
			if tidStr != "superadmin" {
				tenantID = &tidStr
			}
		}

		var usuarioID *int
		if uid, exists := c.Get("user_id"); exists {
			uidInt := uid.(int)
			usuarioID = &uidInt
		}

		var superadminID *int
		if said, exists := c.Get("superadmin_id"); exists {
			saidInt := said.(int)
			superadminID = &saidInt
		}

		// Registrar en audit_log después de procesar en una goroutine
		go func() {
			_, err := db.Exec(`
				INSERT INTO audit_log (tenant_id, usuario_id, superadmin_id, accion,
					ip_origen, user_agent, metodo_http, path, status_code, duracion_ms)
				VALUES ($1, $2, $3, $4, $5::inet, $6, $7, $8, $9, $10)
			`,
				tenantID,
				usuarioID,
				superadminID,
				metodo+" "+ruta,
				ip,
				userAgent,
				metodo,
				ruta,
				statusCode,
				duracion,
			)
			if err != nil {
				log.Printf("[AUDIT] Error al registrar audit log: %v", err)
			}
		}()
	}
}
