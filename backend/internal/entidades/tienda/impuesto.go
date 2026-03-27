package tienda

// Impuesto representa un impuesto configurado por el tenant
type Impuesto struct {
	ID         int     `json:"id" db:"id"`
	TenantID   string  `json:"tenant_id" db:"tenant_id"`
	Nombre     string  `json:"nombre" db:"nombre"`
	Codigo     string  `json:"codigo,omitempty" db:"codigo"`
	Porcentaje float64 `json:"porcentaje" db:"porcentaje"`
	EsDefault  bool    `json:"es_default" db:"es_default"`
	Activo     bool    `json:"activo" db:"activo"`
}

// NuevoImpuestoRequest datos para crear un impuesto
type NuevoImpuestoRequest struct {
	Nombre     string  `json:"nombre" validate:"required,min=2,max=50"`
	Codigo     string  `json:"codigo" validate:"omitempty,max=10"`
	Porcentaje float64 `json:"porcentaje" validate:"required,gte=0"`
	EsDefault  bool    `json:"es_default"`
}

// ActualizarImpuestoRequest datos para actualizar un impuesto
type ActualizarImpuestoRequest struct {
	Nombre     *string  `json:"nombre" validate:"omitempty,min=2,max=50"`
	Codigo     *string  `json:"codigo" validate:"omitempty,max=10"`
	Porcentaje *float64 `json:"porcentaje" validate:"omitempty,gte=0"`
	EsDefault  *bool    `json:"es_default"`
	Activo     *bool    `json:"activo"`
}
