// Paquete ventas contiene la logica de negocio del modulo de ventas.
// Coordina operaciones entre repositorios y aplica reglas de negocio
// como validacion de caja abierta, actualizacion de stock y acumulacion de puntos.
package ventas

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/ventas"
	repoVentas "github.com/shopflow/backend/internal/repositorios/ventas"
	"github.com/shopflow/backend/internal/utils"
)

// VentaServicio contiene la logica de negocio para la gestion de ventas.
type VentaServicio struct {
	db               *sql.DB
	cfg              *config.Config
	ventaRepo        *repoVentas.VentaRepositorio
	detalleRepo      *repoVentas.DetalleVentaRepositorio
	pagoRepo         *repoVentas.PagoVentaRepositorio
	cierreCajaRepo   *repoVentas.CierreCajaRepositorio
	devolucionRepo   *repoVentas.DevolucionRepositorio
}

// NuevoVentaServicio crea una nueva instancia del servicio de ventas
// con todas las dependencias necesarias.
func NuevoVentaServicio(db *sql.DB, cfg *config.Config) *VentaServicio {
	return &VentaServicio{
		db:               db,
		cfg:              cfg,
		ventaRepo:        repoVentas.NuevoVentaRepositorio(db),
		detalleRepo:      repoVentas.NuevoDetalleVentaRepositorio(db),
		pagoRepo:         repoVentas.NuevoPagoVentaRepositorio(db),
		cierreCajaRepo:   repoVentas.NuevoCierreCajaRepositorio(db),
		devolucionRepo:   repoVentas.NuevoDevolucionRepositorio(db),
	}
}

