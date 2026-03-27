package auth

import (
	"database/sql"
	"fmt"
	"time"

	entidades "github.com/shopflow/backend/internal/entidades/auth"
)

// SuperAdminRepositorio gestiona el acceso a datos de los superadministradores de la plataforma
type SuperAdminRepositorio struct {
	db *sql.DB
}

// NuevoSuperAdminRepositorio crea una nueva instancia de SuperAdminRepositorio
func NuevoSuperAdminRepositorio(db *sql.DB) *SuperAdminRepositorio {
	return &SuperAdminRepositorio{db: db}
}

// Crear inserta un nuevo superadmin en la base de datos
func (r *SuperAdminRepositorio) Crear(sa *entidades.SuperAdmin) error {
	query := `
		INSERT INTO superadmins (nombre, apellidos, correo, numero_celular, contrasena, nivel)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		sa.Nombre, sa.Apellidos, sa.Correo, sa.NumeroCelular,
		sa.Contrasena, sa.Nivel,
	).Scan(&sa.ID, &sa.CreatedAt, &sa.UpdatedAt)
}

// ObtenerPorID busca un superadmin activo por su identificador
func (r *SuperAdminRepositorio) ObtenerPorID(id int) (*entidades.SuperAdmin, error) {
	query := `
		SELECT id, nombre, apellidos, correo, numero_celular, contrasena,
			   nivel, activo, eliminado, ultimo_login, created_at, updated_at
		FROM superadmins
		WHERE id = $1 AND eliminado = false`

	sa := &entidades.SuperAdmin{}
	err := r.db.QueryRow(query, id).Scan(
		&sa.ID, &sa.Nombre, &sa.Apellidos, &sa.Correo, &sa.NumeroCelular,
		&sa.Contrasena, &sa.Nivel, &sa.Activo, &sa.Eliminado,
		&sa.UltimoLogin, &sa.CreatedAt, &sa.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("superadmin con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener superadmin: %w", err)
	}
	return sa, nil
}

// ObtenerPorCorreo busca un superadmin activo por su correo cifrado
func (r *SuperAdminRepositorio) ObtenerPorCorreo(correoCifrado string) (*entidades.SuperAdmin, error) {
	query := `
		SELECT id, nombre, apellidos, correo, numero_celular, contrasena,
			   nivel, activo, eliminado, ultimo_login, created_at, updated_at
		FROM superadmins
		WHERE correo = $1 AND eliminado = false AND activo = true`

	sa := &entidades.SuperAdmin{}
	err := r.db.QueryRow(query, correoCifrado).Scan(
		&sa.ID, &sa.Nombre, &sa.Apellidos, &sa.Correo, &sa.NumeroCelular,
		&sa.Contrasena, &sa.Nivel, &sa.Activo, &sa.Eliminado,
		&sa.UltimoLogin, &sa.CreatedAt, &sa.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("superadmin con ese correo no encontrado")
	}
	if err != nil {
		return nil, fmt.Errorf("error al buscar superadmin por correo: %w", err)
	}
	return sa, nil
}

// Listar devuelve todos los superadmins activos con paginacion
func (r *SuperAdminRepositorio) Listar(pagina, limite int) ([]entidades.SuperAdmin, int64, error) {
	// Obtener el total de registros
	var total int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM superadmins WHERE eliminado = false").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar superadmins: %w", err)
	}

	offset := (pagina - 1) * limite

	query := `
		SELECT id, nombre, apellidos, correo, numero_celular,
			   nivel, activo, eliminado, ultimo_login, created_at, updated_at
		FROM superadmins
		WHERE eliminado = false
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar superadmins: %w", err)
	}
	defer rows.Close()

	var superadmins []entidades.SuperAdmin
	for rows.Next() {
		var sa entidades.SuperAdmin
		if err := rows.Scan(
			&sa.ID, &sa.Nombre, &sa.Apellidos, &sa.Correo, &sa.NumeroCelular,
			&sa.Nivel, &sa.Activo, &sa.Eliminado, &sa.UltimoLogin,
			&sa.CreatedAt, &sa.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear superadmin: %w", err)
		}
		superadmins = append(superadmins, sa)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar superadmins: %w", err)
	}
	return superadmins, total, nil
}

// Actualizar modifica los datos de un superadmin existente
func (r *SuperAdminRepositorio) Actualizar(sa *entidades.SuperAdmin) error {
	query := `
		UPDATE superadmins SET
			nombre = $1, apellidos = $2, correo = $3, numero_celular = $4,
			nivel = $5, activo = $6, updated_at = NOW()
		WHERE id = $7 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		sa.Nombre, sa.Apellidos, sa.Correo, sa.NumeroCelular,
		sa.Nivel, sa.Activo, sa.ID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar superadmin: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("superadmin con id %d no encontrado", sa.ID)
	}
	return nil
}

// Eliminar realiza un borrado logico del superadmin
func (r *SuperAdminRepositorio) Eliminar(id int) error {
	query := `UPDATE superadmins SET eliminado = true, activo = false, updated_at = NOW() WHERE id = $1`

	resultado, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar superadmin: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("superadmin con id %d no encontrado", id)
	}
	return nil
}

// ActualizarUltimoLogin registra la fecha y hora del ultimo inicio de sesion del superadmin
func (r *SuperAdminRepositorio) ActualizarUltimoLogin(id int) error {
	_, err := r.db.Exec("UPDATE superadmins SET ultimo_login = $1 WHERE id = $2", time.Now(), id)
	if err != nil {
		return fmt.Errorf("error al actualizar ultimo login de superadmin: %w", err)
	}
	return nil
}
