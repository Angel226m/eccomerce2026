package auth

import "time"

// SuperAdmin administrador de la plataforma (no pertenece a ningun tenant)
type SuperAdmin struct {
	ID            int        `json:"id" db:"id"`
	Nombre        string     `json:"nombre" db:"nombre"`
	Apellidos     string     `json:"apellidos" db:"apellidos"`
	Correo        string     `json:"correo" db:"correo"`
	NumeroCelular string     `json:"numero_celular,omitempty" db:"numero_celular"`
	Contrasena    string     `json:"-" db:"contrasena"`
	Nivel         string     `json:"nivel" db:"nivel"`
	Activo        bool       `json:"activo" db:"activo"`
	Eliminado     bool       `json:"eliminado" db:"eliminado"`
	UltimoLogin   *time.Time `json:"ultimo_login,omitempty" db:"ultimo_login"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// LoginSuperAdminRequest datos para login de superadmin
type LoginSuperAdminRequest struct {
	Correo     string `json:"correo" validate:"required"`
	Contrasena string `json:"contrasena" validate:"required"`
}

// SuperAdminClaims claims especificos del JWT de superadmin
type SuperAdminClaims struct {
	SuperAdminID int    `json:"superadmin_id"`
	Nivel        string `json:"nivel"`
}
