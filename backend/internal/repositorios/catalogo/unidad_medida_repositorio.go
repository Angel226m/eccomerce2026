package catalogo

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
)

// UnidadMedidaRepositorio gestiona el acceso a datos de las unidades de medida.
// Las unidades de medida usan campo activo para control de estado (sin eliminado).
type UnidadMedidaRepositorio struct {
	db *sql.DB
}

// NuevoUnidadMedidaRepositorio crea una nueva instancia de UnidadMedidaRepositorio
func NuevoUnidadMedidaRepositorio(db *sql.DB) *UnidadMedidaRepositorio {
	return &UnidadMedidaRepositorio{db: db}
}

// Crear inserta una nueva unidad de medida en la base de datos
func (r *UnidadMedidaRepositorio) Crear(um *entidades.UnidadMedida) error {
	query := `
		INSERT INTO unidades_medida (tenant_id, nombre, abreviatura, tipo, activo)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	return r.db.QueryRow(
		query,
		um.TenantID, um.Nombre, um.Abreviatura, um.Tipo, um.Activo,
	).Scan(&um.ID)
}

// ObtenerPorID busca una unidad de medida por su identificador y tenant
func (r *UnidadMedidaRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.UnidadMedida, error) {
	query := `
		SELECT id, tenant_id, nombre, abreviatura, tipo, activo
		FROM unidades_medida
		WHERE id = $1 AND tenant_id = $2`

	um := &entidades.UnidadMedida{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&um.ID, &um.TenantID, &um.Nombre, &um.Abreviatura, &um.Tipo, &um.Activo,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("unidad de medida con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener unidad de medida: %w", err)
	}
	return um, nil
}

// Listar devuelve todas las unidades de medida de un tenant
func (r *UnidadMedidaRepositorio) Listar(tenantID string, soloActivas bool) ([]entidades.UnidadMedida, error) {
	query := `
		SELECT id, tenant_id, nombre, abreviatura, tipo, activo
		FROM unidades_medida
		WHERE tenant_id = $1`

	// Filtrar solo las activas si se solicita
	if soloActivas {
		query += " AND activo = true"
	}
	query += " ORDER BY nombre ASC"

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar unidades de medida: %w", err)
	}
	defer rows.Close()

	var unidades []entidades.UnidadMedida
	for rows.Next() {
		var um entidades.UnidadMedida
		if err := rows.Scan(
			&um.ID, &um.TenantID, &um.Nombre, &um.Abreviatura, &um.Tipo, &um.Activo,
		); err != nil {
			return nil, fmt.Errorf("error al escanear unidad de medida: %w", err)
		}
		unidades = append(unidades, um)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar unidades de medida: %w", err)
	}
	return unidades, nil
}

// Actualizar modifica los datos de una unidad de medida existente
func (r *UnidadMedidaRepositorio) Actualizar(um *entidades.UnidadMedida) error {
	query := `
		UPDATE unidades_medida SET
			nombre = $1, abreviatura = $2, tipo = $3, activo = $4
		WHERE id = $5 AND tenant_id = $6`

	resultado, err := r.db.Exec(
		query,
		um.Nombre, um.Abreviatura, um.Tipo, um.Activo, um.ID, um.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar unidad de medida: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("unidad de medida con id %d no encontrada", um.ID)
	}
	return nil
}

// CambiarEstado activa o desactiva una unidad de medida
func (r *UnidadMedidaRepositorio) CambiarEstado(tenantID string, id int, activo bool) error {
	query := `UPDATE unidades_medida SET activo = $1 WHERE id = $2 AND tenant_id = $3`

	resultado, err := r.db.Exec(query, activo, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al cambiar estado de unidad de medida: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar cambio de estado: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("unidad de medida con id %d no encontrada", id)
	}
	return nil
}
