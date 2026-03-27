package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/reportes"
)

// ConfigurarRutasDashboard configura las rutas del dashboard de tenant.
// Proporciona endpoints para obtener metricas, graficos y reportes
// de ventas, productos, clientes y pedidos.
// Todas las rutas requieren autenticacion, contexto de tenant y suscripcion activa.
// Acceso: OWNER, ADMIN
func ConfigurarRutasDashboard(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar repositorio, servicio y controlador del dashboard
	dashboardServicio := servicios.NuevoDashboardServicio(db, cfg)
	dashboardCtrl := controladores.NuevoDashboardController(dashboardServicio, cfg)

	// Middlewares base para el dashboard
	base := api.Group("/dashboard")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))
	base.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// --- Metricas generales ---

		// Resumen principal: total ventas, transacciones, ticket promedio
		base.GET("/resumen", dashboardCtrl.Resumen)

		// Comparativa del periodo actual vs periodo anterior
		base.GET("/comparativa", dashboardCtrl.Comparativa)

		// --- Graficos de ventas ---

		// Datos para grafico de ventas por dia
		base.GET("/ventas-grafico", dashboardCtrl.VentasGrafico)

		// Ventas agrupadas por hora del dia
		base.GET("/ventas-por-hora", dashboardCtrl.VentasPorHora)

		// Distribucion de ventas por metodo de pago
		base.GET("/ventas-por-metodo-pago", dashboardCtrl.VentasPorMetodoPago)

		// Distribucion de ventas por categoria de producto
		base.GET("/ventas-por-categoria", dashboardCtrl.VentasPorCategoria)

		// Mapa de calor de ventas por dia y hora
		base.GET("/mapa-calor-ventas", dashboardCtrl.MapaCalorVentas)

		// --- Productos ---

		// Ranking de productos mas vendidos
		base.GET("/productos-mas-vendidos", dashboardCtrl.ProductosMasVendidos)

		// Productos con stock por debajo del minimo
		base.GET("/productos-stock-critico", dashboardCtrl.ProductosStockCritico)

		// Productos sin movimiento de inventario reciente
		base.GET("/productos-sin-movimiento", dashboardCtrl.ProductosSinMovimiento)

		// --- Clientes ---

		// Ranking de mejores clientes por volumen de compras
		base.GET("/clientes-top", dashboardCtrl.ClientesTop)

		// Comparativa de clientes nuevos vs recurrentes
		base.GET("/clientes-nuevos-vs-recurrentes", dashboardCtrl.ClientesNuevosVsRecurrentes)

		// --- Pedidos ---

		// Conteo de pedidos agrupados por estado
		base.GET("/pedidos-resumen", dashboardCtrl.PedidosResumen)
	}
}
