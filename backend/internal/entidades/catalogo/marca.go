package catalogo

import "time"

// Marca representa una marca o fabricante de productos
type Marca struct {
	ID          int       `json:"id" db:"id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	Nombre      string    `json:"nombre" db:"nombre"`
	Descripcion string    `json:"descripcion,omitempty" db:"descripcion"`
	LogoURL     string    `json:"logo_url,omitempty" db:"logo_url"`
	SitioWeb    string    `json:"sitio_web,omitempty" db:"sitio_web"`
	Activo      bool      `json:"activo" db:"activo"`
	Eliminado   bool      `json:"eliminado" db:"eliminado"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// NuevaMarcaRequest datos necesarios para crear una nueva marca
type NuevaMarcaRequest struct {
	Nombre      string `json:"nombre" validate:"required,min=2,max=150"`
	Descripcion string `json:"descripcion"`
	LogoURL     string `json:"logo_url"`
	SitioWeb    string `json:"sitio_web"`
}

// ActualizarMarcaRequest datos opcionales para actualizar una marca existente
type ActualizarMarcaRequest struct {
	Nombre      *string `json:"nombre" validate:"omitempty,min=2,max=150"`
	Descripcion *string `json:"descripcion"`
	LogoURL     *string `json:"logo_url"`
	SitioWeb    *string `json:"sitio_web"`
	Activo      *bool   `json:"activo"`
}
