package clientes

import "time"

// MovimientoPuntos representa un movimiento en el saldo de puntos de fidelidad
// de un cliente (INMUTABLE). No tiene campos eliminado ni updated_at por diseno.
// Cada registro es un evento que documenta acumulacion, canje, ajuste o vencimiento.
type MovimientoPuntos struct {
	ID                int64     `json:"id" db:"id"`
	TenantID          string    `json:"tenant_id" db:"tenant_id"`
	ClienteID         int64     `json:"cliente_id" db:"cliente_id"`
	Tipo              string    `json:"tipo" db:"tipo"`
	Puntos            int       `json:"puntos" db:"puntos"`
	PuntosAnteriores  int       `json:"puntos_anteriores" db:"puntos_anteriores"`
	PuntosResultantes int       `json:"puntos_resultantes" db:"puntos_resultantes"`
	ReferenciaTipo    string    `json:"referencia_tipo,omitempty" db:"referencia_tipo"`
	ReferenciaID      *int64    `json:"referencia_id,omitempty" db:"referencia_id"`
	Motivo            string    `json:"motivo,omitempty" db:"motivo"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}
