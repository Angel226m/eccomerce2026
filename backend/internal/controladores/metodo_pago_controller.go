package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	servicios "github.com/shopflow/backend/internal/servicios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// MetodoPagoController maneja las rutas de gestion de metodos de pago
type MetodoPagoController struct {
	servicio *servicios.MetodoPagoServicio
	cfg      *config.Config
}

// NuevoMetodoPagoController crea una nueva instancia del controlador de metodos de pago
func NuevoMetodoPagoController(servicio *servicios.MetodoPagoServicio, cfg *config.Config) *MetodoPagoController {
	return &MetodoPagoController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/metodos-pago
// Crea un nuevo metodo de pago dentro del tenant
func (ctrl *MetodoPagoController) Crear(c *gin.Context) {
	var req entidades.NuevoMetodoPagoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de metodo de pago invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	metodo, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Metodo de pago creado exitosamente", metodo)
}

// ObtenerPorID maneja GET /api/metodos-pago/:id
// Obtiene un metodo de pago por su ID
func (ctrl *MetodoPagoController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de metodo de pago invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	metodo, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Metodo de pago no encontrado")
		return
	}

	utils.SuccessResponse(c, "Metodo de pago obtenido exitosamente", metodo)
}

// Listar maneja GET /api/metodos-pago
// Lista todos los metodos de pago del tenant con paginacion
func (ctrl *MetodoPagoController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	metodos, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar metodos de pago")
		return
	}

	utils.PaginatedResponse(c, "Metodos de pago obtenidos exitosamente", metodos, total, pagina, limite)
}

// Actualizar maneja PUT /api/metodos-pago/:id
// Actualiza los datos de un metodo de pago existente
func (ctrl *MetodoPagoController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de metodo de pago invalido", err)
		return
	}

	var req entidades.ActualizarMetodoPagoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	metodo, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Metodo de pago actualizado exitosamente", metodo)
}

// Eliminar maneja DELETE /api/metodos-pago/:id
// Desactiva un metodo de pago (no se elimina fisicamente)
func (ctrl *MetodoPagoController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de metodo de pago invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Metodo de pago eliminado exitosamente", nil)
}
