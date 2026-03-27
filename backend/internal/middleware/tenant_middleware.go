package middleware

import (
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/utils"
)

// TenantMiddleware establece el contexto del tenant para RLS (Row Level Security).
// Ejecuta SET LOCAL app.tenant_id = $1 para que las políticas RLS funcionen correctamente.
// Verifica que el tenant exista y no esté suspendido ni cancelado.
func TenantMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, exists := c.Get("tenant_id")
		if !exists {
			utils.UnauthorizedResponse(c, "Tenant no identificado")
			c.Abort()
			return
		}

		tenantIDStr, ok := tenantID.(string)
		if !ok || tenantIDStr == "" {
			utils.UnauthorizedResponse(c, "ID de tenant inválido")
			c.Abort()
			return
		}

		// Verificar que el tenant existe y está activo
		var estado string
		err := db.QueryRow("SELECT estado FROM tenants WHERE id = $1", tenantIDStr).Scan(&estado)
		if err != nil {
			utils.NotFoundResponse(c, "Tenant no encontrado")
			c.Abort()
			return
		}

		if estado == "suspendido" {
			utils.ForbiddenResponse(c, "Tu cuenta está suspendida. Contacta soporte.")
			c.Abort()
			return
		}

		if estado == "cancelado" {
			utils.ForbiddenResponse(c, "Tu cuenta ha sido cancelada.")
			c.Abort()
			return
		}

		// Establecer tenant_id para RLS - SET LOCAL solo afecta la transacción actual
		_, err = db.Exec(fmt.Sprintf("SET LOCAL app.tenant_id = '%s'", tenantIDStr))
		if err != nil {
			utils.InternalErrorResponse(c, "Error al configurar contexto de tenant")
			c.Abort()
			return
		}

		c.Set("tenant_estado", estado)
		c.Next()
	}
}
