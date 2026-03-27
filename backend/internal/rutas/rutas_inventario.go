package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	serviciosInventario "github.com/shopflow/backend/internal/servicios/inventario"
)

// ConfigurarRutasInventario configura las rutas del modulo de inventario.
// Incluye proveedores, ordenes de compra, movimientos de inventario
// y transferencias de stock entre sedes.
// Todas las rutas requieren autenticacion, contexto de tenant y suscripcion activa.
func ConfigurarRutasInventario(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar servicios de compras e inventario
	proveedorServicio := serviciosInventario.NuevoProveedorServicio(db, cfg)
	ordenCompraServicio := serviciosInventario.NuevoOrdenCompraServicio(db, cfg)
	movimientoServicio := serviciosInventario.NuevoMovimientoInventarioServicio(db, cfg)
	transferenciaServicio := serviciosInventario.NuevoTransferenciaStockServicio(db, cfg)

	// Inicializar controladores
	proveedorCtrl := controladores.NuevoProveedorController(proveedorServicio, cfg)
	ordenCompraCtrl := controladores.NuevoOrdenCompraController(ordenCompraServicio, cfg)
	movimientoCtrl := controladores.NuevoMovimientoInventarioController(movimientoServicio, cfg)
	transferenciaCtrl := controladores.NuevoTransferenciaStockController(transferenciaServicio, cfg)

	// Middlewares base para todas las rutas de inventario
	base := api.Group("")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))

	// --- Proveedores ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	proveedores := base.Group("/proveedores")
	proveedores.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear un nuevo proveedor
		proveedores.POST("", proveedorCtrl.Crear)

		// Listar todos los proveedores del tenant
		proveedores.GET("", proveedorCtrl.Listar)

		// Obtener un proveedor por su ID
		proveedores.GET("/:id", proveedorCtrl.ObtenerPorID)

		// Actualizar un proveedor existente
		proveedores.PUT("/:id", proveedorCtrl.Actualizar)

		// Eliminar (soft delete) un proveedor
		proveedores.DELETE("/:id", proveedorCtrl.Eliminar)
	}

	// --- Ordenes de compra ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	ordenes := base.Group("/ordenes-compra")
	ordenes.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear una nueva orden de compra con items
		ordenes.POST("", ordenCompraCtrl.Crear)

		// Listar todas las ordenes de compra del tenant
		ordenes.GET("", ordenCompraCtrl.Listar)

		// Obtener una orden de compra por su ID
		ordenes.GET("/:id", ordenCompraCtrl.ObtenerPorID)

		// Cambiar el estado de una orden (borrador -> enviada -> etc.)
		ordenes.PUT("/:id/estado", ordenCompraCtrl.CambiarEstado)
	}

	// --- Movimientos de inventario ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	movimientos := base.Group("/movimientos-inventario")
	movimientos.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Registrar un nuevo movimiento de inventario (entrada, salida, ajuste)
		movimientos.POST("", movimientoCtrl.RegistrarMovimiento)

		// Listar movimientos filtrados por fecha y otros criterios
		movimientos.GET("", movimientoCtrl.ListarPorFecha)

		// Listar movimientos de un producto especifico
		movimientos.GET("/producto/:producto_id", movimientoCtrl.ListarPorProducto)
	}

	// --- Transferencias de stock entre sedes ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	transferencias := base.Group("/transferencias-stock")
	transferencias.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear una nueva transferencia entre sedes
		transferencias.POST("", transferenciaCtrl.Crear)

		// Listar todas las transferencias del tenant
		transferencias.GET("", transferenciaCtrl.Listar)

		// Obtener una transferencia por su ID
		transferencias.GET("/:id", transferenciaCtrl.ObtenerPorID)

		// Actualizar una transferencia (solo en estado pendiente)
		transferencias.PUT("/:id", transferenciaCtrl.Actualizar)

		// Cambiar el estado de una transferencia
		transferencias.PUT("/:id/estado", transferenciaCtrl.CambiarEstado)

		// Cancelar una transferencia (solo en estado pendiente)
		transferencias.DELETE("/:id", transferenciaCtrl.Eliminar)
	}
}
