package inventario

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/inventario"
)

// TransferenciaStockRepositorio gestiona el acceso a datos de las transferencias de stock entre sedes
type TransferenciaStockRepositorio struct {
	db *sql.DB
}

// NuevoTransferenciaStockRepositorio crea una nueva instancia de TransferenciaStockRepositorio
func NuevoTransferenciaStockRepositorio(db *sql.DB) *TransferenciaStockRepositorio {
	return &TransferenciaStockRepositorio{db: db}
}

// Crear inserta una nueva transferencia de stock y retorna el ID generado
func (r *TransferenciaStockRepositorio) Crear(t *entidades.TransferenciaStock) error {
	return r.db.QueryRow(`
		INSERT INTO transferencias_stock (tenant_id, sede_origen_id, sede_destino_id, usuario_id, estado, notas)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, numero_transferencia, created_at, updated_at`,
		t.TenantID, t.SedeOrigenID, t.SedeDestinoID, t.UsuarioID, t.Estado, t.Notas,
	).Scan(&t.ID, &t.NumeroTransferencia, &t.CreatedAt, &t.UpdatedAt)
}

// ObtenerPorID busca una transferencia de stock por su ID y tenant, incluyendo nombres de sedes
func (r *TransferenciaStockRepositorio) ObtenerPorID(tenantID string, id int64) (*entidades.TransferenciaStock, error) {
	t := &entidades.TransferenciaStock{}
	err := r.db.QueryRow(`
		SELECT ts.id, ts.tenant_id, ts.sede_origen_id, ts.sede_destino_id, ts.usuario_id,
			ts.numero_transferencia, ts.estado, ts.notas, ts.fecha_envio, ts.fecha_recepcion,
			ts.created_at, ts.updated_at,
			COALESCE(so.nombre, '') AS sede_origen_nombre,
			COALESCE(sd.nombre, '') AS sede_destino_nombre
		FROM transferencias_stock ts
		LEFT JOIN sedes so ON so.id = ts.sede_origen_id AND so.tenant_id = ts.tenant_id
		LEFT JOIN sedes sd ON sd.id = ts.sede_destino_id AND sd.tenant_id = ts.tenant_id
		WHERE ts.id = $1 AND ts.tenant_id = $2`, id, tenantID,
	).Scan(&t.ID, &t.TenantID, &t.SedeOrigenID, &t.SedeDestinoID, &t.UsuarioID,
		&t.NumeroTransferencia, &t.Estado, &t.Notas, &t.FechaEnvio, &t.FechaRecepcion,
		&t.CreatedAt, &t.UpdatedAt, &t.SedeOrigenNombre, &t.SedeDestinoNombre)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transferencia con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener transferencia: %w", err)
	}
	return t, nil
}

// Listar devuelve una lista paginada de transferencias del tenant con conteo total
func (r *TransferenciaStockRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.TransferenciaStock, int64, error) {
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM transferencias_stock WHERE tenant_id=$1", tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar transferencias: %w", err)
	}

	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT ts.id, ts.tenant_id, ts.sede_origen_id, ts.sede_destino_id, ts.usuario_id,
			ts.numero_transferencia, ts.estado, ts.notas, ts.fecha_envio, ts.fecha_recepcion,
			ts.created_at, ts.updated_at,
			COALESCE(so.nombre, '') AS sede_origen_nombre,
			COALESCE(sd.nombre, '') AS sede_destino_nombre
		FROM transferencias_stock ts
		LEFT JOIN sedes so ON so.id = ts.sede_origen_id AND so.tenant_id = ts.tenant_id
		LEFT JOIN sedes sd ON sd.id = ts.sede_destino_id AND sd.tenant_id = ts.tenant_id
		WHERE ts.tenant_id=$1
		ORDER BY ts.created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar transferencias: %w", err)
	}
	defer rows.Close()

	var transferencias []entidades.TransferenciaStock
	for rows.Next() {
		var t entidades.TransferenciaStock
		if err := rows.Scan(&t.ID, &t.TenantID, &t.SedeOrigenID, &t.SedeDestinoID, &t.UsuarioID,
			&t.NumeroTransferencia, &t.Estado, &t.Notas, &t.FechaEnvio, &t.FechaRecepcion,
			&t.CreatedAt, &t.UpdatedAt, &t.SedeOrigenNombre, &t.SedeDestinoNombre); err != nil {
			return nil, 0, fmt.Errorf("error al escanear transferencia: %w", err)
		}
		transferencias = append(transferencias, t)
	}
	return transferencias, total, nil
}

