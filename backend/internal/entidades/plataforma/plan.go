package plataforma

import "time"

// Plan representa un plan de suscripcion de la plataforma
type Plan struct {
	ID                      int       `json:"id" db:"id"`
	Nombre                  string    `json:"nombre" db:"nombre"`
	Descripcion             string    `json:"descripcion,omitempty" db:"descripcion"`
	PrecioMensual           float64   `json:"precio_mensual" db:"precio_mensual"`
	PrecioAnual             *float64  `json:"precio_anual,omitempty" db:"precio_anual"`
	MaxUsuarios             *int      `json:"max_usuarios,omitempty" db:"max_usuarios"`
	MaxProductos            *int      `json:"max_productos,omitempty" db:"max_productos"`
	MaxSedes                int       `json:"max_sedes" db:"max_sedes"`
	MaxStorageMB            int       `json:"max_storage_mb" db:"max_storage_mb"`
	TieneReportesAvanzados  bool      `json:"tiene_reportes_avanzados" db:"tiene_reportes_avanzados"`
	TieneWebsockets         bool      `json:"tiene_websockets" db:"tiene_websockets"`
	TieneAPIAccess          bool      `json:"tiene_api_access" db:"tiene_api_access"`
	TieneImportacionCSV     bool      `json:"tiene_importacion_csv" db:"tiene_importacion_csv"`
	TienePuntosFidelidad    bool      `json:"tiene_puntos_fidelidad" db:"tiene_puntos_fidelidad"`
	TieneMultiSede          bool      `json:"tiene_multi_sede" db:"tiene_multi_sede"`
	TieneSoportePrioritario bool      `json:"tiene_soporte_prioritario" db:"tiene_soporte_prioritario"`
	TieneFacturacionSunat   bool      `json:"tiene_facturacion_sunat" db:"tiene_facturacion_sunat"`
	OrdenDisplay            int       `json:"orden_display" db:"orden_display"`
	EsPopular               bool      `json:"es_popular" db:"es_popular"`
	Activo                  bool      `json:"activo" db:"activo"`
	CreatedAt               time.Time `json:"created_at" db:"created_at"`
	UpdatedAt               time.Time `json:"updated_at" db:"updated_at"`
}

// CaracteristicaPlan representa una caracteristica individual de un plan
type CaracteristicaPlan struct {
	ID          int    `json:"id" db:"id"`
	PlanID      int    `json:"plan_id" db:"plan_id"`
	Descripcion string `json:"descripcion" db:"descripcion"`
	Incluido    bool   `json:"incluido" db:"incluido"`
	Orden       int    `json:"orden" db:"orden"`
}

// NuevoPlanRequest datos para crear un plan
type NuevoPlanRequest struct {
	Nombre        string   `json:"nombre" validate:"required,min=2,max=50"`
	Descripcion   string   `json:"descripcion"`
	PrecioMensual float64  `json:"precio_mensual" validate:"required,gt=0"`
	PrecioAnual   *float64 `json:"precio_anual"`
	MaxUsuarios   *int     `json:"max_usuarios"`
	MaxProductos  *int     `json:"max_productos"`
	MaxSedes      int      `json:"max_sedes" validate:"gte=1"`
}

// ActualizarPlanRequest datos para actualizar un plan
type ActualizarPlanRequest struct {
	Nombre        *string  `json:"nombre" validate:"omitempty,min=2,max=50"`
	Descripcion   *string  `json:"descripcion"`
	PrecioMensual *float64 `json:"precio_mensual" validate:"omitempty,gt=0"`
	PrecioAnual   *float64 `json:"precio_anual"`
	Activo        *bool    `json:"activo"`
}
