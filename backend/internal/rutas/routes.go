package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopflow/backend/internal/config"
)

// ConfigurarRutas configura todas las rutas de la API.
// Agrupa los endpoints bajo el prefijo /api y delega a cada módulo
// la configuración de sus rutas específicas.
func ConfigurarRutas(router *gin.Engine, db *sql.DB, redisClient *redis.Client, cfg *config.Config) {
	// Grupo base de API
	api := router.Group("/api")

	// Configurar rutas por módulo
	ConfigurarRutasAuth(api, db, redisClient, cfg)
	ConfigurarRutasSuperAdmin(api, db, redisClient, cfg)
	ConfigurarRutasCatalogo(api, db, cfg)
	ConfigurarRutasInventario(api, db, cfg)
	ConfigurarRutasClientes(api, db, cfg)
	ConfigurarRutasPedidos(api, db, cfg)
	ConfigurarRutasVentas(api, db, cfg)
	ConfigurarRutasDashboard(api, db, cfg)
}
