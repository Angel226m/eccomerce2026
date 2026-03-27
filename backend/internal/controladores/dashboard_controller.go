package controladores

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	servicios "github.com/shopflow/backend/internal/servicios/reportes"
	"github.com/shopflow/backend/internal/utils"
)

// DashboardController maneja los endpoints del dashboard de tenant.
// Proporciona metricas de ventas, productos, clientes y pedidos
// filtradas por periodo y sede.
type DashboardController struct {
	servicio *servicios.DashboardServicio
	cfg      *config.Config
}

// NuevoDashboardController crea una nueva instancia del controlador de dashboard
func NuevoDashboardController(servicio *servicios.DashboardServicio, cfg *config.Config) *DashboardController {
	return &DashboardController{servicio: servicio, cfg: cfg}
}

// extraerParametrosPeriodo extrae y valida los parametros comunes de periodo
// desde el query string: periodo, fecha_inicio, fecha_fin, sede_id
func (ctrl *DashboardController) extraerParametrosPeriodo(c *gin.Context) (tenantID string, sedeID *int, err error) {
	tid, _ := c.Get("tenant_id")
	tenantID = tid.(string)

	// Extraer sede_id opcional del query string
	sedeIDStr := c.Query("sede_id")
	if sedeIDStr != "" {
		id := 0
		fmt.Sscanf(sedeIDStr, "%d", &id)
		if id > 0 {
			sedeID = &id
		}
	}

	return tenantID, sedeID, nil
}

// extraerFechasPeriodo parsea el periodo y calcula las fechas de inicio y fin
func (ctrl *DashboardController) extraerFechasPeriodo(c *gin.Context) (inicio, fin interface{}, err error) {
	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	i, f, e := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if e != nil {
		return nil, nil, e
	}
	return i, f, nil
}

// Resumen maneja GET /api/dashboard/resumen
// Devuelve las metricas principales del dashboard: total de ventas,
// numero de transacciones, ticket promedio y comparativa con periodo anterior
func (ctrl *DashboardController) Resumen(c *gin.Context) {
	tenantID, sedeID, err := ctrl.extraerParametrosPeriodo(c)
	if err != nil {
		utils.BadRequestResponse(c, "Parametros invalidos", err)
		return
	}

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerResumen(tenantID, sedeID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener resumen del dashboard")
		return
	}

	utils.SuccessResponse(c, "Resumen obtenido exitosamente", data)
}

// VentasGrafico maneja GET /api/dashboard/ventas-grafico
// Devuelve datos para el grafico de ventas agrupados por dia dentro del periodo
func (ctrl *DashboardController) VentasGrafico(c *gin.Context) {
	tenantID, sedeID, err := ctrl.extraerParametrosPeriodo(c)
	if err != nil {
		utils.BadRequestResponse(c, "Parametros invalidos", err)
		return
	}

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerVentasGrafico(tenantID, sedeID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener grafico de ventas")
		return
	}

	utils.SuccessResponse(c, "Grafico de ventas obtenido exitosamente", data)
}

// VentasPorHora maneja GET /api/dashboard/ventas-por-hora
// Devuelve la distribucion de ventas agrupadas por hora del dia
func (ctrl *DashboardController) VentasPorHora(c *gin.Context) {
	tenantID, sedeID, err := ctrl.extraerParametrosPeriodo(c)
	if err != nil {
		utils.BadRequestResponse(c, "Parametros invalidos", err)
		return
	}

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerVentasPorHora(tenantID, sedeID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener ventas por hora")
		return
	}

	utils.SuccessResponse(c, "Ventas por hora obtenidas exitosamente", data)
}

// VentasPorMetodoPago maneja GET /api/dashboard/ventas-por-metodo-pago
// Devuelve la distribucion de ventas por metodo de pago (efectivo, yape, etc.)
func (ctrl *DashboardController) VentasPorMetodoPago(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerVentasPorMetodoPago(tenantID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener ventas por metodo de pago")
		return
	}

	utils.SuccessResponse(c, "Ventas por metodo de pago obtenidas exitosamente", data)
}

// VentasPorCategoria maneja GET /api/dashboard/ventas-por-categoria
// Devuelve la distribucion de ventas por categoria de producto
func (ctrl *DashboardController) VentasPorCategoria(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerVentasPorCategoria(tenantID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener ventas por categoria")
		return
	}

	utils.SuccessResponse(c, "Ventas por categoria obtenidas exitosamente", data)
}

