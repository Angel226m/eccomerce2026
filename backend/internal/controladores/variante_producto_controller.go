package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

// VarianteProductoController maneja las rutas de gestion de variantes de productos
type VarianteProductoController struct {
	servicio *servicios.VarianteProductoServicio
	cfg      *config.Config
}

// NuevoVarianteProductoController crea una nueva instancia del controlador de variantes
func NuevoVarianteProductoController(servicio *servicios.VarianteProductoServicio, cfg *config.Config) *VarianteProductoController {
	return &VarianteProductoController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/productos/:producto_id/variantes
func (ctrl *VarianteProductoController) Crear(c *gin.Context) {
	productoID, err := strconv.Atoi(c.Param("producto_id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	var req entidades.NuevaVarianteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de variante invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	variante, err := ctrl.servicio.Crear(tenantID.(string), productoID, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Variante creada exitosamente", variante)
}

// ObtenerPorID maneja GET /api/productos/:producto_id/variantes/:id
func (ctrl *VarianteProductoController) ObtenerPorID(c *gin.Context) {
	productoID, err := strconv.Atoi(c.Param("producto_id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de variante invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	variante, err := ctrl.servicio.ObtenerPorID(tenantID.(string), productoID, id)
	if err != nil {
		utils.NotFoundResponse(c, "Variante no encontrada")
		return
	}

	utils.SuccessResponse(c, "Variante obtenida exitosamente", variante)
}

// ListarPorProducto maneja GET /api/productos/:producto_id/variantes
func (ctrl *VarianteProductoController) ListarPorProducto(c *gin.Context) {
	productoID, err := strconv.Atoi(c.Param("producto_id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	variantes, err := ctrl.servicio.ListarPorProducto(tenantID.(string), productoID)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar variantes del producto")
		return
	}

	utils.SuccessResponse(c, "Variantes obtenidas exitosamente", variantes)
}

// Actualizar maneja PUT /api/productos/:producto_id/variantes/:id
func (ctrl *VarianteProductoController) Actualizar(c *gin.Context) {
	productoID, err := strconv.Atoi(c.Param("producto_id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de variante invalido", err)
		return
	}

	var req entidades.ActualizarVarianteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	variante, err := ctrl.servicio.Actualizar(tenantID.(string), productoID, id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Variante actualizada exitosamente", variante)
}

// Eliminar maneja DELETE /api/productos/:producto_id/variantes/:id
func (ctrl *VarianteProductoController) Eliminar(c *gin.Context) {
	productoID, err := strconv.Atoi(c.Param("producto_id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de variante invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), productoID, id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Variante eliminada exitosamente", nil)
}
