package inventario

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/inventario"
)

// OrdenCompraRepositorio gestiona el acceso a datos de las ordenes de compra a proveedores
type OrdenCompraRepositorio struct {
	db *sql.DB
}

// NuevoOrdenCompraRepositorio crea una nueva instancia de OrdenCompraRepositorio
func NuevoOrdenCompraRepositorio(db *sql.DB) *OrdenCompraRepositorio {
	return &OrdenCompraRepositorio{db: db}
}

// Crear inserta una nueva orden de compra en la base de datos y retorna el ID y timestamps generados
func (r *OrdenCompraRepositorio) Crear(tx *sql.Tx, oc *entidades.OrdenCompra) error {
	return tx.QueryRow(`
		INSERT INTO ordenes_compra (tenant_id, proveedor_id, sede_id, usuario_creador_id,
			numero_orden, estado, fecha_emision, fecha_esperada,
			subtotal, igv, otros_cargos, total, notas, documento_referencia)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id, created_at, updated_at`,
		oc.TenantID, oc.ProveedorID, oc.SedeID, oc.UsuarioCreadorID,
		oc.NumeroOrden, oc.Estado, oc.FechaEmision, oc.FechaEsperada,
		oc.Subtotal, oc.IGV, oc.OtrosCargos, oc.Total, oc.Notas, oc.DocumentoReferencia,
	).Scan(&oc.ID, &oc.CreatedAt, &oc.UpdatedAt)
}

// ObtenerPorID busca una orden de compra por su identificador y tenant, incluyendo nombre del proveedor
func (r *OrdenCompraRepositorio) ObtenerPorID(id int64, tenantID string) (*entidades.OrdenCompra, error) {
	oc := &entidades.OrdenCompra{}
	err := r.db.QueryRow(`
		SELECT oc.id, oc.tenant_id, oc.proveedor_id, oc.sede_id, oc.usuario_creador_id,
			oc.usuario_receptor_id, oc.numero_orden, oc.estado, oc.fecha_emision,
			oc.fecha_esperada, oc.fecha_recepcion, oc.subtotal, oc.igv, oc.otros_cargos,
			oc.total, oc.notas, oc.documento_referencia, oc.eliminado,
			oc.created_at, oc.updated_at,
			COALESCE(p.razon_social, '') AS proveedor_nombre
		FROM ordenes_compra oc
		LEFT JOIN proveedores p ON p.id = oc.proveedor_id AND p.tenant_id = oc.tenant_id
		WHERE oc.id = $1 AND oc.tenant_id = $2 AND oc.eliminado = false`, id, tenantID,
	).Scan(&oc.ID, &oc.TenantID, &oc.ProveedorID, &oc.SedeID, &oc.UsuarioCreadorID,
		&oc.UsuarioReceptorID, &oc.NumeroOrden, &oc.Estado, &oc.FechaEmision,
		&oc.FechaEsperada, &oc.FechaRecepcion, &oc.Subtotal, &oc.IGV, &oc.OtrosCargos,
		&oc.Total, &oc.Notas, &oc.DocumentoReferencia, &oc.Eliminado,
		&oc.CreatedAt, &oc.UpdatedAt, &oc.ProveedorNombre)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("orden de compra con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener orden de compra: %w", err)
	}
	return oc, nil
}

