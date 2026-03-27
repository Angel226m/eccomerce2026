package inventario

import (
	"database/sql"
	"fmt"
	"time"

	entidades "github.com/shopflow/backend/internal/entidades/inventario"
)

// MovimientoInventarioRepositorio gestiona el acceso a datos de los movimientos de inventario.
// Los movimientos son INMUTABLES: solo se pueden crear y consultar, nunca actualizar ni eliminar.
type MovimientoInventarioRepositorio struct {
	db *sql.DB
}

// NuevoMovimientoInventarioRepositorio crea una nueva instancia de MovimientoInventarioRepositorio
func NuevoMovimientoInventarioRepositorio(db *sql.DB) *MovimientoInventarioRepositorio {
	return &MovimientoInventarioRepositorio{db: db}
}

// Crear inserta un nuevo movimiento de inventario en la base de datos.
// Esta es la unica operacion de escritura permitida ya que los movimientos son inmutables.
func (r *MovimientoInventarioRepositorio) Crear(tx *sql.Tx, m *entidades.MovimientoInventario) error {
	return tx.QueryRow(`
		INSERT INTO movimientos_inventario (tenant_id, producto_id, variante_id, sede_id,
			tipo, cantidad, stock_anterior, stock_resultante,
			referencia_tipo, referencia_id, motivo, usuario_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id, created_at`,
		m.TenantID, m.ProductoID, m.VarianteID, m.SedeID,
		m.Tipo, m.Cantidad, m.StockAnterior, m.StockResultante,
		m.ReferenciaTipo, m.ReferenciaID, m.Motivo, m.UsuarioID,
	).Scan(&m.ID, &m.CreatedAt)
}

// ListarPorProducto devuelve los movimientos de un producto especifico con paginacion.
// Permite filtrar opcionalmente por variante y sede.
func (r *MovimientoInventarioRepositorio) ListarPorProducto(tenantID string, productoID int64, pagina, limite int) ([]entidades.MovimientoInventario, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM movimientos_inventario WHERE tenant_id=$1 AND producto_id=$2",
		tenantID, productoID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar movimientos del producto: %w", err)
	}

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT id, tenant_id, producto_id, variante_id, sede_id,
			tipo, cantidad, stock_anterior, stock_resultante,
			referencia_tipo, referencia_id, motivo, usuario_id, created_at
		FROM movimientos_inventario
		WHERE tenant_id=$1 AND producto_id=$2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		tenantID, productoID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar movimientos del producto: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de movimientos
	var movimientos []entidades.MovimientoInventario
	for rows.Next() {
		var m entidades.MovimientoInventario
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ProductoID, &m.VarianteID, &m.SedeID,
			&m.Tipo, &m.Cantidad, &m.StockAnterior, &m.StockResultante,
			&m.ReferenciaTipo, &m.ReferenciaID, &m.Motivo, &m.UsuarioID, &m.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("error al escanear movimiento de inventario: %w", err)
		}
		movimientos = append(movimientos, m)
	}
	return movimientos, total, nil
}

// ListarPorFecha devuelve los movimientos de inventario del tenant en un rango de fechas con paginacion.
// Util para auditorias y reportes de movimientos en un periodo especifico.
func (r *MovimientoInventarioRepositorio) ListarPorFecha(tenantID string, fechaInicio, fechaFin time.Time, pagina, limite int) ([]entidades.MovimientoInventario, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM movimientos_inventario WHERE tenant_id=$1 AND created_at >= $2 AND created_at <= $3",
		tenantID, fechaInicio, fechaFin,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar movimientos por fecha: %w", err)
	}

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT id, tenant_id, producto_id, variante_id, sede_id,
			tipo, cantidad, stock_anterior, stock_resultante,
			referencia_tipo, referencia_id, motivo, usuario_id, created_at
		FROM movimientos_inventario
		WHERE tenant_id=$1 AND created_at >= $2 AND created_at <= $3
		ORDER BY created_at DESC LIMIT $4 OFFSET $5`,
		tenantID, fechaInicio, fechaFin, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar movimientos por fecha: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de movimientos
	var movimientos []entidades.MovimientoInventario
	for rows.Next() {
		var m entidades.MovimientoInventario
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ProductoID, &m.VarianteID, &m.SedeID,
			&m.Tipo, &m.Cantidad, &m.StockAnterior, &m.StockResultante,
			&m.ReferenciaTipo, &m.ReferenciaID, &m.Motivo, &m.UsuarioID, &m.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("error al escanear movimiento de inventario: %w", err)
		}
		movimientos = append(movimientos, m)
	}
	return movimientos, total, nil
}
