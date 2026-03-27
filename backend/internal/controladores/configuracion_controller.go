package controladores

import (
	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	servicios "github.com/shopflow/backend/internal/servicios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// ConfiguracionController maneja las rutas de configuracion de la tienda.
// Permite obtener y actualizar la configuracion general del tenant
// (moneda, impuestos, notificaciones, puntos de fidelidad, etc.)
type ConfiguracionController struct {
	servicio *servicios.ConfiguracionServicio
	cfg      *config.Config
}

// NuevoConfiguracionController crea una nueva instancia del controlador de configuracion
func NuevoConfiguracionController(servicio *servicios.ConfiguracionServicio, cfg *config.Config) *ConfiguracionController {
	return &ConfiguracionController{servicio: servicio, cfg: cfg}
}

// ObtenerConfiguracion maneja GET /api/configuracion
// Devuelve la configuracion actual de la tienda del tenant autenticado.
// Los campos cifrados (correo de notificaciones) se descifran automaticamente.
func (ctrl *ConfiguracionController) ObtenerConfiguracion(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")

	configuracion, err := ctrl.servicio.ObtenerPorTenant(tenantID.(string))
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener la configuracion de la tienda")
		return
	}

	utils.SuccessResponse(c, "Configuracion obtenida exitosamente", configuracion)
}

// ActualizarConfiguracion maneja PUT /api/configuracion
// Actualiza la configuracion de la tienda del tenant autenticado.
// Solo se actualizan los campos enviados en el request (actualizacion parcial).
// El correo de notificaciones se cifra automaticamente antes de guardar.
func (ctrl *ConfiguracionController) ActualizarConfiguracion(c *gin.Context) {
	var req entidades.ActualizarConfiguracionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de configuracion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	// Obtener la configuracion actual para aplicar cambios parciales
	configuracion, err := ctrl.servicio.ObtenerPorTenant(tenantID.(string))
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener la configuracion actual")
		return
	}

	// Aplicar solo los campos que se enviaron en el request
	if req.Moneda != nil {
		configuracion.Moneda = *req.Moneda
	}
	if req.SimboloMoneda != nil {
		configuracion.SimboloMoneda = *req.SimboloMoneda
	}
	if req.FormatoFecha != nil {
		configuracion.FormatoFecha = *req.FormatoFecha
	}
	if req.ZonaHoraria != nil {
		configuracion.ZonaHoraria = *req.ZonaHoraria
	}
	if req.IGVPorcentaje != nil {
		configuracion.IGVPorcentaje = *req.IGVPorcentaje
	}
	if req.PrecioIncluyeIGV != nil {
		configuracion.PrecioIncluyeIGV = *req.PrecioIncluyeIGV
	}
	if req.PermiteVentaSinStock != nil {
		configuracion.PermiteVentaSinStock = *req.PermiteVentaSinStock
	}
	if req.RequiereClienteVenta != nil {
		configuracion.RequiereClienteVenta = *req.RequiereClienteVenta
	}
	if req.DiasDevolucion != nil {
		configuracion.DiasDevolucion = *req.DiasDevolucion
	}
	if req.MensajeTicket != nil {
		configuracion.MensajeTicket = *req.MensajeTicket
	}
	if req.CorreoNotificaciones != nil {
		configuracion.CorreoNotificaciones = *req.CorreoNotificaciones
	}
	if req.EnviarEmailVenta != nil {
		configuracion.EnviarEmailVenta = *req.EnviarEmailVenta
	}
	if req.EnviarEmailPedido != nil {
		configuracion.EnviarEmailPedido = *req.EnviarEmailPedido
	}
	if req.PuntosPorSol != nil {
		configuracion.PuntosPorSol = *req.PuntosPorSol
	}
	if req.SolesPorPunto != nil {
		configuracion.SolesPorPunto = *req.SolesPorPunto
	}

	// Guardar la configuracion actualizada (cifra correo automaticamente)
	if err := ctrl.servicio.Actualizar(configuracion); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Configuracion actualizada exitosamente", configuracion)
}
