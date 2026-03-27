package catalogo

import (
	"database/sql"
	"fmt"
	"strings"

	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
)

// ProductoRepositorio gestiona el acceso a datos de los productos del catalogo
type ProductoRepositorio struct {
	db *sql.DB
}

// NuevoProductoRepositorio crea una nueva instancia de ProductoRepositorio
func NuevoProductoRepositorio(db *sql.DB) *ProductoRepositorio {
	return &ProductoRepositorio{db: db}
}

// Crear inserta un nuevo producto en la base de datos
func (r *ProductoRepositorio) Crear(p *entidades.Producto) error {
	query := `
		INSERT INTO productos (
			tenant_id, categoria_id, marca_id, unidad_medida_id, impuesto_id,
			nombre, descripcion, descripcion_corta, codigo_barras, codigo_interno,
			codigo_proveedor, precio_costo, precio_venta, precio_mayoreo,
			cantidad_minima_mayoreo, stock_actual, stock_minimo, stock_maximo,
			imagen_principal_url, permite_venta_sin_stock, es_servicio,
			tiene_variantes, destacado, visible_portal, activo
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23, $24, $25
		) RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		p.TenantID, p.CategoriaID, p.MarcaID, p.UnidadMedidaID, p.ImpuestoID,
		p.Nombre, p.Descripcion, p.DescripcionCorta, p.CodigoBarras, p.CodigoInterno,
		p.CodigoProveedor, p.PrecioCosto, p.PrecioVenta, p.PrecioMayoreo,
		p.CantidadMinimaMayoreo, p.StockActual, p.StockMinimo, p.StockMaximo,
		p.ImagenPrincipalURL, p.PermiteVentaSinStock, p.EsServicio,
		p.TieneVariantes, p.Destacado, p.VisiblePortal, p.Activo,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

// ObtenerPorID busca un producto activo por su identificador y tenant, incluyendo nombre de categoria y marca
func (r *ProductoRepositorio) ObtenerPorID(tenantID string, id int64) (*entidades.Producto, error) {
	query := `
		SELECT p.id, p.tenant_id, p.categoria_id, p.marca_id, p.unidad_medida_id, p.impuesto_id,
			   p.nombre, p.descripcion, p.descripcion_corta, p.codigo_barras, p.codigo_interno,
			   p.codigo_proveedor, p.precio_costo, p.precio_venta, p.precio_mayoreo,
			   p.cantidad_minima_mayoreo, p.stock_actual, p.stock_minimo, p.stock_maximo,
			   p.imagen_principal_url, p.permite_venta_sin_stock, p.es_servicio,
			   p.tiene_variantes, p.destacado, p.visible_portal, p.activo, p.eliminado,
			   p.created_at, p.updated_at,
			   COALESCE(c.nombre, '') AS categoria_nombre,
			   COALESCE(m.nombre, '') AS marca_nombre
		FROM productos p
		LEFT JOIN categorias c ON c.id = p.categoria_id AND c.tenant_id = p.tenant_id
		LEFT JOIN marcas m ON m.id = p.marca_id AND m.tenant_id = p.tenant_id
		WHERE p.id = $1 AND p.tenant_id = $2 AND p.eliminado = false`

	p := &entidades.Producto{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.CategoriaID, &p.MarcaID, &p.UnidadMedidaID, &p.ImpuestoID,
		&p.Nombre, &p.Descripcion, &p.DescripcionCorta, &p.CodigoBarras, &p.CodigoInterno,
		&p.CodigoProveedor, &p.PrecioCosto, &p.PrecioVenta, &p.PrecioMayoreo,
		&p.CantidadMinimaMayoreo, &p.StockActual, &p.StockMinimo, &p.StockMaximo,
		&p.ImagenPrincipalURL, &p.PermiteVentaSinStock, &p.EsServicio,
		&p.TieneVariantes, &p.Destacado, &p.VisiblePortal, &p.Activo, &p.Eliminado,
		&p.CreatedAt, &p.UpdatedAt,
		&p.CategoriaNombre, &p.MarcaNombre,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("producto con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener producto: %w", err)
	}
	return p, nil
}

// ObtenerPorCodigoBarras busca un producto por su codigo de barras dentro del tenant
func (r *ProductoRepositorio) ObtenerPorCodigoBarras(tenantID, codigoBarras string) (*entidades.Producto, error) {
	query := `
		SELECT id, tenant_id, categoria_id, marca_id, unidad_medida_id, impuesto_id,
			   nombre, descripcion, descripcion_corta, codigo_barras, codigo_interno,
			   codigo_proveedor, precio_costo, precio_venta, precio_mayoreo,
			   cantidad_minima_mayoreo, stock_actual, stock_minimo, stock_maximo,
			   imagen_principal_url, permite_venta_sin_stock, es_servicio,
			   tiene_variantes, destacado, visible_portal, activo, eliminado,
			   created_at, updated_at
		FROM productos
		WHERE codigo_barras = $1 AND tenant_id = $2 AND eliminado = false`

	p := &entidades.Producto{}
	err := r.db.QueryRow(query, codigoBarras, tenantID).Scan(
		&p.ID, &p.TenantID, &p.CategoriaID, &p.MarcaID, &p.UnidadMedidaID, &p.ImpuestoID,
		&p.Nombre, &p.Descripcion, &p.DescripcionCorta, &p.CodigoBarras, &p.CodigoInterno,
		&p.CodigoProveedor, &p.PrecioCosto, &p.PrecioVenta, &p.PrecioMayoreo,
		&p.CantidadMinimaMayoreo, &p.StockActual, &p.StockMinimo, &p.StockMaximo,
		&p.ImagenPrincipalURL, &p.PermiteVentaSinStock, &p.EsServicio,
		&p.TieneVariantes, &p.Destacado, &p.VisiblePortal, &p.Activo, &p.Eliminado,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("producto con codigo de barras %s no encontrado", codigoBarras)
	}
	if err != nil {
		return nil, fmt.Errorf("error al buscar producto por codigo de barras: %w", err)
	}
	return p, nil
}

// Listar devuelve productos del tenant con filtros avanzados, busqueda FTS y paginacion
func (r *ProductoRepositorio) Listar(tenantID string, filtros entidades.ProductoFiltros) ([]entidades.Producto, int64, error) {
	// Construir la consulta base con filtros dinamicos
	baseQuery := `
		FROM productos p
		LEFT JOIN categorias c ON c.id = p.categoria_id AND c.tenant_id = p.tenant_id
		LEFT JOIN marcas m ON m.id = p.marca_id AND m.tenant_id = p.tenant_id
		WHERE p.tenant_id = $1 AND p.eliminado = false`

	args := []interface{}{tenantID}
	argIdx := 2

	// Filtro por busqueda de texto libre (busqueda por nombre, codigo_barras, codigo_interno)
	if filtros.Busqueda != "" {
		patron := "%" + strings.ToLower(filtros.Busqueda) + "%"
		baseQuery += fmt.Sprintf(
			" AND (LOWER(p.nombre) LIKE $%d OR p.codigo_barras LIKE $%d OR p.codigo_interno LIKE $%d)",
			argIdx, argIdx, argIdx,
		)
		args = append(args, patron)
		argIdx++
	}

	// Filtro por categoria
	if filtros.CategoriaID != nil {
		baseQuery += fmt.Sprintf(" AND p.categoria_id = $%d", argIdx)
		args = append(args, *filtros.CategoriaID)
		argIdx++
	}

	// Filtro por marca
	if filtros.MarcaID != nil {
		baseQuery += fmt.Sprintf(" AND p.marca_id = $%d", argIdx)
		args = append(args, *filtros.MarcaID)
		argIdx++
	}

	// Filtro por rango de precios
	if filtros.PrecioMinimo != nil {
		baseQuery += fmt.Sprintf(" AND p.precio_venta >= $%d", argIdx)
		args = append(args, *filtros.PrecioMinimo)
		argIdx++
	}
	if filtros.PrecioMaximo != nil {
		baseQuery += fmt.Sprintf(" AND p.precio_venta <= $%d", argIdx)
		args = append(args, *filtros.PrecioMaximo)
		argIdx++
	}

	// Filtro por estado activo
	if filtros.Activo != nil {
		baseQuery += fmt.Sprintf(" AND p.activo = $%d", argIdx)
		args = append(args, *filtros.Activo)
		argIdx++
	}

	// Filtro por destacado
	if filtros.Destacado != nil {
		baseQuery += fmt.Sprintf(" AND p.destacado = $%d", argIdx)
		args = append(args, *filtros.Destacado)
		argIdx++
	}

	// Filtro por visible en portal
	if filtros.VisiblePortal != nil {
		baseQuery += fmt.Sprintf(" AND p.visible_portal = $%d", argIdx)
		args = append(args, *filtros.VisiblePortal)
		argIdx++
	}

	// Filtro por con stock disponible
	if filtros.ConStock != nil && *filtros.ConStock {
		baseQuery += " AND p.stock_actual > 0"
	}

	// Contar total de registros con los filtros aplicados
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar productos: %w", err)
	}

	// Determinar ordenamiento
	ordenamiento := "p.created_at DESC"
	if filtros.OrdenarPor != "" {
		columna := "p.created_at"
		switch filtros.OrdenarPor {
		case "nombre":
			columna = "p.nombre"
		case "precio_venta":
			columna = "p.precio_venta"
		case "stock_actual":
			columna = "p.stock_actual"
		case "created_at":
			columna = "p.created_at"
		}
		direccion := "DESC"
		if strings.ToLower(filtros.Direccion) == "asc" {
			direccion = "ASC"
		}
		ordenamiento = columna + " " + direccion
	}

	// Aplicar paginacion
	offset := (filtros.Pagina - 1) * filtros.Cantidad
	selectQuery := fmt.Sprintf(`
		SELECT p.id, p.tenant_id, p.categoria_id, p.marca_id, p.unidad_medida_id, p.impuesto_id,
			   p.nombre, p.descripcion, p.descripcion_corta, p.codigo_barras, p.codigo_interno,
			   p.codigo_proveedor, p.precio_costo, p.precio_venta, p.precio_mayoreo,
			   p.cantidad_minima_mayoreo, p.stock_actual, p.stock_minimo, p.stock_maximo,
			   p.imagen_principal_url, p.permite_venta_sin_stock, p.es_servicio,
			   p.tiene_variantes, p.destacado, p.visible_portal, p.activo, p.eliminado,
			   p.created_at, p.updated_at,
			   COALESCE(c.nombre, '') AS categoria_nombre,
			   COALESCE(m.nombre, '') AS marca_nombre
		%s ORDER BY %s LIMIT $%d OFFSET $%d`,
		baseQuery, ordenamiento, argIdx, argIdx+1,
	)
	args = append(args, filtros.Cantidad, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar productos: %w", err)
	}
	defer rows.Close()

	var productos []entidades.Producto
	for rows.Next() {
		var p entidades.Producto
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.CategoriaID, &p.MarcaID, &p.UnidadMedidaID, &p.ImpuestoID,
			&p.Nombre, &p.Descripcion, &p.DescripcionCorta, &p.CodigoBarras, &p.CodigoInterno,
			&p.CodigoProveedor, &p.PrecioCosto, &p.PrecioVenta, &p.PrecioMayoreo,
			&p.CantidadMinimaMayoreo, &p.StockActual, &p.StockMinimo, &p.StockMaximo,
			&p.ImagenPrincipalURL, &p.PermiteVentaSinStock, &p.EsServicio,
			&p.TieneVariantes, &p.Destacado, &p.VisiblePortal, &p.Activo, &p.Eliminado,
			&p.CreatedAt, &p.UpdatedAt,
			&p.CategoriaNombre, &p.MarcaNombre,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear producto: %w", err)
		}
		productos = append(productos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar productos: %w", err)
	}
	return productos, total, nil
}

// Actualizar modifica los datos de un producto existente
func (r *ProductoRepositorio) Actualizar(p *entidades.Producto) error {
	query := `
		UPDATE productos SET
			categoria_id = $1, marca_id = $2, unidad_medida_id = $3, impuesto_id = $4,
			nombre = $5, descripcion = $6, descripcion_corta = $7, codigo_barras = $8,
			codigo_interno = $9, codigo_proveedor = $10, precio_costo = $11, precio_venta = $12,
			precio_mayoreo = $13, cantidad_minima_mayoreo = $14, stock_minimo = $15,
			stock_maximo = $16, imagen_principal_url = $17, permite_venta_sin_stock = $18,
			es_servicio = $19, tiene_variantes = $20, destacado = $21, visible_portal = $22,
			activo = $23, updated_at = NOW()
		WHERE id = $24 AND tenant_id = $25 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		p.CategoriaID, p.MarcaID, p.UnidadMedidaID, p.ImpuestoID,
		p.Nombre, p.Descripcion, p.DescripcionCorta, p.CodigoBarras,
		p.CodigoInterno, p.CodigoProveedor, p.PrecioCosto, p.PrecioVenta,
		p.PrecioMayoreo, p.CantidadMinimaMayoreo, p.StockMinimo,
		p.StockMaximo, p.ImagenPrincipalURL, p.PermiteVentaSinStock,
		p.EsServicio, p.TieneVariantes, p.Destacado, p.VisiblePortal,
		p.Activo, p.ID, p.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar producto: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("producto con id %d no encontrado", p.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico del producto
func (r *ProductoRepositorio) Eliminar(tenantID string, id int64) error {
	query := `UPDATE productos SET eliminado = true, activo = false, updated_at = NOW() WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	resultado, err := r.db.Exec(query, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar producto: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("producto con id %d no encontrado", id)
	}
	return nil
}

// ActualizarStock modifica el stock actual de un producto directamente
func (r *ProductoRepositorio) ActualizarStock(tenantID string, id int64, nuevoStock float64) error {
	query := `UPDATE productos SET stock_actual = $1, updated_at = NOW() WHERE id = $2 AND tenant_id = $3 AND eliminado = false`

	_, err := r.db.Exec(query, nuevoStock, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar stock del producto: %w", err)
	}
	return nil
}
