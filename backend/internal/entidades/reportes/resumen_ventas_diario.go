package reportes

import "time"

// ResumenVentasDiario representa el resumen consolidado de ventas por dia y sede.
// Se actualiza periodicamente para consultas rapidas de dashboard y reportes.
type ResumenVentasDiario struct {
	ID                  int64     `json:"id" db:"id"`
	TenantID            string    `json:"tenant_id" db:"tenant_id"`
	SedeID              *int      `json:"sede_id,omitempty" db:"sede_id"`
	Fecha               time.Time `json:"fecha" db:"fecha"`
	TotalVentas         float64   `json:"total_ventas" db:"total_ventas"`
	NumeroVentas        int       `json:"numero_ventas" db:"numero_ventas"`
	TicketPromedio      float64   `json:"ticket_promedio" db:"ticket_promedio"`
	TotalPedidos        int       `json:"total_pedidos" db:"total_pedidos"`
	PedidosCompletados  int       `json:"pedidos_completados" db:"pedidos_completados"`
	ClientesNuevos      int       `json:"clientes_nuevos" db:"clientes_nuevos"`
	ProductosVendidos   int       `json:"productos_vendidos" db:"productos_vendidos"`
	MargenBruto         float64   `json:"margen_bruto" db:"margen_bruto"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`

	// Campos calculados (no almacenados en BD)
	SedeNombre string `json:"sede_nombre,omitempty" db:"-"`
}
