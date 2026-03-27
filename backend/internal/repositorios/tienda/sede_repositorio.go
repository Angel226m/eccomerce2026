// Paquete tienda contiene los repositorios de la capa de configuracion
// de tienda: sedes, configuracion, metodos de pago e impuestos.
package tienda

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/tienda"
)

// SedeRepositorio gestiona el acceso a datos de las sedes (sucursales) del tenant
type SedeRepositorio struct {
	db *sql.DB
}

// NuevoSedeRepositorio crea una nueva instancia de SedeRepositorio
func NuevoSedeRepositorio(db *sql.DB) *SedeRepositorio {
	return &SedeRepositorio{db: db}
}

// Crear inserta una nueva sede en la base de datos
func (r *SedeRepositorio) Crear(s *entidades.Sede) error {
	query := `
		INSERT INTO sedes (
			tenant_id, nombre, direccion, distrito, provincia,
			departamento, telefono, correo, es_principal,
			latitud, longitud, activo, eliminado, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, false, NOW(), NOW()
		) RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		s.TenantID, s.Nombre, s.Direccion, s.Distrito, s.Provincia,
		s.Departamento, s.Telefono, s.Correo, s.EsPrincipal,
		s.Latitud, s.Longitud, s.Activo,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

// ObtenerPorID busca una sede por su identificador, filtrando por tenant
func (r *SedeRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.Sede, error) {
	query := `
		SELECT id, tenant_id, nombre, direccion, distrito, provincia,
			   departamento, telefono, correo, es_principal,
			   latitud, longitud, activo, eliminado, created_at, updated_at
		FROM sedes
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	s := &entidades.Sede{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&s.ID, &s.TenantID, &s.Nombre, &s.Direccion, &s.Distrito, &s.Provincia,
		&s.Departamento, &s.Telefono, &s.Correo, &s.EsPrincipal,
		&s.Latitud, &s.Longitud, &s.Activo, &s.Eliminado, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("sede con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener sede: %w", err)
	}
	return s, nil
}

// Listar devuelve todas las sedes activas (no eliminadas) de un tenant
func (r *SedeRepositorio) Listar(tenantID string) ([]entidades.Sede, error) {
	query := `
		SELECT id, tenant_id, nombre, direccion, distrito, provincia,
			   departamento, telefono, correo, es_principal,
			   latitud, longitud, activo, eliminado, created_at, updated_at
		FROM sedes
		WHERE tenant_id = $1 AND eliminado = false
		ORDER BY es_principal DESC, nombre ASC`

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar sedes: %w", err)
	}
	defer rows.Close()

	var sedes []entidades.Sede
	for rows.Next() {
		var s entidades.Sede
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.Nombre, &s.Direccion, &s.Distrito, &s.Provincia,
			&s.Departamento, &s.Telefono, &s.Correo, &s.EsPrincipal,
			&s.Latitud, &s.Longitud, &s.Activo, &s.Eliminado, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error al escanear sede: %w", err)
		}
		sedes = append(sedes, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar sedes: %w", err)
	}
	return sedes, nil
}

// Actualizar modifica los datos de una sede existente
func (r *SedeRepositorio) Actualizar(s *entidades.Sede) error {
	query := `
		UPDATE sedes SET
			nombre = $1, direccion = $2, distrito = $3, provincia = $4,
			departamento = $5, telefono = $6, correo = $7, es_principal = $8,
			latitud = $9, longitud = $10, activo = $11, updated_at = NOW()
		WHERE id = $12 AND tenant_id = $13 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		s.Nombre, s.Direccion, s.Distrito, s.Provincia,
		s.Departamento, s.Telefono, s.Correo, s.EsPrincipal,
		s.Latitud, s.Longitud, s.Activo, s.ID, s.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar sede: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("sede con id %d no encontrada", s.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico de la sede (eliminado = true)
func (r *SedeRepositorio) Eliminar(tenantID string, id int) error {
	query := `
		UPDATE sedes SET eliminado = true, activo = false, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false AND es_principal = false`

	resultado, err := r.db.Exec(query, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar sede: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("sede con id %d no encontrada o es la sede principal", id)
	}
	return nil
}

// ContarActivas devuelve el numero de sedes activas (no eliminadas) de un tenant
func (r *SedeRepositorio) ContarActivas(tenantID string) (int, error) {
	var total int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM sedes WHERE tenant_id = $1 AND eliminado = false",
		tenantID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error al contar sedes activas: %w", err)
	}
	return total, nil
}
