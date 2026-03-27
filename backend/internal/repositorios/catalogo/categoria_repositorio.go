// Paquete catalogo contiene los repositorios del modulo de catalogo de productos.
package catalogo

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
)

// CategoriaRepositorio gestiona el acceso a datos de las categorias de productos
type CategoriaRepositorio struct {
	db *sql.DB
}

// NuevoCategoriaRepositorio crea una nueva instancia de CategoriaRepositorio
func NuevoCategoriaRepositorio(db *sql.DB) *CategoriaRepositorio {
	return &CategoriaRepositorio{db: db}
}

// Crear inserta una nueva categoria en la base de datos
func (r *CategoriaRepositorio) Crear(c *entidades.Categoria) error {
	query := `
		INSERT INTO categorias (tenant_id, categoria_padre_id, nombre, descripcion, imagen_url, slug, orden, activo)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		c.TenantID, c.CategoriaPadreID, c.Nombre, c.Descripcion,
		c.ImagenURL, c.Slug, c.Orden, c.Activo,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

// ObtenerPorID busca una categoria activa por su identificador y tenant
func (r *CategoriaRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.Categoria, error) {
	query := `
		SELECT id, tenant_id, categoria_padre_id, nombre, descripcion, imagen_url,
			   slug, orden, activo, eliminado, created_at, updated_at
		FROM categorias
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	c := &entidades.Categoria{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&c.ID, &c.TenantID, &c.CategoriaPadreID, &c.Nombre, &c.Descripcion,
		&c.ImagenURL, &c.Slug, &c.Orden, &c.Activo, &c.Eliminado,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("categoria con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener categoria: %w", err)
	}
	return c, nil
}

// Listar devuelve todas las categorias activas de un tenant con paginacion
func (r *CategoriaRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.Categoria, int64, error) {
	// Obtener total de registros
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM categorias WHERE tenant_id = $1 AND eliminado = false",
		tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar categorias: %w", err)
	}

	offset := (pagina - 1) * limite

	query := `
		SELECT id, tenant_id, categoria_padre_id, nombre, descripcion, imagen_url,
			   slug, orden, activo, eliminado, created_at, updated_at
		FROM categorias
		WHERE tenant_id = $1 AND eliminado = false
		ORDER BY orden ASC, nombre ASC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar categorias: %w", err)
	}
	defer rows.Close()

	var categorias []entidades.Categoria
	for rows.Next() {
		var c entidades.Categoria
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.CategoriaPadreID, &c.Nombre, &c.Descripcion,
			&c.ImagenURL, &c.Slug, &c.Orden, &c.Activo, &c.Eliminado,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear categoria: %w", err)
		}
		categorias = append(categorias, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar categorias: %w", err)
	}
	return categorias, total, nil
}

// Actualizar modifica los datos de una categoria existente
func (r *CategoriaRepositorio) Actualizar(c *entidades.Categoria) error {
	query := `
		UPDATE categorias SET
			nombre = $1, descripcion = $2, imagen_url = $3, slug = $4,
			orden = $5, activo = $6, categoria_padre_id = $7, updated_at = NOW()
		WHERE id = $8 AND tenant_id = $9 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		c.Nombre, c.Descripcion, c.ImagenURL, c.Slug,
		c.Orden, c.Activo, c.CategoriaPadreID, c.ID, c.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar categoria: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("categoria con id %d no encontrada", c.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico de la categoria
func (r *CategoriaRepositorio) Eliminar(tenantID string, id int) error {
	query := `UPDATE categorias SET eliminado = true, activo = false, updated_at = NOW() WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	resultado, err := r.db.Exec(query, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar categoria: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("categoria con id %d no encontrada", id)
	}
	return nil
}
