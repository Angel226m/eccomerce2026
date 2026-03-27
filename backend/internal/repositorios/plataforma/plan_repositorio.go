// Paquete plataforma contiene los repositorios de la capa de plataforma:
// planes, tenants, suscripciones y facturacion.
package plataforma

import (
	"database/sql"
	"fmt"
	"time"

	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
)

// PlanRepositorio gestiona el acceso a datos de los planes de suscripcion
type PlanRepositorio struct {
	db *sql.DB
}

// NuevoPlanRepositorio crea una nueva instancia de PlanRepositorio
func NuevoPlanRepositorio(db *sql.DB) *PlanRepositorio {
	return &PlanRepositorio{db: db}
}

// Crear inserta un nuevo plan en la base de datos
func (r *PlanRepositorio) Crear(p *entidades.Plan) error {
	query := `
		INSERT INTO planes (
			nombre, descripcion, precio_mensual, precio_anual,
			max_usuarios, max_productos, max_sedes, max_storage_mb,
			tiene_reportes_avanzados, tiene_websockets, tiene_api_access,
			tiene_importacion_csv, tiene_puntos_fidelidad, tiene_multi_sede,
			tiene_soporte_prioritario, tiene_facturacion_sunat,
			orden_display, es_popular, activo, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14,
			$15, $16,
			$17, $18, $19, NOW(), NOW()
		) RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		p.Nombre, p.Descripcion, p.PrecioMensual, p.PrecioAnual,
		p.MaxUsuarios, p.MaxProductos, p.MaxSedes, p.MaxStorageMB,
		p.TieneReportesAvanzados, p.TieneWebsockets, p.TieneAPIAccess,
		p.TieneImportacionCSV, p.TienePuntosFidelidad, p.TieneMultiSede,
		p.TieneSoportePrioritario, p.TieneFacturacionSunat,
		p.OrdenDisplay, p.EsPopular, p.Activo,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

// ObtenerPorID busca un plan por su identificador unico
func (r *PlanRepositorio) ObtenerPorID(id int) (*entidades.Plan, error) {
	query := `
		SELECT id, nombre, descripcion, precio_mensual, precio_anual,
			   max_usuarios, max_productos, max_sedes, max_storage_mb,
			   tiene_reportes_avanzados, tiene_websockets, tiene_api_access,
			   tiene_importacion_csv, tiene_puntos_fidelidad, tiene_multi_sede,
			   tiene_soporte_prioritario, tiene_facturacion_sunat,
			   orden_display, es_popular, activo, created_at, updated_at
		FROM planes
		WHERE id = $1`

	p := &entidades.Plan{}
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Nombre, &p.Descripcion, &p.PrecioMensual, &p.PrecioAnual,
		&p.MaxUsuarios, &p.MaxProductos, &p.MaxSedes, &p.MaxStorageMB,
		&p.TieneReportesAvanzados, &p.TieneWebsockets, &p.TieneAPIAccess,
		&p.TieneImportacionCSV, &p.TienePuntosFidelidad, &p.TieneMultiSede,
		&p.TieneSoportePrioritario, &p.TieneFacturacionSunat,
		&p.OrdenDisplay, &p.EsPopular, &p.Activo, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("plan con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener plan: %w", err)
	}
	return p, nil
}

// Listar devuelve todos los planes ordenados por orden_display.
// Si soloActivos es true, filtra unicamente los planes con activo = true.
func (r *PlanRepositorio) Listar(soloActivos bool) ([]entidades.Plan, error) {
	query := `
		SELECT id, nombre, descripcion, precio_mensual, precio_anual,
			   max_usuarios, max_productos, max_sedes, max_storage_mb,
			   tiene_reportes_avanzados, tiene_websockets, tiene_api_access,
			   tiene_importacion_csv, tiene_puntos_fidelidad, tiene_multi_sede,
			   tiene_soporte_prioritario, tiene_facturacion_sunat,
			   orden_display, es_popular, activo, created_at, updated_at
		FROM planes`

	// Agregar filtro de activos si es necesario
	if soloActivos {
		query += " WHERE activo = true"
	}
	query += " ORDER BY orden_display ASC"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al listar planes: %w", err)
	}
	defer rows.Close()

	var planes []entidades.Plan
	for rows.Next() {
		var p entidades.Plan
		if err := rows.Scan(
			&p.ID, &p.Nombre, &p.Descripcion, &p.PrecioMensual, &p.PrecioAnual,
			&p.MaxUsuarios, &p.MaxProductos, &p.MaxSedes, &p.MaxStorageMB,
			&p.TieneReportesAvanzados, &p.TieneWebsockets, &p.TieneAPIAccess,
			&p.TieneImportacionCSV, &p.TienePuntosFidelidad, &p.TieneMultiSede,
			&p.TieneSoportePrioritario, &p.TieneFacturacionSunat,
			&p.OrdenDisplay, &p.EsPopular, &p.Activo, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error al escanear plan: %w", err)
		}
		planes = append(planes, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar planes: %w", err)
	}
	return planes, nil
}

// Actualizar modifica los datos de un plan existente
func (r *PlanRepositorio) Actualizar(p *entidades.Plan) error {
	query := `
		UPDATE planes SET
			nombre = $1, descripcion = $2, precio_mensual = $3, precio_anual = $4,
			max_usuarios = $5, max_productos = $6, max_sedes = $7, max_storage_mb = $8,
			tiene_reportes_avanzados = $9, tiene_websockets = $10, tiene_api_access = $11,
			tiene_importacion_csv = $12, tiene_puntos_fidelidad = $13, tiene_multi_sede = $14,
			tiene_soporte_prioritario = $15, tiene_facturacion_sunat = $16,
			orden_display = $17, es_popular = $18, activo = $19, updated_at = NOW()
		WHERE id = $20`

	resultado, err := r.db.Exec(
		query,
		p.Nombre, p.Descripcion, p.PrecioMensual, p.PrecioAnual,
		p.MaxUsuarios, p.MaxProductos, p.MaxSedes, p.MaxStorageMB,
		p.TieneReportesAvanzados, p.TieneWebsockets, p.TieneAPIAccess,
		p.TieneImportacionCSV, p.TienePuntosFidelidad, p.TieneMultiSede,
		p.TieneSoportePrioritario, p.TieneFacturacionSunat,
		p.OrdenDisplay, p.EsPopular, p.Activo, p.ID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar plan: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("plan con id %d no encontrado", p.ID)
	}

	// Actualizar la marca de tiempo en el struct
	p.UpdatedAt = time.Now()
	return nil
}

// ListarCaracteristicas devuelve las caracteristicas asociadas a un plan
func (r *PlanRepositorio) ListarCaracteristicas(planID int) ([]entidades.CaracteristicaPlan, error) {
	query := `
		SELECT id, plan_id, descripcion, incluido, orden
		FROM caracteristicas_plan
		WHERE plan_id = $1
		ORDER BY orden ASC`

	rows, err := r.db.Query(query, planID)
	if err != nil {
		return nil, fmt.Errorf("error al listar caracteristicas del plan: %w", err)
	}
	defer rows.Close()

	var caracteristicas []entidades.CaracteristicaPlan
	for rows.Next() {
		var c entidades.CaracteristicaPlan
		if err := rows.Scan(&c.ID, &c.PlanID, &c.Descripcion, &c.Incluido, &c.Orden); err != nil {
			return nil, fmt.Errorf("error al escanear caracteristica: %w", err)
		}
		caracteristicas = append(caracteristicas, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar caracteristicas: %w", err)
	}
	return caracteristicas, nil
}
