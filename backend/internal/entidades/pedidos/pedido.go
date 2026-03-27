// Paquete pedidos contiene las entidades y DTOs del modulo de pedidos.
package pedidos

import "time"

// Pedido representa un pedido de un cliente en el sistema.
type Pedido struct {
	ID                  int64      `json:"id" db:"id"`
	TenantID            string     `json:"tenant_id" db:"tenant_id"`
	ClienteID           int64      `json:"cliente_id" db:"cliente_id"`
	SedeID              *int       `json:"sede_id,omitempty" db:"sede_id"`
	VendedorID          *int       `json:"vendedor_id,omitempty" db:"vendedor_id"`
	VentaID             *int64     `json:"venta_id,omitempty" db:"venta_id"`
	NumeroPedido        string     `json:"numero_pedido" db:"numero_pedido"`
	Origen              string     `json:"origen" db:"origen"`
	Estado              string     `json:"estado" db:"estado"`
	TipoEntrega         string     `json:"tipo_entrega" db:"tipo_entrega"`
	DireccionEntregaID  *int64     `json:"direccion_entrega_id,omitempty" db:"direccion_entrega_id"`
	Subtotal            float64    `json:"subtotal" db:"subtotal"`
	DescuentoTotal      float64    `json:"descuento_total" db:"descuento_total"`
	CostoEnvio          float64    `json:"costo_envio" db:"costo_envio"`
	IGV                 float64    `json:"igv" db:"igv"`
	Total               float64    `json:"total" db:"total"`
	EstadoPago          string     `json:"estado_pago" db:"estado_pago"`
	MontoPagado         float64    `json:"monto_pagado" db:"monto_pagado"`
	NotasCliente        string     `json:"notas_cliente,omitempty" db:"notas_cliente"`
	NotasInternas       string     `json:"notas_internas,omitempty" db:"notas_internas"`
	FechaConfirmacion   *time.Time `json:"fecha_confirmacion,omitempty" db:"fecha_confirmacion"`
	FechaDespacho       *time.Time `json:"fecha_despacho,omitempty" db:"fecha_despacho"`
	FechaEntrega        *time.Time `json:"fecha_entrega,omitempty" db:"fecha_entrega"`
	FechaEntregaEstimada *time.Time `json:"fecha_entrega_estimada,omitempty" db:"fecha_entrega_estimada"`
	Eliminado           bool       `json:"eliminado" db:"eliminado"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
	// Campos calculados (no en BD)
	ClienteNombre string        `json:"cliente_nombre,omitempty" db:"-"`
	Detalles      []DetallePedido `json:"detalles,omitempty" db:"-"`
}

// DetallePedido representa una linea de detalle de un pedido.
type DetallePedido struct {
	ID                  int64   `json:"id" db:"id"`
	TenantID            string  `json:"tenant_id" db:"tenant_id"`
	PedidoID            int64   `json:"pedido_id" db:"pedido_id"`
	ProductoID          int64   `json:"producto_id" db:"producto_id"`
	VarianteID          *int64  `json:"variante_id,omitempty" db:"variante_id"`
	Cantidad            float64 `json:"cantidad" db:"cantidad"`
	PrecioUnitario      float64 `json:"precio_unitario" db:"precio_unitario"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje" db:"descuento_porcentaje"`
	DescuentoMonto      float64 `json:"descuento_monto" db:"descuento_monto"`
	Subtotal            float64 `json:"subtotal" db:"subtotal"`
	Notas               string  `json:"notas,omitempty" db:"notas"`
}

// HistorialEstadoPedido representa un cambio de estado en el pedido (INMUTABLE).
type HistorialEstadoPedido struct {
	ID             int64     `json:"id" db:"id"`
	TenantID       string    `json:"tenant_id" db:"tenant_id"`
	PedidoID       int64     `json:"pedido_id" db:"pedido_id"`
	EstadoAnterior string    `json:"estado_anterior,omitempty" db:"estado_anterior"`
	EstadoNuevo    string    `json:"estado_nuevo" db:"estado_nuevo"`
	UsuarioID      *int      `json:"usuario_id,omitempty" db:"usuario_id"`
	Motivo         string    `json:"motivo,omitempty" db:"motivo"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// PagoPedido representa un pago asociado a un pedido (INMUTABLE).
type PagoPedido struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      string    `json:"tenant_id" db:"tenant_id"`
	PedidoID      int64     `json:"pedido_id" db:"pedido_id"`
	MetodoPagoID  *int      `json:"metodo_pago_id,omitempty" db:"metodo_pago_id"`
	Monto         float64   `json:"monto" db:"monto"`
	Referencia    string    `json:"referencia,omitempty" db:"referencia"`
	Estado        string    `json:"estado" db:"estado"`
	MercadoPagoID string    `json:"mercadopago_id,omitempty" db:"mercadopago_id"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// NuevoPedidoRequest datos para crear un nuevo pedido.
type NuevoPedidoRequest struct {
	ClienteID           int64                    `json:"cliente_id" validate:"required"`
	SedeID              *int                     `json:"sede_id"`
	VendedorID          *int                     `json:"vendedor_id"`
	Origen              string                   `json:"origen" validate:"required,oneof=portal presencial telefono whatsapp otro"`
	TipoEntrega         string                   `json:"tipo_entrega" validate:"required,oneof=recojo_tienda delivery envio_courier"`
	DireccionEntregaID  *int64                   `json:"direccion_entrega_id"`
	CostoEnvio          float64                  `json:"costo_envio"`
	NotasCliente        string                   `json:"notas_cliente"`
	NotasInternas       string                   `json:"notas_internas"`
	FechaEntregaEstimada *time.Time              `json:"fecha_entrega_estimada"`
	Detalles            []NuevoDetallePedidoRequest `json:"detalles" validate:"required,min=1"`
}

// NuevoDetallePedidoRequest datos para una linea de detalle del pedido.
type NuevoDetallePedidoRequest struct {
	ProductoID          int64   `json:"producto_id" validate:"required"`
	VarianteID          *int64  `json:"variante_id"`
	Cantidad            float64 `json:"cantidad" validate:"required,gt=0"`
	PrecioUnitario      float64 `json:"precio_unitario" validate:"required,gte=0"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje"`
	Notas               string  `json:"notas"`
}

// CambiarEstadoRequest datos para cambiar el estado de un pedido.
type CambiarEstadoRequest struct {
	NuevoEstado string `json:"nuevo_estado" validate:"required"`
	UsuarioID   int    `json:"usuario_id" validate:"required"`
	Motivo      string `json:"motivo"`
}

// PagoPedidoRequest datos para registrar un pago en un pedido.
type PagoPedidoRequest struct {
	MetodoPagoID  *int    `json:"metodo_pago_id"`
	Monto         float64 `json:"monto" validate:"required,gt=0"`
	Referencia    string  `json:"referencia"`
	Estado        string  `json:"estado" validate:"omitempty,oneof=pendiente aprobado rechazado devuelto"`
	MercadoPagoID string  `json:"mercadopago_id"`
}
