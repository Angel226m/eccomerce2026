package superadmin

import (
	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	servicios "github.com/shopflow/backend/internal/servicios/plataforma"
	"github.com/shopflow/backend/internal/utils"
)

// TenantController maneja los endpoints de gestion de tenants
// desde el panel del superadministrador.
// Permite crear, listar, actualizar, suspender y activar tenants.
type TenantController struct {
	servicio *servicios.TenantServicio
	cfg      *config.Config
}

// NuevoTenantController crea una nueva instancia del controlador de tenants
func NuevoTenantController(servicio *servicios.TenantServicio, cfg *config.Config) *TenantController {
	return &TenantController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/superadmin/tenants
// Registra un nuevo tenant en la plataforma con todos sus recursos iniciales:
// suscripcion trial, configuracion de tienda, sede principal y metodos de pago
func (ctrl *TenantController) Crear(c *gin.Context) {
	var req entidades.NuevoTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de tenant invalidos", err)
		return
	}

	// Construir entidad del tenant a partir del request
	tenant := &entidades.Tenant{
		Nombre:         req.Nombre,
		Slug:           req.Slug,
		RUC:            req.RUC,
		CorreoContacto: req.CorreoContacto,
		Telefono:       req.Telefono,
		Direccion:      req.Direccion,
	}

	// Crear el tenant con periodo de prueba de 14 dias
	if err := ctrl.servicio.Crear(tenant, req.PlanID, 14); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Tenant creado exitosamente", tenant)
}

// ObtenerPorID maneja GET /api/superadmin/tenants/:id
// Obtiene los datos de un tenant por su UUID con campos sensibles descifrados
func (ctrl *TenantController) ObtenerPorID(c *gin.Context) {
	id := c.Param("id")
	if !utils.ValidarUUID(id) {
		utils.BadRequestResponse(c, "ID de tenant invalido", nil)
		return
	}

	tenant, err := ctrl.servicio.ObtenerPorID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Tenant no encontrado")
		return
	}

	utils.SuccessResponse(c, "Tenant obtenido exitosamente", tenant)
}

// Listar maneja GET /api/superadmin/tenants
// Lista todos los tenants de la plataforma con paginacion y filtro por estado.
// Los campos sensibles se descifran automaticamente en la respuesta.
func (ctrl *TenantController) Listar(c *gin.Context) {
	pagina, limite := utils.ValidarPaginacion(c)
	estado := c.Query("estado")

	tenants, total, err := ctrl.servicio.Listar(pagina, limite, estado)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar tenants")
		return
	}

	utils.PaginatedResponse(c, "Tenants obtenidos exitosamente", tenants, total, pagina, limite)
}

// Actualizar maneja PUT /api/superadmin/tenants/:id
// Actualiza los datos de un tenant existente.
// Los campos sensibles se recifran automaticamente antes de guardar.
func (ctrl *TenantController) Actualizar(c *gin.Context) {
	id := c.Param("id")
	if !utils.ValidarUUID(id) {
		utils.BadRequestResponse(c, "ID de tenant invalido", nil)
		return
	}

	var req entidades.ActualizarTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	// Obtener el tenant actual para aplicar los cambios parciales
	tenant, err := ctrl.servicio.ObtenerPorID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Tenant no encontrado")
		return
	}

	// Aplicar solo los campos enviados en el request
	if req.Nombre != nil {
		tenant.Nombre = *req.Nombre
	}
	if req.RUC != nil {
		tenant.RUC = *req.RUC
	}
	if req.CorreoContacto != nil {
		tenant.CorreoContacto = *req.CorreoContacto
	}
	if req.Telefono != nil {
		tenant.Telefono = *req.Telefono
	}
	if req.Direccion != nil {
		tenant.Direccion = *req.Direccion
	}
	if req.LogoURL != nil {
		tenant.LogoURL = *req.LogoURL
	}
	if req.ColorPrimario != nil {
		tenant.ColorPrimario = *req.ColorPrimario
	}
	if req.ColorSecundario != nil {
		tenant.ColorSecundario = *req.ColorSecundario
	}
	if req.Estado != nil {
		tenant.Estado = *req.Estado
	}

	// Guardar los cambios (recifra campos sensibles automaticamente)
	if err := ctrl.servicio.Actualizar(tenant); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Tenant actualizado exitosamente", tenant)
}

// Eliminar maneja DELETE /api/superadmin/tenants/:id
// Suspende un tenant, desactivando su acceso a la plataforma.
// No realiza eliminacion fisica para preservar datos historicos.
func (ctrl *TenantController) Eliminar(c *gin.Context) {
	id := c.Param("id")
	if !utils.ValidarUUID(id) {
		utils.BadRequestResponse(c, "ID de tenant invalido", nil)
		return
	}

	if err := ctrl.servicio.Suspender(id); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Tenant suspendido exitosamente", nil)
}
