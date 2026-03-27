package catalogo

// UnidadMedida representa una unidad de medida para productos (kg, litro, unidad, etc.)
type UnidadMedida struct {
	ID          int    `json:"id" db:"id"`
	TenantID    string `json:"tenant_id" db:"tenant_id"`
	Nombre      string `json:"nombre" db:"nombre"`
	Abreviatura string `json:"abreviatura" db:"abreviatura"`
	Tipo        string `json:"tipo,omitempty" db:"tipo"`
	Activo      bool   `json:"activo" db:"activo"`
}

// NuevaUnidadMedidaRequest datos necesarios para crear una nueva unidad de medida
type NuevaUnidadMedidaRequest struct {
	Nombre      string `json:"nombre" validate:"required,min=1,max=50"`
	Abreviatura string `json:"abreviatura" validate:"required,min=1,max=10"`
	Tipo        string `json:"tipo" validate:"omitempty,oneof=peso volumen longitud unidad area tiempo"`
}

// ActualizarUnidadMedidaRequest datos opcionales para actualizar una unidad de medida
type ActualizarUnidadMedidaRequest struct {
	Nombre      *string `json:"nombre" validate:"omitempty,min=1,max=50"`
	Abreviatura *string `json:"abreviatura" validate:"omitempty,min=1,max=10"`
	Tipo        *string `json:"tipo" validate:"omitempty,oneof=peso volumen longitud unidad area tiempo"`
	Activo      *bool   `json:"activo"`
}
