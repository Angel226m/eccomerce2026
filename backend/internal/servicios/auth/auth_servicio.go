// Paquete auth contiene los servicios de la capa de autenticacion:
// login, registro, refresco de token y cambio de contrasena.
package auth

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/auth"
	repositorios "github.com/shopflow/backend/internal/repositorios/auth"
	"github.com/shopflow/backend/internal/utils"
)

// AuthServicio encapsula la logica de negocio para autenticacion de usuarios y superadmins
type AuthServicio struct {
	db             *sql.DB
	cfg            *config.Config
	usuarioRepo    *repositorios.UsuarioRepositorio
	superAdminRepo *repositorios.SuperAdminRepositorio
}

// NuevoAuthServicio crea una nueva instancia de AuthServicio
func NuevoAuthServicio(db *sql.DB, cfg *config.Config) *AuthServicio {
	return &AuthServicio{
		db:             db,
		cfg:            cfg,
		usuarioRepo:    repositorios.NuevoUsuarioRepositorio(db),
		superAdminRepo: repositorios.NuevoSuperAdminRepositorio(db),
	}
}

// LoginUsuario autentica un usuario por correo y contrasena.
// Cifra el correo para buscar en BD, verifica contrasena y genera tokens JWT.
func (s *AuthServicio) LoginUsuario(req entidades.LoginRequest) (*entidades.LoginResponse, error) {
	// Cifrar el correo para buscarlo en la base de datos (cifrado deterministico)
	correoCifrado, err := utils.EncryptCorreo(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al procesar credenciales")
	}

	// Buscar usuario por correo cifrado sin filtrar por tenant
	usuario, err := s.usuarioRepo.ObtenerPorCorreoGlobal(correoCifrado)
	if err != nil {
		return nil, fmt.Errorf("credenciales invalidas")
	}

	// Verificar que el usuario este activo
	if !usuario.Activo {
		return nil, fmt.Errorf("cuenta desactivada, contacte al administrador")
	}

	// Comparar la contrasena proporcionada con el hash almacenado
	if !utils.CheckPasswordHash(req.Contrasena, usuario.Contrasena) {
		return nil, fmt.Errorf("credenciales invalidas")
	}

	// Obtener el sede_id como entero (0 si es nil)
	sedeID := 0
	if usuario.SedeID != nil {
		sedeID = *usuario.SedeID
	}

	// Generar access token con los claims del usuario
	accessToken, err := utils.GenerarAccessToken(
		usuario.ID, usuario.TenantID, usuario.Rol, sedeID, s.cfg.JWTSecret,
	)
	if err != nil {
		return nil, fmt.Errorf("error al generar token de acceso")
	}

	// Generar refresh token con duracion segun "remember me"
	refreshToken, err := utils.GenerarRefreshToken(
		usuario.ID, usuario.TenantID, s.cfg.JWTRefreshSecret, req.RememberMe,
	)
	if err != nil {
		return nil, fmt.Errorf("error al generar token de refresco")
	}

	// Registrar la fecha del ultimo login
	_ = s.usuarioRepo.ActualizarUltimoLogin(usuario.ID)

	// Descifrar nombre para la respuesta
	correoDescifrado, _ := utils.DecryptCorreo(usuario.Correo)

	// Construir y devolver la respuesta de login
	resp := &entidades.LoginResponse{
		Usuario: entidades.UsuarioInfo{
			ID:        usuario.ID,
			TenantID:  usuario.TenantID,
			Nombre:    usuario.Nombre,
			Apellidos: usuario.Apellidos,
			Correo:    correoDescifrado,
			Rol:       usuario.Rol,
			SedeID:    usuario.SedeID,
			AvatarURL: usuario.AvatarURL,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return resp, nil
}

// LoginSuperAdmin autentica un superadmin por correo y contrasena.
// Genera tokens JWT con claims especiales de superadmin.
func (s *AuthServicio) LoginSuperAdmin(req entidades.LoginSuperAdminRequest) (*entidades.LoginResponse, error) {
	// Cifrar el correo para buscarlo en la base de datos
	correoCifrado, err := utils.EncryptCorreo(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al procesar credenciales")
	}

	// Buscar superadmin por correo cifrado
	sa, err := s.superAdminRepo.ObtenerPorCorreo(correoCifrado)
	if err != nil {
		return nil, fmt.Errorf("credenciales invalidas")
	}

	// Verificar que este activo
	if !sa.Activo {
		return nil, fmt.Errorf("cuenta de superadmin desactivada")
	}

	// Comparar contrasena
	if !utils.CheckPasswordHash(req.Contrasena, sa.Contrasena) {
		return nil, fmt.Errorf("credenciales invalidas")
	}

	// Generar tokens con tenant_id vacio y rol SUPERADMIN
	accessToken, err := utils.GenerarAccessToken(
		sa.ID, "", "SUPERADMIN", 0, s.cfg.JWTSecret,
	)
	if err != nil {
		return nil, fmt.Errorf("error al generar token de acceso")
	}

	refreshToken, err := utils.GenerarRefreshToken(
		sa.ID, "", s.cfg.JWTRefreshSecret, false,
	)
	if err != nil {
		return nil, fmt.Errorf("error al generar token de refresco")
	}

	// Registrar la fecha del ultimo login
	_ = s.superAdminRepo.ActualizarUltimoLogin(sa.ID)

	// Descifrar correo para la respuesta
	correoDescifrado, _ := utils.DecryptCorreo(sa.Correo)

	resp := &entidades.LoginResponse{
		Usuario: entidades.UsuarioInfo{
			ID:        sa.ID,
			Nombre:    sa.Nombre,
			Apellidos: sa.Apellidos,
			Correo:    correoDescifrado,
			Rol:       "SUPERADMIN",
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return resp, nil
}

// RefrescarToken valida un refresh token y genera un nuevo access token.
// El refresh token debe ser valido y no expirado.
func (s *AuthServicio) RefrescarToken(refreshToken string) (string, error) {
	// Validar el refresh token y extraer los claims
	claims, err := utils.ValidarRefreshToken(refreshToken, s.cfg.JWTRefreshSecret)
	if err != nil {
		return "", fmt.Errorf("token de refresco invalido o expirado")
	}

	// Verificar que el usuario aun exista y este activo
	if claims.TenantID == "" {
		// Es un superadmin (no tiene tenant_id)
		sa, err := s.superAdminRepo.ObtenerPorID(claims.UserID)
		if err != nil || !sa.Activo {
			return "", fmt.Errorf("cuenta no encontrada o desactivada")
		}
		return utils.GenerarAccessToken(sa.ID, "", "SUPERADMIN", 0, s.cfg.JWTSecret)
	}

	// Es un usuario normal de tenant
	usuario, err := s.usuarioRepo.ObtenerPorID(claims.UserID, claims.TenantID)
	if err != nil || !usuario.Activo {
		return "", fmt.Errorf("cuenta no encontrada o desactivada")
	}

	sedeID := 0
	if usuario.SedeID != nil {
		sedeID = *usuario.SedeID
	}

	return utils.GenerarAccessToken(
		usuario.ID, usuario.TenantID, usuario.Rol, sedeID, s.cfg.JWTSecret,
	)
}

// RegistrarUsuario crea un nuevo usuario cifrando datos sensibles y hasheando la contrasena.
// Valida que el correo no este duplicado en el tenant.
func (s *AuthServicio) RegistrarUsuario(tenantID string, req entidades.NuevoUsuarioRequest) (*entidades.Usuario, error) {
	// Cifrar el correo (deterministico) para verificar duplicados
	correoCifrado, err := utils.EncryptCorreo(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar correo: %w", err)
	}

	// Verificar que no exista otro usuario con el mismo correo en el tenant
	_, err = s.usuarioRepo.ObtenerPorCorreo(correoCifrado, tenantID)
	if err == nil {
		return nil, fmt.Errorf("ya existe un usuario con ese correo en este tenant")
	}

	// Hashear la contrasena
	hashContrasena, err := utils.HashPassword(req.Contrasena)
	if err != nil {
		return nil, fmt.Errorf("error al procesar contrasena: %w", err)
	}

	// Cifrar el numero de celular (aleatorio)
	celularCifrado, err := utils.EncryptNumeroCelular(req.NumeroCelular)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar numero de celular: %w", err)
	}

	// Construir la entidad del usuario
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

	// Insertar en la base de datos
	if err := s.usuarioRepo.Crear(usuario); err != nil {
		return nil, fmt.Errorf("error al registrar usuario: %w", err)
	}

	// Limpiar contrasena y descifrar campos para la respuesta
	usuario.Contrasena = ""
	usuario.Correo, _ = utils.DecryptCorreo(usuario.Correo)
	usuario.NumeroCelular, _ = utils.DecryptNumeroCelular(usuario.NumeroCelular)

	return usuario, nil
}

// CambiarContrasena cambia la contrasena de un usuario verificando la contrasena actual
func (s *AuthServicio) CambiarContrasena(userID int, tenantID string, req entidades.CambiarContrasenaRequest) error {
	// Obtener el usuario actual para verificar la contrasena
	usuario, err := s.usuarioRepo.ObtenerPorID(userID, tenantID)
	if err != nil {
		return fmt.Errorf("usuario no encontrado")
	}

	// Verificar la contrasena actual
	if !utils.CheckPasswordHash(req.ContrasenaActual, usuario.Contrasena) {
		return fmt.Errorf("la contrasena actual es incorrecta")
	}

	// Hashear la nueva contrasena
	nuevoHash, err := utils.HashPassword(req.ContrasenaNueva)
	if err != nil {
		return fmt.Errorf("error al procesar nueva contrasena: %w", err)
	}

	// Actualizar la contrasena en la base de datos
	return s.usuarioRepo.ActualizarContrasena(userID, tenantID, nuevoHash)
}
