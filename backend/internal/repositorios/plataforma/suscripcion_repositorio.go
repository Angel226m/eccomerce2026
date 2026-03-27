package plataforma

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
)

// SuscripcionRepositorio gestiona el acceso a datos de las suscripciones
type SuscripcionRepositorio struct {
	db *sql.DB
}

// NuevoSuscripcionRepositorio crea una nueva instancia de SuscripcionRepositorio
func NuevoSuscripcionRepositorio(db *sql.DB) *SuscripcionRepositorio {
	return &SuscripcionRepositorio{db: db}
}

// Crear inserta una nueva suscripcion en la base de datos
func (r *SuscripcionRepositorio) Crear(s *entidades.Suscripcion) error {
	query := `
		INSERT INTO suscripciones (
			tenant_id, plan_id, estado, tipo_facturacion,
			fecha_inicio, fecha_vencimiento, precio_pagado,
			mercadopago_subscription_id, renovacion_automatica,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9,
			NOW(), NOW()
		) RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		s.TenantID, s.PlanID, s.Estado, s.TipoFacturacion,
		s.FechaInicio, s.FechaVencimiento, s.PrecioPagado,
		s.MercadopagoSubscriptionID, s.RenovacionAutomatica,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

// ObtenerActiva busca la suscripcion activa o en periodo de prueba de un tenant.
// Solo considera suscripciones con estado 'activa' o 'trial'.
func (r *SuscripcionRepositorio) ObtenerActiva(tenantID string) (*entidades.Suscripcion, error) {
	query := `
		SELECT id, tenant_id, plan_id, estado, tipo_facturacion,
			   fecha_inicio, fecha_vencimiento, fecha_cancelacion,
			   precio_pagado, mercadopago_subscription_id,
			   renovacion_automatica, created_at, updated_at
		FROM suscripciones
		WHERE tenant_id = $1 AND estado IN ('activa', 'trial')
		ORDER BY created_at DESC
		LIMIT 1`

	s := &entidades.Suscripcion{}
	err := r.db.QueryRow(query, tenantID).Scan(
		&s.ID, &s.TenantID, &s.PlanID, &s.Estado, &s.TipoFacturacion,
		&s.FechaInicio, &s.FechaVencimiento, &s.FechaCancelacion,
		&s.PrecioPagado, &s.MercadopagoSubscriptionID,
		&s.RenovacionAutomatica, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no se encontro suscripcion activa para tenant %s", tenantID)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener suscripcion activa: %w", err)
	}
	return s, nil
}

// ActualizarEstado cambia el estado de una suscripcion
func (r *SuscripcionRepositorio) ActualizarEstado(id int64, estado string) error {
	query := `UPDATE suscripciones SET estado = $1, updated_at = NOW() WHERE id = $2`

	resultado, err := r.db.Exec(query, estado, id)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de suscripcion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("suscripcion con id %d no encontrada", id)
	}
	return nil
}

// ListarPorTenant devuelve todas las suscripciones de un tenant ordenadas por fecha
func (r *SuscripcionRepositorio) ListarPorTenant(tenantID string) ([]entidades.Suscripcion, error) {
	query := `
		SELECT id, tenant_id, plan_id, estado, tipo_facturacion,
			   fecha_inicio, fecha_vencimiento, fecha_cancelacion,
			   precio_pagado, mercadopago_subscription_id,
			   renovacion_automatica, created_at, updated_at
		FROM suscripciones
		WHERE tenant_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar suscripciones: %w", err)
	}
	defer rows.Close()

	var suscripciones []entidades.Suscripcion
	for rows.Next() {
		var s entidades.Suscripcion
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.PlanID, &s.Estado, &s.TipoFacturacion,
			&s.FechaInicio, &s.FechaVencimiento, &s.FechaCancelacion,
			&s.PrecioPagado, &s.MercadopagoSubscriptionID,
			&s.RenovacionAutomatica, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error al escanear suscripcion: %w", err)
		}
		suscripciones = append(suscripciones, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar suscripciones: %w", err)
	}
	return suscripciones, nil
}

// ListarVencidas devuelve las suscripciones activas cuya fecha de vencimiento ya paso.
// Se usa para el job de suspension automatica de tenants.
func (r *SuscripcionRepositorio) ListarVencidas() ([]entidades.Suscripcion, error) {
	query := `
		SELECT id, tenant_id, plan_id, estado, tipo_facturacion,
			   fecha_inicio, fecha_vencimiento, fecha_cancelacion,
			   precio_pagado, mercadopago_subscription_id,
			   renovacion_automatica, created_at, updated_at
		FROM suscripciones
		WHERE estado IN ('activa', 'trial')
		  AND fecha_vencimiento < NOW()
		ORDER BY fecha_vencimiento ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al listar suscripciones vencidas: %w", err)
	}
	defer rows.Close()

	var suscripciones []entidades.Suscripcion
	for rows.Next() {
		var s entidades.Suscripcion
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.PlanID, &s.Estado, &s.TipoFacturacion,
			&s.FechaInicio, &s.FechaVencimiento, &s.FechaCancelacion,
			&s.PrecioPagado, &s.MercadopagoSubscriptionID,
			&s.RenovacionAutomatica, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error al escanear suscripcion vencida: %w", err)
		}
		suscripciones = append(suscripciones, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar suscripciones vencidas: %w", err)
	}
	return suscripciones, nil
}
