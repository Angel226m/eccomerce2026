package superadmin

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	servicios "github.com/shopflow/backend/internal/servicios/plataforma"
	"github.com/shopflow/backend/internal/utils"
)

// FacturacionController maneja los endpoints de facturacion de la plataforma
// desde el panel del superadministrador.
// Permite listar facturas y marcarlas como pagadas.
type FacturacionController struct {
	servicio *servicios.FacturacionServicio
	cfg      *config.Config
}

// NuevoFacturacionController crea una nueva instancia del controlador de facturacion
func NuevoFacturacionController(servicio *servicios.FacturacionServicio, cfg *config.Config) *FacturacionController {
	return &FacturacionController{servicio: servicio, cfg: cfg}
}

// Listar maneja GET /api/superadmin/facturacion
// Lista todas las facturas de la plataforma con paginacion y filtros opcionales.
// Filtros disponibles: tenant_id, estado (pendiente, pagada, vencida)
func (ctrl *FacturacionController) Listar(c *gin.Context) {
	pagina, limite := utils.ValidarPaginacion(c)

	// Extraer filtros opcionales del query string
	filtros := gin.H{
		"tenant_id": c.Query("tenant_id"),
		"estado":    c.Query("estado"),
	}

	facturas, total, err := ctrl.servicio.Listar(filtros, pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar facturas de la plataforma")
		return
	}

	utils.PaginatedResponse(c, "Facturas obtenidas exitosamente", facturas, total, pagina, limite)
}

// MarcarPagada maneja PUT /api/superadmin/facturacion/:id/marcar-pagada
// Marca una factura como pagada registrando la fecha de pago.
// Este endpoint se usa cuando el pago se confirma manualmente.
func (ctrl *FacturacionController) MarcarPagada(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de factura invalido", err)
		return
	}

	err = ctrl.servicio.MarcarPagada(id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Factura marcada como pagada exitosamente", nil)
}
