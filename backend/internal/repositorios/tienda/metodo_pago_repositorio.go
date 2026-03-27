package tienda

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/tienda"
)

// MetodoPagoRepositorio gestiona el acceso a datos de los metodos de pago
// configurados por cada tenant (efectivo, yape, tarjeta, etc.)
type MetodoPagoRepositorio struct {
	db *sql.DB
}

// NuevoMetodoPagoRepositorio crea una nueva instancia de MetodoPagoRepositorio
func NuevoMetodoPagoRepositorio(db *sql.DB) *MetodoPagoRepositorio {
	return &MetodoPagoRepositorio{db: db}
}

// Crear inserta un nuevo metodo de pago en la base de datos
func (r *MetodoPagoRepositorio) Crear(m *entidades.MetodoPago) error {
	query := `
		INSERT INTO metodos_pago (
			tenant_id, nombre, tipo, requiere_referencia,
			numero_cuenta, activo, orden_display
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7
		) RETURNING id`

	return r.db.QueryRow(
		query,
		m.TenantID, m.Nombre, m.Tipo, m.RequiereReferencia,
		m.NumeroCuenta, m.Activo, m.OrdenDisplay,
	).Scan(&m.ID)
}

// ObtenerPorID busca un metodo de pago por su identificador, filtrando por tenant
func (r *MetodoPagoRepositorio) ObtenerPorID(tenantID string, id int) (*entidades.MetodoPago, error) {
	query := `
		SELECT id, tenant_id, nombre, tipo, requiere_referencia,
			   numero_cuenta, activo, orden_display
		FROM metodos_pago
		WHERE id = $1 AND tenant_id = $2`

	m := &entidades.MetodoPago{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&m.ID, &m.TenantID, &m.Nombre, &m.Tipo, &m.RequiereReferencia,
		&m.NumeroCuenta, &m.Activo, &m.OrdenDisplay,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("metodo de pago con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener metodo de pago: %w", err)
	}
	return m, nil
}

// Listar devuelve todos los metodos de pago de un tenant.
// Si soloActivos es true, filtra unicamente los metodos activos.
func (r *MetodoPagoRepositorio) Listar(tenantID string, soloActivos bool) ([]entidades.MetodoPago, error) {
	query := `
		SELECT id, tenant_id, nombre, tipo, requiere_referencia,
			   numero_cuenta, activo, orden_display
		FROM metodos_pago
		WHERE tenant_id = $1`

	// Filtrar solo los activos si es necesario
	if soloActivos {
		query += " AND activo = true"
	}
	query += " ORDER BY orden_display ASC"

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar metodos de pago: %w", err)
	}
	defer rows.Close()

	var metodos []entidades.MetodoPago
	for rows.Next() {
		var m entidades.MetodoPago
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.Nombre, &m.Tipo, &m.RequiereReferencia,
			&m.NumeroCuenta, &m.Activo, &m.OrdenDisplay,
		); err != nil {
			return nil, fmt.Errorf("error al escanear metodo de pago: %w", err)
		}
		metodos = append(metodos, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar metodos de pago: %w", err)
	}
	return metodos, nil
}

// Actualizar modifica un metodo de pago existente
func (r *MetodoPagoRepositorio) Actualizar(m *entidades.MetodoPago) error {
	query := `
		UPDATE metodos_pago SET
			nombre = $1, tipo = $2, requiere_referencia = $3,
			numero_cuenta = $4, activo = $5, orden_display = $6
		WHERE id = $7 AND tenant_id = $8`

	resultado, err := r.db.Exec(
		query,
		m.Nombre, m.Tipo, m.RequiereReferencia,
		m.NumeroCuenta, m.Activo, m.OrdenDisplay,
		m.ID, m.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar metodo de pago: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("metodo de pago con id %d no encontrado", m.ID)
	}
	return nil
}

// CambiarEstado activa o desactiva un metodo de pago
func (r *MetodoPagoRepositorio) CambiarEstado(tenantID string, id int, activo bool) error {
	query := `UPDATE metodos_pago SET activo = $1 WHERE id = $2 AND tenant_id = $3`

	resultado, err := r.db.Exec(query, activo, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al cambiar estado del metodo de pago: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar cambio de estado: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("metodo de pago con id %d no encontrado", id)
	}
	return nil
}
