package reportes

import "time"

// AlertaStock representa una alerta generada cuando el stock de un producto
// o variante cae por debajo del stock minimo configurado en una sede.
type AlertaStock struct {
	ID              int64     `json:"id" db:"id"`
	TenantID        string    `json:"tenant_id" db:"tenant_id"`
	ProductoID      int64     `json:"producto_id" db:"producto_id"`
	VarianteID      *int64    `json:"variante_id,omitempty" db:"variante_id"`
	SedeID          *int      `json:"sede_id,omitempty" db:"sede_id"`
	StockActual     float64   `json:"stock_actual" db:"stock_actual"`
	StockMinimo     float64   `json:"stock_minimo" db:"stock_minimo"`
	Leida           bool      `json:"leida" db:"leida"`
	EnviadaPorEmail bool      `json:"enviada_por_email" db:"enviada_por_email"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`

	// Campos calculados (no almacenados en BD)
	ProductoNombre string `json:"producto_nombre,omitempty" db:"-"`
	SedeNombre     string `json:"sede_nombre,omitempty" db:"-"`
}
