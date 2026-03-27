package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggerMiddleware registra cada request con método, ruta, código de estado y duración
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()
		ruta := c.Request.URL.Path
		metodo := c.Request.Method

		// Procesar request
		c.Next()

		duracion := time.Since(inicio)
		statusCode := c.Writer.Status()

		log.Printf("[%s] %s %s | %d | %v | %s",
			time.Now().Format("2006-01-02 15:04:05"),
			metodo,
			ruta,
			statusCode,
			duracion,
			c.ClientIP(),
		)
	}
}
