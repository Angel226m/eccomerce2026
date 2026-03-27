package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/clientes"
	servicios "github.com/shopflow/backend/internal/servicios/clientes"
	"github.com/shopflow/backend/internal/utils"
)

// ClienteController maneja las rutas de gestion de clientes
type ClienteController struct {
	servicio *servicios.ClienteServicio
	cfg      *config.Config
}

// NuevoClienteController crea una nueva instancia del controlador de clientes
func NuevoClienteController(servicio *servicios.ClienteServicio, cfg *config.Config) *ClienteController {
	return &ClienteController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/clientes
func (ctrl *ClienteController) Crear(c *gin.Context) {
	var req entidades.NuevoClienteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de cliente invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cliente, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Cliente creado exitosamente", cliente)
}

// ObtenerPorID maneja GET /api/clientes/:id
func (ctrl *ClienteController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de cliente invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cliente, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Cliente no encontrado")
		return
	}

	utils.SuccessResponse(c, "Cliente obtenido exitosamente", cliente)
}

// Listar maneja GET /api/clientes
// Soporta parametros de busqueda: ?busqueda=nombre&activo=true
func (ctrl *ClienteController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	busqueda := utils.SanitizarBusqueda(c.Query("busqueda"))
	var activo *bool
	if c.Query("activo") == "true" {
		a := true
		activo = &a
	} else if c.Query("activo") == "false" {
		a := false
		activo = &a
	}

	clientes, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite, busqueda, activo)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar clientes")
		return
	}

	utils.PaginatedResponse(c, "Clientes obtenidos exitosamente", clientes, total, pagina, limite)
}

// ObtenerResumenCliente maneja GET /api/clientes/:id/resumen
// Devuelve estadisticas del cliente: compras, puntos, direcciones
func (ctrl *ClienteController) ObtenerResumenCliente(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de cliente invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cliente, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Cliente no encontrado")
		return
	}

	utils.SuccessResponse(c, "Resumen del cliente obtenido", cliente)
}

// BuscarPorDocumento maneja GET /api/clientes/documento/:numero
func (ctrl *ClienteController) BuscarPorDocumento(c *gin.Context) {
	numero := c.Param("numero")
	if numero == "" {
		utils.BadRequestResponse(c, "Numero de documento requerido", nil)
		return
	}

	tipoDoc := c.DefaultQuery("tipo", "DNI")
	tenantID, _ := c.Get("tenant_id")

	cliente, err := ctrl.servicio.ObtenerPorDocumento(tenantID.(string), tipoDoc, numero)
	if err != nil {
		utils.NotFoundResponse(c, "Cliente no encontrado con ese documento")
		return
	}

	utils.SuccessResponse(c, "Cliente encontrado exitosamente", cliente)
}

// Actualizar maneja PUT /api/clientes/:id
func (ctrl *ClienteController) Actualizar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de cliente invalido", err)
		return
	}

	var req entidades.ActualizarClienteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cliente, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Cliente actualizado exitosamente", cliente)
}

// Eliminar maneja DELETE /api/clientes/:id
func (ctrl *ClienteController) Eliminar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de cliente invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Cliente eliminado exitosamente", nil)
}
