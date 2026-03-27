// Paquete ventas contiene los repositorios de acceso a datos
// para el modulo de ventas usando SQL puro con database/sql.
package ventas

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	entidades "github.com/shopflow/backend/internal/entidades/ventas"
)

// VentaRepositorio gestiona las operaciones de base de datos para ventas.
type VentaRepositorio struct {
	db *sql.DB
}

// NuevoVentaRepositorio crea una nueva instancia del repositorio de ventas.
func NuevoVentaRepositorio(db *sql.DB) *VentaRepositorio {
	return &VentaRepositorio{db: db}
}

// Crear inserta una nueva venta en la base de datos y asigna el ID y fecha de creacion.
func (r *VentaRepositorio) Crear(v *entidades.Venta) error {
	query := `
		INSERT INTO ventas (
			tenant_id, cierre_caja_id, pedido_id, cliente_id,
			usuario_id, sede_id, numero_venta, tipo_comprobante,
			serie_comprobante, numero_comprobante,
			subtotal, descuento_total, igv, total,
			estado, notas, puntos_acumulados, puntos_canjeados
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10,
			$11, $12, $13, $14,
			$15, $16, $17, $18
		)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		v.TenantID, v.CierreCajaID, v.PedidoID, v.ClienteID,
		v.UsuarioID, v.SedeID, v.NumeroVenta, v.TipoComprobante,
		v.SerieComprobante, v.NumeroComprobante,
		v.Subtotal, v.DescuentoTotal, v.IGV, v.Total,
		v.Estado, v.Notas, v.PuntosAcumulados, v.PuntosCanjeados,
	).Scan(&v.ID, &v.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear venta: %w", err)
	}

	return nil
}

// CrearConTx inserta una nueva venta dentro de una transaccion existente.
func (r *VentaRepositorio) CrearConTx(tx *sql.Tx, v *entidades.Venta) error {
	query := `
		INSERT INTO ventas (
			tenant_id, cierre_caja_id, pedido_id, cliente_id,
			usuario_id, sede_id, numero_venta, tipo_comprobante,
			serie_comprobante, numero_comprobante,
			subtotal, descuento_total, igv, total,
			estado, notas, puntos_acumulados, puntos_canjeados
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10,
			$11, $12, $13, $14,
			$15, $16, $17, $18
		)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		v.TenantID, v.CierreCajaID, v.PedidoID, v.ClienteID,
		v.UsuarioID, v.SedeID, v.NumeroVenta, v.TipoComprobante,
		v.SerieComprobante, v.NumeroComprobante,
		v.Subtotal, v.DescuentoTotal, v.IGV, v.Total,
		v.Estado, v.Notas, v.PuntosAcumulados, v.PuntosCanjeados,
	).Scan(&v.ID, &v.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear venta en transaccion: %w", err)
	}

	return nil
}

// ObtenerPorID obtiene una venta por su ID con informacion del cliente y usuario.
func (r *VentaRepositorio) ObtenerPorID(id int64, tenantID string) (*entidades.Venta, error) {
	query := `
		SELECT
			v.id, v.tenant_id, v.cierre_caja_id, v.pedido_id, v.cliente_id,
			v.usuario_id, v.sede_id, v.numero_venta, v.tipo_comprobante,
			COALESCE(v.serie_comprobante, ''), COALESCE(v.numero_comprobante, ''),
			v.subtotal, v.descuento_total, v.igv, v.total,
			v.estado, COALESCE(v.motivo_anulacion, ''), COALESCE(v.notas, ''),
			v.puntos_acumulados, v.puntos_canjeados,
			v.eliminado, v.created_at, v.updated_at,
			COALESCE(c.nombres || ' ' || c.apellidos, c.razon_social, '') AS cliente_nombre,
			COALESCE(u.nombre || ' ' || u.apellidos, '') AS usuario_nombre
		FROM ventas v
		LEFT JOIN clientes c ON c.id = v.cliente_id AND c.tenant_id = v.tenant_id
		LEFT JOIN usuarios u ON u.id = v.usuario_id AND u.tenant_id = v.tenant_id
		WHERE v.id = $1 AND v.tenant_id = $2 AND v.eliminado = false
	`

	var v entidades.Venta
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&v.ID, &v.TenantID, &v.CierreCajaID, &v.PedidoID, &v.ClienteID,
		&v.UsuarioID, &v.SedeID, &v.NumeroVenta, &v.TipoComprobante,
		&v.SerieComprobante, &v.NumeroComprobante,
		&v.Subtotal, &v.DescuentoTotal, &v.IGV, &v.Total,
		&v.Estado, &v.MotivoAnulacion, &v.Notas,
		&v.PuntosAcumulados, &v.PuntosCanjeados,
		&v.Eliminado, &v.CreatedAt, &v.UpdatedAt,
		&v.ClienteNombre, &v.UsuarioNombre,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("venta con ID %d no encontrada", id)
		}
		return nil, fmt.Errorf("error al obtener venta: %w", err)
	}

	return &v, nil
}

