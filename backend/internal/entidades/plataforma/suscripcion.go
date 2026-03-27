package plataforma

import "time"

// Suscripcion representa la suscripcion de un tenant a un plan
type Suscripcion struct {
	ID                        int64      `json:"id" db:"id"`
	TenantID                  string     `json:"tenant_id" db:"tenant_id"`
	PlanID                    int        `json:"plan_id" db:"plan_id"`
	Estado                    string     `json:"estado" db:"estado"`
	TipoFacturacion           string     `json:"tipo_facturacion" db:"tipo_facturacion"`
	FechaInicio               time.Time  `json:"fecha_inicio" db:"fecha_inicio"`
	FechaVencimiento          time.Time  `json:"fecha_vencimiento" db:"fecha_vencimiento"`
	FechaCancelacion          *time.Time `json:"fecha_cancelacion,omitempty" db:"fecha_cancelacion"`
	PrecioPagado              *float64   `json:"precio_pagado,omitempty" db:"precio_pagado"`
	MercadopagoSubscriptionID *string    `json:"mercadopago_subscription_id,omitempty" db:"mercadopago_subscription_id"`
	RenovacionAutomatica      bool       `json:"renovacion_automatica" db:"renovacion_automatica"`
	CreatedAt                 time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at" db:"updated_at"`
}
