package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/pedidos"
)

// ConfigurarRutasPedidos configura las rutas del modulo de pedidos.
// Incluye la gestion completa del ciclo de vida de un pedido:
// creacion, cambio de estado, registro de pagos, conversion a venta
// y consulta de historial de estados.
// Todas las rutas requieren autenticacion, contexto de tenant y suscripcion activa.
func ConfigurarRutasPedidos(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar servicio y controlador de pedidos
	pedidoServicio := servicios.NuevoPedidoServicio(db, cfg)
	pedidoCtrl := controladores.NuevoPedidoController(pedidoServicio, cfg)

	// Middlewares base para todas las rutas de pedidos
	base := api.Group("")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))

	// --- Pedidos ---
	// Lectura: OWNER, ADMIN, VENDEDOR
	pedidosLectura := base.Group("/pedidos")
	pedidosLectura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Listar todos los pedidos con paginacion y filtros
		pedidosLectura.GET("", pedidoCtrl.Listar)

		// Obtener un pedido por su ID con items y pagos
		pedidosLectura.GET("/:id", pedidoCtrl.ObtenerPorID)
	}

	// Escritura: OWNER, ADMIN, VENDEDOR
	pedidosEscritura := base.Group("/pedidos")
	pedidosEscritura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Crear un nuevo pedido con items
		pedidosEscritura.POST("", pedidoCtrl.Crear)

		// Cambiar el estado de un pedido (pendiente -> confirmado -> etc.)
		pedidosEscritura.PUT("/:id/estado", pedidoCtrl.CambiarEstado)

		// Registrar un pago parcial o total para un pedido
		pedidosEscritura.POST("/:id/pagos", pedidoCtrl.RegistrarPago)

		// Convertir un pedido completamente pagado en una venta
		pedidosEscritura.POST("/:id/convertir-venta", pedidoCtrl.ConvertirAVenta)
	}
}
