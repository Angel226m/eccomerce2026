package inventario

import "time"

// MovimientoInventario representa un movimiento de inventario (INMUTABLE).
// Registra cada entrada, salida o ajuste de stock con trazabilidad completa.
// No tiene campos eliminado ni updated_at por diseno.
type MovimientoInventario struct {
	ID               int64     `json:"id" db:"id"`
	TenantID         string    `json:"tenant_id" db:"tenant_id"`
	ProductoID       int64     `json:"producto_id" db:"producto_id"`
	VarianteID       *int64    `json:"variante_id,omitempty" db:"variante_id"`
	SedeID           *int      `json:"sede_id,omitempty" db:"sede_id"`
	Tipo             string    `json:"tipo" db:"tipo"`
	Cantidad         float64   `json:"cantidad" db:"cantidad"`
	StockAnterior    float64   `json:"stock_anterior" db:"stock_anterior"`
	StockResultante  float64   `json:"stock_resultante" db:"stock_resultante"`
	ReferenciaTipo   string    `json:"referencia_tipo,omitempty" db:"referencia_tipo"`
	ReferenciaID     *int64    `json:"referencia_id,omitempty" db:"referencia_id"`
	Motivo           string    `json:"motivo,omitempty" db:"motivo"`
	UsuarioID        int       `json:"usuario_id" db:"usuario_id"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

// NuevoMovimientoRequest datos necesarios para registrar un nuevo movimiento de inventario
type NuevoMovimientoRequest struct {
	ProductoID     int64   `json:"producto_id" validate:"required"`
	VarianteID     *int64  `json:"variante_id"`
	SedeID         *int    `json:"sede_id"`
	Tipo           string  `json:"tipo" validate:"required,oneof=entrada_compra salida_venta salida_pedido ajuste_positivo ajuste_negativo transferencia_entrada transferencia_salida devolucion_cliente devolucion_proveedor merma produccion_entrada inventario_inicial"`
	Cantidad       float64 `json:"cantidad" validate:"required,gt=0"`
	ReferenciaTipo string  `json:"referencia_tipo"`
	ReferenciaID   *int64  `json:"referencia_id"`
	Motivo         string  `json:"motivo"`
}
