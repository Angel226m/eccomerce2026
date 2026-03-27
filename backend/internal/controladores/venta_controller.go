package controladores

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/ventas"
	servicios "github.com/shopflow/backend/internal/servicios/ventas"
	"github.com/shopflow/backend/internal/utils"
)

// VentaController maneja las rutas de gestion de ventas
type VentaController struct {
	servicio *servicios.VentaServicio
	cfg      *config.Config
}

// NuevoVentaController crea una nueva instancia del controlador de ventas
func NuevoVentaController(servicio *servicios.VentaServicio, cfg *config.Config) *VentaController {
	return &VentaController{servicio: servicio, cfg: cfg}
}

// CrearVentaDirecta maneja POST /api/ventas
func (ctrl *VentaController) CrearVentaDirecta(c *gin.Context) {
	var req entidades.NuevaVentaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de venta invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")
	sedeID := c.GetInt("sede_id")

	venta, err := ctrl.servicio.CrearVentaDirecta(tenantID.(string), req, userID, sedeID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Venta registrada exitosamente", venta)
}

// ObtenerPorID maneja GET /api/ventas/:id
func (ctrl *VentaController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de venta invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	venta, err := ctrl.servicio.ObtenerPorID(id, tenantID.(string))
	if err != nil {
		utils.NotFoundResponse(c, "Venta no encontrada")
		return
	}

	utils.SuccessResponse(c, "Venta obtenida exitosamente", venta)
}

// Listar maneja GET /api/ventas
func (ctrl *VentaController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	var sedeID *int
	if sedeStr := c.Query("sede_id"); sedeStr != "" {
		if v, err := strconv.Atoi(sedeStr); err == nil {
			sedeID = &v
		}
	}

	var fechaInicio, fechaFin *time.Time
	if fiStr := c.Query("fecha_inicio"); fiStr != "" {
		if t, err := time.Parse("2006-01-02", fiStr); err == nil {
			fechaInicio = &t
		}
	}
	if ffStr := c.Query("fecha_fin"); ffStr != "" {
		if t, err := time.Parse("2006-01-02", ffStr); err == nil {
			fechaFin = &t
		}
	}

	ventas, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite, sedeID, fechaInicio, fechaFin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar ventas")
		return
	}

	utils.PaginatedResponse(c, "Ventas obtenidas exitosamente", ventas, total, pagina, limite)
}

// Anular maneja PUT /api/ventas/:id/anular
func (ctrl *VentaController) Anular(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de venta invalido", err)
		return
	}

	var req struct {
		Motivo string `json:"motivo" validate:"required,min=5"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de anulacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	err = ctrl.servicio.Anular(id, tenantID.(string), req.Motivo, userID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Venta anulada exitosamente", nil)
}
