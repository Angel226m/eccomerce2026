package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores/superadmin"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/plataforma"
	serviciosReportes "github.com/shopflow/backend/internal/servicios/reportes"
)

// ConfigurarRutasSuperAdmin configura las rutas exclusivas del superadministrador.
// Todas las rutas están bajo /api/superadmin y protegidas con AuthSuperAdminMiddleware.
// NO se aplica TenantMiddleware ni PlanMiddleware ya que el superadmin opera a nivel plataforma.
func ConfigurarRutasSuperAdmin(api *gin.RouterGroup, db *sql.DB, redisClient *redis.Client, cfg *config.Config) {
	// Inicializar servicios de plataforma
	tenantServicio := servicios.NuevoTenantServicio(db, cfg)
	planServicio := servicios.NuevoPlanServicio(db, cfg)
	facturacionServicio := servicios.NuevoFacturacionServicio(db, cfg)
	dashboardServicio := serviciosReportes.NuevoMetricasPlataformaServicio(db, cfg)

	// Inicializar controladores de superadmin
	tenantCtrl := superadmin.NuevoTenantController(tenantServicio, cfg)
	planCtrl := superadmin.NuevoPlanController(planServicio, cfg)
	facturacionCtrl := superadmin.NuevoFacturacionController(facturacionServicio, cfg)
	dashboardCtrl := superadmin.NuevoDashboardSuperAdminController(dashboardServicio, cfg)

	// Grupo base de superadmin con autenticación exclusiva
	sa := api.Group("/superadmin")
	sa.Use(middleware.AuthSuperAdminMiddleware(db, cfg))
	{
		// --- Gestión de tenants ---
		tenants := sa.Group("/tenants")
		{
			// Crear un nuevo tenant (tienda)
			tenants.POST("", tenantCtrl.Crear)

			// Listar todos los tenants con paginación y filtros
			tenants.GET("", tenantCtrl.Listar)

			// Obtener detalle de un tenant por ID
			tenants.GET("/:id", tenantCtrl.ObtenerPorID)

			// Actualizar datos de un tenant
			tenants.PUT("/:id", tenantCtrl.Actualizar)

			// Eliminar (soft delete) un tenant
			tenants.DELETE("/:id", tenantCtrl.Eliminar)
		}

		// --- Gestión de planes de suscripción ---
		planes := sa.Group("/planes")
		{
			// Crear un nuevo plan de suscripción
			planes.POST("", planCtrl.Crear)

			// Listar todos los planes disponibles
			planes.GET("", planCtrl.Listar)

			// Obtener detalle de un plan por ID
			planes.GET("/:id", planCtrl.ObtenerPorID)

			// Actualizar un plan existente
			planes.PUT("/:id", planCtrl.Actualizar)

			// Eliminar un plan
			planes.DELETE("/:id", planCtrl.Eliminar)
		}

		// --- Gestión de facturación ---
		facturacion := sa.Group("/facturacion")
		{
			// Listar todas las facturas de la plataforma
			facturacion.GET("", facturacionCtrl.Listar)

			// Marcar una factura como pagada
			facturacion.PUT("/:id/marcar-pagada", facturacionCtrl.MarcarPagada)
		}

		// --- Dashboard del superadmin ---
		dashboard := sa.Group("/dashboard")
		{
			// Resumen general de la plataforma (totales de tenants, usuarios, ingresos)
			dashboard.GET("/resumen", dashboardCtrl.Resumen)

			// Ingresos agrupados por período (mensual, semanal)
			dashboard.GET("/ingresos", dashboardCtrl.Ingresos)

			// Tenants creados por período (gráfico de crecimiento)
			dashboard.GET("/tenants-por-periodo", dashboardCtrl.TenantsPorPeriodo)

			// Distribución de tenants por plan de suscripción
			dashboard.GET("/tenants-por-plan", dashboardCtrl.TenantsPorPlan)

			// Tenants con suscripciones próximas a vencer
			dashboard.GET("/suscripciones-por-vencer", dashboardCtrl.SuscripcionesPorVencer)

			// Actividad reciente en la plataforma (últimos registros, pagos, etc.)
			dashboard.GET("/actividad-reciente", dashboardCtrl.ActividadReciente)
		}
	}
}
