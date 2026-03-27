package inventario

// DetalleTransferencia representa una linea de detalle dentro de una transferencia de stock
type DetalleTransferencia struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        string  `json:"tenant_id" db:"tenant_id"`
	TransferenciaID int64   `json:"transferencia_id" db:"transferencia_id"`
	ProductoID      int64   `json:"producto_id" db:"producto_id"`
	VarianteID      *int64  `json:"variante_id,omitempty" db:"variante_id"`
	Cantidad        float64 `json:"cantidad" db:"cantidad"`

	// Campos calculados (no almacenados en BD)
	ProductoNombre string `json:"producto_nombre,omitempty" db:"-"`
}
