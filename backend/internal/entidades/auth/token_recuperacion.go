package auth

import "time"

// TokenRecuperacion token para recuperar contrasena o verificacion
type TokenRecuperacion struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     *string   `json:"tenant_id,omitempty" db:"tenant_id"`
	UsuarioID    *int      `json:"usuario_id,omitempty" db:"usuario_id"`
	SuperAdminID *int      `json:"superadmin_id,omitempty" db:"superadmin_id"`
	Token        string    `json:"token" db:"token"`
	Tipo         string    `json:"tipo" db:"tipo"`
	Usado        bool      `json:"usado" db:"usado"`
	ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// RecuperarContrasenaRequest datos para solicitar recuperacion
type RecuperarContrasenaRequest struct {
	Correo string `json:"correo" validate:"required"`
}

// ResetearContrasenaRequest datos para resetear contrasena
type ResetearContrasenaRequest struct {
	Token           string `json:"token" validate:"required"`
	ContrasenaNueva string `json:"contrasena_nueva" validate:"required,min=8"`
}