// ProductosMasVendidos maneja GET /api/dashboard/productos-mas-vendidos
// Devuelve el ranking de productos mas vendidos en el periodo indicado.
// Acepta parametro 'limite' (default 10)
func (ctrl *DashboardController) ProductosMasVendidos(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	// Extraer limite opcional, por defecto 10
	limite := 10
	if l := c.Query("limite"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limite = val
		}
	}

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerProductosMasVendidos(tenantID, limite, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener productos mas vendidos")
		return
	}

	utils.SuccessResponse(c, "Productos mas vendidos obtenidos exitosamente", data)
}

// ProductosStockCritico maneja GET /api/dashboard/productos-stock-critico
// Devuelve los productos cuyo stock actual esta por debajo del minimo configurado
func (ctrl *DashboardController) ProductosStockCritico(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	data, err := ctrl.servicio.ObtenerProductosStockCritico(tenantID)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener productos con stock critico")
		return
	}

	utils.SuccessResponse(c, "Productos con stock critico obtenidos exitosamente", data)
}

// ProductosSinMovimiento maneja GET /api/dashboard/productos-sin-movimiento
// Devuelve los productos que no han tenido movimiento de inventario reciente
func (ctrl *DashboardController) ProductosSinMovimiento(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	data, err := ctrl.servicio.ObtenerProductosSinMovimiento(tenantID)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener productos sin movimiento")
		return
	}

	utils.SuccessResponse(c, "Productos sin movimiento obtenidos exitosamente", data)
}

// ClientesTop maneja GET /api/dashboard/clientes-top
// Devuelve los clientes con mayor volumen de compras.
// Acepta parametro 'limite' (default 10)
func (ctrl *DashboardController) ClientesTop(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	// Extraer limite opcional, por defecto 10
	limite := 10
	if l := c.Query("limite"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limite = val
		}
	}

	data, err := ctrl.servicio.ObtenerClientesTop(tenantID, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener clientes top")
		return
	}

	utils.SuccessResponse(c, "Clientes top obtenidos exitosamente", data)
}

// ClientesNuevosVsRecurrentes maneja GET /api/dashboard/clientes-nuevos-vs-recurrentes
// Compara la cantidad de clientes nuevos versus recurrentes en el periodo
func (ctrl *DashboardController) ClientesNuevosVsRecurrentes(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerNuevosVsRecurrentes(tenantID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener comparativa de clientes")
		return
	}

	utils.SuccessResponse(c, "Comparativa de clientes obtenida exitosamente", data)
}

// PedidosResumen maneja GET /api/dashboard/pedidos-resumen
// Devuelve el conteo de pedidos agrupados por estado (pendiente, confirmado, etc.)
func (ctrl *DashboardController) PedidosResumen(c *gin.Context) {
	tenantID, sedeID, err := ctrl.extraerParametrosPeriodo(c)
	if err != nil {
		utils.BadRequestResponse(c, "Parametros invalidos", err)
		return
	}

	data, err := ctrl.servicio.ObtenerPedidosResumen(tenantID, sedeID)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener resumen de pedidos")
		return
	}

	utils.SuccessResponse(c, "Resumen de pedidos obtenido exitosamente", data)
}

// Comparativa maneja GET /api/dashboard/comparativa
// Compara las metricas del periodo actual con el periodo anterior
// de igual duracion (e.g. mes actual vs mes anterior)
func (ctrl *DashboardController) Comparativa(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerComparativa(tenantID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener comparativa")
		return
	}

	utils.SuccessResponse(c, "Comparativa obtenida exitosamente", data)
}

// MapaCalorVentas maneja GET /api/dashboard/mapa-calor-ventas
// Devuelve datos para el mapa de calor de ventas por dia de la semana y hora
func (ctrl *DashboardController) MapaCalorVentas(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tenantID := tid.(string)

	periodo := c.DefaultQuery("periodo", "mes")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")

	inicio, fin, err := utils.ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin)
	if err != nil {
		utils.BadRequestResponse(c, "Periodo invalido", err)
		return
	}

	data, err := ctrl.servicio.ObtenerMapaCalorVentas(tenantID, &inicio, &fin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener mapa de calor de ventas")
		return
	}

	utils.SuccessResponse(c, "Mapa de calor de ventas obtenido exitosamente", data)
}
