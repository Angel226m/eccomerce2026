// Paquete ventas contiene las entidades y DTOs del modulo de ventas,
// cierres de caja y devoluciones.
package ventas

import "time"

// Venta representa una venta realizada en el sistema.
type Venta struct {
	ID                 int64      `json:"id" db:"id"`
	TenantID           string     `json:"tenant_id" db:"tenant_id"`
	CierreCajaID       *int64     `json:"cierre_caja_id,omitempty" db:"cierre_caja_id"`
	PedidoID           *int64     `json:"pedido_id,omitempty" db:"pedido_id"`
	ClienteID          *int64     `json:"cliente_id,omitempty" db:"cliente_id"`
	UsuarioID          int        `json:"usuario_id" db:"usuario_id"`
	SedeID             int        `json:"sede_id" db:"sede_id"`
	NumeroVenta        string     `json:"numero_venta" db:"numero_venta"`
	TipoComprobante    string     `json:"tipo_comprobante" db:"tipo_comprobante"`
	SerieComprobante   string     `json:"serie_comprobante,omitempty" db:"serie_comprobante"`
	NumeroComprobante  string     `json:"numero_comprobante,omitempty" db:"numero_comprobante"`
	Subtotal           float64    `json:"subtotal" db:"subtotal"`
	DescuentoTotal     float64    `json:"descuento_total" db:"descuento_total"`
	IGV                float64    `json:"igv" db:"igv"`
	Total              float64    `json:"total" db:"total"`
	Estado             string     `json:"estado" db:"estado"`
	MotivoAnulacion    string     `json:"motivo_anulacion,omitempty" db:"motivo_anulacion"`
	Notas              string     `json:"notas,omitempty" db:"notas"`
	PuntosAcumulados   int        `json:"puntos_acumulados" db:"puntos_acumulados"`
	PuntosCanjeados    int        `json:"puntos_canjeados" db:"puntos_canjeados"`
	Eliminado          bool       `json:"eliminado" db:"eliminado"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
	// Campos calculados (no en BD)
	ClienteNombre string         `json:"cliente_nombre,omitempty" db:"-"`
	UsuarioNombre string         `json:"usuario_nombre,omitempty" db:"-"`
	Detalles      []DetalleVenta `json:"detalles,omitempty" db:"-"`
	Pagos         []PagoVenta    `json:"pagos,omitempty" db:"-"`
}

// DetalleVenta representa una linea de detalle de una venta.
type DetalleVenta struct {
	ID                  int64   `json:"id" db:"id"`
	TenantID            string  `json:"tenant_id" db:"tenant_id"`
	VentaID             int64   `json:"venta_id" db:"venta_id"`
	ProductoID          int64   `json:"producto_id" db:"producto_id"`
	VarianteID          *int64  `json:"variante_id,omitempty" db:"variante_id"`
	Cantidad            float64 `json:"cantidad" db:"cantidad"`
	PrecioUnitario      float64 `json:"precio_unitario" db:"precio_unitario"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje" db:"descuento_porcentaje"`
	DescuentoMonto      float64 `json:"descuento_monto" db:"descuento_monto"`
	Subtotal            float64 `json:"subtotal" db:"subtotal"`
	CostoUnitario       float64 `json:"costo_unitario" db:"costo_unitario"`
	IGVItem             float64 `json:"igv_item" db:"igv_item"`
}

// PagoVenta representa un pago realizado en una venta (INMUTABLE).
type PagoVenta struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     string    `json:"tenant_id" db:"tenant_id"`
	VentaID      int64     `json:"venta_id" db:"venta_id"`
	MetodoPagoID int       `json:"metodo_pago_id" db:"metodo_pago_id"`
	Monto        float64   `json:"monto" db:"monto"`
	Referencia   string    `json:"referencia,omitempty" db:"referencia"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// CierreCaja representa una sesion de caja abierta por un usuario.
type CierreCaja struct {
	ID                  int64      `json:"id" db:"id"`
	TenantID            string     `json:"tenant_id" db:"tenant_id"`
	SedeID              int        `json:"sede_id" db:"sede_id"`
	UsuarioID           int        `json:"usuario_id" db:"usuario_id"`
	Estado              string     `json:"estado" db:"estado"`
	FechaApertura       time.Time  `json:"fecha_apertura" db:"fecha_apertura"`
	FechaCierre         *time.Time `json:"fecha_cierre,omitempty" db:"fecha_cierre"`
	MontoInicial        float64    `json:"monto_inicial" db:"monto_inicial"`
	MontoFinalDeclarado *float64   `json:"monto_final_declarado,omitempty" db:"monto_final_declarado"`
	MontoFinalSistema   *float64   `json:"monto_final_sistema,omitempty" db:"monto_final_sistema"`
	Diferencia          *float64   `json:"diferencia,omitempty" db:"diferencia"`
	TotalVentas         float64    `json:"total_ventas" db:"total_ventas"`
	NumeroVentas        int        `json:"numero_ventas" db:"numero_ventas"`
	Notas               string     `json:"notas,omitempty" db:"notas"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
}

