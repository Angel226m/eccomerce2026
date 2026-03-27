package inventario

import "time"

// TransferenciaStock representa una transferencia de productos entre sedes
type TransferenciaStock struct {
	ID                  int64      `json:"id" db:"id"`
	TenantID            string     `json:"tenant_id" db:"tenant_id"`
	SedeOrigenID        int        `json:"sede_origen_id" db:"sede_origen_id"`
	SedeDestinoID       int        `json:"sede_destino_id" db:"sede_destino_id"`
	UsuarioID           int        `json:"usuario_id" db:"usuario_id"`
	NumeroTransferencia string     `json:"numero_transferencia,omitempty" db:"numero_transferencia"`
	Estado              string     `json:"estado" db:"estado"`
	Notas               string     `json:"notas,omitempty" db:"notas"`
	FechaEnvio          *time.Time `json:"fecha_envio,omitempty" db:"fecha_envio"`
	FechaRecepcion      *time.Time `json:"fecha_recepcion,omitempty" db:"fecha_recepcion"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`

	// Campos calculados (no almacenados en BD)
	SedeOrigenNombre  string                 `json:"sede_origen_nombre,omitempty" db:"-"`
	SedeDestinoNombre string                 `json:"sede_destino_nombre,omitempty" db:"-"`
	Detalles          []DetalleTransferencia `json:"detalles,omitempty" db:"-"`
}

// NuevaTransferenciaRequest datos necesarios para crear una nueva transferencia entre sedes
type NuevaTransferenciaRequest struct {
	SedeOrigenID  int                                `json:"sede_origen_id" validate:"required"`
	SedeDestinoID int                                `json:"sede_destino_id" validate:"required"`
	Notas         string                             `json:"notas"`
	Detalles      []NuevoDetalleTransferenciaRequest `json:"detalles" validate:"required,min=1"`
}

// NuevoDetalleTransferenciaRequest datos para una linea de la transferencia
type NuevoDetalleTransferenciaRequest struct {
	ProductoID int64   `json:"producto_id" validate:"required"`
	VarianteID *int64  `json:"variante_id"`
	Cantidad   float64 `json:"cantidad" validate:"required,gt=0"`
}

// CambiarEstadoTransferenciaRequest datos para actualizar el estado de una transferencia
type CambiarEstadoTransferenciaRequest struct {
	NuevoEstado string `json:"nuevo_estado" validate:"required,oneof=pendiente en_transito recibida cancelada"`
}
