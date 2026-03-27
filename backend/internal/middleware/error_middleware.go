package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/utils"
)

// ErrorMiddleware captura panics y errores no manejados
func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[ERROR CRÍTICO] Panic recuperado: %v", err)
				utils.ErrorResponse(c, http.StatusInternalServerError, "Error interno del servidor", nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}
