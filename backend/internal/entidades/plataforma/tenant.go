package plataforma

import "time"

// Tenant representa una tienda/empresa registrada en la plataforma
type Tenant struct {
	ID              string    `json:"id" db:"id"`
	Nombre          string    `json:"nombre" db:"nombre"`
	Slug            string    `json:"slug" db:"slug"`
	RUC             string    `json:"ruc,omitempty" db:"ruc"`
	CorreoContacto  string    `json:"correo_contacto" db:"correo_contacto"`
	Telefono        string    `json:"telefono,omitempty" db:"telefono"`
	Direccion       string    `json:"direccion,omitempty" db:"direccion"`
	LogoURL         string    `json:"logo_url,omitempty" db:"logo_url"`
	ColorPrimario   string    `json:"color_primario" db:"color_primario"`
	ColorSecundario string    `json:"color_secundario" db:"color_secundario"`
	Estado          string    `json:"estado" db:"estado"`
	DiasTrial       int       `json:"dias_trial" db:"dias_trial"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// NuevoTenantRequest datos para crear un tenant
type NuevoTenantRequest struct {
	Nombre         string `json:"nombre" validate:"required,min=2,max=200"`
	Slug           string `json:"slug" validate:"required,min=2,max=100"`
	RUC            string `json:"ruc"`
	CorreoContacto string `json:"correo_contacto" validate:"required"`
	Telefono       string `json:"telefono"`
	Direccion      string `json:"direccion"`
	PlanID         int    `json:"plan_id" validate:"required"`
}

// ActualizarTenantRequest datos para actualizar un tenant
type ActualizarTenantRequest struct {
	Nombre          *string `json:"nombre" validate:"omitempty,min=2,max=200"`
	RUC             *string `json:"ruc"`
	CorreoContacto  *string `json:"correo_contacto"`
	Telefono        *string `json:"telefono"`
	Direccion       *string `json:"direccion"`
	LogoURL         *string `json:"logo_url"`
	ColorPrimario   *string `json:"color_primario"`
	ColorSecundario *string `json:"color_secundario"`
	Estado          *string `json:"estado" validate:"omitempty,oneof=activo suspendido cancelado trial"`
}
