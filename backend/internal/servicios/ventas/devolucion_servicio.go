// Paquete ventas contiene la logica de negocio del modulo de ventas.
// Este archivo gestiona la logica de devoluciones de ventas.
package ventas

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/ventas"
	repoVentas "github.com/shopflow/backend/internal/repositorios/ventas"
)

// DevolucionServicio contiene la logica de negocio para la gestion de devoluciones.
type DevolucionServicio struct {
	db             *sql.DB
	cfg            *config.Config
	devolucionRepo *repoVentas.DevolucionRepositorio
	ventaRepo      *repoVentas.VentaRepositorio
	detalleRepo    *repoVentas.DetalleVentaRepositorio
}

// NuevoDevolucionServicio crea una nueva instancia del servicio de devoluciones.
func NuevoDevolucionServicio(db *sql.DB, cfg *config.Config) *DevolucionServicio {
	return &DevolucionServicio{
		db:             db,
		cfg:            cfg,
		devolucionRepo: repoVentas.NuevoDevolucionRepositorio(db),
		ventaRepo:      repoVentas.NuevoVentaRepositorio(db),
		detalleRepo:    repoVentas.NuevoDetalleVentaRepositorio(db),
	}
}

// CrearDevolucion crea una devolucion parcial o total de una venta.
// Registra la devolucion con sus detalles, reingresa stock si aplica
// y actualiza el estado de la venta.
func (s *DevolucionServicio) CrearDevolucion(tenantID string, req entidades.NuevaDevolucionRequest, usuarioID int) (*entidades.Devolucion, error) {
	// Obtener la venta para validar
	venta, err := s.ventaRepo.ObtenerPorID(req.VentaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener venta: %w", err)
	}

	// Validar que la venta esta en estado valido para devolucion
	if venta.Estado != "completada" && venta.Estado != "devuelta_parcial" {
		return nil, fmt.Errorf("solo se pueden devolver ventas completadas o con devolucion parcial, estado actual: '%s'", venta.Estado)
	}

	// Obtener los detalles de la venta para validar cantidades
	detallesVenta, err := s.detalleRepo.ListarPorVenta(req.VentaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener detalles de la venta: %w", err)
	}

	// Crear mapa de detalles de venta para validacion rapida
	mapaDetalles := make(map[int64]entidades.DetalleVenta)
	for _, d := range detallesVenta {
		mapaDetalles[d.ID] = d
	}

	// Validar que los detalles de la devolucion sean validos
	for _, dd := range req.Detalles {
		detalleVenta, existe := mapaDetalles[dd.DetalleVentaID]
		if !existe {
			return nil, fmt.Errorf("detalle de venta con ID %d no pertenece a esta venta", dd.DetalleVentaID)
		}
		if dd.Cantidad > detalleVenta.Cantidad {
			return nil, fmt.Errorf("la cantidad a devolver (%.3f) supera la cantidad vendida (%.3f) para el detalle %d",
				dd.Cantidad, detalleVenta.Cantidad, dd.DetalleVentaID)
		}
	}

	// Iniciar transaccion
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errors.New("error al iniciar transaccion")
	}
	defer tx.Rollback()

	// Crear la devolucion
	devolucion := &entidades.Devolucion{
		TenantID:         tenantID,
		VentaID:          req.VentaID,
		UsuarioID:        usuarioID,
		Tipo:             req.Tipo,
		Motivo:           req.Motivo,
		MontoDevuelto:    req.MontoDevuelto,
		MetodoDevolucion: req.MetodoDevolucion,
	}

	if err := s.devolucionRepo.CrearConTx(tx, devolucion); err != nil {
		return nil, err
	}

	// Crear los detalles de la devolucion y reingresar stock si aplica
	var detallesDevolucion []entidades.DetalleDevolucion
	for _, dd := range req.Detalles {
		detalleDevolucion := &entidades.DetalleDevolucion{
			TenantID:       tenantID,
			DevolucionID:   devolucion.ID,
			DetalleVentaID: dd.DetalleVentaID,
			Cantidad:       dd.Cantidad,
			ReingresaStock: dd.ReingresaStock,
		}

		if err := s.devolucionRepo.CrearDetalleConTx(tx, detalleDevolucion); err != nil {
			return nil, err
		}

		detallesDevolucion = append(detallesDevolucion, *detalleDevolucion)

		// Reingresar stock si aplica
		if dd.ReingresaStock {
			detalleVenta := mapaDetalles[dd.DetalleVentaID]

			// Crear movimiento de inventario (devolucion)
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
					'devolucion', $6, $7, $8
				FROM productos p
				WHERE p.id = $2 AND p.tenant_id = $1
			`
			motivoMov := fmt.Sprintf("Devolucion de venta: %s", req.Motivo)
			_, err := tx.Exec(queryMov,
				tenantID, detalleVenta.ProductoID, detalleVenta.VarianteID, venta.SedeID,
				dd.Cantidad, devolucion.ID, motivoMov, usuarioID,
			)
			if err != nil {
				return nil, fmt.Errorf("error al crear movimiento de inventario por devolucion: %w", err)
			}

			// Restaurar stock general del producto
			queryStock := `
				UPDATE productos
				SET stock_actual = stock_actual + $3, updated_at = NOW()
				WHERE id = $1 AND tenant_id = $2
			`
			_, err = tx.Exec(queryStock, detalleVenta.ProductoID, tenantID, dd.Cantidad)
			if err != nil {
				return nil, fmt.Errorf("error al restaurar stock del producto: %w", err)
			}

			// Restaurar stock por sede si existe el registro
			queryStockSede := `
				UPDATE stock_por_sede
				SET stock_actual = stock_actual + $4, updated_at = NOW()
				WHERE producto_id = $1 AND COALESCE(variante_id, 0) = COALESCE($2, 0)
					AND sede_id = $3 AND tenant_id = $5
			`
			_, err = tx.Exec(queryStockSede,
				detalleVenta.ProductoID, detalleVenta.VarianteID,
				venta.SedeID, dd.Cantidad, tenantID,
			)
			if err != nil {
				return nil, fmt.Errorf("error al restaurar stock por sede: %w", err)
			}
		}
	}

	// Actualizar estado de la venta segun el tipo de devolucion
	nuevoEstado := "devuelta_parcial"
	if req.Tipo == "total" {
		nuevoEstado = "devuelta_total"
	}

	if err := s.ventaRepo.ActualizarEstadoConTx(tx, req.VentaID, tenantID, nuevoEstado); err != nil {
		return nil, err
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, errors.New("error al confirmar transaccion")
	}

	devolucion.Detalles = detallesDevolucion
	return devolucion, nil
}
