package inventario

import "time"

// OrdenCompra representa una orden de compra emitida a un proveedor
type OrdenCompra struct {
	ID                  int64      `json:"id" db:"id"`
	TenantID            string     `json:"tenant_id" db:"tenant_id"`
	ProveedorID         *int       `json:"proveedor_id,omitempty" db:"proveedor_id"`
	SedeID              *int       `json:"sede_id,omitempty" db:"sede_id"`
	UsuarioCreadorID    int        `json:"usuario_creador_id" db:"usuario_creador_id"`
	UsuarioReceptorID   *int       `json:"usuario_receptor_id,omitempty" db:"usuario_receptor_id"`
	NumeroOrden         string     `json:"numero_orden" db:"numero_orden"`
	Estado              string     `json:"estado" db:"estado"`
	FechaEmision        time.Time  `json:"fecha_emision" db:"fecha_emision"`
	FechaEsperada       *time.Time `json:"fecha_esperada,omitempty" db:"fecha_esperada"`
	FechaRecepcion      *time.Time `json:"fecha_recepcion,omitempty" db:"fecha_recepcion"`
	Subtotal            float64    `json:"subtotal" db:"subtotal"`
	IGV                 float64    `json:"igv" db:"igv"`
	OtrosCargos         float64    `json:"otros_cargos" db:"otros_cargos"`
	Total               float64    `json:"total" db:"total"`
	Notas               string     `json:"notas,omitempty" db:"notas"`
	DocumentoReferencia string     `json:"documento_referencia,omitempty" db:"documento_referencia"`
	Eliminado           bool       `json:"eliminado" db:"eliminado"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`

	// Campos calculados (no almacenados en BD)
	ProveedorNombre string               `json:"proveedor_nombre,omitempty" db:"-"`
	Detalles        []DetalleOrdenCompra `json:"detalles,omitempty" db:"-"`
}

// NuevaOrdenCompraRequest datos necesarios para crear una nueva orden de compra
type NuevaOrdenCompraRequest struct {
	ProveedorID         *int                             `json:"proveedor_id"`
	SedeID              *int                             `json:"sede_id"`
	FechaEsperada       *time.Time                       `json:"fecha_esperada"`
	Notas               string                           `json:"notas"`
	DocumentoReferencia string                           `json:"documento_referencia"`
	Detalles            []NuevoDetalleOrdenCompraRequest `json:"detalles" validate:"required,min=1"`
}

// NuevoDetalleOrdenCompraRequest datos para una linea de detalle de la orden de compra
type NuevoDetalleOrdenCompraRequest struct {
	ProductoID          int64   `json:"producto_id" validate:"required"`
	VarianteID          *int64  `json:"variante_id"`
	CantidadPedida      float64 `json:"cantidad_pedida" validate:"required,gt=0"`
	PrecioUnitario      float64 `json:"precio_unitario" validate:"required,gte=0"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje"`
	Notas               string  `json:"notas"`
}

// CambiarEstadoOrdenRequest datos para actualizar el estado de una orden de compra
type CambiarEstadoOrdenRequest struct {
	NuevoEstado string `json:"nuevo_estado" validate:"required,oneof=borrador enviada confirmada en_transito recibida_parcial recibida cancelada"`
}
