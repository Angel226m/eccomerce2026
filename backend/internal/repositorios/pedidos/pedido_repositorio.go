// Paquete pedidos contiene los repositorios de acceso a datos
// para el modulo de pedidos usando SQL puro con database/sql.
package pedidos

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	entidades "github.com/shopflow/backend/internal/entidades/pedidos"
)

// PedidoRepositorio gestiona las operaciones de base de datos para pedidos.
type PedidoRepositorio struct {
	db *sql.DB
}

// NuevoPedidoRepositorio crea una nueva instancia del repositorio de pedidos.
func NuevoPedidoRepositorio(db *sql.DB) *PedidoRepositorio {
	return &PedidoRepositorio{db: db}
}

// Crear inserta un nuevo pedido en la base de datos y asigna el ID y fecha de creacion.
func (r *PedidoRepositorio) Crear(p *entidades.Pedido) error {
	query := `
		INSERT INTO pedidos (
			tenant_id, cliente_id, sede_id, vendedor_id, numero_pedido,
			origen, estado, tipo_entrega, direccion_entrega_id,
			subtotal, descuento_total, costo_envio, igv, total,
			estado_pago, monto_pagado, notas_cliente, notas_internas,
			fecha_entrega_estimada
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13, $14,
			$15, $16, $17, $18,
			$19
		)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		p.TenantID, p.ClienteID, p.SedeID, p.VendedorID, p.NumeroPedido,
		p.Origen, p.Estado, p.TipoEntrega, p.DireccionEntregaID,
		p.Subtotal, p.DescuentoTotal, p.CostoEnvio, p.IGV, p.Total,
		p.EstadoPago, p.MontoPagado, p.NotasCliente, p.NotasInternas,
		p.FechaEntregaEstimada,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pedido: %w", err)
	}

	return nil
}

// CrearConTx inserta un nuevo pedido dentro de una transaccion existente.
func (r *PedidoRepositorio) CrearConTx(tx *sql.Tx, p *entidades.Pedido) error {
	query := `
		INSERT INTO pedidos (
			tenant_id, cliente_id, sede_id, vendedor_id, numero_pedido,
			origen, estado, tipo_entrega, direccion_entrega_id,
			subtotal, descuento_total, costo_envio, igv, total,
			estado_pago, monto_pagado, notas_cliente, notas_internas,
			fecha_entrega_estimada
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13, $14,
			$15, $16, $17, $18,
			$19
		)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		p.TenantID, p.ClienteID, p.SedeID, p.VendedorID, p.NumeroPedido,
		p.Origen, p.Estado, p.TipoEntrega, p.DireccionEntregaID,
		p.Subtotal, p.DescuentoTotal, p.CostoEnvio, p.IGV, p.Total,
		p.EstadoPago, p.MontoPagado, p.NotasCliente, p.NotasInternas,
		p.FechaEntregaEstimada,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pedido en transaccion: %w", err)
	}

	return nil
}

// ObtenerPorID obtiene un pedido por su ID con LEFT JOIN a clientes para el nombre.
func (r *PedidoRepositorio) ObtenerPorID(id int64, tenantID string) (*entidades.Pedido, error) {
	query := `
		SELECT
			p.id, p.tenant_id, p.cliente_id, p.sede_id, p.vendedor_id,
			p.venta_id, p.numero_pedido, p.origen, p.estado, p.tipo_entrega,
			p.direccion_entrega_id, p.subtotal, p.descuento_total,
			p.costo_envio, p.igv, p.total, p.estado_pago, p.monto_pagado,
			p.notas_cliente, p.notas_internas,
			p.fecha_confirmacion, p.fecha_despacho, p.fecha_entrega,
			p.fecha_entrega_estimada, p.eliminado, p.created_at, p.updated_at,
			COALESCE(c.nombres || ' ' || c.apellidos, c.razon_social, '') AS cliente_nombre
		FROM pedidos p
		LEFT JOIN clientes c ON c.id = p.cliente_id AND c.tenant_id = p.tenant_id
		WHERE p.id = $1 AND p.tenant_id = $2 AND p.eliminado = false
	`

	var p entidades.Pedido
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.ClienteID, &p.SedeID, &p.VendedorID,
		&p.VentaID, &p.NumeroPedido, &p.Origen, &p.Estado, &p.TipoEntrega,
		&p.DireccionEntregaID, &p.Subtotal, &p.DescuentoTotal,
		&p.CostoEnvio, &p.IGV, &p.Total, &p.EstadoPago, &p.MontoPagado,
		&p.NotasCliente, &p.NotasInternas,
		&p.FechaConfirmacion, &p.FechaDespacho, &p.FechaEntrega,
		&p.FechaEntregaEstimada, &p.Eliminado, &p.CreatedAt, &p.UpdatedAt,
		&p.ClienteNombre,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pedido con ID %d no encontrado", id)
		}
		return nil, fmt.Errorf("error al obtener pedido: %w", err)
	}

	return &p, nil
}

