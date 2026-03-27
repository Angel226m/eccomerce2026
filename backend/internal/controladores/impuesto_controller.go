package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	servicios "github.com/shopflow/backend/internal/servicios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// ImpuestoController maneja las rutas de gestion de impuestos
type ImpuestoController struct {
	servicio *servicios.ImpuestoServicio
	cfg      *config.Config
}

// NuevoImpuestoController crea una nueva instancia del controlador de impuestos
func NuevoImpuestoController(servicio *servicios.ImpuestoServicio, cfg *config.Config) *ImpuestoController {
	return &ImpuestoController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/impuestos
// Crea un nuevo impuesto dentro del tenant
func (ctrl *ImpuestoController) Crear(c *gin.Context) {
	var req entidades.NuevoImpuestoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de impuesto invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	impuesto, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Impuesto creado exitosamente", impuesto)
}

// ObtenerPorID maneja GET /api/impuestos/:id
// Obtiene un impuesto por su ID
func (ctrl *ImpuestoController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de impuesto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	impuesto, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Impuesto no encontrado")
		return
	}

	utils.SuccessResponse(c, "Impuesto obtenido exitosamente", impuesto)
}

// Listar maneja GET /api/impuestos
// Lista todos los impuestos del tenant con paginacion
func (ctrl *ImpuestoController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	impuestos, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar impuestos")
		return
	}

	utils.PaginatedResponse(c, "Impuestos obtenidos exitosamente", impuestos, total, pagina, limite)
}

// Actualizar maneja PUT /api/impuestos/:id
// Actualiza los datos de un impuesto existente
func (ctrl *ImpuestoController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de impuesto invalido", err)
		return
	}

	var req entidades.ActualizarImpuestoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	impuesto, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Impuesto actualizado exitosamente", impuesto)
}

// Eliminar maneja DELETE /api/impuestos/:id
// Realiza eliminacion logica de un impuesto (soft delete)
func (ctrl *ImpuestoController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de impuesto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Impuesto eliminado exitosamente", nil)
}
