package catalogo

import "time"

// Categoria representa una categoria de productos (arbol con subcategorias)
type Categoria struct {
	ID               int       `json:"id" db:"id"`
	TenantID         string    `json:"tenant_id" db:"tenant_id"`
	CategoriaPadreID *int      `json:"categoria_padre_id,omitempty" db:"categoria_padre_id"`
	Nombre           string    `json:"nombre" db:"nombre"`
	Descripcion      string    `json:"descripcion,omitempty" db:"descripcion"`
	ImagenURL        string    `json:"imagen_url,omitempty" db:"imagen_url"`
	Slug             string    `json:"slug,omitempty" db:"slug"`
	Orden            int       `json:"orden" db:"orden"`
	Activo           bool      `json:"activo" db:"activo"`
	Eliminado        bool      `json:"eliminado" db:"eliminado"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// NuevaCategoriaRequest datos necesarios para crear una nueva categoria
type NuevaCategoriaRequest struct {
	Nombre           string `json:"nombre" validate:"required,min=2,max=150"`
	CategoriaPadreID *int   `json:"categoria_padre_id"`
	Descripcion      string `json:"descripcion"`
	ImagenURL        string `json:"imagen_url"`
	Slug             string `json:"slug"`
	Orden            int    `json:"orden"`
}

// ActualizarCategoriaRequest datos opcionales para actualizar una categoria existente
type ActualizarCategoriaRequest struct {
	Nombre      *string `json:"nombre" validate:"omitempty,min=2,max=150"`
	Descripcion *string `json:"descripcion"`
	ImagenURL   *string `json:"imagen_url"`
	Slug        *string `json:"slug"`
	Orden       *int    `json:"orden"`
	Activo      *bool   `json:"activo"`
}
