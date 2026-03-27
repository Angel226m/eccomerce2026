package middleware

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/utils"
)

// PlanMiddleware verifica que el tenant tiene una suscripción activa
// y carga las características del plan en el contexto para su uso en handlers.
func PlanMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := c.Get("tenant_id")
		tenantIDStr := tenantID.(string)

		// Obtener suscripción activa del tenant
		var planID int
		var maxUsuarios, maxProductos, maxSedes sql.NullInt64
		var tieneReportes, tieneWebsockets, tieneAPI, tieneCSV bool
		var tienePuntos, tieneMultiSede, tieneSoporte, tieneFacturacion bool

		err := db.QueryRow(`
			SELECT p.id, p.max_usuarios, p.max_productos, p.max_sedes,
				   p.tiene_reportes_avanzados, p.tiene_websockets, p.tiene_api_access,
				   p.tiene_importacion_csv, p.tiene_puntos_fidelidad, p.tiene_multi_sede,
				   p.tiene_soporte_prioritario, p.tiene_facturacion_sunat
			FROM suscripciones s
			JOIN planes p ON p.id = s.plan_id
			WHERE s.tenant_id = $1 AND s.estado IN ('activa', 'trial')
			ORDER BY s.created_at DESC LIMIT 1
		`, tenantIDStr).Scan(
			&planID, &maxUsuarios, &maxProductos, &maxSedes,
			&tieneReportes, &tieneWebsockets, &tieneAPI, &tieneCSV,
			&tienePuntos, &tieneMultiSede, &tieneSoporte, &tieneFacturacion,
		)

		if err != nil {
			utils.ForbiddenResponse(c, "No tienes una suscripción activa")
			c.Abort()
			return
		}

		// Guardar datos del plan en el contexto
		c.Set("plan_id", planID)
		if maxUsuarios.Valid {
			c.Set("max_usuarios", int(maxUsuarios.Int64))
		}
		if maxProductos.Valid {
			c.Set("max_productos", int(maxProductos.Int64))
		}
		if maxSedes.Valid {
			c.Set("max_sedes", int(maxSedes.Int64))
		}
		c.Set("tiene_reportes_avanzados", tieneReportes)
		c.Set("tiene_websockets", tieneWebsockets)
		c.Set("tiene_api_access", tieneAPI)
		c.Set("tiene_importacion_csv", tieneCSV)
		c.Set("tiene_puntos_fidelidad", tienePuntos)
		c.Set("tiene_multi_sede", tieneMultiSede)
		c.Set("tiene_soporte_prioritario", tieneSoporte)
		c.Set("tiene_facturacion_sunat", tieneFacturacion)

		c.Next()
	}
}

// RequierePlanFeature middleware que verifica una característica específica del plan.
// Recibe el nombre de la feature (por ejemplo "tiene_reportes_avanzados") y valida
// que esté presente y habilitada en el contexto.
func RequierePlanFeature(feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		valor, exists := c.Get(feature)
		if !exists {
			utils.ForbiddenResponse(c, "Característica no disponible en tu plan")
			c.Abort()
			return
		}
		if tiene, ok := valor.(bool); ok && !tiene {
			utils.ForbiddenResponse(c, "Esta función requiere un plan superior")
			c.Abort()
			return
		}
		c.Next()
	}
}
