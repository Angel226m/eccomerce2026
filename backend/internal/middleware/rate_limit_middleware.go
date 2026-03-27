package middleware

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopflow/backend/internal/utils"
)

// RateLimitMiddleware limita la cantidad de requests por IP usando ventana deslizante en Redis.
// Parámetros:
//   - redisClient: cliente de conexión a Redis
//   - limite: número máximo de requests permitidos en la ventana
//   - ventanaSegundos: duración de la ventana en segundos
//
// Si Redis no está disponible, permite el request (fail open para disponibilidad).
// Formato de clave: "rate_limit:{IP}:{prefijo_ruta}"
func RateLimitMiddleware(redisClient *redis.Client, limite int, ventanaSegundos int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		ip := c.ClientIP()
		prefijo := c.Request.URL.Path

		// Construir clave única para la combinación IP + ruta
		clave := fmt.Sprintf("rate_limit:%s:%s", ip, prefijo)

		// Intentar incrementar el contador en Redis
		contador, err := redisClient.Incr(ctx, clave).Result()
		if err != nil {
			// Si Redis falla, permitir el request (fail open para disponibilidad)
			log.Printf("[RATE LIMIT] Error al conectar con Redis: %v. Permitiendo request.", err)
			c.Next()
			return
		}

		// Si es la primera solicitud en la ventana, establecer expiración
		if contador == 1 {
			err = redisClient.Expire(ctx, clave, time.Duration(ventanaSegundos)*time.Second).Err()
			if err != nil {
				log.Printf("[RATE LIMIT] Error al establecer expiración en Redis: %v", err)
			}
		}

		// Verificar si se excedió el límite
		if int(contador) > limite {
			// Obtener el TTL restante para el header Retry-After
			ttl, err := redisClient.TTL(ctx, clave).Result()
			if err != nil || ttl < 0 {
				ttl = time.Duration(ventanaSegundos) * time.Second
			}

			segundosRestantes := int(ttl.Seconds())
			if segundosRestantes <= 0 {
				segundosRestantes = ventanaSegundos
			}

			// Agregar header Retry-After indicando cuántos segundos esperar
			c.Header("Retry-After", strconv.Itoa(segundosRestantes))
			utils.TooManyRequestsResponse(c, "Demasiadas solicitudes. Intenta de nuevo más tarde.", segundosRestantes)
			c.Abort()
			return
		}

		c.Next()
	}
}
