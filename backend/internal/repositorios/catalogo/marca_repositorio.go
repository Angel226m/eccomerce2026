package catalogo

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
)

// MarcaRepositorio gestiona el acceso a datos de las marcas de productos
type MarcaRepositorio struct {
	db *sql.DB
}

// NuevoMarcaRepositorio crea una nueva instancia de MarcaRepositorio
func NuevoMarcaRepositorio(db *sql.DB) *MarcaRepositorio {
	return &MarcaRepositorio{db: db}
}

// Crear inserta una nueva marca en la base de datos
func (r *MarcaRepositorio) Crear(m *entidades.Marca) error {
	query := `
		INSERT INTO marcas (tenant_id, nombre, descripcion, logo_url, sitio_web, activo)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		m.TenantID, m.Nombre, m.Descripcion, m.LogoURL, m.SitioWeb, m.Activo,
	).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

// ObtenerPorID busca una marca activa por su identificador y tenant
func (r *MarcaRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.Marca, error) {
	query := `
		SELECT id, tenant_id, nombre, descripcion, logo_url, sitio_web,
			   activo, eliminado, created_at, updated_at
		FROM marcas
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	m := &entidades.Marca{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&m.ID, &m.TenantID, &m.Nombre, &m.Descripcion, &m.LogoURL,
		&m.SitioWeb, &m.Activo, &m.Eliminado, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("marca con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener marca: %w", err)
	}
	return m, nil
}

// Listar devuelve todas las marcas activas de un tenant con paginacion
func (r *MarcaRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.Marca, int64, error) {
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM marcas WHERE tenant_id = $1 AND eliminado = false",
		tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar marcas: %w", err)
	}

	offset := (pagina - 1) * limite

	query := `
		SELECT id, tenant_id, nombre, descripcion, logo_url, sitio_web,
			   activo, eliminado, created_at, updated_at
		FROM marcas
		WHERE tenant_id = $1 AND eliminado = false
		ORDER BY nombre ASC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar marcas: %w", err)
	}
	defer rows.Close()

	var marcas []entidades.Marca
	for rows.Next() {
		var m entidades.Marca
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.Nombre, &m.Descripcion, &m.LogoURL,
			&m.SitioWeb, &m.Activo, &m.Eliminado, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear marca: %w", err)
		}
		marcas = append(marcas, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar marcas: %w", err)
	}
	return marcas, total, nil
}

// Actualizar modifica los datos de una marca existente
func (r *MarcaRepositorio) Actualizar(m *entidades.Marca) error {
	query := `
		UPDATE marcas SET
			nombre = $1, descripcion = $2, logo_url = $3, sitio_web = $4,
			activo = $5, updated_at = NOW()
		WHERE id = $6 AND tenant_id = $7 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		m.Nombre, m.Descripcion, m.LogoURL, m.SitioWeb, m.Activo, m.ID, m.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar marca: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("marca con id %d no encontrada", m.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico de la marca
func (r *MarcaRepositorio) Eliminar(tenantID string, id int) error {
	query := `UPDATE marcas SET eliminado = true, activo = false, updated_at = NOW() WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	resultado, err := r.db.Exec(query, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar marca: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("marca con id %d no encontrada", id)
	}
	return nil
}
