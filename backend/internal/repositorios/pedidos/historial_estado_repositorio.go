// Paquete pedidos contiene los repositorios de acceso a datos
// para el modulo de pedidos usando SQL puro con database/sql.
package pedidos

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/pedidos"
)

// HistorialEstadoPedidoRepositorio gestiona las operaciones de base de datos
// para el historial de cambios de estado de pedidos.
// Esta tabla es INMUTABLE: solo permite INSERT y SELECT.
type HistorialEstadoPedidoRepositorio struct {
	db *sql.DB
}

// NuevoHistorialEstadoPedidoRepositorio crea una nueva instancia del repositorio.
func NuevoHistorialEstadoPedidoRepositorio(db *sql.DB) *HistorialEstadoPedidoRepositorio {
	return &HistorialEstadoPedidoRepositorio{db: db}
}

// Crear inserta un nuevo registro de historial de estado del pedido.
// Este registro es INMUTABLE y no puede ser modificado ni eliminado.
func (r *HistorialEstadoPedidoRepositorio) Crear(h *entidades.HistorialEstadoPedido) error {
	query := `
		INSERT INTO historial_estados_pedido (
			tenant_id, pedido_id, estado_anterior, estado_nuevo,
			usuario_id, motivo
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		h.TenantID, h.PedidoID, h.EstadoAnterior, h.EstadoNuevo,
		h.UsuarioID, h.Motivo,
	).Scan(&h.ID, &h.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear historial de estado del pedido: %w", err)
	}

	return nil
}

// CrearConTx inserta un historial de estado dentro de una transaccion existente.
func (r *HistorialEstadoPedidoRepositorio) CrearConTx(tx *sql.Tx, h *entidades.HistorialEstadoPedido) error {
	query := `
		INSERT INTO historial_estados_pedido (
			tenant_id, pedido_id, estado_anterior, estado_nuevo,
			usuario_id, motivo
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		h.TenantID, h.PedidoID, h.EstadoAnterior, h.EstadoNuevo,
		h.UsuarioID, h.Motivo,
	).Scan(&h.ID, &h.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear historial de estado en transaccion: %w", err)
	}

	return nil
}

// ListarPorPedido obtiene todo el historial de estados de un pedido,
// ordenado cronologicamente por fecha de creacion.
func (r *HistorialEstadoPedidoRepositorio) ListarPorPedido(pedidoID int64, tenantID string) ([]entidades.HistorialEstadoPedido, error) {
	query := `
		SELECT
			id, tenant_id, pedido_id, COALESCE(estado_anterior, ''),
			estado_nuevo, usuario_id, COALESCE(motivo, ''), created_at
		FROM historial_estados_pedido
		WHERE pedido_id = $1 AND tenant_id = $2
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(query, pedidoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar historial de estados del pedido: %w", err)
	}
	defer rows.Close()

	var historial []entidades.HistorialEstadoPedido
	for rows.Next() {
		var h entidades.HistorialEstadoPedido
		err := rows.Scan(
			&h.ID, &h.TenantID, &h.PedidoID, &h.EstadoAnterior,
			&h.EstadoNuevo, &h.UsuarioID, &h.Motivo, &h.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear historial de estado: %w", err)
		}
		historial = append(historial, h)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar historial de estados: %w", err)
	}

	return historial, nil
}
