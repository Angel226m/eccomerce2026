package catalogo

import "time"

// VarianteProducto representa una variante de un producto (talla, color, etc.)
type VarianteProducto struct {
	ID              int64     `json:"id" db:"id"`
	TenantID        string    `json:"tenant_id" db:"tenant_id"`
	ProductoID      int64     `json:"producto_id" db:"producto_id"`
	Nombre          string    `json:"nombre" db:"nombre"`
	TipoVariante    string    `json:"tipo_variante,omitempty" db:"tipo_variante"`
	Valor           string    `json:"valor" db:"valor"`
	CodigoBarras    string    `json:"codigo_barras,omitempty" db:"codigo_barras"`
	CodigoInterno   string    `json:"codigo_interno,omitempty" db:"codigo_interno"`
	PrecioAdicional float64   `json:"precio_adicional" db:"precio_adicional"`
	StockActual     float64   `json:"stock_actual" db:"stock_actual"`
	StockMinimo     float64   `json:"stock_minimo" db:"stock_minimo"`
	ImagenURL       string    `json:"imagen_url,omitempty" db:"imagen_url"`
	Activo          bool      `json:"activo" db:"activo"`
	Eliminado       bool      `json:"eliminado" db:"eliminado"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// NuevaVarianteRequest datos necesarios para crear una nueva variante de producto
type NuevaVarianteRequest struct {
	ProductoID      int64   `json:"producto_id" validate:"required"`
	Nombre          string  `json:"nombre" validate:"required,min=1,max=100"`
	TipoVariante    string  `json:"tipo_variante" validate:"omitempty,max=50"`
	Valor           string  `json:"valor" validate:"required,min=1,max=100"`
	CodigoBarras    string  `json:"codigo_barras" validate:"omitempty,max=50"`
	CodigoInterno   string  `json:"codigo_interno" validate:"omitempty,max=50"`
	PrecioAdicional float64 `json:"precio_adicional"`
	StockActual     float64 `json:"stock_actual" validate:"gte=0"`
	StockMinimo     float64 `json:"stock_minimo" validate:"gte=0"`
	ImagenURL       string  `json:"imagen_url"`
}

// ActualizarVarianteRequest datos opcionales para actualizar una variante existente
type ActualizarVarianteRequest struct {
	Nombre          *string  `json:"nombre" validate:"omitempty,min=1,max=100"`
	TipoVariante    *string  `json:"tipo_variante"`
	Valor           *string  `json:"valor" validate:"omitempty,min=1,max=100"`
	CodigoBarras    *string  `json:"codigo_barras"`
	CodigoInterno   *string  `json:"codigo_interno"`
	PrecioAdicional *float64 `json:"precio_adicional"`
	StockMinimo     *float64 `json:"stock_minimo"`
	ImagenURL       *string  `json:"imagen_url"`
	Activo          *bool    `json:"activo"`
}