// CrearVentaDirecta crea una venta directa (sin pedido previo).
// Verifica caja abierta, crea la venta con detalles y pagos,
// actualiza stock, totales de caja y acumula puntos de fidelidad si aplica.
func (s *VentaServicio) CrearVentaDirecta(tenantID string, req entidades.NuevaVentaRequest, usuarioID, sedeID int) (*entidades.Venta, error) {
	// Verificar que existe una caja abierta para el usuario y sede
	cajaAbierta, err := s.cierreCajaRepo.ObtenerCajaAbierta(usuarioID, sedeID, tenantID)
	if err != nil {
		return nil, errors.New("debe abrir una caja antes de realizar una venta")
	}

	// Iniciar transaccion para operacion multi-tabla
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Generar numero de venta secuencial: V-YYYY-NNNNNN
	numeroVenta, err := utils.GenerarNumero(s.db, tenantID, "ventas", "V")
	if err != nil {
		return nil, fmt.Errorf("error al generar numero de venta: %w", err)
	}

	// Calcular subtotales y total de la venta
	var subtotal, descuentoTotal float64
	for _, d := range req.Detalles {
		descuentoMonto := d.PrecioUnitario * d.Cantidad * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.Cantidad) - descuentoMonto
		subtotal += lineaSubtotal
		descuentoTotal += descuentoMonto
	}

	// Calcular IGV (18%) sobre el subtotal
	igv := subtotal * 0.18
	total := subtotal + igv

	// Validar que el total de pagos cubra el monto de la venta
	var totalPagos float64
	for _, p := range req.Pagos {
		totalPagos += p.Monto
	}
	if totalPagos < total {
		return nil, fmt.Errorf("el total de pagos (%.2f) no cubre el total de la venta (%.2f)", totalPagos, total)
	}

	// Construir la entidad venta
	venta := &entidades.Venta{
		TenantID:        tenantID,
		CierreCajaID:    &cajaAbierta.ID,
		ClienteID:       req.ClienteID,
		UsuarioID:       usuarioID,
		SedeID:          sedeID,
		NumeroVenta:     numeroVenta,
		TipoComprobante: req.TipoComprobante,
		Subtotal:        subtotal,
		DescuentoTotal:  descuentoTotal,
		IGV:             igv,
		Total:           total,
		Estado:          "completada",
		Notas:           req.Notas,
	}

	// Crear la venta en la base de datos
	if err := s.ventaRepo.CrearConTx(tx, venta); err != nil {
		return nil, err
	}

	// Crear los detalles de la venta
	var detalles []entidades.DetalleVenta
	for _, d := range req.Detalles {
		descuentoMonto := d.PrecioUnitario * d.Cantidad * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.Cantidad) - descuentoMonto
		igvItem := lineaSubtotal * 0.18

		detalle := entidades.DetalleVenta{
			TenantID:            tenantID,
			VentaID:             venta.ID,
			ProductoID:          d.ProductoID,
			VarianteID:          d.VarianteID,
			Cantidad:            d.Cantidad,
			PrecioUnitario:      d.PrecioUnitario,
			DescuentoPorcentaje: d.DescuentoPorcentaje,
			DescuentoMonto:      descuentoMonto,
			Subtotal:            lineaSubtotal,
			CostoUnitario:       d.CostoUnitario,
			IGVItem:             igvItem,
		}
		detalles = append(detalles, detalle)
	}

	if err := s.detalleRepo.CrearBatchConTx(tx, detalles); err != nil {
		return nil, err
	}

	// Crear los pagos de la venta
	for _, p := range req.Pagos {
		pago := &entidades.PagoVenta{
			TenantID:     tenantID,
			VentaID:      venta.ID,
			MetodoPagoID: p.MetodoPagoID,
			Monto:        p.Monto,
			Referencia:   p.Referencia,
		}
		if err := s.pagoRepo.CrearConTx(tx, pago); err != nil {
			return nil, err
		}
	}

	// Actualizar stock para cada producto vendido
	for _, d := range detalles {
		// Crear movimiento de inventario (salida por venta)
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
				'venta', $6, 'Venta directa', $7
			FROM productos p
			WHERE p.id = $2 AND p.tenant_id = $1
		`
		_, err := tx.Exec(queryMov,
			tenantID, d.ProductoID, d.VarianteID, sedeID,
			d.Cantidad, venta.ID, usuarioID,
		)
		if err != nil {
			return nil, fmt.Errorf("error al crear movimiento de inventario: %w", err)
		}

		// Actualizar stock general del producto
		queryStock := `
			UPDATE productos
			SET stock_actual = stock_actual - $3, updated_at = NOW()
			WHERE id = $1 AND tenant_id = $2
		`
		_, err = tx.Exec(queryStock, d.ProductoID, tenantID, d.Cantidad)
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
		_, err = tx.Exec(queryStockSede, d.ProductoID, d.VarianteID, sedeID, d.Cantidad, tenantID)
		if err != nil {
			return nil, fmt.Errorf("error al actualizar stock por sede: %w", err)
		}
	}

	// Actualizar totales del cierre de caja
	if err := s.cierreCajaRepo.ActualizarTotalesConTx(tx, cajaAbierta.ID, tenantID, venta.Total); err != nil {
		return nil, err
	}

	// Acumular puntos de fidelidad si el cliente existe
	// Regla: 1 punto por cada unidad monetaria gastada
	if req.ClienteID != nil {
		puntosAcumulados := int(total)

		// Obtener puntos actuales del cliente
		var puntosAnteriores int
		queryPuntos := `SELECT puntos_fidelidad FROM clientes WHERE id = $1 AND tenant_id = $2`
		err := tx.QueryRow(queryPuntos, *req.ClienteID, tenantID).Scan(&puntosAnteriores)
		if err == nil {
			// Actualizar puntos del cliente
			queryActualizarPuntos := `
				UPDATE clientes
				SET
					puntos_fidelidad = puntos_fidelidad + $3,
					total_compras = total_compras + $4,
					numero_compras = numero_compras + 1,
					updated_at = NOW()
				WHERE id = $1 AND tenant_id = $2
			`
			_, err = tx.Exec(queryActualizarPuntos, *req.ClienteID, tenantID, puntosAcumulados, total)
			if err != nil {
				return nil, fmt.Errorf("error al actualizar puntos del cliente: %w", err)
			}

			// Registrar movimiento de puntos
			queryMovPuntos := `
				INSERT INTO movimientos_puntos (
					tenant_id, cliente_id, tipo, puntos,
					puntos_anteriores, puntos_resultantes,
					referencia_tipo, referencia_id, motivo
				) VALUES ($1, $2, 'acumulacion', $3, $4, $5, 'venta', $6, 'Acumulacion por venta')
			`
			puntosResultantes := puntosAnteriores + puntosAcumulados
			_, err = tx.Exec(queryMovPuntos,
				tenantID, *req.ClienteID, puntosAcumulados,
				puntosAnteriores, puntosResultantes, venta.ID,
			)
			if err != nil {
				return nil, fmt.Errorf("error al registrar movimiento de puntos: %w", err)
			}

			venta.PuntosAcumulados = puntosAcumulados
		}
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, errors.New("error al confirmar transaccion")
	}

	venta.Detalles = detalles
	return venta, nil
}

// ObtenerPorID obtiene una venta por su ID incluyendo detalles y pagos.
func (s *VentaServicio) ObtenerPorID(id int64, tenantID string) (*entidades.Venta, error) {
	// Obtener la venta principal
	venta, err := s.ventaRepo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Obtener los detalles de la venta
	detalles, err := s.detalleRepo.ListarPorVenta(id, tenantID)
	if err != nil {
		return nil, err
	}
	venta.Detalles = detalles

	// Obtener los pagos de la venta
	pagos, err := s.pagoRepo.ListarPorVenta(id, tenantID)
	if err != nil {
		return nil, err
	}
	venta.Pagos = pagos

	return venta, nil
}

// Listar obtiene una lista paginada de ventas con filtros opcionales.
func (s *VentaServicio) Listar(tenantID string, pagina, limite int, sedeID *int, fechaInicio, fechaFin *time.Time) ([]entidades.Venta, int64, error) {
	// Validar parametros de paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.ventaRepo.Listar(tenantID, pagina, limite, sedeID, fechaInicio, fechaFin)
}

// Anular anula una venta completada, revirtiendo el stock de los productos.
// Tambien registra una devolucion total automatica.
func (s *VentaServicio) Anular(id int64, tenantID, motivo string, usuarioID int) error {
	// Obtener la venta con detalles para revertir stock
	venta, err := s.ObtenerPorID(id, tenantID)
	if err != nil {
		return err
	}

	// Validar que la venta se puede anular
	if venta.Estado != "completada" {
		return fmt.Errorf("solo se pueden anular ventas completadas, estado actual: '%s'", venta.Estado)
	}

	// Iniciar transaccion
	tx, err := s.db.Begin()
	if err != nil {
		return errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Anular la venta
	if err := s.ventaRepo.AnularConTx(tx, id, tenantID, motivo); err != nil {
		return err
	}

	// Revertir stock para cada producto
	for _, d := range venta.Detalles {
		// Crear movimiento de inventario (devolucion por anulacion)
		queryMov := `
			INSERT INTO movimientos_inventario (
				tenant_id, producto_id, variante_id, sede_id, tipo,
				cantidad, stock_anterior, stock_resultante,
				referencia_tipo, referencia_id, motivo, usuario_id
			)
			SELECT
				$1, $2, $3, $4, 'devolucion_cliente',
				$5,
				COALESCE(p.stock_actual, 0),
				COALESCE(p.stock_actual, 0) + $5,
				'venta', $6, $7, $8
			FROM productos p
			WHERE p.id = $2 AND p.tenant_id = $1
		`
		motivoMov := fmt.Sprintf("Anulacion de venta: %s", motivo)
		_, err := tx.Exec(queryMov,
			tenantID, d.ProductoID, d.VarianteID, venta.SedeID,
			d.Cantidad, id, motivoMov, usuarioID,
		)
		if err != nil {
			return fmt.Errorf("error al crear movimiento de inventario por anulacion: %w", err)
		}

		// Restaurar stock general del producto
		queryStock := `
			UPDATE productos
			SET stock_actual = stock_actual + $3, updated_at = NOW()
			WHERE id = $1 AND tenant_id = $2
		`
		_, err = tx.Exec(queryStock, d.ProductoID, tenantID, d.Cantidad)
		if err != nil {
			return fmt.Errorf("error al restaurar stock del producto: %w", err)
		}

		// Restaurar stock por sede si existe el registro
		queryStockSede := `
			UPDATE stock_por_sede
			SET stock_actual = stock_actual + $4, updated_at = NOW()
			WHERE producto_id = $1 AND COALESCE(variante_id, 0) = COALESCE($2, 0)
				AND sede_id = $3 AND tenant_id = $5
		`
		_, err = tx.Exec(queryStockSede, d.ProductoID, d.VarianteID, venta.SedeID, d.Cantidad, tenantID)
		if err != nil {
			return fmt.Errorf("error al restaurar stock por sede: %w", err)
		}
	}

	// Crear devolucion total automatica
	devolucion := &entidades.Devolucion{
		TenantID:      tenantID,
		VentaID:       id,
		UsuarioID:     usuarioID,
		Tipo:          "total",
		Motivo:        motivo,
		MontoDevuelto: venta.Total,
	}

	if err := s.devolucionRepo.CrearConTx(tx, devolucion); err != nil {
		return err
	}

	// Crear detalles de devolucion para cada linea de la venta
	for _, d := range venta.Detalles {
		detalleDevolucion := &entidades.DetalleDevolucion{
			TenantID:       tenantID,
			DevolucionID:   devolucion.ID,
			DetalleVentaID: d.ID,
			Cantidad:       d.Cantidad,
			ReingresaStock: true,
		}
		if err := s.devolucionRepo.CrearDetalleConTx(tx, detalleDevolucion); err != nil {
			return err
		}
	}

	// Revertir puntos de fidelidad si el cliente existe
	if venta.ClienteID != nil && venta.PuntosAcumulados > 0 {
		var puntosAnteriores int
		queryPuntos := `SELECT puntos_fidelidad FROM clientes WHERE id = $1 AND tenant_id = $2`
		err := tx.QueryRow(queryPuntos, *venta.ClienteID, tenantID).Scan(&puntosAnteriores)
		if err == nil {
			// Revertir puntos del cliente
			queryRevertirPuntos := `
				UPDATE clientes
				SET
					puntos_fidelidad = GREATEST(puntos_fidelidad - $3, 0),
					total_compras = GREATEST(total_compras - $4, 0),
					numero_compras = GREATEST(numero_compras - 1, 0),
					updated_at = NOW()
				WHERE id = $1 AND tenant_id = $2
			`
			_, err = tx.Exec(queryRevertirPuntos, *venta.ClienteID, tenantID, venta.PuntosAcumulados, venta.Total)
			if err != nil {
				return fmt.Errorf("error al revertir puntos del cliente: %w", err)
			}

			// Registrar movimiento de puntos negativo
			queryMovPuntos := `
				INSERT INTO movimientos_puntos (
					tenant_id, cliente_id, tipo, puntos,
					puntos_anteriores, puntos_resultantes,
					referencia_tipo, referencia_id, motivo
				) VALUES ($1, $2, 'ajuste_negativo', $3, $4, $5, 'venta', $6, 'Reversion por anulacion de venta')
			`
			puntosResultantes := puntosAnteriores - venta.PuntosAcumulados
			if puntosResultantes < 0 {
				puntosResultantes = 0
			}
			_, err = tx.Exec(queryMovPuntos,
				tenantID, *venta.ClienteID, -venta.PuntosAcumulados,
				puntosAnteriores, puntosResultantes, id,
			)
			if err != nil {
				return fmt.Errorf("error al registrar reversion de puntos: %w", err)
			}
		}
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return errors.New("error al confirmar transaccion")
	}

	return nil
}
