package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	servicios "github.com/shopflow/backend/internal/servicios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// SedeController maneja las rutas de gestion de sedes/sucursales
type SedeController struct {
	servicio *servicios.SedeServicio
	cfg      *config.Config
}

// NuevoSedeController crea una nueva instancia del controlador de sedes
func NuevoSedeController(servicio *servicios.SedeServicio, cfg *config.Config) *SedeController {
	return &SedeController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/sedes
// Crea una nueva sede/sucursal dentro del tenant
func (ctrl *SedeController) Crear(c *gin.Context) {
	var req entidades.NuevaSedeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de sede invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	sede, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Sede creada exitosamente", sede)
}

// ObtenerPorID maneja GET /api/sedes/:id
// Obtiene una sede por su ID dentro del tenant
func (ctrl *SedeController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de sede invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	sede, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Sede no encontrada")
		return
	}

	utils.SuccessResponse(c, "Sede obtenida exitosamente", sede)
}

// Listar maneja GET /api/sedes
// Lista todas las sedes del tenant con paginacion
func (ctrl *SedeController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	sedes, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar sedes")
		return
	}

	utils.PaginatedResponse(c, "Sedes obtenidas exitosamente", sedes, total, pagina, limite)
}

// Actualizar maneja PUT /api/sedes/:id
// Actualiza los datos de una sede existente
func (ctrl *SedeController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de sede invalido", err)
		return
	}

	var req entidades.ActualizarSedeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	sede, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Sede actualizada exitosamente", sede)
}

// Eliminar maneja DELETE /api/sedes/:id
// Realiza eliminacion logica de una sede (soft delete)
func (ctrl *SedeController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de sede invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Sede eliminada exitosamente", nil)
}
