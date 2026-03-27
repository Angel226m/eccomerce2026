// Paquete ventas contiene los repositorios de acceso a datos
// para el modulo de ventas usando SQL puro con database/sql.
package ventas

import (
	"database/sql"
	"fmt"
	"strings"

	entidades "github.com/shopflow/backend/internal/entidades/ventas"
)

// DetalleVentaRepositorio gestiona las operaciones de base de datos
// para los detalles (lineas) de una venta.
type DetalleVentaRepositorio struct {
	db *sql.DB
}

// NuevoDetalleVentaRepositorio crea una nueva instancia del repositorio.
func NuevoDetalleVentaRepositorio(db *sql.DB) *DetalleVentaRepositorio {
	return &DetalleVentaRepositorio{db: db}
}

// CrearBatch inserta multiples lineas de detalle de una venta en una sola operacion.
// Utiliza una consulta INSERT con multiples filas para mayor eficiencia.
func (r *DetalleVentaRepositorio) CrearBatch(detalles []entidades.DetalleVenta) error {
	if len(detalles) == 0 {
		return nil
	}

	query := `
		INSERT INTO detalle_ventas (
			tenant_id, venta_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, costo_unitario, igv_item
		) VALUES
	`

	var placeholders []string
	var args []interface{}
	argIdx := 1

	for _, d := range detalles {
		placeholder := fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			argIdx, argIdx+1, argIdx+2, argIdx+3, argIdx+4,
			argIdx+5, argIdx+6, argIdx+7, argIdx+8, argIdx+9, argIdx+10,
		)
		placeholders = append(placeholders, placeholder)
		args = append(args,
			d.TenantID, d.VentaID, d.ProductoID, d.VarianteID,
			d.Cantidad, d.PrecioUnitario, d.DescuentoPorcentaje,
			d.DescuentoMonto, d.Subtotal, d.CostoUnitario, d.IGVItem,
		)
		argIdx += 11
	}

	query += strings.Join(placeholders, ", ")

	_, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al crear detalles de venta en batch: %w", err)
	}

	return nil
}

// CrearBatchConTx inserta multiples detalles de venta dentro de una transaccion.
func (r *DetalleVentaRepositorio) CrearBatchConTx(tx *sql.Tx, detalles []entidades.DetalleVenta) error {
	if len(detalles) == 0 {
		return nil
	}

	query := `
		INSERT INTO detalle_ventas (
			tenant_id, venta_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, costo_unitario, igv_item
		) VALUES
	`

	var placeholders []string
	var args []interface{}
	argIdx := 1

	for _, d := range detalles {
		placeholder := fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			argIdx, argIdx+1, argIdx+2, argIdx+3, argIdx+4,
			argIdx+5, argIdx+6, argIdx+7, argIdx+8, argIdx+9, argIdx+10,
		)
		placeholders = append(placeholders, placeholder)
		args = append(args,
			d.TenantID, d.VentaID, d.ProductoID, d.VarianteID,
			d.Cantidad, d.PrecioUnitario, d.DescuentoPorcentaje,
			d.DescuentoMonto, d.Subtotal, d.CostoUnitario, d.IGVItem,
		)
		argIdx += 11
	}

	query += strings.Join(placeholders, ", ")

	_, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al crear detalles de venta en transaccion: %w", err)
	}

	return nil
}

// ListarPorVenta obtiene todos los detalles de una venta especifica.
func (r *DetalleVentaRepositorio) ListarPorVenta(ventaID int64, tenantID string) ([]entidades.DetalleVenta, error) {
	query := `
		SELECT
			id, tenant_id, venta_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, costo_unitario, igv_item
		FROM detalle_ventas
		WHERE venta_id = $1 AND tenant_id = $2
		ORDER BY id ASC
	`

	rows, err := r.db.Query(query, ventaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar detalles de la venta: %w", err)
	}
	defer rows.Close()

	var detalles []entidades.DetalleVenta
	for rows.Next() {
		var d entidades.DetalleVenta
		err := rows.Scan(
			&d.ID, &d.TenantID, &d.VentaID, &d.ProductoID, &d.VarianteID,
			&d.Cantidad, &d.PrecioUnitario, &d.DescuentoPorcentaje,
			&d.DescuentoMonto, &d.Subtotal, &d.CostoUnitario, &d.IGVItem,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear detalle de la venta: %w", err)
		}
		detalles = append(detalles, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar detalles de la venta: %w", err)
	}

	return detalles, nil
}
