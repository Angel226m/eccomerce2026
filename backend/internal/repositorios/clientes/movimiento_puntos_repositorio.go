package clientes

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/clientes"
)

// MovimientoPuntosRepositorio gestiona el acceso a datos de los movimientos de puntos de fidelidad.
// Los movimientos son INMUTABLES: solo se pueden crear y consultar, nunca actualizar ni eliminar.
type MovimientoPuntosRepositorio struct {
	db *sql.DB
}

// NuevoMovimientoPuntosRepositorio crea una nueva instancia de MovimientoPuntosRepositorio
func NuevoMovimientoPuntosRepositorio(db *sql.DB) *MovimientoPuntosRepositorio {
	return &MovimientoPuntosRepositorio{db: db}
}

// Crear inserta un nuevo movimiento de puntos de fidelidad en la base de datos.
// Esta es la unica operacion de escritura permitida ya que los movimientos son inmutables.
func (r *MovimientoPuntosRepositorio) Crear(m *entidades.MovimientoPuntos) error {
	return r.db.QueryRow(`
		INSERT INTO movimientos_puntos (tenant_id, cliente_id, tipo, puntos,
			puntos_anteriores, puntos_resultantes, referencia_tipo, referencia_id, motivo)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, created_at`,
		m.TenantID, m.ClienteID, m.Tipo, m.Puntos,
		m.PuntosAnteriores, m.PuntosResultantes,
		m.ReferenciaTipo, m.ReferenciaID, m.Motivo,
	).Scan(&m.ID, &m.CreatedAt)
}

// ListarPorCliente devuelve los movimientos de puntos de un cliente con paginacion.
// Ordenados por fecha de creacion descendente (mas recientes primero).
func (r *MovimientoPuntosRepositorio) ListarPorCliente(clienteID int64, tenantID string, pagina, limite int) ([]entidades.MovimientoPuntos, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM movimientos_puntos WHERE cliente_id=$1 AND tenant_id=$2",
		clienteID, tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar movimientos de puntos: %w", err)
	}

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT id, tenant_id, cliente_id, tipo, puntos,
			puntos_anteriores, puntos_resultantes,
			referencia_tipo, referencia_id, motivo, created_at
		FROM movimientos_puntos
		WHERE cliente_id=$1 AND tenant_id=$2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		clienteID, tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar movimientos de puntos: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de movimientos
	var movimientos []entidades.MovimientoPuntos
	for rows.Next() {
		var m entidades.MovimientoPuntos
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ClienteID, &m.Tipo, &m.Puntos,
			&m.PuntosAnteriores, &m.PuntosResultantes,
			&m.ReferenciaTipo, &m.ReferenciaID, &m.Motivo, &m.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("error al escanear movimiento de puntos: %w", err)
		}
		movimientos = append(movimientos, m)
	}
	return movimientos, total, nil
}
