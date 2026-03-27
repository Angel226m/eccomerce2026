package inventario

import "time"

// Proveedor representa un proveedor de productos del negocio
type Proveedor struct {
	ID             int       `json:"id" db:"id"`
	TenantID       string    `json:"tenant_id" db:"tenant_id"`
	RazonSocial    string    `json:"razon_social" db:"razon_social"`
	RUC            string    `json:"ruc" db:"ruc"`
	Correo         string    `json:"correo,omitempty" db:"correo"`
	Telefono       string    `json:"telefono,omitempty" db:"telefono"`
	Direccion      string    `json:"direccion,omitempty" db:"direccion"`
	Distrito       string    `json:"distrito,omitempty" db:"distrito"`
	Ciudad         string    `json:"ciudad,omitempty" db:"ciudad"`
	ContactoNombre string    `json:"contacto_nombre,omitempty" db:"contacto_nombre"`
	ContactoCargo  string    `json:"contacto_cargo,omitempty" db:"contacto_cargo"`
	CondicionPago  string    `json:"condicion_pago" db:"condicion_pago"`
	CuentaBancaria string    `json:"cuenta_bancaria,omitempty" db:"cuenta_bancaria"`
	Banco          string    `json:"banco,omitempty" db:"banco"`
	Notas          string    `json:"notas,omitempty" db:"notas"`
	Activo         bool      `json:"activo" db:"activo"`
	Eliminado      bool      `json:"eliminado" db:"eliminado"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// NuevoProveedorRequest datos necesarios para registrar un nuevo proveedor
type NuevoProveedorRequest struct {
	RazonSocial    string `json:"razon_social" validate:"required,min=2,max=300"`
	RUC            string `json:"ruc" validate:"required"`
	Correo         string `json:"correo"`
	Telefono       string `json:"telefono"`
	Direccion      string `json:"direccion"`
	Distrito       string `json:"distrito"`
	Ciudad         string `json:"ciudad"`
	ContactoNombre string `json:"contacto_nombre"`
	ContactoCargo  string `json:"contacto_cargo"`
	CondicionPago  string `json:"condicion_pago" validate:"omitempty,oneof=contado 7_dias 15_dias 30_dias 60_dias 90_dias"`
	CuentaBancaria string `json:"cuenta_bancaria"`
	Banco          string `json:"banco"`
}

// ActualizarProveedorRequest datos opcionales para actualizar un proveedor existente
type ActualizarProveedorRequest struct {
	RazonSocial   *string `json:"razon_social"`
	RUC           *string `json:"ruc"`
	Correo        *string `json:"correo"`
	Telefono      *string `json:"telefono"`
	Direccion     *string `json:"direccion"`
	CondicionPago *string `json:"condicion_pago"`
	Activo        *bool   `json:"activo"`
}
