package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	serviciosTienda "github.com/shopflow/backend/internal/servicios/tienda"
	serviciosVentas "github.com/shopflow/backend/internal/servicios/ventas"
)

// ConfigurarRutasVentas configura las rutas del modulo de ventas.
// Incluye ventas directas (POS), cierres de caja, metodos de pago
// y configuracion de la tienda.
// Todas las rutas requieren autenticacion, contexto de tenant y suscripcion activa.
func ConfigurarRutasVentas(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar servicios de ventas y tienda
	ventaServicio := serviciosVentas.NuevoVentaServicio(db, cfg)
	cierreCajaServicio := serviciosVentas.NuevoCierreCajaServicio(db, cfg)
	metodoPagoServicio := serviciosTienda.NuevoMetodoPagoServicio(db, cfg)
	configuracionServicio := serviciosTienda.NuevoConfiguracionServicio(db, cfg)

	// Inicializar controladores
	ventaCtrl := controladores.NuevoVentaController(ventaServicio, cfg)
	cierreCajaCtrl := controladores.NuevoCierreCajaController(cierreCajaServicio, cfg)
	metodoPagoCtrl := controladores.NuevoMetodoPagoController(metodoPagoServicio, cfg)
	configuracionCtrl := controladores.NuevoConfiguracionController(configuracionServicio, cfg)

	// Middlewares base para todas las rutas de ventas
	base := api.Group("")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))

	// --- Ventas directas (POS) ---
	// Lectura: OWNER, ADMIN, VENDEDOR
	ventasLectura := base.Group("/ventas")
	ventasLectura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Listar ventas con paginacion y filtros
		ventasLectura.GET("", ventaCtrl.Listar)

		// Obtener una venta por su ID con items y pagos
		ventasLectura.GET("/:id", ventaCtrl.ObtenerPorID)
	}

	// Escritura de ventas: OWNER, ADMIN, VENDEDOR
	ventasEscritura := base.Group("/ventas")
	ventasEscritura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Crear una venta directa desde el punto de venta (POS)
		ventasEscritura.POST("", ventaCtrl.CrearVentaDirecta)

		// Anular una venta registrando el motivo
		ventasEscritura.PUT("/:id/anular", ventaCtrl.Anular)
	}

	// --- Cierres de caja ---
	// Acceso: OWNER, ADMIN, VENDEDOR
	cierresCaja := base.Group("/cierres-caja")
	cierresCaja.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "VENDEDOR"))
	{
		// Abrir una nueva caja en la sede indicada
		cierresCaja.POST("/abrir", cierreCajaCtrl.AbrirCaja)

		// Cerrar la caja abierta del usuario con arqueo
		cierresCaja.POST("/cerrar", cierreCajaCtrl.CerrarCaja)

		// Obtener la caja actualmente abierta del usuario
		cierresCaja.GET("/abierta", cierreCajaCtrl.ObtenerCajaAbierta)

		// Listar todos los cierres de caja con paginacion
		cierresCaja.GET("", cierreCajaCtrl.Listar)

		// Obtener el detalle de un cierre de caja especifico
		cierresCaja.GET("/:id", cierreCajaCtrl.ObtenerPorID)
	}

	// --- Metodos de pago ---
	// Acceso: OWNER, ADMIN
	metodosPago := base.Group("/metodos-pago")
	metodosPago.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// Crear un nuevo metodo de pago
		metodosPago.POST("", metodoPagoCtrl.Crear)

		// Listar todos los metodos de pago del tenant
		metodosPago.GET("", metodoPagoCtrl.Listar)

		// Obtener un metodo de pago por su ID
		metodosPago.GET("/:id", metodoPagoCtrl.ObtenerPorID)

		// Actualizar un metodo de pago existente
		metodosPago.PUT("/:id", metodoPagoCtrl.Actualizar)

		// Desactivar un metodo de pago
		metodosPago.DELETE("/:id", metodoPagoCtrl.Eliminar)
	}

	// --- Configuracion de la tienda ---
	// Acceso: OWNER, ADMIN
	configuracion := base.Group("/configuracion")
	configuracion.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// Obtener la configuracion actual de la tienda
		configuracion.GET("", configuracionCtrl.ObtenerConfiguracion)

		// Actualizar la configuracion de la tienda
		configuracion.PUT("", configuracionCtrl.ActualizarConfiguracion)
	}
}
