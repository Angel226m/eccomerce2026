package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/ventas"
	servicios "github.com/shopflow/backend/internal/servicios/ventas"
	"github.com/shopflow/backend/internal/utils"
)

// CierreCajaController maneja las rutas de gestion de apertura y cierre de caja
type CierreCajaController struct {
	servicio *servicios.CierreCajaServicio
	cfg      *config.Config
}

// NuevoCierreCajaController crea una nueva instancia del controlador de cierre de caja
func NuevoCierreCajaController(servicio *servicios.CierreCajaServicio, cfg *config.Config) *CierreCajaController {
	return &CierreCajaController{servicio: servicio, cfg: cfg}
}

// AbrirCaja maneja POST /api/cierres-caja/abrir
func (ctrl *CierreCajaController) AbrirCaja(c *gin.Context) {
	var req entidades.AbrirCajaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de apertura de caja invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")
	sedeID := c.GetInt("sede_id")

	caja, err := ctrl.servicio.AbrirCaja(tenantID.(string), req, userID, sedeID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Caja abierta exitosamente", caja)
}

// CerrarCaja maneja POST /api/cierres-caja/cerrar
func (ctrl *CierreCajaController) CerrarCaja(c *gin.Context) {
	var req struct {
		CajaID              int64   `json:"caja_id" validate:"required"`
		MontoFinalDeclarado float64 `json:"monto_final_declarado" validate:"required,gte=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de cierre de caja invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cierre, err := ctrl.servicio.CerrarCaja(req.CajaID, tenantID.(string), req.MontoFinalDeclarado)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Caja cerrada exitosamente", cierre)
}

// ObtenerCajaAbierta maneja GET /api/cierres-caja/abierta
func (ctrl *CierreCajaController) ObtenerCajaAbierta(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")
	sedeID := c.GetInt("sede_id")

	caja, err := ctrl.servicio.ObtenerCajaAbierta(userID, sedeID, tenantID.(string))
	if err != nil {
		utils.NotFoundResponse(c, "No hay caja abierta para este usuario")
		return
	}

	utils.SuccessResponse(c, "Caja abierta obtenida exitosamente", caja)
}

// ObtenerPorID maneja GET /api/cierres-caja/:id
func (ctrl *CierreCajaController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de cierre de caja invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	cierre, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Cierre de caja no encontrado")
		return
	}

	utils.SuccessResponse(c, "Cierre de caja obtenido exitosamente", cierre)
}

// Listar maneja GET /api/cierres-caja
func (ctrl *CierreCajaController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	var sedeID *int
	if sid := c.Query("sede_id"); sid != "" {
		parsed, err := strconv.Atoi(sid)
		if err == nil {
			sedeID = &parsed
		}
	}

	cierres, total, err := ctrl.servicio.Listar(tenantID.(string), sedeID, pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar cierres de caja")
		return
	}

	utils.PaginatedResponse(c, "Cierres de caja obtenidos exitosamente", cierres, total, pagina, limite)
}
