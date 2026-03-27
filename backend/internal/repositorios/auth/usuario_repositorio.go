// Paquete auth contiene los repositorios de la capa de autenticacion y gestion de usuarios.
package auth

import (
	"database/sql"
	"fmt"
	"time"

	entidades "github.com/shopflow/backend/internal/entidades/auth"
)

// UsuarioRepositorio gestiona el acceso a datos de los usuarios de cada tenant
type UsuarioRepositorio struct {
	db *sql.DB
}

// NuevoUsuarioRepositorio crea una nueva instancia de UsuarioRepositorio
func NuevoUsuarioRepositorio(db *sql.DB) *UsuarioRepositorio {
	return &UsuarioRepositorio{db: db}
}

// Crear inserta un nuevo usuario en la base de datos y devuelve el id y timestamps generados
func (r *UsuarioRepositorio) Crear(u *entidades.Usuario) error {
	query := `
		INSERT INTO usuarios (tenant_id, sede_id, nombre, apellidos, correo, numero_celular, contrasena, rol)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		u.TenantID, u.SedeID, u.Nombre, u.Apellidos,
		u.Correo, u.NumeroCelular, u.Contrasena, u.Rol,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

// ObtenerPorID busca un usuario activo por su identificador y tenant
func (r *UsuarioRepositorio) ObtenerPorID(id int, tenantID string) (*entidades.Usuario, error) {
	query := `
		SELECT id, tenant_id, sede_id, nombre, apellidos, correo, numero_celular, contrasena,
			   rol, avatar_url, activo, eliminado, ultimo_login, created_at, updated_at
		FROM usuarios
		WHERE id = $1 AND tenant_id = $2 AND eliminado = false`

	u := &entidades.Usuario{}
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&u.ID, &u.TenantID, &u.SedeID, &u.Nombre, &u.Apellidos, &u.Correo,
		&u.NumeroCelular, &u.Contrasena, &u.Rol, &u.AvatarURL, &u.Activo,
		&u.Eliminado, &u.UltimoLogin, &u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("usuario con id %d no encontrado", id)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener usuario: %w", err)
	}
	return u, nil
}

// ObtenerPorCorreo busca un usuario activo por su correo cifrado dentro de un tenant
func (r *UsuarioRepositorio) ObtenerPorCorreo(correoCifrado, tenantID string) (*entidades.Usuario, error) {
	query := `
		SELECT id, tenant_id, sede_id, nombre, apellidos, correo, numero_celular, contrasena,
			   rol, avatar_url, activo, eliminado, ultimo_login, created_at, updated_at
		FROM usuarios
		WHERE correo = $1 AND tenant_id = $2 AND eliminado = false`

	u := &entidades.Usuario{}
	err := r.db.QueryRow(query, correoCifrado, tenantID).Scan(
		&u.ID, &u.TenantID, &u.SedeID, &u.Nombre, &u.Apellidos, &u.Correo,
		&u.NumeroCelular, &u.Contrasena, &u.Rol, &u.AvatarURL, &u.Activo,
		&u.Eliminado, &u.UltimoLogin, &u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("usuario con ese correo no encontrado")
	}
	if err != nil {
		return nil, fmt.Errorf("error al buscar usuario por correo: %w", err)
	}
	return u, nil
}

// ObtenerPorCorreoGlobal busca un usuario activo por su correo cifrado sin filtrar por tenant.
// Se usa en el flujo de login cuando el tenant aun no se ha identificado.
func (r *UsuarioRepositorio) ObtenerPorCorreoGlobal(correoCifrado string) (*entidades.Usuario, error) {
	query := `
		SELECT id, tenant_id, sede_id, nombre, apellidos, correo, numero_celular, contrasena,
			   rol, avatar_url, activo, eliminado, ultimo_login, created_at, updated_at
		FROM usuarios
		WHERE correo = $1 AND eliminado = false AND activo = true
		LIMIT 1`

	u := &entidades.Usuario{}
	err := r.db.QueryRow(query, correoCifrado).Scan(
		&u.ID, &u.TenantID, &u.SedeID, &u.Nombre, &u.Apellidos, &u.Correo,
		&u.NumeroCelular, &u.Contrasena, &u.Rol, &u.AvatarURL, &u.Activo,
		&u.Eliminado, &u.UltimoLogin, &u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("usuario con ese correo no encontrado")
	}
	if err != nil {
		return nil, fmt.Errorf("error al buscar usuario global por correo: %w", err)
	}
	return u, nil
}

// Listar devuelve los usuarios de un tenant con paginacion y el total de registros
func (r *UsuarioRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.Usuario, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM usuarios WHERE tenant_id = $1 AND eliminado = false",
		tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar usuarios: %w", err)
	}

	// Calcular el offset para la pagina solicitada
	offset := (pagina - 1) * limite

	query := `
		SELECT id, tenant_id, sede_id, nombre, apellidos, correo, numero_celular,
			   rol, avatar_url, activo, eliminado, ultimo_login, created_at, updated_at
		FROM usuarios
		WHERE tenant_id = $1 AND eliminado = false
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, tenantID, limite, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar usuarios: %w", err)
	}
	defer rows.Close()

	var usuarios []entidades.Usuario
	for rows.Next() {
		var u entidades.Usuario
		if err := rows.Scan(
			&u.ID, &u.TenantID, &u.SedeID, &u.Nombre, &u.Apellidos, &u.Correo,
			&u.NumeroCelular, &u.Rol, &u.AvatarURL, &u.Activo, &u.Eliminado,
			&u.UltimoLogin, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error al escanear usuario: %w", err)
		}
		usuarios = append(usuarios, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar usuarios: %w", err)
	}
	return usuarios, total, nil
}

