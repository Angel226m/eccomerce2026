// Paquete pedidos contiene los repositorios de acceso a datos
// para el modulo de pedidos usando SQL puro con database/sql.
package pedidos

import (
	"database/sql"
	"fmt"
	"strings"

	entidades "github.com/shopflow/backend/internal/entidades/pedidos"
)

// DetallePedidoRepositorio gestiona las operaciones de base de datos
// para los detalles (lineas) de un pedido.
type DetallePedidoRepositorio struct {
	db *sql.DB
}

// NuevoDetallePedidoRepositorio crea una nueva instancia del repositorio.
func NuevoDetallePedidoRepositorio(db *sql.DB) *DetallePedidoRepositorio {
	return &DetallePedidoRepositorio{db: db}
}

// CrearBatch inserta multiples lineas de detalle de un pedido en una sola operacion.
// Utiliza una consulta INSERT con multiples filas para mayor eficiencia.
func (r *DetallePedidoRepositorio) CrearBatch(detalles []entidades.DetallePedido) error {
	if len(detalles) == 0 {
		return nil
	}

	// Construir INSERT con multiples filas
	query := `
		INSERT INTO detalle_pedidos (
			tenant_id, pedido_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, notas
		) VALUES
	`

	// Construir los placeholders y valores para cada fila
	var placeholders []string
	var args []interface{}
	argIdx := 1

	for _, d := range detalles {
		placeholder := fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			argIdx, argIdx+1, argIdx+2, argIdx+3, argIdx+4,
			argIdx+5, argIdx+6, argIdx+7, argIdx+8, argIdx+9,
		)
		placeholders = append(placeholders, placeholder)
		args = append(args,
			d.TenantID, d.PedidoID, d.ProductoID, d.VarianteID,
			d.Cantidad, d.PrecioUnitario, d.DescuentoPorcentaje,
			d.DescuentoMonto, d.Subtotal, d.Notas,
		)
		argIdx += 10
	}

	query += strings.Join(placeholders, ", ")

	_, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al crear detalles del pedido en batch: %w", err)
	}

	return nil
}

// CrearBatchConTx inserta multiples detalles dentro de una transaccion existente.
func (r *DetallePedidoRepositorio) CrearBatchConTx(tx *sql.Tx, detalles []entidades.DetallePedido) error {
	if len(detalles) == 0 {
		return nil
	}

	query := `
		INSERT INTO detalle_pedidos (
			tenant_id, pedido_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, notas
		) VALUES
	`

	var placeholders []string
	var args []interface{}
	argIdx := 1

	for _, d := range detalles {
		placeholder := fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			argIdx, argIdx+1, argIdx+2, argIdx+3, argIdx+4,
			argIdx+5, argIdx+6, argIdx+7, argIdx+8, argIdx+9,
		)
		placeholders = append(placeholders, placeholder)
		args = append(args,
			d.TenantID, d.PedidoID, d.ProductoID, d.VarianteID,
			d.Cantidad, d.PrecioUnitario, d.DescuentoPorcentaje,
			d.DescuentoMonto, d.Subtotal, d.Notas,
		)
		argIdx += 10
	}

	query += strings.Join(placeholders, ", ")

	_, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al crear detalles del pedido en transaccion: %w", err)
	}

	return nil
}

// ListarPorPedido obtiene todos los detalles de un pedido especifico.
func (r *DetallePedidoRepositorio) ListarPorPedido(pedidoID int64, tenantID string) ([]entidades.DetallePedido, error) {
	query := `
		SELECT
			id, tenant_id, pedido_id, producto_id, variante_id,
			cantidad, precio_unitario, descuento_porcentaje,
			descuento_monto, subtotal, COALESCE(notas, '')
		FROM detalle_pedidos
		WHERE pedido_id = $1 AND tenant_id = $2
		ORDER BY id ASC
	`

	rows, err := r.db.Query(query, pedidoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar detalles del pedido: %w", err)
	}
	defer rows.Close()

	var detalles []entidades.DetallePedido
	for rows.Next() {
		var d entidades.DetallePedido
		err := rows.Scan(
			&d.ID, &d.TenantID, &d.PedidoID, &d.ProductoID, &d.VarianteID,
			&d.Cantidad, &d.PrecioUnitario, &d.DescuentoPorcentaje,
			&d.DescuentoMonto, &d.Subtotal, &d.Notas,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear detalle del pedido: %w", err)
		}
		detalles = append(detalles, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar detalles del pedido: %w", err)
	}

	return detalles, nil
}

// EliminarPorPedido elimina todos los detalles de un pedido para permitir
// la re-creacion durante una edicion del pedido.
func (r *DetallePedidoRepositorio) EliminarPorPedido(pedidoID int64, tenantID string) error {
	query := `
		DELETE FROM detalle_pedidos
		WHERE pedido_id = $1 AND tenant_id = $2
	`

	_, err := r.db.Exec(query, pedidoID, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar detalles del pedido: %w", err)
	}

	return nil
}

// EliminarPorPedidoConTx elimina todos los detalles de un pedido dentro de una transaccion.
func (r *DetallePedidoRepositorio) EliminarPorPedidoConTx(tx *sql.Tx, pedidoID int64, tenantID string) error {
	query := `
		DELETE FROM detalle_pedidos
		WHERE pedido_id = $1 AND tenant_id = $2
	`

	_, err := tx.Exec(query, pedidoID, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar detalles del pedido en transaccion: %w", err)
	}

	return nil
}
