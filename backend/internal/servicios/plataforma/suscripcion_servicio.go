package plataforma

import (
	"database/sql"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	repositorios "github.com/shopflow/backend/internal/repositorios/plataforma"
)

// SuscripcionServicio encapsula la logica de negocio para la gestion de suscripciones
type SuscripcionServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.SuscripcionRepositorio
}

// NuevoSuscripcionServicio crea una nueva instancia de SuscripcionServicio
func NuevoSuscripcionServicio(db *sql.DB, cfg *config.Config) *SuscripcionServicio {
	return &SuscripcionServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoSuscripcionRepositorio(db),
	}
}

// Crear registra una nueva suscripcion
func (s *SuscripcionServicio) Crear(suscripcion *entidades.Suscripcion) error {
	return s.repo.Crear(suscripcion)
}

// ObtenerActiva devuelve la suscripcion activa o en trial de un tenant
func (s *SuscripcionServicio) ObtenerActiva(tenantID string) (*entidades.Suscripcion, error) {
	return s.repo.ObtenerActiva(tenantID)
}

// ActualizarEstado cambia el estado de una suscripcion
func (s *SuscripcionServicio) ActualizarEstado(id int64, estado string) error {
	return s.repo.ActualizarEstado(id, estado)
}

// ListarPorTenant devuelve todas las suscripciones de un tenant
func (s *SuscripcionServicio) ListarPorTenant(tenantID string) ([]entidades.Suscripcion, error) {
	return s.repo.ListarPorTenant(tenantID)
}

// ListarVencidas devuelve las suscripciones que ya pasaron su fecha de vencimiento.
// Utilizado por el job de suspension automatica.
func (s *SuscripcionServicio) ListarVencidas() ([]entidades.Suscripcion, error) {
	return s.repo.ListarVencidas()
}
