package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

// UnidadMedidaController maneja las rutas de gestion de unidades de medida
type UnidadMedidaController struct {
	servicio *servicios.UnidadMedidaServicio
	cfg      *config.Config
}

// NuevoUnidadMedidaController crea una nueva instancia del controlador de unidades de medida
func NuevoUnidadMedidaController(servicio *servicios.UnidadMedidaServicio, cfg *config.Config) *UnidadMedidaController {
	return &UnidadMedidaController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/unidades-medida
func (ctrl *UnidadMedidaController) Crear(c *gin.Context) {
	var req entidades.NuevaUnidadMedidaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de unidad de medida invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	unidad, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Unidad de medida creada exitosamente", unidad)
}

// ObtenerPorID maneja GET /api/unidades-medida/:id
func (ctrl *UnidadMedidaController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de unidad de medida invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	unidad, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Unidad de medida no encontrada")
		return
	}

	utils.SuccessResponse(c, "Unidad de medida obtenida exitosamente", unidad)
}

// Listar maneja GET /api/unidades-medida
func (ctrl *UnidadMedidaController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	unidades, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar unidades de medida")
		return
	}

	utils.PaginatedResponse(c, "Unidades de medida obtenidas exitosamente", unidades, total, pagina, limite)
}

// Actualizar maneja PUT /api/unidades-medida/:id
func (ctrl *UnidadMedidaController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de unidad de medida invalido", err)
		return
	}

	var req entidades.ActualizarUnidadMedidaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	unidad, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Unidad de medida actualizada exitosamente", unidad)
}

// Eliminar maneja DELETE /api/unidades-medida/:id
func (ctrl *UnidadMedidaController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de unidad de medida invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Unidad de medida eliminada exitosamente", nil)
}
