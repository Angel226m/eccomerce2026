package reportes

import (
	"database/sql"
	"time"

	"github.com/shopflow/backend/internal/config"
	repositorios "github.com/shopflow/backend/internal/repositorios/reportes"
)

// MetricasPlataformaServicio encapsula la logica de negocio para las metricas
// globales de la plataforma, utilizadas en el dashboard del superadmin.
type MetricasPlataformaServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.MetricasPlataformaRepositorio
}

// NuevoMetricasPlataformaServicio crea una nueva instancia de MetricasPlataformaServicio
func NuevoMetricasPlataformaServicio(db *sql.DB, cfg *config.Config) *MetricasPlataformaServicio {
	return &MetricasPlataformaServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoMetricasPlataformaRepositorio(db),
	}
}

// ObtenerResumenPlataforma devuelve el resumen general de la plataforma:
// conteo de tenants por estado, MRR y ARR
func (s *MetricasPlataformaServicio) ObtenerResumenPlataforma() (*repositorios.ResumenPlataforma, error) {
	return s.repo.ObtenerResumenPlataforma()
}

// ObtenerCrecimientoTenants devuelve el crecimiento de tenants en un periodo.
// Si no se proporcionan fechas, usa los ultimos 30 dias.
func (s *MetricasPlataformaServicio) ObtenerCrecimientoTenants(fechaInicio, fechaFin *time.Time) ([]repositorios.CrecimientoTenants, error) {
	inicio, fin := obtenerFechasPlataforma(fechaInicio, fechaFin)
	return s.repo.ObtenerCrecimientoTenants(inicio, fin)
}

// ObtenerTenantsPorPlan devuelve el conteo de tenants por plan
func (s *MetricasPlataformaServicio) ObtenerTenantsPorPlan() ([]repositorios.TenantsPorPlan, error) {
	return s.repo.ObtenerTenantsPorPlan()
}

// ObtenerIngresosGrafico devuelve los ingresos de la plataforma en un periodo.
// Si no se proporcionan fechas, usa los ultimos 30 dias.
func (s *MetricasPlataformaServicio) ObtenerIngresosGrafico(fechaInicio, fechaFin *time.Time) ([]repositorios.IngresoGrafico, error) {
	inicio, fin := obtenerFechasPlataforma(fechaInicio, fechaFin)
	return s.repo.ObtenerIngresosGrafico(inicio, fin)
}

// ObtenerChurn calcula la tasa de churn para los ultimos N meses.
// Si meses es 0, usa 12 por defecto.
func (s *MetricasPlataformaServicio) ObtenerChurn(meses int) ([]repositorios.MetricaChurn, error) {
	if meses <= 0 {
		meses = 12
	}
	return s.repo.ObtenerChurn(meses)
}

// obtenerFechasPlataforma devuelve fechas de inicio y fin.
// Si los punteros son nil, retorna los ultimos 30 dias hasta hoy.
func obtenerFechasPlataforma(fechaInicio, fechaFin *time.Time) (time.Time, time.Time) {
	ahora := time.Now()

	var inicio time.Time
	if fechaInicio != nil {
		inicio = *fechaInicio
	} else {
		// 30 dias atras
		inicio = ahora.AddDate(0, 0, -30)
		inicio = time.Date(inicio.Year(), inicio.Month(), inicio.Day(), 0, 0, 0, 0, ahora.Location())
	}

	var fin time.Time
	if fechaFin != nil {
		fin = *fechaFin
	} else {
		// Fin del dia actual
		fin = time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 0, ahora.Location())
	}

	return inicio, fin
}
