package clientes

import "time"

// Cliente representa un cliente del negocio, ya sea persona natural o juridica.
// Puede tener una cuenta de portal web opcional para compras en linea.
type Cliente struct {
	ID                int64      `json:"id" db:"id"`
	TenantID          string     `json:"tenant_id" db:"tenant_id"`
	TipoDocumento     string     `json:"tipo_documento" db:"tipo_documento"`
	NumeroDocumento   string     `json:"numero_documento" db:"numero_documento"`
	Nombres           string     `json:"nombres,omitempty" db:"nombres"`
	Apellidos         string     `json:"apellidos,omitempty" db:"apellidos"`
	RazonSocial       string     `json:"razon_social,omitempty" db:"razon_social"`
	Correo            string     `json:"correo,omitempty" db:"correo"`
	NumeroCelular     string     `json:"numero_celular,omitempty" db:"numero_celular"`
	FechaNacimiento   *time.Time `json:"fecha_nacimiento,omitempty" db:"fecha_nacimiento"`
	Sexo              string     `json:"sexo,omitempty" db:"sexo"`
	Contrasena        string     `json:"-" db:"contrasena"`
	TieneCuentaPortal bool       `json:"tiene_cuenta_portal" db:"tiene_cuenta_portal"`
	PuntosFidelidad   int        `json:"puntos_fidelidad" db:"puntos_fidelidad"`
	TotalCompras      float64    `json:"total_compras" db:"total_compras"`
	NumeroCompras     int        `json:"numero_compras" db:"numero_compras"`
	Activo            bool       `json:"activo" db:"activo"`
	Eliminado         bool       `json:"eliminado" db:"eliminado"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

// NuevoClienteRequest datos necesarios para registrar un nuevo cliente
type NuevoClienteRequest struct {
	TipoDocumento   string `json:"tipo_documento" validate:"required,oneof=DNI CE Pasaporte RUC"`
	NumeroDocumento string `json:"numero_documento" validate:"required"`
	Nombres         string `json:"nombres"`
	Apellidos       string `json:"apellidos"`
	RazonSocial     string `json:"razon_social"`
	Correo          string `json:"correo"`
	NumeroCelular   string `json:"numero_celular"`
	Sexo            string `json:"sexo" validate:"omitempty,oneof=M F otro"`
	Contrasena      string `json:"contrasena"`
	CrearCuenta     bool   `json:"crear_cuenta"`
}

// ActualizarClienteRequest datos opcionales para actualizar un cliente existente
type ActualizarClienteRequest struct {
	Nombres       *string `json:"nombres"`
	Apellidos     *string `json:"apellidos"`
	RazonSocial   *string `json:"razon_social"`
	Correo        *string `json:"correo"`
	NumeroCelular *string `json:"numero_celular"`
	Activo        *bool   `json:"activo"`
}
