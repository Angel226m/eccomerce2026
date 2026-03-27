package superadmin

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	servicios "github.com/shopflow/backend/internal/servicios/plataforma"
	"github.com/shopflow/backend/internal/utils"
)

// PlanController maneja los endpoints de gestion de planes de suscripcion
// desde el panel del superadministrador.
// Permite la administracion completa del ciclo de vida de los planes.
type PlanController struct {
	servicio *servicios.PlanServicio
	cfg      *config.Config
}

// NuevoPlanController crea una nueva instancia del controlador de planes
func NuevoPlanController(servicio *servicios.PlanServicio, cfg *config.Config) *PlanController {
	return &PlanController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/superadmin/planes
// Registra un nuevo plan de suscripcion con sus limites y precios
func (ctrl *PlanController) Crear(c *gin.Context) {
	var req entidades.NuevoPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de plan invalidos", err)
		return
	}

	// Construir entidad del plan a partir del request
	plan := &entidades.Plan{
		Nombre:        req.Nombre,
		Descripcion:   req.Descripcion,
		PrecioMensual: req.PrecioMensual,
		PrecioAnual:   req.PrecioAnual,
		MaxUsuarios:   req.MaxUsuarios,
		MaxProductos:  req.MaxProductos,
		MaxSedes:      req.MaxSedes,
		Activo:        true,
	}

	if err := ctrl.servicio.Crear(plan); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Plan creado exitosamente", plan)
}

// ObtenerPorID maneja GET /api/superadmin/planes/:id
// Obtiene el detalle de un plan de suscripcion por su ID
func (ctrl *PlanController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de plan invalido", err)
		return
	}

	plan, err := ctrl.servicio.ObtenerPorID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Plan no encontrado")
		return
	}

	utils.SuccessResponse(c, "Plan obtenido exitosamente", plan)
}

// Listar maneja GET /api/superadmin/planes
// Lista todos los planes de suscripcion de la plataforma.
// Acepta parametro 'solo_activos' para filtrar planes activos.
func (ctrl *PlanController) Listar(c *gin.Context) {
	soloActivos := c.Query("solo_activos") == "true"

	planes, err := ctrl.servicio.Listar(soloActivos)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar planes")
		return
	}

	utils.SuccessResponse(c, "Planes obtenidos exitosamente", planes)
}

// Actualizar maneja PUT /api/superadmin/planes/:id
// Actualiza los datos de un plan existente
func (ctrl *PlanController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de plan invalido", err)
		return
	}

	var req entidades.ActualizarPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	// Obtener el plan actual para aplicar cambios parciales
	plan, err := ctrl.servicio.ObtenerPorID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Plan no encontrado")
		return
	}

	// Aplicar solo los campos enviados en el request
	if req.Nombre != nil {
		plan.Nombre = *req.Nombre
	}
	if req.Descripcion != nil {
		plan.Descripcion = *req.Descripcion
	}
	if req.PrecioMensual != nil {
		plan.PrecioMensual = *req.PrecioMensual
	}
	if req.PrecioAnual != nil {
		plan.PrecioAnual = req.PrecioAnual
	}
	if req.Activo != nil {
		plan.Activo = *req.Activo
	}

	if err := ctrl.servicio.Actualizar(plan); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Plan actualizado exitosamente", plan)
}

// Eliminar maneja DELETE /api/superadmin/planes/:id
// Desactiva un plan de suscripcion (no se elimina fisicamente).
// Los tenants con este plan no se ven afectados hasta la siguiente renovacion.
func (ctrl *PlanController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de plan invalido", err)
		return
	}

	// Obtener el plan y desactivarlo
	plan, err := ctrl.servicio.ObtenerPorID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Plan no encontrado")
		return
	}

	plan.Activo = false
	if err := ctrl.servicio.Actualizar(plan); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Plan desactivado exitosamente", nil)
}
