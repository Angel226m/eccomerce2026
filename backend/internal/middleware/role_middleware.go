package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/utils"
)

// RoleMiddleware verifica que el usuario tiene uno de los roles permitidos.
// Recibe una lista variable de roles como parámetro (por ejemplo "admin", "cajero").
func RoleMiddleware(rolesPermitidos ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rol, exists := c.Get("rol")
		if !exists {
			utils.UnauthorizedResponse(c, "Rol no encontrado en el contexto")
			c.Abort()
			return
		}

		rolStr := rol.(string)
		permitido := false
		for _, r := range rolesPermitidos {
			if rolStr == r {
				permitido = true
				break
			}
		}

		if !permitido {
			utils.ForbiddenResponse(c, "No tienes permisos para esta acción")
			c.Abort()
			return
		}

		c.Next()
	}
}