// Listar obtiene una lista paginada de ventas con filtros opcionales
// por sede y rango de fechas.
func (r *VentaRepositorio) Listar(tenantID string, pagina, limite int, sedeID *int, fechaInicio, fechaFin *time.Time) ([]entidades.Venta, int64, error) {
	// Construir la consulta base con filtros dinamicos
	baseQuery := `
		FROM ventas v
		LEFT JOIN clientes c ON c.id = v.cliente_id AND c.tenant_id = v.tenant_id
		LEFT JOIN usuarios u ON u.id = v.usuario_id AND u.tenant_id = v.tenant_id
		WHERE v.tenant_id = $1 AND v.eliminado = false
	`

	args := []interface{}{tenantID}
	argIdx := 2

	// Filtro por sede
	if sedeID != nil {
		baseQuery += fmt.Sprintf(" AND v.sede_id = $%d", argIdx)
		args = append(args, *sedeID)
		argIdx++
	}

	// Filtro por fecha de inicio
	if fechaInicio != nil {
		baseQuery += fmt.Sprintf(" AND v.created_at >= $%d", argIdx)
		args = append(args, *fechaInicio)
		argIdx++
	}

	// Filtro por fecha de fin
	if fechaFin != nil {
		baseQuery += fmt.Sprintf(" AND v.created_at <= $%d", argIdx)
		args = append(args, *fechaFin)
		argIdx++
	}

	// Contar total de registros
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar ventas: %w", err)
	}

	// Obtener registros paginados
	selectQuery := `
		SELECT
			v.id, v.tenant_id, v.cierre_caja_id, v.pedido_id, v.cliente_id,
			v.usuario_id, v.sede_id, v.numero_venta, v.tipo_comprobante,
			v.subtotal, v.descuento_total, v.igv, v.total,
			v.estado, v.puntos_acumulados, v.puntos_canjeados,
			v.eliminado, v.created_at, v.updated_at,
			COALESCE(c.nombres || ' ' || c.apellidos, c.razon_social, '') AS cliente_nombre,
			COALESCE(u.nombre || ' ' || u.apellidos, '') AS usuario_nombre
	` + baseQuery + fmt.Sprintf(" ORDER BY v.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)

	offset := (pagina - 1) * limite
	args = append(args, limite, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar ventas: %w", err)
	}
	defer rows.Close()

	var ventasList []entidades.Venta
	for rows.Next() {
		var v entidades.Venta
		err := rows.Scan(
			&v.ID, &v.TenantID, &v.CierreCajaID, &v.PedidoID, &v.ClienteID,
			&v.UsuarioID, &v.SedeID, &v.NumeroVenta, &v.TipoComprobante,
			&v.Subtotal, &v.DescuentoTotal, &v.IGV, &v.Total,
			&v.Estado, &v.PuntosAcumulados, &v.PuntosCanjeados,
			&v.Eliminado, &v.CreatedAt, &v.UpdatedAt,
			&v.ClienteNombre, &v.UsuarioNombre,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error al escanear venta: %w", err)
		}
		ventasList = append(ventasList, v)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar ventas: %w", err)
	}

	return ventasList, total, nil
}

// Anular marca una venta como anulada con un motivo.
func (r *VentaRepositorio) Anular(id int64, tenantID, motivo string) error {
	query := `
		UPDATE ventas
		SET estado = 'anulada', motivo_anulacion = $3, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false AND estado = 'completada'
	`

	resultado, err := r.db.Exec(query, id, tenantID, motivo)
	if err != nil {
		return fmt.Errorf("error al anular venta: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("venta con ID %d no encontrada o no se puede anular (solo ventas completadas)", id)
	}

	return nil
}

// AnularConTx marca una venta como anulada dentro de una transaccion.
func (r *VentaRepositorio) AnularConTx(tx *sql.Tx, id int64, tenantID, motivo string) error {
	query := `
		UPDATE ventas
		SET estado = 'anulada', motivo_anulacion = $3, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false AND estado = 'completada'
	`

	resultado, err := tx.Exec(query, id, tenantID, motivo)
	if err != nil {
		return fmt.Errorf("error al anular venta en transaccion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("venta con ID %d no encontrada o no se puede anular", id)
	}

	return nil
}

// ActualizarEstadoConTx actualiza el estado de una venta dentro de una transaccion.
func (r *VentaRepositorio) ActualizarEstadoConTx(tx *sql.Tx, id int64, tenantID, estado string) error {
	query := `
		UPDATE ventas
		SET estado = $3, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`

	resultado, err := tx.Exec(query, id, tenantID, estado)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de venta: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("venta con ID %d no encontrada para actualizar estado", id)
	}

	return nil
}

// ContarPorPeriodo cuenta el numero de ventas en un periodo de tiempo.
func (r *VentaRepositorio) ContarPorPeriodo(tenantID string, fechaInicio, fechaFin time.Time) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM ventas
		WHERE tenant_id = $1
			AND eliminado = false
			AND estado = 'completada'
			AND created_at >= $2
			AND created_at <= $3
	`

	var total int64
	err := r.db.QueryRow(query, tenantID, fechaInicio, fechaFin).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error al contar ventas por periodo: %w", err)
	}

	return total, nil
}

// TotalPorPeriodo calcula el monto total de ventas en un periodo de tiempo.
func (r *VentaRepositorio) TotalPorPeriodo(tenantID string, fechaInicio, fechaFin time.Time) (float64, error) {
	query := `
		SELECT COALESCE(SUM(total), 0)
		FROM ventas
		WHERE tenant_id = $1
			AND eliminado = false
			AND estado = 'completada'
			AND created_at >= $2
			AND created_at <= $3
	`

	var totalMonto float64
	err := r.db.QueryRow(query, tenantID, fechaInicio, fechaFin).Scan(&totalMonto)
	if err != nil {
		return 0, fmt.Errorf("error al calcular total de ventas por periodo: %w", err)
	}

	return totalMonto, nil
}
