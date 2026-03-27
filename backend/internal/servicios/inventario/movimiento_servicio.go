package inventario

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	repositorios "github.com/shopflow/backend/internal/repositorios/inventario"
)

// MovimientoInventarioServicio encapsula la logica de negocio para la gestion de
// movimientos de inventario. Coordina la creacion de movimientos inmutables
// con la actualizacion atomica de stock en productos y stock por sede.
type MovimientoInventarioServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.MovimientoInventarioRepositorio
}

// NuevoMovimientoInventarioServicio crea una nueva instancia de MovimientoInventarioServicio
func NuevoMovimientoInventarioServicio(db *sql.DB, cfg *config.Config) *MovimientoInventarioServicio {
	return &MovimientoInventarioServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoMovimientoInventarioRepositorio(db),
	}
}

// RegistrarMovimiento crea un movimiento de inventario y actualiza el stock del producto
// dentro de una transaccion atomica. Segun el tipo de movimiento, el stock se incrementa
// (entradas) o decrementa (salidas). Tambien actualiza el stock por sede si aplica.
func (s *MovimientoInventarioServicio) RegistrarMovimiento(tenantID string, req entidades.NuevoMovimientoRequest, usuarioID int) (*entidades.MovimientoInventario, error) {
	// Validar campos obligatorios
	if req.ProductoID == 0 {
		return nil, fmt.Errorf("el producto es obligatorio")
	}
	if req.Cantidad <= 0 {
		return nil, fmt.Errorf("la cantidad debe ser mayor a cero")
	}

	// Iniciar transaccion para garantizar atomicidad entre movimiento y stock
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	// Obtener el stock actual del producto con bloqueo para evitar condiciones de carrera
	var stockActual float64
	err = tx.QueryRow(
		"SELECT stock_actual FROM productos WHERE id=$1 AND tenant_id=$2 AND eliminado=false FOR UPDATE",
		req.ProductoID, tenantID,
	).Scan(&stockActual)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("producto con id %d no encontrado", req.ProductoID)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener stock actual del producto: %w", err)
	}

	// Calcular el stock resultante segun el tipo de movimiento
	stockResultante := calcularStockResultante(stockActual, req.Cantidad, req.Tipo)

	// Validar que el stock resultante no sea negativo para salidas
	if esSalida(req.Tipo) && stockResultante < 0 {
		return nil, fmt.Errorf("stock insuficiente: stock actual %.2f, cantidad solicitada %.2f", stockActual, req.Cantidad)
	}

	// Construir la entidad movimiento
	movimiento := &entidades.MovimientoInventario{
		TenantID:        tenantID,
		ProductoID:      req.ProductoID,
		VarianteID:      req.VarianteID,
		SedeID:          req.SedeID,
		Tipo:            req.Tipo,
		Cantidad:        req.Cantidad,
		StockAnterior:   stockActual,
		StockResultante: stockResultante,
		ReferenciaTipo:  req.ReferenciaTipo,
		ReferenciaID:    req.ReferenciaID,
		Motivo:          req.Motivo,
		UsuarioID:       usuarioID,
	}

	// Crear el movimiento inmutable
	if err := s.repo.Crear(tx, movimiento); err != nil {
		return nil, fmt.Errorf("error al crear movimiento de inventario: %w", err)
	}

	// Actualizar el stock general del producto
	_, err = tx.Exec(
		"UPDATE productos SET stock_actual=$1, updated_at=NOW() WHERE id=$2 AND tenant_id=$3",
		stockResultante, req.ProductoID, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("error al actualizar stock del producto: %w", err)
	}

	// Actualizar stock por sede si se especifica una sede
	if req.SedeID != nil {
		_, err = tx.Exec(`
			INSERT INTO stock_por_sede (tenant_id, producto_id, variante_id, sede_id, stock_actual, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW())
			ON CONFLICT (tenant_id, producto_id, COALESCE(variante_id, 0), sede_id)
			DO UPDATE SET stock_actual=$5, updated_at=NOW()`,
			tenantID, req.ProductoID, req.VarianteID, *req.SedeID, stockResultante,
		)
		if err != nil {
			return nil, fmt.Errorf("error al actualizar stock por sede: %w", err)
		}
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error al confirmar transaccion: %w", err)
	}

	return movimiento, nil
}

// ListarPorProducto devuelve los movimientos de inventario de un producto con paginacion
func (s *MovimientoInventarioServicio) ListarPorProducto(tenantID string, productoID int64, pagina, limite int) ([]entidades.MovimientoInventario, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.repo.ListarPorProducto(tenantID, productoID, pagina, limite)
}

// ListarPorFecha devuelve los movimientos de inventario en un rango de fechas con paginacion
func (s *MovimientoInventarioServicio) ListarPorFecha(tenantID string, fechaInicio, fechaFin time.Time, pagina, limite int) ([]entidades.MovimientoInventario, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.repo.ListarPorFecha(tenantID, fechaInicio, fechaFin, pagina, limite)
}

// calcularStockResultante calcula el nuevo stock segun el tipo de movimiento.
// Las entradas suman al stock, las salidas restan.
func calcularStockResultante(stockActual, cantidad float64, tipo string) float64 {
	if esSalida(tipo) {
		return stockActual - cantidad
	}
	// Tipo de entrada: el stock aumenta
	return stockActual + cantidad
}

// esSalida determina si un tipo de movimiento representa una salida de inventario
func esSalida(tipo string) bool {
	salidas := map[string]bool{
		"salida_venta":         true,
		"salida_pedido":        true,
		"ajuste_negativo":      true,
		"transferencia_salida": true,
		"devolucion_proveedor": true,
		"merma":                true,
	}
	return salidas[tipo]
}
