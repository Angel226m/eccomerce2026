package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	servicios "github.com/shopflow/backend/internal/servicios/inventario"
	"github.com/shopflow/backend/internal/utils"
)

// TransferenciaStockController maneja las rutas de gestion de transferencias de stock
type TransferenciaStockController struct {
	servicio *servicios.TransferenciaStockServicio
	cfg      *config.Config
}

// NuevoTransferenciaStockController crea una nueva instancia del controlador de transferencias
func NuevoTransferenciaStockController(servicio *servicios.TransferenciaStockServicio, cfg *config.Config) *TransferenciaStockController {
	return &TransferenciaStockController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/transferencias-stock
func (ctrl *TransferenciaStockController) Crear(c *gin.Context) {
	var req entidades.NuevaTransferenciaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de transferencia invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	transferencia, err := ctrl.servicio.Crear(tenantID.(string), userID, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Transferencia de stock creada exitosamente", transferencia)
}

// ObtenerPorID maneja GET /api/transferencias-stock/:id
func (ctrl *TransferenciaStockController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de transferencia invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	transferencia, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Transferencia no encontrada")
		return
	}

	utils.SuccessResponse(c, "Transferencia obtenida exitosamente", transferencia)
}

// Listar maneja GET /api/transferencias-stock
func (ctrl *TransferenciaStockController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	transferencias, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar transferencias de stock")
		return
	}

	utils.PaginatedResponse(c, "Transferencias de stock obtenidas exitosamente", transferencias, total, pagina, limite)
}

// Actualizar maneja PUT /api/transferencias-stock/:id
func (ctrl *TransferenciaStockController) Actualizar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de transferencia invalido", err)
		return
	}

	var req entidades.NuevaTransferenciaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	transferencia, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Transferencia actualizada exitosamente", transferencia)
}

// CambiarEstado maneja PUT /api/transferencias-stock/:id/estado
func (ctrl *TransferenciaStockController) CambiarEstado(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de transferencia invalido", err)
		return
	}

	var req entidades.CambiarEstadoTransferenciaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de estado invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.CambiarEstado(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Estado de transferencia actualizado exitosamente", nil)
}

// Eliminar maneja DELETE /api/transferencias-stock/:id
func (ctrl *TransferenciaStockController) Eliminar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de transferencia invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Transferencia eliminada exitosamente", nil)
}
