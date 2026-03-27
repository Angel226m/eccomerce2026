package inventario

import "time"

// StockSede representa el stock de un producto (o variante) en una sede especifica.
// Permite controlar el inventario por ubicacion fisica.
type StockSede struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	ProductoID  int64     `json:"producto_id" db:"producto_id"`
	VarianteID  *int64    `json:"variante_id,omitempty" db:"variante_id"`
	SedeID      int       `json:"sede_id" db:"sede_id"`
	StockActual float64   `json:"stock_actual" db:"stock_actual"`
	StockMinimo float64   `json:"stock_minimo" db:"stock_minimo"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`

	// Campos calculados (no almacenados en BD)
	ProductoNombre string `json:"producto_nombre,omitempty" db:"-"`
	SedeNombre     string `json:"sede_nombre,omitempty" db:"-"`
}
