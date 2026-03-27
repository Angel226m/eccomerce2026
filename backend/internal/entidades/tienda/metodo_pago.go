package tienda

// MetodoPago representa un metodo de pago configurado por el tenant
type MetodoPago struct {
	ID                 int    `json:"id" db:"id"`
	TenantID           string `json:"tenant_id" db:"tenant_id"`
	Nombre             string `json:"nombre" db:"nombre"`
	Tipo               string `json:"tipo" db:"tipo"`
	RequiereReferencia bool   `json:"requiere_referencia" db:"requiere_referencia"`
	NumeroCuenta       string `json:"numero_cuenta,omitempty" db:"numero_cuenta"`
	Activo             bool   `json:"activo" db:"activo"`
	OrdenDisplay       int    `json:"orden_display" db:"orden_display"`
}

// NuevoMetodoPagoRequest datos para crear un metodo de pago
type NuevoMetodoPagoRequest struct {
	Nombre             string `json:"nombre" validate:"required,min=2,max=100"`
	Tipo               string `json:"tipo" validate:"required,oneof=efectivo yape plin tarjeta_credito tarjeta_debito transferencia mercadopago credito_tienda otro"`
	RequiereReferencia bool   `json:"requiere_referencia"`
	NumeroCuenta       string `json:"numero_cuenta"`
	OrdenDisplay       int    `json:"orden_display"`
}

// ActualizarMetodoPagoRequest datos para actualizar un metodo de pago
type ActualizarMetodoPagoRequest struct {
	Nombre             *string `json:"nombre" validate:"omitempty,min=2,max=100"`
	Tipo               *string `json:"tipo" validate:"omitempty,oneof=efectivo yape plin tarjeta_credito tarjeta_debito transferencia mercadopago credito_tienda otro"`
	RequiereReferencia *bool   `json:"requiere_referencia"`
	NumeroCuenta       *string `json:"numero_cuenta"`
	Activo             *bool   `json:"activo"`
	OrdenDisplay       *int    `json:"orden_display"`
}
