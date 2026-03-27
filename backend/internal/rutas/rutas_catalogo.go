package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	serviciosTienda "github.com/shopflow/backend/internal/servicios/tienda"
)

// ConfigurarRutasCatalogo configura las rutas del módulo de catálogo.
// Incluye categorías, marcas, unidades de medida, impuestos, productos y variantes.
// Todas las rutas requieren autenticación, contexto de tenant y suscripción activa.
func ConfigurarRutasCatalogo(api *gin.RouterGroup, db *sql.DB, cfg *config.Config) {
	// Inicializar servicios del catálogo
	categoriaServicio := servicios.NuevoCategoriaServicio(db, cfg)
	marcaServicio := servicios.NuevoMarcaServicio(db, cfg)
	unidadServicio := servicios.NuevoUnidadMedidaServicio(db, cfg)
	impuestoServicio := serviciosTienda.NuevoImpuestoServicio(db, cfg)
	productoServicio := servicios.NuevoProductoServicio(db, cfg)
	varianteServicio := servicios.NuevoVarianteProductoServicio(db, cfg)

	// Inicializar controladores del catálogo
	categoriaCtrl := controladores.NuevoCategoriaController(categoriaServicio, cfg)
	marcaCtrl := controladores.NuevoMarcaController(marcaServicio, cfg)
	unidadCtrl := controladores.NuevoUnidadMedidaController(unidadServicio, cfg)
	impuestoCtrl := controladores.NuevoImpuestoController(impuestoServicio, cfg)
	productoCtrl := controladores.NuevoProductoController(productoServicio, cfg)
	varianteCtrl := controladores.NuevoVarianteProductoController(varianteServicio, cfg)

	// Middlewares base para todas las rutas del catálogo
	base := api.Group("")
	base.Use(middleware.AuthMiddleware(db, cfg))
	base.Use(middleware.TenantMiddleware(db))
	base.Use(middleware.PlanMiddleware(db))

	// --- Categorías ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	categorias := base.Group("/categorias")
	categorias.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear una nueva categoría de productos
		categorias.POST("", categoriaCtrl.Crear)

		// Listar todas las categorías del tenant
		categorias.GET("", categoriaCtrl.Listar)

		// Obtener una categoría por su ID
		categorias.GET("/:id", categoriaCtrl.ObtenerPorID)

		// Actualizar una categoría existente
		categorias.PUT("/:id", categoriaCtrl.Actualizar)

		// Eliminar (soft delete) una categoría
		categorias.DELETE("/:id", categoriaCtrl.Eliminar)
	}

	// --- Marcas ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	marcas := base.Group("/marcas")
	marcas.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear una nueva marca
		marcas.POST("", marcaCtrl.Crear)

		// Listar todas las marcas del tenant
		marcas.GET("", marcaCtrl.Listar)

		// Obtener una marca por su ID
		marcas.GET("/:id", marcaCtrl.ObtenerPorID)

		// Actualizar una marca existente
		marcas.PUT("/:id", marcaCtrl.Actualizar)

		// Eliminar (soft delete) una marca
		marcas.DELETE("/:id", marcaCtrl.Eliminar)
	}

	// --- Unidades de medida ---
	// Acceso: OWNER, ADMIN
	unidades := base.Group("/unidades-medida")
	unidades.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// Crear una nueva unidad de medida
		unidades.POST("", unidadCtrl.Crear)

		// Listar todas las unidades de medida del tenant
		unidades.GET("", unidadCtrl.Listar)

		// Obtener una unidad de medida por su ID
		unidades.GET("/:id", unidadCtrl.ObtenerPorID)

		// Actualizar una unidad de medida
		unidades.PUT("/:id", unidadCtrl.Actualizar)

		// Eliminar (soft delete) una unidad de medida
		unidades.DELETE("/:id", unidadCtrl.Eliminar)
	}

	// --- Impuestos ---
	// Acceso: OWNER, ADMIN
	impuestos := base.Group("/impuestos")
	impuestos.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// Crear un nuevo tipo de impuesto
		impuestos.POST("", impuestoCtrl.Crear)

		// Listar todos los impuestos del tenant
		impuestos.GET("", impuestoCtrl.Listar)

		// Obtener un impuesto por su ID
		impuestos.GET("/:id", impuestoCtrl.ObtenerPorID)

		// Actualizar un impuesto existente
		impuestos.PUT("/:id", impuestoCtrl.Actualizar)

		// Eliminar (soft delete) un impuesto
		impuestos.DELETE("/:id", impuestoCtrl.Eliminar)
	}

	// --- Productos ---
	// Lectura: OWNER, ADMIN, ALMACENERO, VENDEDOR
	// Escritura: OWNER, ADMIN, ALMACENERO
	productosLectura := base.Group("/productos")
	productosLectura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO", "VENDEDOR"))
	{
		// Listar todos los productos del tenant con paginación y filtros
		productosLectura.GET("", productoCtrl.Listar)

		// Obtener detalle completo de un producto por su ID
		productosLectura.GET("/:id", productoCtrl.ObtenerPorID)
	}

	productosEscritura := base.Group("/productos")
	productosEscritura.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear un nuevo producto
		productosEscritura.POST("", productoCtrl.Crear)

		// Actualizar un producto existente
		productosEscritura.PUT("/:id", productoCtrl.Actualizar)

		// Eliminar (soft delete) un producto
		productosEscritura.DELETE("/:id", productoCtrl.Eliminar)
	}

	// --- Variantes de productos ---
	// Acceso: OWNER, ADMIN, ALMACENERO
	variantes := base.Group("/productos/:id/variantes")
	variantes.Use(middleware.RoleMiddleware("OWNER", "ADMIN", "ALMACENERO"))
	{
		// Crear una nueva variante para un producto
		variantes.POST("", varianteCtrl.Crear)

		// Listar todas las variantes de un producto
		variantes.GET("", varianteCtrl.ListarPorProducto)

		// Obtener una variante específica por su ID
		variantes.GET("/:varianteId", varianteCtrl.ObtenerPorID)

		// Actualizar una variante existente
		variantes.PUT("/:varianteId", varianteCtrl.Actualizar)

		// Eliminar (soft delete) una variante
		variantes.DELETE("/:varianteId", varianteCtrl.Eliminar)
	}
}
