package tienda

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	repositorios "github.com/shopflow/backend/internal/repositorios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// ConfiguracionServicio encapsula la logica de negocio para la configuracion de tienda.
// Cifra y descifra el correo de notificaciones.
type ConfiguracionServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.ConfiguracionTiendaRepositorio
}

// NuevoConfiguracionServicio crea una nueva instancia de ConfiguracionServicio
func NuevoConfiguracionServicio(db *sql.DB, cfg *config.Config) *ConfiguracionServicio {
	return &ConfiguracionServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoConfiguracionTiendaRepositorio(db),
	}
}

// ObtenerPorTenant devuelve la configuracion de tienda con el correo descifrado
func (s *ConfiguracionServicio) ObtenerPorTenant(tenantID string) (*entidades.ConfiguracionTienda, error) {
	cfg, err := s.repo.ObtenerPorTenant(tenantID)
	if err != nil {
		return nil, err
	}

	// Descifrar el correo de notificaciones para la respuesta
	if cfg.CorreoNotificaciones != "" {
		cfg.CorreoNotificaciones, err = utils.DecryptCorreo(cfg.CorreoNotificaciones)
		if err != nil {
			return nil, fmt.Errorf("error al descifrar correo de notificaciones: %w", err)
		}
	}

	return cfg, nil
}

// Actualizar modifica la configuracion de tienda, cifrando el correo de notificaciones
func (s *ConfiguracionServicio) Actualizar(cfg *entidades.ConfiguracionTienda) error {
	// Cifrar el correo de notificaciones antes de guardar
	if cfg.CorreoNotificaciones != "" {
		correoCifrado, err := utils.EncryptCorreo(cfg.CorreoNotificaciones)
		if err != nil {
			return fmt.Errorf("error al cifrar correo de notificaciones: %w", err)
		}
		cfg.CorreoNotificaciones = correoCifrado
	}

	return s.repo.Actualizar(cfg)
}
