package catalogo

import "time"

// ProductoImagen representa una imagen asociada a un producto del catalogo
type ProductoImagen struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	ProductoID  int64     `json:"producto_id" db:"producto_id"`
	URL         string    `json:"url" db:"url"`
	AltText     string    `json:"alt_text,omitempty" db:"alt_text"`
	EsPrincipal bool      `json:"es_principal" db:"es_principal"`
	Orden       int       `json:"orden" db:"orden"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// NuevaImagenRequest datos necesarios para agregar una imagen a un producto
type NuevaImagenRequest struct {
	ProductoID  int64  `json:"producto_id" validate:"required"`
	URL         string `json:"url" validate:"required"`
	AltText     string `json:"alt_text" validate:"omitempty,max=200"`
	EsPrincipal bool   `json:"es_principal"`
	Orden       int    `json:"orden"`
}
