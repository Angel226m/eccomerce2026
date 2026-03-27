package reportes

import (
	"database/sql"
	"fmt"
	"time"
)

// === Tipos de respuesta para las metricas de la plataforma (superadmin) ===

// ResumenPlataforma contiene las metricas principales de la plataforma
type ResumenPlataforma struct {
	TenantsActivos    int64   `json:"tenants_activos"`
	TenantsTrial      int64   `json:"tenants_trial"`
	TenantsSuspendidos int64  `json:"tenants_suspendidos"`
	TenantsCancelados int64   `json:"tenants_cancelados"`
	TenantsTotal      int64   `json:"tenants_total"`
	MRR               float64 `json:"mrr"`
	ARR               float64 `json:"arr"`
}

// CrecimientoTenants representa el crecimiento de tenants en un periodo
type CrecimientoTenants struct {
	Fecha string `json:"fecha"`
	Nuevos int64 `json:"nuevos"`
	Total  int64 `json:"total"`
}

// TenantsPorPlan agrupa los tenants por plan de suscripcion
type TenantsPorPlan struct {
	PlanID   int    `json:"plan_id"`
	Plan     string `json:"plan"`
	Cantidad int64  `json:"cantidad"`
}

// IngresoGrafico representa un punto de ingresos en el grafico del superadmin
type IngresoGrafico struct {
	Fecha string  `json:"fecha"`
	Monto float64 `json:"monto"`
}

// MetricaChurn contiene la tasa de cancelacion mensual
type MetricaChurn struct {
	Mes            string  `json:"mes"`
	TenantsInicio  int64   `json:"tenants_inicio"`
	TenantsPerdidos int64  `json:"tenants_perdidos"`
	TasaChurn      float64 `json:"tasa_churn"`
}

// === Repositorio ===

// MetricasPlataformaRepositorio gestiona las consultas de metricas
// globales de la plataforma para el dashboard del superadmin
type MetricasPlataformaRepositorio struct {
	db *sql.DB
}

// NuevoMetricasPlataformaRepositorio crea una nueva instancia de MetricasPlataformaRepositorio
func NuevoMetricasPlataformaRepositorio(db *sql.DB) *MetricasPlataformaRepositorio {
	return &MetricasPlataformaRepositorio{db: db}
}

// ObtenerResumenPlataforma devuelve un resumen general de la plataforma:
// conteo de tenants por estado, MRR (Monthly Recurring Revenue) y ARR (Annual Recurring Revenue)
func (r *MetricasPlataformaRepositorio) ObtenerResumenPlataforma() (*ResumenPlataforma, error) {
	resumen := &ResumenPlataforma{}

	// Conteo de tenants por estado
	estadoQuery := `
		SELECT
			COALESCE(SUM(CASE WHEN estado = 'activo' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'trial' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'suspendido' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'cancelado' THEN 1 ELSE 0 END), 0),
			COUNT(*)
		FROM tenants`

	err := r.db.QueryRow(estadoQuery).Scan(
		&resumen.TenantsActivos,
		&resumen.TenantsTrial,
		&resumen.TenantsSuspendidos,
		&resumen.TenantsCancelados,
		&resumen.TenantsTotal,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener conteo de tenants: %w", err)
	}

	// Calcular MRR sumando el precio mensual de todas las suscripciones activas
	mrrQuery := `
		SELECT COALESCE(SUM(
			CASE
				WHEN s.tipo_facturacion = 'anual' AND p.precio_anual IS NOT NULL
					THEN p.precio_anual / 12
				ELSE p.precio_mensual
			END
		), 0)
		FROM suscripciones s
		JOIN planes p ON p.id = s.plan_id
		WHERE s.estado = 'activa'`

	err = r.db.QueryRow(mrrQuery).Scan(&resumen.MRR)
	if err != nil {
		return nil, fmt.Errorf("error al calcular MRR: %w", err)
	}

	// ARR = MRR * 12
	resumen.ARR = resumen.MRR * 12

	return resumen, nil
}

