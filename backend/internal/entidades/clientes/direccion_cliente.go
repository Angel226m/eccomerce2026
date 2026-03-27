package clientes

import "time"

// DireccionCliente representa una direccion de envio o facturacion de un cliente.
// Un cliente puede tener multiples direcciones, pero solo una marcada como principal.
type DireccionCliente struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     string    `json:"tenant_id" db:"tenant_id"`
	ClienteID    int64     `json:"cliente_id" db:"cliente_id"`
	Alias        string    `json:"alias" db:"alias"`
	Direccion    string    `json:"direccion" db:"direccion"`
	Referencia   string    `json:"referencia,omitempty" db:"referencia"`
	Distrito     string    `json:"distrito,omitempty" db:"distrito"`
	Provincia    string    `json:"provincia,omitempty" db:"provincia"`
	Departamento string    `json:"departamento,omitempty" db:"departamento"`
	CodigoPostal string    `json:"codigo_postal,omitempty" db:"codigo_postal"`
	Latitud      *float64  `json:"latitud,omitempty" db:"latitud"`
	Longitud     *float64  `json:"longitud,omitempty" db:"longitud"`
	EsPrincipal  bool      `json:"es_principal" db:"es_principal"`
	Activo       bool      `json:"activo" db:"activo"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// NuevaDireccionRequest datos necesarios para agregar una nueva direccion a un cliente
type NuevaDireccionRequest struct {
	ClienteID    int64    `json:"cliente_id" validate:"required"`
	Alias        string   `json:"alias" validate:"omitempty,max=50"`
	Direccion    string   `json:"direccion" validate:"required"`
	Referencia   string   `json:"referencia"`
	Distrito     string   `json:"distrito"`
	Provincia    string   `json:"provincia"`
	Departamento string   `json:"departamento"`
	CodigoPostal string   `json:"codigo_postal" validate:"omitempty,max=10"`
	Latitud      *float64 `json:"latitud"`
	Longitud     *float64 `json:"longitud"`
	EsPrincipal  bool     `json:"es_principal"`
}

// ActualizarDireccionRequest datos opcionales para actualizar una direccion existente
type ActualizarDireccionRequest struct {
	Alias        *string  `json:"alias"`
	Direccion    *string  `json:"direccion"`
	Referencia   *string  `json:"referencia"`
	Distrito     *string  `json:"distrito"`
	Provincia    *string  `json:"provincia"`
	Departamento *string  `json:"departamento"`
	CodigoPostal *string  `json:"codigo_postal"`
	Latitud      *float64 `json:"latitud"`
	Longitud     *float64 `json:"longitud"`
	EsPrincipal  *bool    `json:"es_principal"`
	Activo       *bool    `json:"activo"`
}
