package controladores

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	servicios "github.com/shopflow/backend/internal/servicios/inventario"
	"github.com/shopflow/backend/internal/utils"
)

// MovimientoInventarioController maneja las rutas de gestion de movimientos de inventario
type MovimientoInventarioController struct {
	servicio *servicios.MovimientoInventarioServicio
	cfg      *config.Config
}

// NuevoMovimientoInventarioController crea una nueva instancia del controlador de movimientos
func NuevoMovimientoInventarioController(servicio *servicios.MovimientoInventarioServicio, cfg *config.Config) *MovimientoInventarioController {
	return &MovimientoInventarioController{servicio: servicio, cfg: cfg}
}

// RegistrarMovimiento maneja POST /api/movimientos-inventario
// Registra un nuevo movimiento de inventario (entrada, salida, ajuste, etc.)
func (ctrl *MovimientoInventarioController) RegistrarMovimiento(c *gin.Context) {
	var req entidades.NuevoMovimientoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de movimiento invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	movimiento, err := ctrl.servicio.RegistrarMovimiento(tenantID.(string), req, userID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Movimiento de inventario registrado exitosamente", movimiento)
}

// ListarPorProducto maneja GET /api/movimientos-inventario/producto/:producto_id
// Lista todos los movimientos de inventario de un producto especifico
func (ctrl *MovimientoInventarioController) ListarPorProducto(c *gin.Context) {
	productoID, err := strconv.ParseInt(c.Param("producto_id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de producto invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	movimientos, total, err := ctrl.servicio.ListarPorProducto(tenantID.(string), productoID, pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar movimientos del producto")
		return
	}

	utils.PaginatedResponse(c, "Movimientos del producto obtenidos exitosamente", movimientos, total, pagina, limite)
}

// ListarPorFecha maneja GET /api/movimientos-inventario
// Lista movimientos de inventario filtrados por rango de fechas y otros criterios
// Filtros disponibles: fecha_inicio, fecha_fin
func (ctrl *MovimientoInventarioController) ListarPorFecha(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	// Parsear fechas del query string
	fechaInicio := time.Now().AddDate(0, -1, 0) // default: ultimo mes
	fechaFin := time.Now()

	if fi := c.Query("fecha_inicio"); fi != "" {
		if parsed, err := time.Parse("2006-01-02", fi); err == nil {
			fechaInicio = parsed
		}
	}
	if ff := c.Query("fecha_fin"); ff != "" {
		if parsed, err := time.Parse("2006-01-02", ff); err == nil {
			fechaFin = parsed
		}
	}

	movimientos, total, err := ctrl.servicio.ListarPorFecha(tenantID.(string), fechaInicio, fechaFin, pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar movimientos de inventario")
		return
	}

	utils.PaginatedResponse(c, "Movimientos de inventario obtenidos exitosamente", movimientos, total, pagina, limite)
}
