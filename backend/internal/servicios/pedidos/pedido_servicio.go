// Paquete pedidos contiene la logica de negocio del modulo de pedidos.
// Coordina operaciones entre repositorios y aplica reglas de negocio
// como validacion de transiciones de estado y generacion de numeros.
package pedidos

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidadesPedidos "github.com/shopflow/backend/internal/entidades/pedidos"
	entidadesVentas "github.com/shopflow/backend/internal/entidades/ventas"
	repoPedidos "github.com/shopflow/backend/internal/repositorios/pedidos"
	repoVentas "github.com/shopflow/backend/internal/repositorios/ventas"
	"github.com/shopflow/backend/internal/utils"
)

// transicionesValidas define las transiciones de estado permitidas para un pedido.
// Cada estado tiene una lista de estados a los que puede transicionar.
var transicionesValidas = map[string][]string{
	"borrador":       {"confirmado", "cancelado"},
	"confirmado":     {"en_preparacion", "cancelado"},
	"en_preparacion": {"listo", "cancelado"},
	"listo":          {"enviado", "entregado", "cancelado"},
	"enviado":        {"entregado"},
	"entregado":      {"completado", "devuelto"},
	"completado":     {"devuelto"},
}

// PedidoServicio contiene la logica de negocio para la gestion de pedidos.
type PedidoServicio struct {
	db                *sql.DB
	cfg               *config.Config
	pedidoRepo        *repoPedidos.PedidoRepositorio
	detalleRepo       *repoPedidos.DetallePedidoRepositorio
	historialRepo     *repoPedidos.HistorialEstadoPedidoRepositorio
	pagoRepo          *repoPedidos.PagoPedidoRepositorio
	ventaRepo         *repoVentas.VentaRepositorio
	detalleVentaRepo  *repoVentas.DetalleVentaRepositorio
	pagoVentaRepo     *repoVentas.PagoVentaRepositorio
	cierreCajaRepo    *repoVentas.CierreCajaRepositorio
}

// NuevoPedidoServicio crea una nueva instancia del servicio de pedidos
// con todas las dependencias necesarias.
func NuevoPedidoServicio(db *sql.DB, cfg *config.Config) *PedidoServicio {
	return &PedidoServicio{
		db:                db,
		cfg:               cfg,
		pedidoRepo:        repoPedidos.NuevoPedidoRepositorio(db),
		detalleRepo:       repoPedidos.NuevoDetallePedidoRepositorio(db),
		historialRepo:     repoPedidos.NuevoHistorialEstadoPedidoRepositorio(db),
		pagoRepo:          repoPedidos.NuevoPagoPedidoRepositorio(db),
		ventaRepo:         repoVentas.NuevoVentaRepositorio(db),
		detalleVentaRepo:  repoVentas.NuevoDetalleVentaRepositorio(db),
		pagoVentaRepo:     repoVentas.NuevoPagoVentaRepositorio(db),
		cierreCajaRepo:    repoVentas.NuevoCierreCajaRepositorio(db),
	}
}