// Actualizar modifica los datos de un usuario existente (no modifica contrasena)
func (r *UsuarioRepositorio) Actualizar(u *entidades.Usuario) error {
	query := `
		UPDATE usuarios SET
			nombre = $1, apellidos = $2, correo = $3, numero_celular = $4,
			rol = $5, sede_id = $6, avatar_url = $7, activo = $8, updated_at = NOW()
		WHERE id = $9 AND tenant_id = $10 AND eliminado = false`

	resultado, err := r.db.Exec(
		query,
		u.Nombre, u.Apellidos, u.Correo, u.NumeroCelular,
		u.Rol, u.SedeID, u.AvatarURL, u.Activo, u.ID, u.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar usuario: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("usuario con id %d no encontrado", u.ID)
	}
	return nil
}

// ActualizarContrasena cambia la contrasena hasheada de un usuario
func (r *UsuarioRepositorio) ActualizarContrasena(id int, tenantID, hash string) error {
	query := `UPDATE usuarios SET contrasena = $1, updated_at = NOW() WHERE id = $2 AND tenant_id = $3`

	resultado, err := r.db.Exec(query, hash, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al actualizar contrasena: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion de contrasena: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("usuario con id %d no encontrado", id)
	}
	return nil
}

// Eliminar realiza un borrado logico del usuario (eliminado = true)
func (r *UsuarioRepositorio) Eliminar(id int, tenantID string) error {
	query := `UPDATE usuarios SET eliminado = true, activo = false, updated_at = NOW() WHERE id = $1 AND tenant_id = $2`

	resultado, err := r.db.Exec(query, id, tenantID)
	if err != nil {
		return fmt.Errorf("error al eliminar usuario: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar eliminacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("usuario con id %d no encontrado", id)
	}
	return nil
}

// ActualizarUltimoLogin registra la fecha y hora del ultimo inicio de sesion
func (r *UsuarioRepositorio) ActualizarUltimoLogin(id int) error {
	_, err := r.db.Exec("UPDATE usuarios SET ultimo_login = $1 WHERE id = $2", time.Now(), id)
	if err != nil {
		return fmt.Errorf("error al actualizar ultimo login: %w", err)
	}
	return nil
}

// ContarPorTenant devuelve el numero de usuarios activos (no eliminados) de un tenant
func (r *UsuarioRepositorio) ContarPorTenant(tenantID string) (int, error) {
	var total int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM usuarios WHERE tenant_id = $1 AND eliminado = false",
		tenantID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error al contar usuarios del tenant: %w", err)
	}
	return total, nil
}
