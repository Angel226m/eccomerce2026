package tienda

import "time"

// Sede representa una sucursal/local del tenant
type Sede struct {
	ID           int       `json:"id" db:"id"`
	TenantID     string    `json:"tenant_id" db:"tenant_id"`
	Nombre       string    `json:"nombre" db:"nombre"`
	Direccion    string    `json:"direccion" db:"direccion"`
	Distrito     string    `json:"distrito,omitempty" db:"distrito"`
	Provincia    string    `json:"provincia,omitempty" db:"provincia"`
	Departamento string    `json:"departamento,omitempty" db:"departamento"`
	Telefono     string    `json:"telefono,omitempty" db:"telefono"`
	Correo       string    `json:"correo,omitempty" db:"correo"`
	EsPrincipal  bool      `json:"es_principal" db:"es_principal"`
	Latitud      *float64  `json:"latitud,omitempty" db:"latitud"`
	Longitud     *float64  `json:"longitud,omitempty" db:"longitud"`
	Activo       bool      `json:"activo" db:"activo"`
	Eliminado    bool      `json:"eliminado" db:"eliminado"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// NuevaSedeRequest datos para crear una sede
type NuevaSedeRequest struct {
	Nombre       string   `json:"nombre" validate:"required,min=2,max=200"`
	Direccion    string   `json:"direccion" validate:"required"`
	Distrito     string   `json:"distrito"`
	Provincia    string   `json:"provincia"`
	Departamento string   `json:"departamento"`
	Telefono     string   `json:"telefono"`
	Correo       string   `json:"correo"`
	EsPrincipal  bool     `json:"es_principal"`
	Latitud      *float64 `json:"latitud"`
	Longitud     *float64 `json:"longitud"`
}

// ActualizarSedeRequest datos para actualizar una sede
type ActualizarSedeRequest struct {
	Nombre       *string `json:"nombre" validate:"omitempty,min=2,max=200"`
	Direccion    *string `json:"direccion"`
	Distrito     *string `json:"distrito"`
	Provincia    *string `json:"provincia"`
	Departamento *string `json:"departamento"`
	Telefono     *string `json:"telefono"`
	Correo       *string `json:"correo"`
	EsPrincipal  *bool   `json:"es_principal"`
	Activo       *bool   `json:"activo"`
}