// Devolucion representa una devolucion de una venta.
type Devolucion struct {
	ID                int64     `json:"id" db:"id"`
	TenantID          string    `json:"tenant_id" db:"tenant_id"`
	VentaID           int64     `json:"venta_id" db:"venta_id"`
	UsuarioID         int       `json:"usuario_id" db:"usuario_id"`
	Tipo              string    `json:"tipo" db:"tipo"`
	Motivo            string    `json:"motivo" db:"motivo"`
	MontoDevuelto     float64   `json:"monto_devuelto" db:"monto_devuelto"`
	MetodoDevolucion  string    `json:"metodo_devolucion,omitempty" db:"metodo_devolucion"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	// Campos calculados (no en BD)
	Detalles []DetalleDevolucion `json:"detalles,omitempty" db:"-"`
}

// DetalleDevolucion representa una linea de detalle de una devolucion.
type DetalleDevolucion struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        string  `json:"tenant_id" db:"tenant_id"`
	DevolucionID    int64   `json:"devolucion_id" db:"devolucion_id"`
	DetalleVentaID  int64   `json:"detalle_venta_id" db:"detalle_venta_id"`
	Cantidad        float64 `json:"cantidad" db:"cantidad"`
	ReingresaStock  bool    `json:"reingresa_stock" db:"reingresa_stock"`
}

// NuevaVentaRequest datos para crear una venta directa.
type NuevaVentaRequest struct {
	ClienteID       *int64                      `json:"cliente_id"`
	TipoComprobante string                      `json:"tipo_comprobante" validate:"required,oneof=ticket boleta factura nota_venta"`
	Notas           string                      `json:"notas"`
	Detalles        []NuevoDetalleVentaRequest  `json:"detalles" validate:"required,min=1"`
	Pagos           []NuevoPagoVentaRequest     `json:"pagos" validate:"required,min=1"`
}

// NuevoDetalleVentaRequest datos para una linea de detalle de venta.
type NuevoDetalleVentaRequest struct {
	ProductoID          int64   `json:"producto_id" validate:"required"`
	VarianteID          *int64  `json:"variante_id"`
	Cantidad            float64 `json:"cantidad" validate:"required,gt=0"`
	PrecioUnitario      float64 `json:"precio_unitario" validate:"required,gte=0"`
	DescuentoPorcentaje float64 `json:"descuento_porcentaje"`
	CostoUnitario       float64 `json:"costo_unitario"`
}

// NuevoPagoVentaRequest datos para un pago de venta.
type NuevoPagoVentaRequest struct {
	MetodoPagoID int     `json:"metodo_pago_id" validate:"required"`
	Monto        float64 `json:"monto" validate:"required,gt=0"`
	Referencia   string  `json:"referencia"`
}

// AbrirCajaRequest datos para abrir una caja.
type AbrirCajaRequest struct {
	MontoInicial float64 `json:"monto_inicial" validate:"gte=0"`
	Notas        string  `json:"notas"`
}

// NuevaDevolucionRequest datos para crear una devolucion.
type NuevaDevolucionRequest struct {
	VentaID          int64                           `json:"venta_id" validate:"required"`
	Tipo             string                          `json:"tipo" validate:"required,oneof=total parcial"`
	Motivo           string                          `json:"motivo" validate:"required"`
	MontoDevuelto    float64                         `json:"monto_devuelto" validate:"required,gt=0"`
	MetodoDevolucion string                          `json:"metodo_devolucion"`
	Detalles         []NuevoDetalleDevolucionRequest `json:"detalles" validate:"required,min=1"`
}

// NuevoDetalleDevolucionRequest datos para una linea de detalle de devolucion.
type NuevoDetalleDevolucionRequest struct {
	DetalleVentaID int64   `json:"detalle_venta_id" validate:"required"`
	Cantidad       float64 `json:"cantidad" validate:"required,gt=0"`
	ReingresaStock bool    `json:"reingresa_stock"`
}
