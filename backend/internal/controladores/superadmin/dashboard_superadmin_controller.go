package superadmin

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	servicios "github.com/shopflow/backend/internal/servicios/reportes"
	"github.com/shopflow/backend/internal/utils"
)

// DashboardSuperAdminController maneja los endpoints del dashboard
// exclusivo del superadministrador de la plataforma.
// Proporciona una vista general de tenants, ingresos y actividad reciente.
type DashboardSuperAdminController struct {
	servicio *servicios.MetricasPlataformaServicio
	cfg      *config.Config
}

// NuevoDashboardSuperAdminController crea una nueva instancia del controlador
func NuevoDashboardSuperAdminController(servicio *servicios.MetricasPlataformaServicio, cfg *config.Config) *DashboardSuperAdminController {
	return &DashboardSuperAdminController{servicio: servicio, cfg: cfg}
}

// Resumen maneja GET /api/superadmin/dashboard/resumen
// Devuelve el resumen general de la plataforma: total de tenants,
// usuarios activos, ingresos MRR y ARR
func (ctrl *DashboardSuperAdminController) Resumen(c *gin.Context) {
	data, err := ctrl.servicio.ObtenerResumenPlataforma()
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener resumen de la plataforma")
		return
	}

	utils.SuccessResponse(c, "Resumen de plataforma obtenido exitosamente", data)
}

// Ingresos maneja GET /api/superadmin/dashboard/ingresos
// Devuelve los ingresos de la plataforma agrupados por periodo
func (ctrl *DashboardSuperAdminController) Ingresos(c *gin.Context) {
	// Parsear fechas opcionales
	var fechaInicio, fechaFin *time.Time

	if fi := c.Query("fecha_inicio"); fi != "" {
		parsed, err := time.Parse("2006-01-02", fi)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_inicio invalido", err)
			return
		}
		fechaInicio = &parsed
	}

	if ff := c.Query("fecha_fin"); ff != "" {
		parsed, err := time.Parse("2006-01-02", ff)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_fin invalido", err)
			return
		}
		fechaFin = &parsed
	}

	data, err := ctrl.servicio.ObtenerIngresosGrafico(fechaInicio, fechaFin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener ingresos")
		return
	}

	utils.SuccessResponse(c, "Ingresos obtenidos exitosamente", data)
}

// TenantsPorPeriodo maneja GET /api/superadmin/dashboard/tenants-por-periodo
// Devuelve el crecimiento de tenants registrados por periodo
func (ctrl *DashboardSuperAdminController) TenantsPorPeriodo(c *gin.Context) {
	// Parsear fechas opcionales
	var fechaInicio, fechaFin *time.Time

	if fi := c.Query("fecha_inicio"); fi != "" {
		parsed, err := time.Parse("2006-01-02", fi)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_inicio invalido", err)
			return
		}
		fechaInicio = &parsed
	}

	if ff := c.Query("fecha_fin"); ff != "" {
		parsed, err := time.Parse("2006-01-02", ff)
		if err != nil {
			utils.BadRequestResponse(c, "Formato de fecha_fin invalido", err)
			return
		}
		fechaFin = &parsed
	}

	data, err := ctrl.servicio.ObtenerCrecimientoTenants(fechaInicio, fechaFin)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener tenants por periodo")
		return
	}

	utils.SuccessResponse(c, "Tenants por periodo obtenidos exitosamente", data)
}

// TenantsPorPlan maneja GET /api/superadmin/dashboard/tenants-por-plan
// Devuelve la distribucion de tenants activos por plan de suscripcion
func (ctrl *DashboardSuperAdminController) TenantsPorPlan(c *gin.Context) {
	data, err := ctrl.servicio.ObtenerTenantsPorPlan()
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener tenants por plan")
		return
	}

	utils.SuccessResponse(c, "Tenants por plan obtenidos exitosamente", data)
}

// SuscripcionesPorVencer maneja GET /api/superadmin/dashboard/suscripciones-por-vencer
// Devuelve la lista de tenants cuyas suscripciones estan proximas a vencer.
// Calcula la tasa de churn de los ultimos 3 meses como referencia.
func (ctrl *DashboardSuperAdminController) SuscripcionesPorVencer(c *gin.Context) {
	data, err := ctrl.servicio.ObtenerChurn(3)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener suscripciones por vencer")
		return
	}

	utils.SuccessResponse(c, "Suscripciones por vencer obtenidas exitosamente", data)
}

// ActividadReciente maneja GET /api/superadmin/dashboard/actividad-reciente
// Devuelve los ultimos tenants registrados y la actividad reciente de la plataforma
func (ctrl *DashboardSuperAdminController) ActividadReciente(c *gin.Context) {
	// Obtener crecimiento reciente como indicador de actividad
	ahora := time.Now()
	hace7Dias := ahora.AddDate(0, 0, -7)

	data, err := ctrl.servicio.ObtenerCrecimientoTenants(&hace7Dias, &ahora)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al obtener actividad reciente")
		return
	}

	utils.SuccessResponse(c, "Actividad reciente obtenida exitosamente", data)
}
