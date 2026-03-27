package superadmin

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	servicios "github.com/shopflow/backend/internal/servicios/reportes"
	"github.com/shopflow/backend/internal/utils"
)

// MetricasPlataformaController maneja los endpoints de metricas globales
// de la plataforma desde el panel del superadministrador.
// Proporciona datos agregados de tenants, ingresos y churn.
type MetricasPlataformaController struct {
	servicio *servicios.MetricasPlataformaServicio
	cfg      *config.Config
}

// NuevoMetricasPlataformaController crea una nueva instancia del controlador de metricas
func NuevoMetricasPlataformaController(servicio *servicios.MetricasPlataformaServicio, cfg *config.Config) *MetricasPlataformaController {
	return &MetricasPlataformaController{servicio: servicio, cfg: cfg}
}

// Resumen maneja GET /api/superadmin/metricas/resumen
// Devuelve el resumen general de la plataforma: total de tenants por estado,
// ingresos recurrentes mensuales (MRR) y anuales (ARR)
func (ctrl *MetricasPlataformaController) Resumen(c *gin.Context) {
	data, err := ctrl.servicio.ObtenerResumenPlataforma()
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener resumen de la plataforma")
		return
	}

	utils.SuccessResponse(c, "Resumen de plataforma obtenido exitosamente", data)
}

// TenantsCrecimiento maneja GET /api/superadmin/metricas/tenants-crecimiento
// Devuelve el crecimiento de tenants registrados por periodo.
// Acepta parametros opcionales: fecha_inicio, fecha_fin (formato YYYY-MM-DD)
func (ctrl *MetricasPlataformaController) TenantsCrecimiento(c *gin.Context) {
	// Parsear fechas opcionales del query string
	var fechaInicio, fechaFin *time.Time

	if fi := c.Query("fecha_inicio"); fi != "" {
		parsed, err := time.Parse("2006-01-02", fi)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_inicio invalido, use YYYY-MM-DD", err)
			return
		}
		fechaInicio = &parsed
	}

	if ff := c.Query("fecha_fin"); ff != "" {
		parsed, err := time.Parse("2006-01-02", ff)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_fin invalido, use YYYY-MM-DD", err)
			return
		}
		fechaFin = &parsed
	}

	data, err := ctrl.servicio.ObtenerCrecimientoTenants(fechaInicio, fechaFin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener crecimiento de tenants")
		return
	}

	utils.SuccessResponse(c, "Crecimiento de tenants obtenido exitosamente", data)
}

// TenantsPorPlan maneja GET /api/superadmin/metricas/tenants-por-plan
// Devuelve la distribucion de tenants activos agrupados por plan de suscripcion
func (ctrl *MetricasPlataformaController) TenantsPorPlan(c *gin.Context) {
	data, err := ctrl.servicio.ObtenerTenantsPorPlan()
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener distribucion de tenants por plan")
		return
	}

	utils.SuccessResponse(c, "Distribucion de tenants por plan obtenida exitosamente", data)
}

// IngresosGrafico maneja GET /api/superadmin/metricas/ingresos-grafico
// Devuelve los ingresos de la plataforma agrupados por periodo para graficar.
// Acepta parametros opcionales: fecha_inicio, fecha_fin (formato YYYY-MM-DD)
func (ctrl *MetricasPlataformaController) IngresosGrafico(c *gin.Context) {
	// Parsear fechas opcionales del query string
	var fechaInicio, fechaFin *time.Time

	if fi := c.Query("fecha_inicio"); fi != "" {
		parsed, err := time.Parse("2006-01-02", fi)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_inicio invalido, use YYYY-MM-DD", err)
			return
		}
		fechaInicio = &parsed
	}

	if ff := c.Query("fecha_fin"); ff != "" {
		parsed, err := time.Parse("2006-01-02", ff)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_fin invalido, use YYYY-MM-DD", err)
			return
		}
		fechaFin = &parsed
	}

	data, err := ctrl.servicio.ObtenerIngresosGrafico(fechaInicio, fechaFin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener grafico de ingresos")
		return
	}

	utils.SuccessResponse(c, "Grafico de ingresos obtenido exitosamente", data)
}

// Churn maneja GET /api/superadmin/metricas/churn
// Calcula y devuelve la tasa de churn (cancelacion) de los ultimos N meses.
// Acepta parametro 'meses' (default 12)
func (ctrl *MetricasPlataformaController) Churn(c *gin.Context) {
	// Extraer cantidad de meses, por defecto 12
	meses := 12
	if m := c.Query("meses"); m != "" {
		if val, err := strconv.Atoi(m); err == nil && val > 0 {
			meses = val
		}
	}

	data, err := ctrl.servicio.ObtenerChurn(meses)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener tasa de churn")
		return
	}

	utils.SuccessResponse(c, "Tasa de churn obtenida exitosamente", data)
}
