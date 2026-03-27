// Paquete ventas contiene los repositorios de acceso a datos
// para el modulo de ventas usando SQL puro con database/sql.
package ventas

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/ventas"
)

// PagoVentaRepositorio gestiona las operaciones de base de datos
// para los pagos asociados a ventas.
// Esta tabla es INMUTABLE: solo permite INSERT y SELECT.
type PagoVentaRepositorio struct {
	db *sql.DB
}

// NuevoPagoVentaRepositorio crea una nueva instancia del repositorio.
func NuevoPagoVentaRepositorio(db *sql.DB) *PagoVentaRepositorio {
	return &PagoVentaRepositorio{db: db}
}

// Crear inserta un nuevo registro de pago para una venta.
// Este registro es INMUTABLE y no puede ser modificado ni eliminado.
func (r *PagoVentaRepositorio) Crear(p *entidades.PagoVenta) error {
	query := `
		INSERT INTO pagos_venta (
			tenant_id, venta_id, metodo_pago_id, monto, referencia
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		p.TenantID, p.VentaID, p.MetodoPagoID, p.Monto, p.Referencia,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pago de venta: %w", err)
	}

	return nil
}

// CrearConTx inserta un pago de venta dentro de una transaccion existente.
func (r *PagoVentaRepositorio) CrearConTx(tx *sql.Tx, p *entidades.PagoVenta) error {
	query := `
		INSERT INTO pagos_venta (
			tenant_id, venta_id, metodo_pago_id, monto, referencia
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		query,
		p.TenantID, p.VentaID, p.MetodoPagoID, p.Monto, p.Referencia,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al crear pago de venta en transaccion: %w", err)
	}

	return nil
}

// ListarPorVenta obtiene todos los pagos asociados a una venta especifica,
// ordenados por fecha de creacion ascendente.
func (r *PagoVentaRepositorio) ListarPorVenta(ventaID int64, tenantID string) ([]entidades.PagoVenta, error) {
	query := `
		SELECT
			id, tenant_id, venta_id, metodo_pago_id, monto,
			COALESCE(referencia, ''), created_at
		FROM pagos_venta
		WHERE venta_id = $1 AND tenant_id = $2
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(query, ventaID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar pagos de la venta: %w", err)
	}
	defer rows.Close()

	var pagos []entidades.PagoVenta
	for rows.Next() {
		var p entidades.PagoVenta
		err := rows.Scan(
			&p.ID, &p.TenantID, &p.VentaID, &p.MetodoPagoID, &p.Monto,
			&p.Referencia, &p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear pago de la venta: %w", err)
		}
		pagos = append(pagos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar pagos de la venta: %w", err)
	}

	return pagos, nil
}