// Crear crea un nuevo pedido con sus detalles y registra el historial inicial.
// Genera automaticamente el numero de pedido con formato PED-YYYY-NNNNNN.
// Utiliza una transaccion para garantizar la consistencia de los datos.
func (s *PedidoServicio) Crear(tenantID string, req entidadesPedidos.NuevoPedidoRequest) (*entidadesPedidos.Pedido, error) {
	// Iniciar transaccion para operacion multi-tabla
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Generar numero de pedido secuencial: PED-YYYY-NNNNNN
	numeroPedido, err := utils.GenerarNumero(s.db, tenantID, "pedidos", "PED")
	if err != nil {
		return nil, fmt.Errorf("error al generar numero de pedido: %w", err)
	}

	// Calcular subtotales y total del pedido
	var subtotal, descuentoTotal float64
	for _, d := range req.Detalles {
		descuentoMonto := d.PrecioUnitario * d.Cantidad * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.Cantidad) - descuentoMonto
		subtotal += lineaSubtotal
		descuentoTotal += descuentoMonto
	}

	// Calcular IGV (18%) sobre el subtotal
	igv := subtotal * 0.18
	total := subtotal + igv + req.CostoEnvio

	// Construir la entidad pedido
	pedido := &entidadesPedidos.Pedido{
		TenantID:             tenantID,
		ClienteID:            req.ClienteID,
		SedeID:               req.SedeID,
		VendedorID:           req.VendedorID,
		NumeroPedido:         numeroPedido,
		Origen:               req.Origen,
		Estado:               "borrador",
		TipoEntrega:          req.TipoEntrega,
		DireccionEntregaID:   req.DireccionEntregaID,
		Subtotal:             subtotal,
		DescuentoTotal:       descuentoTotal,
		CostoEnvio:           req.CostoEnvio,
		IGV:                  igv,
		Total:                total,
		EstadoPago:           "pendiente",
		MontoPagado:          0,
		NotasCliente:         req.NotasCliente,
		NotasInternas:        req.NotasInternas,
		FechaEntregaEstimada: req.FechaEntregaEstimada,
	}

	// Crear el pedido en la base de datos
	if err := s.pedidoRepo.CrearConTx(tx, pedido); err != nil {
		return nil, err
	}

	// Crear los detalles del pedido
	var detalles []entidadesPedidos.DetallePedido
	for _, d := range req.Detalles {
		descuentoMonto := d.PrecioUnitario * d.Cantidad * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.Cantidad) - descuentoMonto

		detalle := entidadesPedidos.DetallePedido{
			TenantID:            tenantID,
			PedidoID:            pedido.ID,
			ProductoID:          d.ProductoID,
			VarianteID:          d.VarianteID,
			Cantidad:            d.Cantidad,
			PrecioUnitario:      d.PrecioUnitario,
			DescuentoPorcentaje: d.DescuentoPorcentaje,
			DescuentoMonto:      descuentoMonto,
			Subtotal:            lineaSubtotal,
			Notas:               d.Notas,
		}
		detalles = append(detalles, detalle)
	}

	if err := s.detalleRepo.CrearBatchConTx(tx, detalles); err != nil {
		return nil, err
	}

	// Registrar el estado inicial en el historial
	historial := &entidadesPedidos.HistorialEstadoPedido{
		TenantID:    tenantID,
		PedidoID:    pedido.ID,
		EstadoNuevo: "borrador",
		Motivo:      "Pedido creado",
	}

	if err := s.historialRepo.CrearConTx(tx, historial); err != nil {
		return nil, err
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, errors.New("error al confirmar transaccion")
	}

	pedido.Detalles = detalles
	return pedido, nil
}

// ObtenerPorID obtiene un pedido por su ID incluyendo sus detalles.
func (s *PedidoServicio) ObtenerPorID(id int64, tenantID string) (*entidadesPedidos.Pedido, error) {
	// Obtener el pedido principal
	pedido, err := s.pedidoRepo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Obtener los detalles del pedido
	detalles, err := s.detalleRepo.ListarPorPedido(id, tenantID)
	if err != nil {
		return nil, err
	}
	pedido.Detalles = detalles

	return pedido, nil
}

// Listar obtiene una lista paginada de pedidos con filtros opcionales.
func (s *PedidoServicio) Listar(tenantID string, pagina, limite int, estado string, sedeID *int) ([]entidadesPedidos.Pedido, int64, error) {
	// Validar parametros de paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.pedidoRepo.Listar(tenantID, pagina, limite, estado, sedeID)
}

