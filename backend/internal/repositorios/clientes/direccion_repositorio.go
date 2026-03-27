package clientes

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/clientes"
)

// DireccionClienteRepositorio gestiona el acceso a datos de las direcciones de clientes.
// Un cliente puede tener multiples direcciones de envio o facturacion.
type DireccionClienteRepositorio struct {
	db *sql.DB
}

// NuevoDireccionClienteRepositorio crea una nueva instancia de DireccionClienteRepositorio
func NuevoDireccionClienteRepositorio(db *sql.DB) *DireccionClienteRepositorio {
	return &DireccionClienteRepositorio{db: db}
}

// Crear inserta una nueva direccion de cliente en la base de datos y retorna el ID y timestamp generados.
// Si la direccion se marca como principal, se desmarca la principal anterior automaticamente.
func (r *DireccionClienteRepositorio) Crear(d *entidades.DireccionCliente) error {
	// Si la nueva direccion es principal, desmarcar la anterior
	if d.EsPrincipal {
		_, err := r.db.Exec(`
			UPDATE direcciones_clientes SET es_principal=false
			WHERE cliente_id=$1 AND tenant_id=$2 AND es_principal=true`,
			d.ClienteID, d.TenantID)
		if err != nil {
			return fmt.Errorf("error al desmarcar direccion principal anterior: %w", err)
		}
	}

	return r.db.QueryRow(`
		INSERT INTO direcciones_clientes (tenant_id, cliente_id, alias, direccion, referencia,
			distrito, provincia, departamento, codigo_postal, latitud, longitud, es_principal, activo)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, created_at`,
		d.TenantID, d.ClienteID, d.Alias, d.Direccion, d.Referencia,
		d.Distrito, d.Provincia, d.Departamento, d.CodigoPostal,
		d.Latitud, d.Longitud, d.EsPrincipal, d.Activo,
	).Scan(&d.ID, &d.CreatedAt)
}

// ObtenerPorID busca una direccion por su identificador, cliente y tenant
func (r *DireccionClienteRepositorio) ObtenerPorID(id, clienteID int64, tenantID string) (*entidades.DireccionCliente, error) {
	d := &entidades.DireccionCliente{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, cliente_id, alias, direccion, referencia,
			distrito, provincia, departamento, codigo_postal,
			latitud, longitud, es_principal, activo, created_at
		FROM direcciones_clientes
		WHERE id=$1 AND cliente_id=$2 AND tenant_id=$3 AND activo=true`, id, clienteID, tenantID,
	).Scan(&d.ID, &d.TenantID, &d.ClienteID, &d.Alias, &d.Direccion, &d.Referencia,
		&d.Distrito, &d.Provincia, &d.Departamento, &d.CodigoPostal,
		&d.Latitud, &d.Longitud, &d.EsPrincipal, &d.Activo, &d.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("direccion con id %d no encontrada", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener direccion: %w", err)
	}
	return d, nil
}

// ListarPorCliente devuelve todas las direcciones activas de un cliente
func (r *DireccionClienteRepositorio) ListarPorCliente(clienteID int64, tenantID string) ([]entidades.DireccionCliente, error) {
	rows, err := r.db.Query(`
		SELECT id, tenant_id, cliente_id, alias, direccion, referencia,
			distrito, provincia, departamento, codigo_postal,
			latitud, longitud, es_principal, activo, created_at
		FROM direcciones_clientes
		WHERE cliente_id=$1 AND tenant_id=$2 AND activo=true
		ORDER BY es_principal DESC, created_at DESC`, clienteID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al listar direcciones del cliente: %w", err)
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de direcciones
	var direcciones []entidades.DireccionCliente
	for rows.Next() {
		var d entidades.DireccionCliente
		if err := rows.Scan(&d.ID, &d.TenantID, &d.ClienteID, &d.Alias, &d.Direccion, &d.Referencia,
			&d.Distrito, &d.Provincia, &d.Departamento, &d.CodigoPostal,
			&d.Latitud, &d.Longitud, &d.EsPrincipal, &d.Activo, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("error al escanear direccion del cliente: %w", err)
		}
		direcciones = append(direcciones, d)
	}
	return direcciones, nil
}

// Actualizar modifica los datos de una direccion existente.
// Si se marca como principal, se desmarca la principal anterior automaticamente.
func (r *DireccionClienteRepositorio) Actualizar(d *entidades.DireccionCliente) error {
	// Si la direccion se marca como principal, desmarcar la anterior
	if d.EsPrincipal {
		_, err := r.db.Exec(`
			UPDATE direcciones_clientes SET es_principal=false
			WHERE cliente_id=$1 AND tenant_id=$2 AND id!=$3 AND es_principal=true`,
			d.ClienteID, d.TenantID, d.ID)
		if err != nil {
			return fmt.Errorf("error al desmarcar direccion principal anterior: %w", err)
		}
	}

	resultado, err := r.db.Exec(`
		UPDATE direcciones_clientes SET alias=$1, direccion=$2, referencia=$3,
			distrito=$4, provincia=$5, departamento=$6, codigo_postal=$7,
			latitud=$8, longitud=$9, es_principal=$10, activo=$11
		WHERE id=$12 AND cliente_id=$13 AND tenant_id=$14`,
		d.Alias, d.Direccion, d.Referencia,
		d.Distrito, d.Provincia, d.Departamento, d.CodigoPostal,
		d.Latitud, d.Longitud, d.EsPrincipal, d.Activo,
		d.ID, d.ClienteID, d.TenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar direccion: %w", err)
	}

	// Verificar que se afecto al menos un registro
	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion de direccion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("direccion con id %d no encontrada", d.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico de la direccion marcandola como inactiva
func (r *DireccionClienteRepositorio) Eliminar(id, clienteID int64, tenantID string) error {
	resultado, err := r.db.Exec(
		"UPDATE direcciones_clientes SET activo=false WHERE id=$1 AND cliente_id=$2 AND tenant_id=$3",
		id, clienteID, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar direccion: %w", err)
	}

	// Verificar que se afecto al menos un registro
	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion de direccion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("direccion con id %d no encontrada", id)
	}
	return nil
}