// ObtenerCrecimientoTenants devuelve el numero de nuevos tenants por dia
// junto con el total acumulado en un periodo
func (r *MetricasPlataformaRepositorio) ObtenerCrecimientoTenants(fechaInicio, fechaFin time.Time) ([]CrecimientoTenants, error) {
	query := `
		WITH nuevos_por_dia AS (
			SELECT DATE(created_at) AS fecha,
				   COUNT(*) AS nuevos
			FROM tenants
			WHERE created_at >= $1 AND created_at <= $2
			GROUP BY DATE(created_at)
		),
		acumulado AS (
			SELECT fecha, nuevos,
				   SUM(nuevos) OVER (ORDER BY fecha) +
				   (SELECT COUNT(*) FROM tenants WHERE created_at < $1) AS total
			FROM nuevos_por_dia
		)
		SELECT fecha, nuevos, total
		FROM acumulado
		ORDER BY fecha ASC`

	rows, err := r.db.Query(query, fechaInicio, fechaFin)
	if err != nil {
		return nil, fmt.Errorf("error al obtener crecimiento de tenants: %w", err)
	}
	defer rows.Close()

	var datos []CrecimientoTenants
	for rows.Next() {
		var d CrecimientoTenants
		var fecha time.Time
		if err := rows.Scan(&fecha, &d.Nuevos, &d.Total); err != nil {
			return nil, fmt.Errorf("error al escanear crecimiento: %w", err)
		}
		d.Fecha = fecha.Format("2006-01-02")
		datos = append(datos, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar crecimiento: %w", err)
	}
	return datos, nil
}

// ObtenerTenantsPorPlan devuelve el conteo de tenants agrupados por plan de suscripcion
func (r *MetricasPlataformaRepositorio) ObtenerTenantsPorPlan() ([]TenantsPorPlan, error) {
	query := `
		SELECT p.id, p.nombre, COUNT(s.tenant_id)
		FROM planes p
		LEFT JOIN suscripciones s ON s.plan_id = p.id AND s.estado IN ('activa', 'trial')
		WHERE p.activo = true
		GROUP BY p.id, p.nombre
		ORDER BY COUNT(s.tenant_id) DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener tenants por plan: %w", err)
	}
	defer rows.Close()

	var datos []TenantsPorPlan
	for rows.Next() {
		var d TenantsPorPlan
		if err := rows.Scan(&d.PlanID, &d.Plan, &d.Cantidad); err != nil {
			return nil, fmt.Errorf("error al escanear tenants por plan: %w", err)
		}
		datos = append(datos, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar tenants por plan: %w", err)
	}
	return datos, nil
}

// ObtenerIngresosGrafico devuelve los ingresos de la plataforma agrupados por dia
// basado en las facturas pagadas
func (r *MetricasPlataformaRepositorio) ObtenerIngresosGrafico(fechaInicio, fechaFin time.Time) ([]IngresoGrafico, error) {
	query := `
		SELECT DATE(fecha_pago) AS fecha,
			   COALESCE(SUM(monto), 0)
		FROM facturas_plataforma
		WHERE estado = 'pagada'
		  AND fecha_pago >= $1 AND fecha_pago <= $2
		GROUP BY DATE(fecha_pago)
		ORDER BY fecha ASC`

	rows, err := r.db.Query(query, fechaInicio, fechaFin)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ingresos para grafico: %w", err)
	}
	defer rows.Close()

	var ingresos []IngresoGrafico
	for rows.Next() {
		var ig IngresoGrafico
		var fecha time.Time
		if err := rows.Scan(&fecha, &ig.Monto); err != nil {
			return nil, fmt.Errorf("error al escanear ingreso: %w", err)
		}
		ig.Fecha = fecha.Format("2006-01-02")
		ingresos = append(ingresos, ig)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar ingresos: %w", err)
	}
	return ingresos, nil
}

// ObtenerChurn calcula la tasa de churn (cancelacion) mensual para los ultimos N meses.
// Churn = tenants que se cancelaron en el mes / tenants activos al inicio del mes * 100
func (r *MetricasPlataformaRepositorio) ObtenerChurn(meses int) ([]MetricaChurn, error) {
	query := `
		WITH meses AS (
			SELECT generate_series(
				DATE_TRUNC('month', NOW()) - ($1 || ' months')::interval,
				DATE_TRUNC('month', NOW()),
				'1 month'::interval
			) AS inicio_mes
		),
		metricas AS (
			SELECT
				m.inicio_mes,
				(SELECT COUNT(*) FROM tenants
				 WHERE created_at < m.inicio_mes
				   AND (estado != 'cancelado' OR updated_at >= m.inicio_mes)
				) AS tenants_inicio,
				(SELECT COUNT(*) FROM tenants
				 WHERE estado = 'cancelado'
				   AND updated_at >= m.inicio_mes
				   AND updated_at < m.inicio_mes + '1 month'::interval
				) AS perdidos
			FROM meses m
		)
		SELECT TO_CHAR(inicio_mes, 'YYYY-MM') AS mes,
			   tenants_inicio,
			   perdidos,
			   CASE WHEN tenants_inicio > 0
					THEN (perdidos::float / tenants_inicio) * 100
					ELSE 0
			   END AS tasa_churn
		FROM metricas
		ORDER BY inicio_mes ASC`

	rows, err := r.db.Query(query, meses)
	if err != nil {
		return nil, fmt.Errorf("error al calcular churn: %w", err)
	}
	defer rows.Close()

	var datos []MetricaChurn
	for rows.Next() {
		var d MetricaChurn
		if err := rows.Scan(&d.Mes, &d.TenantsInicio, &d.TenantsPerdidos, &d.TasaChurn); err != nil {
			return nil, fmt.Errorf("error al escanear metrica de churn: %w", err)
		}
		datos = append(datos, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar metricas de churn: %w", err)
	}
	return datos, nil
}
