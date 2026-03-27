package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

// ProductoController maneja las rutas de gestion de productos
type ProductoController struct {
	servicio *servicios.ProductoServicio
	cfg      *config.Config
}

// NuevoProductoController crea una nueva instancia del controlador de productos
func NuevoProductoController(servicio *servicios.ProductoServicio, cfg *config.Config) *ProductoController {
	return &ProductoController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/productos
func (ctrl *ProductoController) Crear(c *gin.Context) {
	var req entidades.NuevoProductoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de producto invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	producto, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Producto creado exitosamente", producto)
}

// ObtenerPorID maneja GET /api/productos/:id
func (ctrl *ProductoController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	producto, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Producto no encontrado")
		return
	}

	utils.SuccessResponse(c, "Producto obtenido exitosamente", producto)
}

// Listar maneja GET /api/productos
func (ctrl *ProductoController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")

	// Construir filtros desde query params
	filtros := entidades.ProductoFiltros{
		Busqueda: utils.SanitizarBusqueda(c.Query("busqueda")),
		Pagina:   1,
		Cantidad: 20,
	}

	if p, err := strconv.Atoi(c.Query("pagina")); err == nil && p > 0 {
		filtros.Pagina = p
	}
	if l, err := strconv.Atoi(c.Query("limite")); err == nil && l > 0 {
		filtros.Cantidad = l
	}
	if catID, err := strconv.Atoi(c.Query("categoria_id")); err == nil {
		filtros.CategoriaID = &catID
	}
	if marcaID, err := strconv.Atoi(c.Query("marca_id")); err == nil {
		filtros.MarcaID = &marcaID
	}
	if c.Query("activos") == "true" {
		activo := true
		filtros.Activo = &activo
	}
	if c.Query("destacados") == "true" {
		destacado := true
		filtros.Destacado = &destacado
	}

	productos, total, err := ctrl.servicio.Listar(tenantID.(string), filtros)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar productos")
		return
	}

	utils.PaginatedResponse(c, "Productos obtenidos exitosamente", productos, total, filtros.Pagina, filtros.Cantidad)
}

// BuscarPorCodigoBarras maneja GET /api/productos/codigo-barras/:codigo
func (ctrl *ProductoController) BuscarPorCodigoBarras(c *gin.Context) {
	codigo := c.Param("codigo")
	if codigo == "" {
		utils.BadRequestResponse(c, "Codigo de barras requerido", nil)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	producto, err := ctrl.servicio.ObtenerPorCodigoBarras(tenantID.(string), codigo)
	if err != nil {
		utils.NotFoundResponse(c, "Producto no encontrado con ese codigo de barras")
		return
	}

	utils.SuccessResponse(c, "Producto encontrado exitosamente", producto)
}

// Actualizar maneja PUT /api/productos/:id
func (ctrl *ProductoController) Actualizar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	var req entidades.ActualizarProductoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	producto, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Producto actualizado exitosamente", producto)
}

// Eliminar maneja DELETE /api/productos/:id
func (ctrl *ProductoController) Eliminar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Producto eliminado exitosamente", nil)
}
