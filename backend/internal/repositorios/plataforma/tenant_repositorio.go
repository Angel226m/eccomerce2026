package plataforma

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
)

// TenantRepositorio gestiona el acceso a datos de los tenants (tiendas registradas)
type TenantRepositorio struct {
	db *sql.DB
}

// NuevoTenantRepositorio crea una nueva instancia de TenantRepositorio
func NuevoTenantRepositorio(db *sql.DB) *TenantRepositorio {
	return &TenantRepositorio{db: db}
}

// Crear inserta un nuevo tenant y devuelve el ID generado
func (r *TenantRepositorio) Crear(t *entidades.Tenant) error {
	query := `
		INSERT INTO tenants (
			id, nombre, slug, ruc, correo_contacto, telefono,
			direccion, logo_url, color_primario, color_secundario,
			estado, dias_trial, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, NOW(), NOW()
		) RETURNING created_at, updated_at`

	return r.db.QueryRow(
		query,
		t.ID, t.Nombre, t.Slug, t.RUC, t.CorreoContacto, t.Telefono,
		t.Direccion, t.LogoURL, t.ColorPrimario, t.ColorSecundario,
		t.Estado, t.DiasTrial,
	).Scan(&t.CreatedAt, &t.UpdatedAt)
}

// ObtenerPorID busca un tenant por su identificador unico (UUID)
func (r *TenantRepositorio) ObtenerPorID(id string) (*entidades.Tenant, error) {
	query := `
		SELECT id, nombre, slug, ruc, correo_contacto, telefono,
			   direccion, logo_url, color_primario, color_secundario,
			   estado, dias_trial, created_at, updated_at
		FROM tenants
		WHERE id = $1`

	t := &entidades.Tenant{}
	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.Nombre, &t.Slug, &t.RUC, &t.CorreoContacto, &t.Telefono,
		&t.Direccion, &t.LogoURL, &t.ColorPrimario, &t.ColorSecundario,
		&t.Estado, &t.DiasTrial, &t.CreatedAt, &t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant con id %s no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener tenant: %w", err)
	}
	return t, nil
}

// ObtenerPorSlug busca un tenant por su slug unico (subdominio)
func (r *TenantRepositorio) ObtenerPorSlug(slug string) (*entidades.Tenant, error) {
	query := `
		SELECT id, nombre, slug, ruc, correo_contacto, telefono,
			   direccion, logo_url, color_primario, color_secundario,
			   estado, dias_trial, created_at, updated_at
		FROM tenants
		WHERE slug = $1`

	t := &entidades.Tenant{}
	err := r.db.QueryRow(query, slug).Scan(
		&t.ID, &t.Nombre, &t.Slug, &t.RUC, &t.CorreoContacto, &t.Telefono,
		&t.Direccion, &t.LogoURL, &t.ColorPrimario, &t.ColorSecundario,
		&t.Estado, &t.DiasTrial, &t.CreatedAt, &t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant con slug '%s' no encontrado", slug)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener tenant por slug: %w", err)
	}
	return t, nil
}

// Listar devuelve una lista paginada de tenants con filtro opcional por estado.
// Retorna la lista, el total de registros y un posible error.
func (r *TenantRepositorio) Listar(pagina, limite int, estado string) ([]entidades.Tenant, int64, error) {
	// Calcular offset para la paginacion
	offset := (pagina - 1) * limite

	// Construir la consulta base y la consulta de conteo
	baseQuery := "FROM tenants"
	var args []interface{}
	argIndex := 1

	// Agregar filtro por estado si se especifica
	if estado != "" {
		baseQuery += fmt.Sprintf(" WHERE estado = $%d", argIndex)
		args = append(args, estado)
		argIndex++
	}

	// Obtener el total de registros
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar tenants: %w", err)
	}

	// Obtener los registros paginados
	selectQuery := fmt.Sprintf(`
		SELECT id, nombre, slug, ruc, correo_contacto, telefono,
			   direccion, logo_url, color_primario, color_secundario,
			   estado, dias_trial, created_at, updated_at
		%s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		baseQuery, argIndex, argIndex+1)
	args = append(args, limite, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar tenants: %w", err)
	}
	defer rows.Close()

	var tenants []entidades.Tenant
	for rows.Next() {
		var t entidades.Tenant
		if err := rows.Scan(
			&t.ID, &t.Nombre, &t.Slug, &t.RUC, &t.CorreoContacto, &t.Telefono,
			&t.Direccion, &t.LogoURL, &t.ColorPrimario, &t.ColorSecundario,
			&t.Estado, &t.DiasTrial, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear tenant: %w", err)
		}
		tenants = append(tenants, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar tenants: %w", err)
	}
	return tenants, total, nil
}

// Actualizar modifica los datos de un tenant existente
func (r *TenantRepositorio) Actualizar(t *entidades.Tenant) error {
	query := `
		UPDATE tenants SET
			nombre = $1, slug = $2, ruc = $3, correo_contacto = $4,
			telefono = $5, direccion = $6, logo_url = $7,
			color_primario = $8, color_secundario = $9,
			estado = $10, updated_at = NOW()
		WHERE id = $11`

	resultado, err := r.db.Exec(
		query,
		t.Nombre, t.Slug, t.RUC, t.CorreoContacto,
		t.Telefono, t.Direccion, t.LogoURL,
		t.ColorPrimario, t.ColorSecundario,
		t.Estado, t.ID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar tenant: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("tenant con id %s no encontrado", t.ID)
	}
	return nil
}

// ActualizarEstado cambia el estado de un tenant (activo, suspendido, cancelado, trial)
func (r *TenantRepositorio) ActualizarEstado(id, estado string) error {
	query := `UPDATE tenants SET estado = $1, updated_at = NOW() WHERE id = $2`

	resultado, err := r.db.Exec(query, estado, id)
	if err != nil {
		return fmt.Errorf("error al actualizar estado del tenant: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion de estado: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("tenant con id %s no encontrado", id)
	}
	return nil
}

// Contar devuelve el numero total de tenants registrados
func (r *TenantRepositorio) Contar() (int64, error) {
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM tenants").Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error al contar tenants: %w", err)
	}
	return total, nil
}

// ContarPorEstado devuelve el numero de tenants en un estado especifico
func (r *TenantRepositorio) ContarPorEstado(estado string) (int64, error) {
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM tenants WHERE estado = $1", estado).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error al contar tenants por estado: %w", err)
	}
	return total, nil
}