// Listar devuelve una lista paginada de ordenes de compra del tenant con conteo total
func (r *OrdenCompraRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.OrdenCompra, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM ordenes_compra WHERE tenant_id=$1 AND eliminado=false", tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar ordenes de compra: %w", err)
	}

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT oc.id, oc.tenant_id, oc.proveedor_id, oc.sede_id, oc.usuario_creador_id,
			oc.usuario_receptor_id, oc.numero_orden, oc.estado, oc.fecha_emision,
			oc.fecha_esperada, oc.fecha_recepcion, oc.subtotal, oc.igv, oc.otros_cargos,
			oc.total, oc.notas, oc.documento_referencia, oc.eliminado,
			oc.created_at, oc.updated_at,
			COALESCE(p.razon_social, '') AS proveedor_nombre
		FROM ordenes_compra oc
		LEFT JOIN proveedores p ON p.id = oc.proveedor_id AND p.tenant_id = oc.tenant_id
		WHERE oc.tenant_id=$1 AND oc.eliminado=false
		ORDER BY oc.created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar ordenes de compra: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de ordenes
	var ordenes []entidades.OrdenCompra
	for rows.Next() {
		var oc entidades.OrdenCompra
		if err := rows.Scan(&oc.ID, &oc.TenantID, &oc.ProveedorID, &oc.SedeID, &oc.UsuarioCreadorID,
			&oc.UsuarioReceptorID, &oc.NumeroOrden, &oc.Estado, &oc.FechaEmision,
			&oc.FechaEsperada, &oc.FechaRecepcion, &oc.Subtotal, &oc.IGV, &oc.OtrosCargos,
			&oc.Total, &oc.Notas, &oc.DocumentoReferencia, &oc.Eliminado,
			&oc.CreatedAt, &oc.UpdatedAt, &oc.ProveedorNombre); err != nil {
			return nil, 0, fmt.Errorf("error al escanear orden de compra: %w", err)
		}
		ordenes = append(ordenes, oc)
	}
	return ordenes, total, nil
}

// ActualizarEstado cambia el estado de una orden de compra existente.
// Opcionalmente actualiza el usuario receptor y la fecha de recepcion.
func (r *OrdenCompraRepositorio) ActualizarEstado(tx *sql.Tx, id int64, tenantID, nuevoEstado string, usuarioReceptorID *int) error {
	resultado, err := tx.Exec(`
		UPDATE ordenes_compra SET estado=$1, usuario_receptor_id=COALESCE($2, usuario_receptor_id),
			fecha_recepcion = CASE WHEN $1 IN ('recibida', 'recibida_parcial') THEN NOW() ELSE fecha_recepcion END,
			updated_at=NOW()
		WHERE id=$3 AND tenant_id=$4 AND eliminado=false`,
		nuevoEstado, usuarioReceptorID, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de orden de compra: %w", err)
	}

	// Verificar que se afecto al menos un registro
	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion de estado: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("orden de compra con id %d no encontrada", id)
	}
	return nil
}

// CrearDetalle inserta una linea de detalle dentro de una orden de compra
func (r *OrdenCompraRepositorio) CrearDetalle(tx *sql.Tx, d *entidades.DetalleOrdenCompra) error {
	return tx.QueryRow(`
		INSERT INTO detalles_orden_compra (tenant_id, orden_id, producto_id, variante_id,
			cantidad_pedida, cantidad_recibida, precio_unitario, descuento_porcentaje, subtotal, notas)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		d.TenantID, d.OrdenID, d.ProductoID, d.VarianteID,
		d.CantidadPedida, d.CantidadRecibida, d.PrecioUnitario,
		d.DescuentoPorcentaje, d.Subtotal, d.Notas,
	).Scan(&d.ID)
}

// ListarDetalles devuelve todos los detalles de una orden de compra, incluyendo nombre del producto
func (r *OrdenCompraRepositorio) ListarDetalles(ordenID int64, tenantID string) ([]entidades.DetalleOrdenCompra, error) {
	rows, err := r.db.Query(`
		SELECT d.id, d.tenant_id, d.orden_id, d.producto_id, d.variante_id,
			d.cantidad_pedida, d.cantidad_recibida, d.precio_unitario,
			d.descuento_porcentaje, d.subtotal, d.notas,
			COALESCE(p.nombre, '') AS producto_nombre
		FROM detalles_orden_compra d
		LEFT JOIN productos p ON p.id = d.producto_id AND p.tenant_id = d.tenant_id
		WHERE d.orden_id=$1 AND d.tenant_id=$2
		ORDER BY d.id ASC`, ordenID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar detalles de orden de compra: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de detalles
	var detalles []entidades.DetalleOrdenCompra
	for rows.Next() {
		var d entidades.DetalleOrdenCompra
		if err := rows.Scan(&d.ID, &d.TenantID, &d.OrdenID, &d.ProductoID, &d.VarianteID,
			&d.CantidadPedida, &d.CantidadRecibida, &d.PrecioUnitario,
			&d.DescuentoPorcentaje, &d.Subtotal, &d.Notas,
			&d.ProductoNombre); err != nil {
			return nil, fmt.Errorf("error al escanear detalle de orden: %w", err)
		}
		detalles = append(detalles, d)
	}
	return detalles, nil
}
