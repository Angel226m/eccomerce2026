package auth

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/auth"
	repositorios "github.com/shopflow/backend/internal/repositorios/auth"
	"github.com/shopflow/backend/internal/utils"
)

// UsuarioServicio encapsula la logica de negocio para la gestion CRUD de usuarios.
// Maneja el cifrado/descifrado de datos sensibles (correo, celular).
type UsuarioServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.UsuarioRepositorio
}

// NuevoUsuarioServicio crea una nueva instancia de UsuarioServicio
func NuevoUsuarioServicio(db *sql.DB, cfg *config.Config) *UsuarioServicio {
	return &UsuarioServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoUsuarioRepositorio(db),
	}
}

// Crear registra un nuevo usuario cifrando sus datos sensibles y hasheando la contrasena
func (s *UsuarioServicio) Crear(tenantID string, req entidades.NuevoUsuarioRequest) (*entidades.Usuario, error) {
	// Cifrar el correo (deterministico para permitir busquedas)
	correoCifrado, err := utils.EncryptCorreo(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar correo: %w", err)
	}

	// Verificar que no exista otro usuario con el mismo correo en el tenant
	_, err = s.repo.ObtenerPorCorreo(correoCifrado, tenantID)
	if err == nil {
		return nil, fmt.Errorf("ya existe un usuario con ese correo")
	}

	// Hashear la contrasena con bcrypt
	hashContrasena, err := utils.HashPassword(req.Contrasena)
	if err != nil {
		return nil, fmt.Errorf("error al procesar contrasena: %w", err)
	}

	// Cifrar el numero de celular (aleatorio, no permite busquedas)
	celularCifrado, err := utils.EncryptNumeroCelular(req.NumeroCelular)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar celular: %w", err)
	}

	// Construir la entidad
	usuario := &entidades.Usuario{
		TenantID:      tenantID,
		SedeID:        req.SedeID,
		Nombre:        req.Nombre,
		Apellidos:     req.Apellidos,
		Correo:        correoCifrado,
		NumeroCelular: celularCifrado,
		Contrasena:    hashContrasena,
		Rol:           req.Rol,
		Activo:        true,
	}

	if err := s.repo.Crear(usuario); err != nil {
		return nil, fmt.Errorf("error al crear usuario: %w", err)
	}

	// Limpiar contrasena y descifrar para la respuesta
	usuario.Contrasena = ""
	usuario.Correo, _ = utils.DecryptCorreo(usuario.Correo)
	usuario.NumeroCelular, _ = utils.DecryptNumeroCelular(usuario.NumeroCelular)

	return usuario, nil
}

// ObtenerPorID busca un usuario por ID y descifra sus datos sensibles para la respuesta
func (s *UsuarioServicio) ObtenerPorID(tenantID string, id int) (*entidades.Usuario, error) {
	usuario, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Limpiar contrasena y descifrar campos sensibles
	usuario.Contrasena = ""
	if err := descifrarCamposUsuario(usuario); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del usuario: %w", err)
	}

	return usuario, nil
}

// Listar devuelve los usuarios del tenant con paginacion, descifrando datos sensibles
func (s *UsuarioServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Usuario, int64, error) {
	usuarios, total, err := s.repo.Listar(tenantID, pagina, limite)
	if err != nil {
		return nil, 0, err
	}

	// Descifrar campos sensibles de cada usuario
	for i := range usuarios {
		usuarios[i].Contrasena = ""
		if err := descifrarCamposUsuario(&usuarios[i]); err != nil {
			return nil, 0, fmt.Errorf("error al descifrar usuario %d: %w", usuarios[i].ID, err)
		}
	}

	return usuarios, total, nil
}

// Actualizar modifica los datos de un usuario, recifrando campos sensibles si cambian
func (s *UsuarioServicio) Actualizar(tenantID string, id int, req entidades.ActualizarUsuarioRequest) (*entidades.Usuario, error) {
	// Obtener el usuario actual de la base de datos
	usuario, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales (solo los campos proporcionados)
	if req.Nombre != nil {
		usuario.Nombre = *req.Nombre
	}
	if req.Apellidos != nil {
		usuario.Apellidos = *req.Apellidos
	}
	if req.Correo != nil {
		// Recifrar el nuevo correo
		correoCifrado, err := utils.EncryptCorreo(*req.Correo)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar correo: %w", err)
		}
		usuario.Correo = correoCifrado
	}
	if req.NumeroCelular != nil {
		// Recifrar el nuevo celular
		celularCifrado, err := utils.EncryptNumeroCelular(*req.NumeroCelular)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar celular: %w", err)
		}
		usuario.NumeroCelular = celularCifrado
	}
	if req.Rol != nil {
		usuario.Rol = *req.Rol
	}
	if req.SedeID != nil {
		usuario.SedeID = req.SedeID
	}
	if req.Activo != nil {
		usuario.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(usuario); err != nil {
		return nil, err
	}

	// Limpiar y descifrar para la respuesta
	usuario.Contrasena = ""
	if err := descifrarCamposUsuario(usuario); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del usuario: %w", err)
	}

	return usuario, nil
}

// Eliminar realiza un borrado logico del usuario
func (s *UsuarioServicio) Eliminar(tenantID string, id int) error {
	return s.repo.Eliminar(id, tenantID)
}

// ContarPorTenant devuelve la cantidad de usuarios activos de un tenant
func (s *UsuarioServicio) ContarPorTenant(tenantID string) (int, error) {
	return s.repo.ContarPorTenant(tenantID)
}

// descifrarCamposUsuario descifra correo y celular de un usuario
func descifrarCamposUsuario(u *entidades.Usuario) error {
	var err error

	if u.Correo != "" {
		u.Correo, err = utils.DecryptCorreo(u.Correo)
		if err != nil {
			return fmt.Errorf("error al descifrar correo: %w", err)
		}
	}

	if u.NumeroCelular != "" {
		u.NumeroCelular, err = utils.DecryptNumeroCelular(u.NumeroCelular)
		if err != nil {
			return fmt.Errorf("error al descifrar celular: %w", err)
		}
	}

	return nil
}
