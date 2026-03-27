package auth

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/auth"
)

// TokenRepositorio gestiona el acceso a datos de los tokens de recuperacion y verificacion
type TokenRepositorio struct {
	db *sql.DB
}

// NuevoTokenRepositorio crea una nueva instancia de TokenRepositorio
func NuevoTokenRepositorio(db *sql.DB) *TokenRepositorio {
	return &TokenRepositorio{db: db}
}

// Crear inserta un nuevo token de recuperacion en la base de datos
func (r *TokenRepositorio) Crear(t *entidades.TokenRecuperacion) error {
	query := `
		INSERT INTO tokens_recuperacion (tenant_id, usuario_id, superadmin_id, token, tipo, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`

	return r.db.QueryRow(
		query,
		t.TenantID, t.UsuarioID, t.SuperAdminID, t.Token, t.Tipo, t.ExpiresAt,
	).Scan(&t.ID, &t.CreatedAt)
}

// ObtenerPorToken busca un token valido (no usado y no expirado) por su valor
func (r *TokenRepositorio) ObtenerPorToken(token string) (*entidades.TokenRecuperacion, error) {
	query := `
		SELECT id, tenant_id, usuario_id, superadmin_id, token, tipo, usado, expires_at, created_at
		FROM tokens_recuperacion
		WHERE token = $1 AND usado = false AND expires_at > NOW()`

	t := &entidades.TokenRecuperacion{}
	err := r.db.QueryRow(query, token).Scan(
		&t.ID, &t.TenantID, &t.UsuarioID, &t.SuperAdminID,
		&t.Token, &t.Tipo, &t.Usado, &t.ExpiresAt, &t.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("token no encontrado, ya usado o expirado")
	}
	if err != nil {
		return nil, fmt.Errorf("error al buscar token: %w", err)
	}
	return t, nil
}

// MarcarUsado marca un token como utilizado para que no pueda reutilizarse
func (r *TokenRepositorio) MarcarUsado(id int64) error {
	query := `UPDATE tokens_recuperacion SET usado = true WHERE id = $1`

	resultado, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al marcar token como usado: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar marcado de token: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("token con id %d no encontrado", id)
	}
	return nil
}

// EliminarVencidos elimina todos los tokens que ya expiraron (limpieza periodica)
func (r *TokenRepositorio) EliminarVencidos() (int64, error) {
	query := `DELETE FROM tokens_recuperacion WHERE expires_at < NOW()`

	resultado, err := r.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("error al eliminar tokens vencidos: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("error al verificar eliminacion de tokens: %w", err)
	}
	return filas, nil
}