// CambiarEstado cambia el estado de un pedido validando las transiciones permitidas.
// Registra el cambio en el historial de estados del pedido.
func (s *PedidoServicio) CambiarEstado(id int64, tenantID, nuevoEstado string, usuarioID int, motivo string) error {
	// Obtener el pedido actual para validar la transicion
	pedido, err := s.pedidoRepo.ObtenerPorID(id, tenantID)
	if err != nil {
		return err
	}

	// Validar que la transicion de estado es valida
	if !s.esTransicionValida(pedido.Estado, nuevoEstado) {
		return fmt.Errorf(
			"transicion de estado no permitida: de '%s' a '%s'",
			pedido.Estado, nuevoEstado,
		)
	}

	// Iniciar transaccion para actualizar estado y registrar historial
	tx, err := s.db.Begin()
	if err != nil {
		return errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Actualizar el estado del pedido
	if err := s.pedidoRepo.ActualizarEstadoConTx(tx, id, tenantID, nuevoEstado); err != nil {
		return err
	}

	// Registrar en el historial de estados
	historial := &entidadesPedidos.HistorialEstadoPedido{
		TenantID:       tenantID,
		PedidoID:       id,
		EstadoAnterior: pedido.Estado,
		EstadoNuevo:    nuevoEstado,
		UsuarioID:      &usuarioID,
		Motivo:         motivo,
	}

	if err := s.historialRepo.CrearConTx(tx, historial); err != nil {
		return err
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return errors.New("error al confirmar transaccion")
	}

	return nil
}

// RegistrarPago registra un nuevo pago para un pedido y actualiza el estado de pago.
// Calcula automaticamente si el pedido esta pagado parcial o totalmente.
func (s *PedidoServicio) RegistrarPago(pedidoID int64, tenantID string, req entidadesPedidos.PagoPedidoRequest) error {
	// Obtener el pedido para validar y calcular
	pedido, err := s.pedidoRepo.ObtenerPorID(pedidoID, tenantID)
	if err != nil {
		return err
	}

	// Validar que el pedido no este cancelado o completamente devuelto
	if pedido.Estado == "cancelado" || pedido.Estado == "devuelto" {
		return fmt.Errorf("no se puede registrar pago para un pedido en estado '%s'", pedido.Estado)
	}

	// Establecer estado por defecto del pago si no se especifica
	estadoPago := req.Estado
	if estadoPago == "" {
		estadoPago = "aprobado"
	}

	// Iniciar transaccion
	tx, err := s.db.Begin()
	if err != nil {
		return errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Crear el registro de pago
	pago := &entidadesPedidos.PagoPedido{
		TenantID:      tenantID,
		PedidoID:      pedidoID,
		MetodoPagoID:  req.MetodoPagoID,
		Monto:         req.Monto,
		Referencia:    req.Referencia,
		Estado:        estadoPago,
		MercadoPagoID: req.MercadoPagoID,
	}

	if err := s.pagoRepo.CrearConTx(tx, pago); err != nil {
		return err
	}

	// Calcular nuevo monto pagado (solo pagos aprobados)
	nuevoMontoPagado := pedido.MontoPagado
	if estadoPago == "aprobado" {
		nuevoMontoPagado += req.Monto
	}

	// Determinar el nuevo estado de pago
	nuevoEstadoPago := "pendiente"
	if nuevoMontoPagado >= pedido.Total {
		nuevoEstadoPago = "pagado"
	} else if nuevoMontoPagado > 0 {
		nuevoEstadoPago = "parcial"
	}

	// Actualizar el estado de pago del pedido
	if err := s.pedidoRepo.ActualizarEstadoPagoConTx(tx, pedidoID, tenantID, nuevoEstadoPago, nuevoMontoPagado); err != nil {
		return err
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return errors.New("error al confirmar transaccion")
	}

	return nil
}

// ConvertirAVenta convierte un pedido completado/entregado en una venta.
// Crea la venta con sus detalles y pagos, y asocia la venta al pedido.
// Requiere que exista una caja abierta para el usuario y sede indicados.
func (s *PedidoServicio) ConvertirAVenta(pedidoID int64, tenantID string, usuarioID int, sedeID int) (*entidadesVentas.Venta, error) {
	// Obtener el pedido con sus detalles
	pedido, err := s.ObtenerPorID(pedidoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener pedido: %w", err)
	}

	// Validar que el pedido este en estado valido para convertir a venta
	if pedido.Estado != "entregado" && pedido.Estado != "completado" {
		return nil, fmt.Errorf("el pedido debe estar en estado 'entregado' o 'completado' para convertir a venta, estado actual: '%s'", pedido.Estado)
	}

	// Validar que el pedido no tenga ya una venta asignada
	if pedido.VentaID != nil {
		return nil, errors.New("el pedido ya tiene una venta asignada")
	}

	// Verificar que existe una caja abierta para el usuario y sede
	cajaAbierta, err := s.cierreCajaRepo.ObtenerCajaAbierta(usuarioID, sedeID, tenantID)
	if err != nil {
		return nil, errors.New("no se encontro una caja abierta para el usuario y sede indicados")
	}

	// Iniciar transaccion
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Generar numero de venta: V-YYYY-NNNNNN
	numeroVenta, err := utils.GenerarNumero(s.db, tenantID, "ventas", "V")
	if err != nil {
		return nil, fmt.Errorf("error al generar numero de venta: %w", err)
	}

	// Crear la venta a partir del pedido
	venta := &entidadesVentas.Venta{
		TenantID:        tenantID,
		CierreCajaID:    &cajaAbierta.ID,
		PedidoID:        &pedidoID,
		ClienteID:       &pedido.ClienteID,
		UsuarioID:       usuarioID,
		SedeID:          sedeID,
		NumeroVenta:     numeroVenta,
		TipoComprobante: "ticket",
		Subtotal:        pedido.Subtotal,
		DescuentoTotal:  pedido.DescuentoTotal,
		IGV:             pedido.IGV,
		Total:           pedido.Total,
		Estado:          "completada",
	}

	if err := s.ventaRepo.CrearConTx(tx, venta); err != nil {
		return nil, err
	}

	// Crear detalles de la venta a partir de los detalles del pedido
	var detallesVenta []entidadesVentas.DetalleVenta
	for _, dp := range pedido.Detalles {
		dv := entidadesVentas.DetalleVenta{
			TenantID:            tenantID,
			VentaID:             venta.ID,
			ProductoID:          dp.ProductoID,
			VarianteID:          dp.VarianteID,
			Cantidad:            dp.Cantidad,
			PrecioUnitario:      dp.PrecioUnitario,
			DescuentoPorcentaje: dp.DescuentoPorcentaje,
			DescuentoMonto:      dp.DescuentoMonto,
			Subtotal:            dp.Subtotal,
		}
		detallesVenta = append(detallesVenta, dv)
	}

	if err := s.detalleVentaRepo.CrearBatchConTx(tx, detallesVenta); err != nil {
		return nil, err
	}

	// Obtener los pagos del pedido y crear pagos de venta correspondientes
	pagosPedido, err := s.pagoRepo.ListarPorPedido(pedidoID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener pagos del pedido: %w", err)
	}

	for _, pp := range pagosPedido {
		if pp.Estado != "aprobado" {
			continue
		}
		// Usar metodo de pago 1 (efectivo) si el pedido no tiene metodo definido
		metodoPagoID := 1
		if pp.MetodoPagoID != nil {
			metodoPagoID = *pp.MetodoPagoID
		}

		pagoVenta := &entidadesVentas.PagoVenta{
			TenantID:     tenantID,
			VentaID:      venta.ID,
			MetodoPagoID: metodoPagoID,
			Monto:        pp.Monto,
			Referencia:   pp.Referencia,
		}
		if err := s.pagoVentaRepo.CrearConTx(tx, pagoVenta); err != nil {
			return nil, err
		}
	}

	// Asignar la venta al pedido
	if err := s.pedidoRepo.AsignarVentaConTx(tx, pedidoID, venta.ID, tenantID); err != nil {
		return nil, err
	}

	// Actualizar el estado del pedido a completado si no lo esta
	if pedido.Estado != "completado" {
		if err := s.pedidoRepo.ActualizarEstadoConTx(tx, pedidoID, tenantID, "completado"); err != nil {
			return nil, err
		}

		// Registrar cambio de estado en el historial
		historial := &entidadesPedidos.HistorialEstadoPedido{
			TenantID:       tenantID,
			PedidoID:       pedidoID,
			EstadoAnterior: pedido.Estado,
			EstadoNuevo:    "completado",
			UsuarioID:      &usuarioID,
			Motivo:         "Pedido convertido a venta",
		}
		if err := s.historialRepo.CrearConTx(tx, historial); err != nil {
			return nil, err
		}
	}

	// Actualizar totales del cierre de caja
	if err := s.cierreCajaRepo.ActualizarTotalesConTx(tx, cajaAbierta.ID, tenantID, venta.Total); err != nil {
		return nil, err
	}

	// Crear movimientos de inventario (salida por venta) para cada detalle
	for _, dv := range detallesVenta {
		queryMov := `
			INSERT INTO movimientos_inventario (
				tenant_id, producto_id, variante_id, sede_id, tipo,
				cantidad, stock_anterior, stock_resultante,
				referencia_tipo, referencia_id, motivo, usuario_id
			)
			SELECT
				$1, $2, $3, $4, 'salida_venta',
				$5,
				COALESCE(p.stock_actual, 0),
				COALESCE(p.stock_actual, 0) - $5,
				'venta', $6, 'Venta desde pedido', $7
			FROM productos p
			WHERE p.id = $2 AND p.tenant_id = $1
		`
		_, err := tx.Exec(queryMov,
			tenantID, dv.ProductoID, dv.VarianteID, sedeID,
			dv.Cantidad, venta.ID, usuarioID,
		)
		if err != nil {
			return nil, fmt.Errorf("error al crear movimiento de inventario: %w", err)
		}

		// Actualizar stock del producto
		queryStock := `
			UPDATE productos
			SET stock_actual = stock_actual - $3, updated_at = NOW()
			WHERE id = $1 AND tenant_id = $2
		`
		_, err = tx.Exec(queryStock, dv.ProductoID, tenantID, dv.Cantidad)
		if err != nil {
			return nil, fmt.Errorf("error al actualizar stock del producto: %w", err)
		}

		// Actualizar stock por sede si existe el registro
		queryStockSede := `
			UPDATE stock_por_sede
			SET stock_actual = stock_actual - $4, updated_at = NOW()
			WHERE producto_id = $1 AND COALESCE(variante_id, 0) = COALESCE($2, 0)
				AND sede_id = $3 AND tenant_id = $5
		`
		_, err = tx.Exec(queryStockSede, dv.ProductoID, dv.VarianteID, sedeID, dv.Cantidad, tenantID)
		if err != nil {
			return nil, fmt.Errorf("error al actualizar stock por sede: %w", err)
		}
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, errors.New("error al confirmar transaccion")
	}

	return venta, nil
}

// esTransicionValida verifica si una transicion de estado es permitida.
func (s *PedidoServicio) esTransicionValida(estadoActual, nuevoEstado string) bool {
	estadosPermitidos, existe := transicionesValidas[estadoActual]
	if !existe {
		return false
	}

	for _, ep := range estadosPermitidos {
		if ep == nuevoEstado {
			return true
		}
	}

	return false
}
