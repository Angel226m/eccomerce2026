// Paquete pedidos contiene los repositorios de acceso a datos
// para el modulo de pedidos usando SQL puro con database/sql.
package pedidos

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/pedidos"
)

// PagoPedidoRepositorio gestiona las operaciones de base de datos
// para los pagos asociados a pedidos.
// Esta tabla es INMUTABLE: solo permite INSERT y SELECT.
type PagoPedidoRepositorio struct {
	db *sql.DB
}

// NuevoPagoPedidoRepositorio crea una nueva instancia del repositorio.
func NuevoPagoPedidoRepositorio(db *sql.DB) *PagoPedidoRepositorio {
	return &PagoPedidoRepositorio{db: db}
}

// Crear inserta un nuevo registro de pago para un pedido.
// Este registro es INMUTABLE y no puede ser modificado ni eliminado.
func (r *PagoPedidoRepositorio) Crear(p *entidades.PagoPedido) error {
	query := `
		INSERT INTO pagos_pedido (
			tenant_id, pedido_id, metodo_pago_id, monto,
			referencia, estado, mercadopago_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		p.TenantID, p.PedidoID, p.MetodoPagoID, p.Monto,
		p.Referencia, p.Estado, p.MercadoPagoID,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pago del pedido: %w", err)
	}

	return nil
}

// CrearConTx inserta un pago de pedido dentro de una transaccion existente.
func (r *PagoPedidoRepositorio) CrearConTx(tx *sql.Tx, p *entidades.PagoPedido) error {
	query := `
		INSERT INTO pagos_pedido (
			tenant_id, pedido_id, metodo_pago_id, monto,
			referencia, estado, mercadopago_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		p.TenantID, p.PedidoID, p.MetodoPagoID, p.Monto,
		p.Referencia, p.Estado, p.MercadoPagoID,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pago del pedido en transaccion: %w", err)
	}

	return nil
}

// ListarPorPedido obtiene todos los pagos asociados a un pedido especifico,
// ordenados por fecha de creacion ascendente.
func (r *PagoPedidoRepositorio) ListarPorPedido(pedidoID int64, tenantID string) ([]entidades.PagoPedido, error) {
	query := `
		SELECT
			id, tenant_id, pedido_id, metodo_pago_id, monto,
			COALESCE(referencia, ''), estado, COALESCE(mercadopago_id, ''),
			created_at
		FROM pagos_pedido
		WHERE pedido_id = $1 AND tenant_id = $2
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(query, pedidoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar pagos del pedido: %w", err)
	}
	defer rows.Close()

	var pagos []entidades.PagoPedido
	for rows.Next() {
		var p entidades.PagoPedido
		err := rows.Scan(
			&p.ID, &p.TenantID, &p.PedidoID, &p.MetodoPagoID, &p.Monto,
			&p.Referencia, &p.Estado, &p.MercadoPagoID,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear pago del pedido: %w", err)
		}
		pagos = append(pagos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar pagos del pedido: %w", err)
	}

	return pagos, nil
}