// Listar obtiene una lista paginada de pedidos, con filtros opcionales por estado y sede.
func (r *PedidoRepositorio) Listar(tenantID string, pagina, limite int, estado string, sedeID *int) ([]entidades.Pedido, int64, error) {
	// Construir la consulta base con filtros dinamicos
	baseQuery := `
		FROM pedidos p
		LEFT JOIN clientes c ON c.id = p.cliente_id AND c.tenant_id = p.tenant_id
		WHERE p.tenant_id = $1 AND p.eliminado = false
	`

	// Parametros dinamicos
	args := []interface{}{tenantID}
	argIdx := 2

	// Filtro por estado si se proporciona
	if estado != "" {
		baseQuery += fmt.Sprintf(" AND p.estado = $%d", argIdx)
		args = append(args, estado)
		argIdx++
	}

	// Filtro por sede si se proporciona
	if sedeID != nil {
		baseQuery += fmt.Sprintf(" AND p.sede_id = $%d", argIdx)
		args = append(args, *sedeID)
		argIdx++
	}

	// Contar el total de registros
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar pedidos: %w", err)
	}

	// Obtener los registros paginados
	selectQuery := `
		SELECT
			p.id, p.tenant_id, p.cliente_id, p.sede_id, p.vendedor_id,
			p.venta_id, p.numero_pedido, p.origen, p.estado, p.tipo_entrega,
			p.subtotal, p.descuento_total, p.costo_envio, p.igv, p.total,
			p.estado_pago, p.monto_pagado, p.eliminado,
			p.created_at, p.updated_at,
			COALESCE(c.nombres || ' ' || c.apellidos, c.razon_social, '') AS cliente_nombre
	` + baseQuery + fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)

	offset := (pagina - 1) * limite
	args = append(args, limite, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar pedidos: %w", err)
	}
	defer rows.Close()

	var pedidos []entidades.Pedido
	for rows.Next() {
		var p entidades.Pedido
		err := rows.Scan(
			&p.ID, &p.TenantID, &p.ClienteID, &p.SedeID, &p.VendedorID,
			&p.VentaID, &p.NumeroPedido, &p.Origen, &p.Estado, &p.TipoEntrega,
			&p.Subtotal, &p.DescuentoTotal, &p.CostoEnvio, &p.IGV, &p.Total,
			&p.EstadoPago, &p.MontoPagado, &p.Eliminado,
			&p.CreatedAt, &p.UpdatedAt,
			&p.ClienteNombre,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error al escanear pedido: %w", err)
		}
		pedidos = append(pedidos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar pedidos: %w", err)
	}

	return pedidos, total, nil
}

// ActualizarEstado actualiza el estado de un pedido y las fechas asociadas segun el nuevo estado.
func (r *PedidoRepositorio) ActualizarEstado(id int64, tenantID, estado string) error {
	// Construir campos adicionales segun el estado
	setClauses := []string{"estado = $3", "updated_at = NOW()"}
	args := []interface{}{id, tenantID, estado}

	// Actualizar fechas segun el estado
	switch estado {
	case "confirmado":
		setClauses = append(setClauses, "fecha_confirmacion = NOW()")
	case "enviado":
		setClauses = append(setClauses, "fecha_despacho = NOW()")
	case "entregado":
		setClauses = append(setClauses, "fecha_entrega = NOW()")
	}

	query := fmt.Sprintf(`
		UPDATE pedidos
		SET %s
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`, strings.Join(setClauses, ", "))

	resultado, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al actualizar estado del pedido: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para actualizar estado", id)
	}

	return nil
}

// ActualizarEstadoConTx actualiza el estado del pedido dentro de una transaccion.
func (r *PedidoRepositorio) ActualizarEstadoConTx(tx *sql.Tx, id int64, tenantID, estado string) error {
	setClauses := []string{"estado = $3", "updated_at = NOW()"}
	args := []interface{}{id, tenantID, estado}

	switch estado {
	case "confirmado":
		setClauses = append(setClauses, "fecha_confirmacion = NOW()")
	case "enviado":
		setClauses = append(setClauses, "fecha_despacho = NOW()")
	case "entregado":
		setClauses = append(setClauses, "fecha_entrega = NOW()")
	}

	query := fmt.Sprintf(`
		UPDATE pedidos
		SET %s
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`, strings.Join(setClauses, ", "))

	resultado, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("error al actualizar estado del pedido en transaccion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para actualizar estado", id)
	}

	return nil
}

// ActualizarEstadoPago actualiza el estado de pago y monto pagado de un pedido.
func (r *PedidoRepositorio) ActualizarEstadoPago(id int64, tenantID, estadoPago string, montoPagado float64) error {
	query := `
		UPDATE pedidos
		SET estado_pago = $3, monto_pagado = $4, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`

	resultado, err := r.db.Exec(query, id, tenantID, estadoPago, montoPagado)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de pago del pedido: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para actualizar pago", id)
	}

	return nil
}

// ActualizarEstadoPagoConTx actualiza el estado de pago dentro de una transaccion.
func (r *PedidoRepositorio) ActualizarEstadoPagoConTx(tx *sql.Tx, id int64, tenantID, estadoPago string, montoPagado float64) error {
	query := `
		UPDATE pedidos
		SET estado_pago = $3, monto_pagado = $4, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`

	resultado, err := tx.Exec(query, id, tenantID, estadoPago, montoPagado)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de pago en transaccion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para actualizar pago", id)
	}

	return nil
}

// AsignarVenta asocia una venta al pedido una vez que se convierte a venta.
func (r *PedidoRepositorio) AsignarVenta(pedidoID int64, ventaID int64, tenantID string) error {
	query := `
		UPDATE pedidos
		SET venta_id = $3, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`

	resultado, err := r.db.Exec(query, pedidoID, tenantID, ventaID)
	if err != nil {
		return fmt.Errorf("error al asignar venta al pedido: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para asignar venta", pedidoID)
	}

	return nil
}

// AsignarVentaConTx asocia una venta al pedido dentro de una transaccion.
func (r *PedidoRepositorio) AsignarVentaConTx(tx *sql.Tx, pedidoID int64, ventaID int64, tenantID string) error {
	query := `
		UPDATE pedidos
		SET venta_id = $3, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false
	`

	resultado, err := tx.Exec(query, pedidoID, tenantID, ventaID)
	if err != nil {
		return fmt.Errorf("error al asignar venta al pedido en transaccion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("pedido con ID %d no encontrado para asignar venta", pedidoID)
	}

	return nil
}
