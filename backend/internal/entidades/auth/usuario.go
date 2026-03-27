package auth

import "time"

// Usuario representa un usuario de un tenant
type Usuario struct {
	ID             int        `json:"id" db:"id"`
	TenantID       string     `json:"tenant_id" db:"tenant_id"`
	SedeID         *int       `json:"sede_id,omitempty" db:"sede_id"`
	Nombre         string     `json:"nombre" db:"nombre"`
	Apellidos      string     `json:"apellidos" db:"apellidos"`
	Correo         string     `json:"correo" db:"correo"`
	NumeroCelular  string     `json:"numero_celular,omitempty" db:"numero_celular"`
	Contrasena     string     `json:"-" db:"contrasena"`
	Rol            string     `json:"rol" db:"rol"`
	AvatarURL      string     `json:"avatar_url,omitempty" db:"avatar_url"`
	Activo         bool       `json:"activo" db:"activo"`
	Eliminado      bool       `json:"eliminado" db:"eliminado"`
	UltimoLogin    *time.Time `json:"ultimo_login,omitempty" db:"ultimo_login"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
	// Campos calculados (no en BD)
	NombreCompleto string `json:"nombre_completo,omitempty" db:"-"`
}

// NuevoUsuarioRequest datos para crear un usuario
type NuevoUsuarioRequest struct {
	Nombre        string `json:"nombre" validate:"required,min=2,max=100"`
	Apellidos     string `json:"apellidos" validate:"required,min=2,max=100"`
	Correo        string `json:"correo" validate:"required,email"`
	NumeroCelular string `json:"numero_celular"`
	Contrasena    string `json:"contrasena" validate:"required,min=8"`
	Rol           string `json:"rol" validate:"required,oneof=OWNER ADMIN VENDEDOR CAJERO ALMACENERO"`
	SedeID        *int   `json:"sede_id"`
}

// ActualizarUsuarioRequest datos para actualizar un usuario
type ActualizarUsuarioRequest struct {
	Nombre        *string `json:"nombre" validate:"omitempty,min=2,max=100"`
	Apellidos     *string `json:"apellidos" validate:"omitempty,min=2,max=100"`
	Correo        *string `json:"correo" validate:"omitempty,email"`
	NumeroCelular *string `json:"numero_celular"`
	Rol           *string `json:"rol" validate:"omitempty,oneof=OWNER ADMIN VENDEDOR CAJERO ALMACENERO"`
	SedeID        *int    `json:"sede_id"`
	Activo        *bool   `json:"activo"`
}

// LoginRequest datos para iniciar sesion
type LoginRequest struct {
	Correo     string `json:"correo" validate:"required"`
	Contrasena string `json:"contrasena" validate:"required"`
	RememberMe bool   `json:"remember_me"`
}

// LoginResponse respuesta despues de iniciar sesion
type LoginResponse struct {
	Usuario      UsuarioInfo `json:"usuario"`
	AccessToken  string      `json:"access_token,omitempty"`
	RefreshToken string      `json:"refresh_token,omitempty"`
}

// UsuarioInfo informacion publica del usuario
type UsuarioInfo struct {
	ID           int    `json:"id"`
	TenantID     string `json:"tenant_id"`
	Nombre       string `json:"nombre"`
	Apellidos    string `json:"apellidos"`
	Correo       string `json:"correo"`
	Rol          string `json:"rol"`
	SedeID       *int   `json:"sede_id,omitempty"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	TenantNombre string `json:"tenant_nombre,omitempty"`
}

// CambiarContrasenaRequest datos para cambiar contrasena
type CambiarContrasenaRequest struct {
	ContrasenaActual string `json:"contrasena_actual" validate:"required"`
	ContrasenaNueva  string `json:"contrasena_nueva" validate:"required,min=8"`
}
