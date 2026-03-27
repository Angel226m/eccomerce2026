package inventario

// DetalleOrdenCompra representa una linea de detalle dentro de una orden de compra
type DetalleOrdenCompra struct {
	ID                  int64   `json:"id" db:"id"`
	TenantID            string  `json:"tenant_id" db:"tenant_id"`
	OrdenID             int64   `json:"orden_id" db:"orden_id"`
	ProductoID          int64   `json:"producto_id" db:"producto_id"`
	VarianteID          *int64  `json:"variante_id,omitempty" db:"variante_id"`
	CantidadPedida      float64 `json:"cantidad_pedida" db:"cantidad_pedida"`
	CantidadRecibida    float64 `json:"cantidad_recibida" db:"cantidad_recibida"`
	PrecioUnitario      float64 `json:"precio_unitario" db:"precio_unitario"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje" db:"descuento_porcentaje"`
	Subtotal            float64 `json:"subtotal" db:"subtotal"`
	Notas               string  `json:"notas,omitempty" db:"notas"`

	// Campos calculados (no almacenados en BD)
	ProductoNombre string `json:"producto_nombre,omitempty" db:"-"`
}
