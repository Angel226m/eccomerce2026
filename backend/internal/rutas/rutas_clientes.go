package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/clientes"
)

// ConfigurarRutasClientes configura las rutas del modulo de clientes.
// Permite la gestion completa de la cartera de clientes del tenant:
// crear, listar, buscar por documento, actualizar y eliminar (soft delete).
// Todas las rutas requieren autenticacion, contexto de tenant y suscripcion activa.
func ConfigurarRutasClientes(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar servicio y controlador de clientes
	clienteServicio := servicios.NuevoClienteServicio(db, cfg)
	clienteCtrl := controladores.NuevoClienteController(clienteServicio, cfg)

	// Middlewares base para todas las rutas de clientes
	base := api.Group("")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))

	// --- Clientes ---
	// Lectura: OWNER, ADMIN, VENDEDOR
	// Escritura: OWNER, ADMIN (VENDEDOR puede crear clientes rapidos)
	clientesLectura := base.Group("/clientes")
	clientesLectura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Listar todos los clientes del tenant con paginacion, busqueda y filtros
		clientesLectura.GET("", clienteCtrl.Listar)

		// Obtener un cliente por su ID
		clientesLectura.GET("/:id", clienteCtrl.ObtenerPorID)

		// Obtener resumen/estadisticas de un cliente
		clientesLectura.GET("/:id/resumen", clienteCtrl.ObtenerResumenCliente)

		// Buscar un cliente por su numero de documento (DNI, RUC, etc.)
		clientesLectura.GET("/documento/:numero", clienteCtrl.BuscarPorDocumento)
	}

	clientesEscritura := base.Group("/clientes")
	clientesEscritura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Crear un nuevo cliente (vendedores pueden crear clientes rapidos en el POS)
		clientesEscritura.POST("", clienteCtrl.Crear)

		// Actualizar los datos de un cliente existente
		clientesEscritura.PUT("/:id", clienteCtrl.Actualizar)

		// Eliminar (soft delete) un cliente (solo OWNER, ADMIN)
		clientesEscritura.DELETE("/:id", clienteCtrl.Eliminar)
	}
}