// Actualizar modifica una transferencia de stock (solo si esta pendiente)
func (r *TransferenciaStockRepositorio) Actualizar(t *entidades.TransferenciaStock) error {
	result, err := r.db.Exec(`
		UPDATE transferencias_stock SET sede_origen_id=$1, sede_destino_id=$2, notas=$3, updated_at=NOW()
		WHERE id=$4 AND tenant_id=$5`,
		t.SedeOrigenID, t.SedeDestinoID, t.Notas, t.ID, t.TenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar transferencia: %w", err)
	}
	filas, _ := result.RowsAffected()
	if filas == 0 {
		return fmt.Errorf("transferencia con id %d no encontrada", t.ID)
	}
	return nil
}

// ActualizarEstado cambia el estado de una transferencia y actualiza fechas de envio/recepcion
func (r *TransferenciaStockRepositorio) ActualizarEstado(tenantID string, id int64, nuevoEstado string) error {
	result, err := r.db.Exec(`
		UPDATE transferencias_stock SET estado=$1,
			fecha_envio = CASE WHEN $1 = 'en_transito' THEN NOW() ELSE fecha_envio END,
			fecha_recepcion = CASE WHEN $1 = 'recibida' THEN NOW() ELSE fecha_recepcion END,
			updated_at=NOW()
		WHERE id=$2 AND tenant_id=$3`,
		nuevoEstado, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de transferencia: %w", err)
	}
	filas, _ := result.RowsAffected()
	if filas == 0 {
		return fmt.Errorf("transferencia con id %d no encontrada", id)
	}
	return nil
}

// CrearDetalle inserta una linea de detalle dentro de una transferencia de stock
func (r *TransferenciaStockRepositorio) CrearDetalle(d *entidades.DetalleTransferencia) error {
	return r.db.QueryRow(`
		INSERT INTO detalles_transferencia (tenant_id, transferencia_id, producto_id, variante_id, cantidad)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		d.TenantID, d.TransferenciaID, d.ProductoID, d.VarianteID, d.Cantidad,
	).Scan(&d.ID)
}

// ListarDetalles devuelve los detalles de una transferencia con nombre de producto
func (r *TransferenciaStockRepositorio) ListarDetalles(transferenciaID int64, tenantID string) ([]entidades.DetalleTransferencia, error) {
	rows, err := r.db.Query(`
		SELECT d.id, d.tenant_id, d.transferencia_id, d.producto_id, d.variante_id, d.cantidad,
			COALESCE(p.nombre, '') AS producto_nombre
		FROM detalles_transferencia d
		LEFT JOIN productos p ON p.id = d.producto_id AND p.tenant_id = d.tenant_id
		WHERE d.transferencia_id=$1 AND d.tenant_id=$2
		ORDER BY d.id ASC`, transferenciaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar detalles de transferencia: %w", err)
	}
	defer rows.Close()

	var detalles []entidades.DetalleTransferencia
	for rows.Next() {
		var d entidades.DetalleTransferencia
		if err := rows.Scan(&d.ID, &d.TenantID, &d.TransferenciaID, &d.ProductoID,
			&d.VarianteID, &d.Cantidad, &d.ProductoNombre); err != nil {
			return nil, fmt.Errorf("error al escanear detalle de transferencia: %w", err)
		}
		detalles = append(detalles, d)
	}
	return detalles, nil
}

// Eliminar realiza un borrado de la transferencia (solo si esta pendiente)
func (r *TransferenciaStockRepositorio) Eliminar(tenantID string, id int64) error {
	result, err := r.db.Exec(
		"DELETE FROM transferencias_stock WHERE id=$1 AND tenant_id=$2 AND estado='pendiente'",
		id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar transferencia: %w", err)
	}
	filas, _ := result.RowsAffected()
	if filas == 0 {
		return fmt.Errorf("transferencia con id %d no encontrada o no esta en estado pendiente", id)
	}
	return nil
}
