package plataforma

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
)

// FacturaPlataformaRepositorio gestiona el acceso a datos de las facturas
// emitidas por la plataforma a los tenants
type FacturaPlataformaRepositorio struct {
	db *sql.DB
}

// NuevoFacturaPlataformaRepositorio crea una nueva instancia de FacturaPlataformaRepositorio
func NuevoFacturaPlataformaRepositorio(db *sql.DB) *FacturaPlataformaRepositorio {
	return &FacturaPlataformaRepositorio{db: db}
}

// Crear inserta una nueva factura de plataforma en la base de datos
func (r *FacturaPlataformaRepositorio) Crear(f *entidades.FacturaPlataforma) error {
	query := `
		INSERT INTO facturas_plataforma (
			tenant_id, suscripcion_id, numero_factura, concepto,
			monto, estado, fecha_emision, fecha_vencimiento,
			mercadopago_payment_id, created_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, NOW()
		) RETURNING id, created_at`

	return r.db.QueryRow(
		query,
		f.TenantID, f.SuscripcionID, f.NumeroFactura, f.Concepto,
		f.Monto, f.Estado, f.FechaEmision, f.FechaVencimiento,
		f.MercadopagoPaymentID,
	).Scan(&f.ID, &f.CreatedAt)
}

// ObtenerPorID busca una factura de plataforma por su identificador
func (r *FacturaPlataformaRepositorio) ObtenerPorID(id int64) (*entidades.FacturaPlataforma, error) {
	query := `
		SELECT id, tenant_id, suscripcion_id, numero_factura, concepto,
			   monto, estado, fecha_emision, fecha_vencimiento,
			   fecha_pago, mercadopago_payment_id, created_at
		FROM facturas_plataforma
		WHERE id = $1`

	f := &entidades.FacturaPlataforma{}
	err := r.db.QueryRow(query, id).Scan(
		&f.ID, &f.TenantID, &f.SuscripcionID, &f.NumeroFactura, &f.Concepto,
		&f.Monto, &f.Estado, &f.FechaEmision, &f.FechaVencimiento,
		&f.FechaPago, &f.MercadopagoPaymentID, &f.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("factura con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener factura: %w", err)
	}
	return f, nil
}

// Listar devuelve una lista paginada de facturas de un tenant especifico.
// Retorna la lista, el total de registros y un posible error.
func (r *FacturaPlataformaRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.FacturaPlataforma, int64, error) {
	offset := (pagina - 1) * limite

	// Obtener el total de facturas del tenant
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM facturas_plataforma WHERE tenant_id = $1",
		tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar facturas: %w", err)
	}

	// Obtener las facturas paginadas
	query := `
		SELECT id, tenant_id, suscripcion_id, numero_factura, concepto,
			   monto, estado, fecha_emision, fecha_vencimiento,
			   fecha_pago, mercadopago_payment_id, created_at
		FROM facturas_plataforma
		WHERE tenant_id = $1
		ORDER BY fecha_emision DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar facturas: %w", err)
	}
	defer rows.Close()

	var facturas []entidades.FacturaPlataforma
	for rows.Next() {
		var f entidades.FacturaPlataforma
		if err := rows.Scan(
			&f.ID, &f.TenantID, &f.SuscripcionID, &f.NumeroFactura, &f.Concepto,
			&f.Monto, &f.Estado, &f.FechaEmision, &f.FechaVencimiento,
			&f.FechaPago, &f.MercadopagoPaymentID, &f.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear factura: %w", err)
		}
		facturas = append(facturas, f)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar facturas: %w", err)
	}
	return facturas, total, nil
}

// MarcarPagada actualiza el estado de una factura a 'pagada' y registra la fecha de pago
func (r *FacturaPlataformaRepositorio) MarcarPagada(id int64) error {
	query := `
		UPDATE facturas_plataforma
		SET estado = 'pagada', fecha_pago = NOW()
		WHERE id = $1 AND estado != 'pagada'`

	resultado, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al marcar factura como pagada: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("factura con id %d no encontrada o ya estaba pagada", id)
	}
	return nil
}

// ListarTodas devuelve una lista paginada de todas las facturas (para superadmin).
// Retorna la lista, el total de registros y un posible error.
func (r *FacturaPlataformaRepositorio) ListarTodas(pagina, limite int) ([]entidades.FacturaPlataforma, int64, error) {
	offset := (pagina - 1) * limite

	// Obtener el total global de facturas
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM facturas_plataforma").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar facturas: %w", err)
	}

	// Obtener las facturas paginadas
	query := `
		SELECT id, tenant_id, suscripcion_id, numero_factura, concepto,
			   monto, estado, fecha_emision, fecha_vencimiento,
			   fecha_pago, mercadopago_payment_id, created_at
		FROM facturas_plataforma
		ORDER BY fecha_emision DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar todas las facturas: %w", err)
	}
	defer rows.Close()

	var facturas []entidades.FacturaPlataforma
	for rows.Next() {
		var f entidades.FacturaPlataforma
		if err := rows.Scan(
			&f.ID, &f.TenantID, &f.SuscripcionID, &f.NumeroFactura, &f.Concepto,
			&f.Monto, &f.Estado, &f.FechaEmision, &f.FechaVencimiento,
			&f.FechaPago, &f.MercadopagoPaymentID, &f.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear factura: %w", err)
		}
		facturas = append(facturas, f)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar facturas: %w", err)
	}
	return facturas, total, nil
}
