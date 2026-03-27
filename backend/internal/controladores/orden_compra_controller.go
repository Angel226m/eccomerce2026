package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	servicios "github.com/shopflow/backend/internal/servicios/inventario"
	"github.com/shopflow/backend/internal/utils"
)

// OrdenCompraController maneja las rutas de gestion de ordenes de compra
type OrdenCompraController struct {
	servicio *servicios.OrdenCompraServicio
	cfg      *config.Config
}

// NuevoOrdenCompraController crea una nueva instancia del controlador de ordenes de compra
func NuevoOrdenCompraController(servicio *servicios.OrdenCompraServicio, cfg *config.Config) *OrdenCompraController {
	return &OrdenCompraController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/ordenes-compra
func (ctrl *OrdenCompraController) Crear(c *gin.Context) {
	var req entidades.NuevaOrdenCompraRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de orden de compra invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	orden, err := ctrl.servicio.Crear(tenantID.(string), req, userID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Orden de compra creada exitosamente", orden)
}

// ObtenerPorID maneja GET /api/ordenes-compra/:id
func (ctrl *OrdenCompraController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de orden de compra invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	orden, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Orden de compra no encontrada")
		return
	}

	utils.SuccessResponse(c, "Orden de compra obtenida exitosamente", orden)
}

// Listar maneja GET /api/ordenes-compra
func (ctrl *OrdenCompraController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	ordenes, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar ordenes de compra")
		return
	}

	utils.PaginatedResponse(c, "Ordenes de compra obtenidas exitosamente", ordenes, total, pagina, limite)
}

// CambiarEstado maneja PUT /api/ordenes-compra/:id/estado
func (ctrl *OrdenCompraController) CambiarEstado(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de orden de compra invalido", err)
		return
	}

	var req entidades.CambiarEstadoOrdenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de estado invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	err = ctrl.servicio.CambiarEstado(tenantID.(string), id, req, userID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Estado de orden actualizado exitosamente", nil)
}
