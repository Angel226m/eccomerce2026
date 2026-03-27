package catalogo

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
)

// VarianteRepositorio gestiona el acceso a datos de las variantes de productos
type VarianteRepositorio struct {
	db *sql.DB
}

// NuevoVarianteRepositorio crea una nueva instancia de VarianteRepositorio
func NuevoVarianteRepositorio(db *sql.DB) *VarianteRepositorio {
	return &VarianteRepositorio{db: db}
}

// Crear inserta una nueva variante de producto en la base de datos
func (r *VarianteRepositorio) Crear(v *entidades.VarianteProducto) error {
	query := `
		INSERT INTO variantes_producto (
			tenant_id, producto_id, nombre, tipo_variante, valor,
			codigo_barras, codigo_interno, precio_adicional,
			stock_actual, stock_minimo, imagen_url, activo
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at`

	return r.db.QueryRow(
		query,
		v.TenantID, v.ProductoID, v.Nombre, v.TipoVariante, v.Valor,
		v.CodigoBarras, v.CodigoInterno, v.PrecioAdicional,
		v.StockActual, v.StockMinimo, v.ImagenURL, v.Activo,
	).Scan(&v.ID, &v.CreatedAt)
}

// ObtenerPorID busca una variante activa por su ID, producto y tenant
func (r *VarianteRepositorio) ObtenerPorID(tenantID string, productoID, id int64) (*entidades.VarianteProducto, error) {
	query := `
		SELECT id, tenant_id, producto_id, nombre, tipo_variante, valor,
			   codigo_barras, codigo_interno, precio_adicional,
			   stock_actual, stock_minimo, imagen_url, activo, eliminado, created_at
		FROM variantes_producto
		WHERE id = $1 AND producto_id = $2 AND tenant_id = $3 AND eliminado = false`

	v := &entidades.VarianteProducto{}
	err := r.db.QueryRow(query, id, productoID, tenantID).Scan(
		&v.ID, &v.TenantID, &v.ProductoID, &v.Nombre, &v.TipoVariante, &v.Valor,
		&v.CodigoBarras, &v.CodigoInterno, &v.PrecioAdicional,
		&v.StockActual, &v.StockMinimo, &v.ImagenURL, &v.Activo, &v.Eliminado, &v.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("variante con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener variante: %w", err)
	}
	return v, nil
}

// ListarPorProducto devuelve todas las variantes activas de un producto
func (r *VarianteRepositorio) ListarPorProducto(tenantID string, productoID int64) ([]entidades.VarianteProducto, error) {
	query := `
		SELECT id, tenant_id, producto_id, nombre, tipo_variante, valor,
			   codigo_barras, codigo_interno, precio_adicional,
			   stock_actual, stock_minimo, imagen_url, activo, eliminado, created_at
		FROM variantes_producto
		WHERE producto_id = $1 AND tenant_id = $2 AND eliminado = false
		ORDER BY nombre ASC`

	rows, err := r.db.Query(query, productoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar variantes del producto: %w", err)
	}
	defer rows.Close()

	var variantes []entidades.VarianteProducto
	for rows.Next() {
		var v entidades.VarianteProducto
		if err := rows.Scan(
			&v.ID, &v.TenantID, &v.ProductoID, &v.Nombre, &v.TipoVariante, &v.Valor,
			&v.CodigoBarras, &v.CodigoInterno, &v.PrecioAdicional,
			&v.StockActual, &v.StockMinimo, &v.ImagenURL, &v.Activo, &v.Eliminado, &v.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("error al escanear variante: %w", err)
		}
		variantes = append(variantes, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar variantes: %w", err)
	}
	return variantes, nil
}

// Actualizar modifica los datos de una variante existente
func (r *VarianteRepositorio) Actualizar(v *entidades.VarianteProducto) error {
	query := `
		UPDATE variantes_producto SET
			nombre = $1, tipo_variante = $2, valor = $3, codigo_barras = $4,
			codigo_interno = $5, precio_adicional = $6, stock_minimo = $7,
			imagen_url = $8, activo = $9
		WHERE id = $10 AND producto_id = $11 AND tenant_id = $12 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		v.Nombre, v.TipoVariante, v.Valor, v.CodigoBarras,
		v.CodigoInterno, v.PrecioAdicional, v.StockMinimo,
		v.ImagenURL, v.Activo, v.ID, v.ProductoID, v.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar variante: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("variante con id %d no encontrada", v.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico de la variante
func (r *VarianteRepositorio) Eliminar(tenantID string, productoID, id int64) error {
	query := `UPDATE variantes_producto SET eliminado = true, activo = false WHERE id = $1 AND producto_id = $2 AND tenant_id = $3 AND eliminado = false`

	resultado, err := r.db.Exec(query, id, productoID, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar variante: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("variante con id %d no encontrada", id)
	}
	return nil
}
