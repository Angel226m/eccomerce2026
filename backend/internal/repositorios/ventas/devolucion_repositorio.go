// Paquete ventas contiene los repositorios de acceso a datos
// para el modulo de ventas usando SQL puro con database/sql.
package ventas

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/ventas"
)

// DevolucionRepositorio gestiona las operaciones de base de datos
// para las devoluciones de ventas.
type DevolucionRepositorio struct {
	db *sql.DB
}

// NuevoDevolucionRepositorio crea una nueva instancia del repositorio.
func NuevoDevolucionRepositorio(db *sql.DB) *DevolucionRepositorio {
	return &DevolucionRepositorio{db: db}
}

// Crear inserta una nueva devolucion en la base de datos.
func (r *DevolucionRepositorio) Crear(d *entidades.Devolucion) error {
	query := `
		INSERT INTO devoluciones (
			tenant_id, venta_id, usuario_id, tipo,
			motivo, monto_devuelto, metodo_devolucion
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		d.TenantID, d.VentaID, d.UsuarioID, d.Tipo,
		d.Motivo, d.MontoDevuelto, d.MetodoDevolucion,
	).Scan(&d.ID, &d.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear devolucion: %w", err)
	}

	return nil
}

// CrearConTx inserta una nueva devolucion dentro de una transaccion.
func (r *DevolucionRepositorio) CrearConTx(tx *sql.Tx, d *entidades.Devolucion) error {
	query := `
		INSERT INTO devoluciones (
			tenant_id, venta_id, usuario_id, tipo,
			motivo, monto_devuelto, metodo_devolucion
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		d.TenantID, d.VentaID, d.UsuarioID, d.Tipo,
		d.Motivo, d.MontoDevuelto, d.MetodoDevolucion,
	).Scan(&d.ID, &d.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear devolucion en transaccion: %w", err)
	}

	return nil
}

// CrearDetalle inserta un detalle de devolucion en la base de datos.
func (r *DevolucionRepositorio) CrearDetalle(dd *entidades.DetalleDevolucion) error {
	query := `
		INSERT INTO detalle_devoluciones (
			tenant_id, devolucion_id, detalle_venta_id,
			cantidad, reingresa_stock
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		dd.TenantID, dd.DevolucionID, dd.DetalleVentaID,
		dd.Cantidad, dd.ReingresaStock,
	).Scan(&dd.ID)

	if err != nil {
		return fmt.Errorf("error al crear detalle de devolucion: %w", err)
	}

	return nil
}

// CrearDetalleConTx inserta un detalle de devolucion dentro de una transaccion.
func (r *DevolucionRepositorio) CrearDetalleConTx(tx *sql.Tx, dd *entidades.DetalleDevolucion) error {
	query := `
		INSERT INTO detalle_devoluciones (
			tenant_id, devolucion_id, detalle_venta_id,
			cantidad, reingresa_stock
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	err := tx.QueryRow(
		query,
		dd.TenantID, dd.DevolucionID, dd.DetalleVentaID,
		dd.Cantidad, dd.ReingresaStock,
	).Scan(&dd.ID)

	if err != nil {
		return fmt.Errorf("error al crear detalle de devolucion en transaccion: %w", err)
	}

	return nil
}

// ListarPorVenta obtiene todas las devoluciones asociadas a una venta,
// incluyendo sus detalles.
func (r *DevolucionRepositorio) ListarPorVenta(ventaID int64, tenantID string) ([]entidades.Devolucion, error) {
	query := `
		SELECT
			id, tenant_id, venta_id, usuario_id, tipo,
			motivo, monto_devuelto, COALESCE(metodo_devolucion, ''),
			created_at
		FROM devoluciones
		WHERE venta_id = $1 AND tenant_id = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, ventaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar devoluciones de la venta: %w", err)
	}
	defer rows.Close()

	var devoluciones []entidades.Devolucion
	for rows.Next() {
		var d entidades.Devolucion
		err := rows.Scan(
			&d.ID, &d.TenantID, &d.VentaID, &d.UsuarioID, &d.Tipo,
			&d.Motivo, &d.MontoDevuelto, &d.MetodoDevolucion,
			&d.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear devolucion: %w", err)
		}

		// Obtener los detalles de cada devolucion
		detalles, err := r.listarDetallesPorDevolucion(d.ID, tenantID)
		if err != nil {
			return nil, err
		}
		d.Detalles = detalles

		devoluciones = append(devoluciones, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar devoluciones: %w", err)
	}

	return devoluciones, nil
}

// listarDetallesPorDevolucion obtiene los detalles de una devolucion especifica.
func (r *DevolucionRepositorio) listarDetallesPorDevolucion(devolucionID int64, tenantID string) ([]entidades.DetalleDevolucion, error) {
	query := `
		SELECT
			id, tenant_id, devolucion_id, detalle_venta_id,
			cantidad, reingresa_stock
		FROM detalle_devoluciones
		WHERE devolucion_id = $1 AND tenant_id = $2
		ORDER BY id ASC
	`

	rows, err := r.db.Query(query, devolucionID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar detalles de devolucion: %w", err)
	}
	defer rows.Close()

	var detalles []entidades.DetalleDevolucion
	for rows.Next() {
		var dd entidades.DetalleDevolucion
		err := rows.Scan(
			&dd.ID, &dd.TenantID, &dd.DevolucionID, &dd.DetalleVentaID,
			&dd.Cantidad, &dd.ReingresaStock,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear detalle de devolucion: %w", err)
		}
		detalles = append(detalles, dd)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar detalles de devolucion: %w", err)
	}

	return detalles, nil
}
