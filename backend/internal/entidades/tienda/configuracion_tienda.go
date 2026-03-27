package tienda

import "time"

// ConfiguracionTienda representa la configuracion general de la tienda de un tenant
type ConfiguracionTienda struct {
	ID                   int       `json:"id" db:"id"`
	TenantID             string    `json:"tenant_id" db:"tenant_id"`
	Moneda               string    `json:"moneda" db:"moneda"`
	SimboloMoneda        string    `json:"simbolo_moneda" db:"simbolo_moneda"`
	FormatoFecha         string    `json:"formato_fecha" db:"formato_fecha"`
	ZonaHoraria          string    `json:"zona_horaria" db:"zona_horaria"`
	IGVPorcentaje        float64   `json:"igv_porcentaje" db:"igv_porcentaje"`
	PrecioIncluyeIGV     bool      `json:"precio_incluye_igv" db:"precio_incluye_igv"`
	PermiteVentaSinStock bool      `json:"permite_venta_sin_stock" db:"permite_venta_sin_stock"`
	RequiereClienteVenta bool      `json:"requiere_cliente_venta" db:"requiere_cliente_venta"`
	DiasDevolucion       int       `json:"dias_devolucion" db:"dias_devolucion"`
	MensajeTicket        string    `json:"mensaje_ticket,omitempty" db:"mensaje_ticket"`
	CorreoNotificaciones string    `json:"correo_notificaciones,omitempty" db:"correo_notificaciones"`
	EnviarEmailVenta     bool      `json:"enviar_email_venta" db:"enviar_email_venta"`
	EnviarEmailPedido    bool      `json:"enviar_email_pedido" db:"enviar_email_pedido"`
	PuntosPorSol         float64   `json:"puntos_por_sol" db:"puntos_por_sol"`
	SolesPorPunto        float64   `json:"soles_por_punto" db:"soles_por_punto"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
}

// ActualizarConfiguracionRequest datos para actualizar la configuracion de la tienda
type ActualizarConfiguracionRequest struct {
	Moneda               *string  `json:"moneda" validate:"omitempty,len=3"`
	SimboloMoneda        *string  `json:"simbolo_moneda" validate:"omitempty,max=5"`
	FormatoFecha         *string  `json:"formato_fecha"`
	ZonaHoraria          *string  `json:"zona_horaria"`
	IGVPorcentaje        *float64 `json:"igv_porcentaje" validate:"omitempty,gte=0"`
	PrecioIncluyeIGV     *bool    `json:"precio_incluye_igv"`
	PermiteVentaSinStock *bool    `json:"permite_venta_sin_stock"`
	RequiereClienteVenta *bool    `json:"requiere_cliente_venta"`
	DiasDevolucion       *int     `json:"dias_devolucion" validate:"omitempty,gte=0"`
	MensajeTicket        *string  `json:"mensaje_ticket"`
	CorreoNotificaciones *string  `json:"correo_notificaciones"`
	EnviarEmailVenta     *bool    `json:"enviar_email_venta"`
	EnviarEmailPedido    *bool    `json:"enviar_email_pedido"`
	PuntosPorSol         *float64 `json:"puntos_por_sol" validate:"omitempty,gte=0"`
	SolesPorPunto        *float64 `json:"soles_por_punto" validate:"omitempty,gte=0"`
}
