package tienda

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/tienda"
)

// ImpuestoRepositorio gestiona el acceso a datos de los impuestos
// configurados por cada tenant (IGV, ISC, etc.)
type ImpuestoRepositorio struct {
	db *sql.DB
}

// NuevoImpuestoRepositorio crea una nueva instancia de ImpuestoRepositorio
func NuevoImpuestoRepositorio(db *sql.DB) *ImpuestoRepositorio {
	return &ImpuestoRepositorio{db: db}
}

// Crear inserta un nuevo impuesto en la base de datos
func (r *ImpuestoRepositorio) Crear(imp *entidades.Impuesto) error {
	query := `
		INSERT INTO impuestos (
			tenant_id, nombre, codigo, porcentaje, es_default, activo
		) VALUES (
			$1, $2, $3, $4, $5, $6
		) RETURNING id`

	return r.db.QueryRow(
		query,
		imp.TenantID, imp.Nombre, imp.Codigo,
		imp.Porcentaje, imp.EsDefault, imp.Activo,
	).Scan(&imp.ID)
}

// ObtenerPorID busca un impuesto por su identificador, filtrando por tenant
func (r *ImpuestoRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.Impuesto, error) {
	query := `
		SELECT id, tenant_id, nombre, codigo, porcentaje, es_default, activo
		FROM impuestos
		WHERE id = $1 AND tenant_id = $2`

	imp := &entidades.Impuesto{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&imp.ID, &imp.TenantID, &imp.Nombre, &imp.Codigo,
		&imp.Porcentaje, &imp.EsDefault, &imp.Activo,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("impuesto con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener impuesto: %w", err)
	}
	return imp, nil
}

// Listar devuelve todos los impuestos de un tenant.
// Si soloActivos es true, filtra unicamente los impuestos activos.
func (r *ImpuestoRepositorio) Listar(tenantID string, soloActivos bool) ([]entidades.Impuesto, error) {
	query := `
		SELECT id, tenant_id, nombre, codigo, porcentaje, es_default, activo
		FROM impuestos
		WHERE tenant_id = $1`

	// Filtrar solo los activos si es necesario
	if soloActivos {
		query += " AND activo = true"
	}
	query += " ORDER BY es_default DESC, nombre ASC"

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar impuestos: %w", err)
	}
	defer rows.Close()

	var impuestos []entidades.Impuesto
	for rows.Next() {
		var imp entidades.Impuesto
		if err := rows.Scan(
			&imp.ID, &imp.TenantID, &imp.Nombre, &imp.Codigo,
			&imp.Porcentaje, &imp.EsDefault, &imp.Activo,
		); err != nil {
			return nil, fmt.Errorf("error al escanear impuesto: %w", err)
		}
		impuestos = append(impuestos, imp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar impuestos: %w", err)
	}
	return impuestos, nil
}

// Actualizar modifica un impuesto existente
func (r *ImpuestoRepositorio) Actualizar(imp *entidades.Impuesto) error {
	query := `
		UPDATE impuestos SET
			nombre = $1, codigo = $2, porcentaje = $3,
			es_default = $4, activo = $5
		WHERE id = $6 AND tenant_id = $7`

	resultado, err := r.db.Exec(
		query,
		imp.Nombre, imp.Codigo, imp.Porcentaje,
		imp.EsDefault, imp.Activo, imp.ID, imp.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar impuesto: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("impuesto con id %d no encontrado", imp.ID)
	}
	return nil
}

// CambiarEstado activa o desactiva un impuesto
func (r *ImpuestoRepositorio) CambiarEstado(tenantID string, id int, activo bool) error {
	query := `UPDATE impuestos SET activo = $1 WHERE id = $2 AND tenant_id = $3`

	resultado, err := r.db.Exec(query, activo, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al cambiar estado del impuesto: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar cambio de estado: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("impuesto con id %d no encontrado", id)
	}
	return nil
}
