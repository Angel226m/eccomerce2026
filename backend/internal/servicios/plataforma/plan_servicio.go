// Paquete plataforma contiene los servicios de la capa de plataforma:
// planes, tenants y suscripciones.
package plataforma

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	repositorios "github.com/shopflow/backend/internal/repositorios/plataforma"
)

// PlanServicio encapsula la logica de negocio para la gestion de planes
type PlanServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.PlanRepositorio
}

// NuevoPlanServicio crea una nueva instancia de PlanServicio
func NuevoPlanServicio(db *sql.DB, cfg *config.Config) *PlanServicio {
	return &PlanServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoPlanRepositorio(db),
	}
}

// Crear registra un nuevo plan de suscripcion
func (s *PlanServicio) Crear(p *entidades.Plan) error {
	if p.Nombre == "" {
		return fmt.Errorf("el nombre del plan es obligatorio")
	}
	if p.PrecioMensual <= 0 {
		return fmt.Errorf("el precio mensual debe ser mayor a cero")
	}
	return s.repo.Crear(p)
}

// ObtenerPorID devuelve un plan por su identificador
func (s *PlanServicio) ObtenerPorID(id int) (*entidades.Plan, error) {
	return s.repo.ObtenerPorID(id)
}

// Listar devuelve todos los planes ordenados por orden_display.
// Si soloActivos es true solo devuelve los planes activos.
func (s *PlanServicio) Listar(soloActivos bool) ([]entidades.Plan, error) {
	return s.repo.Listar(soloActivos)
}

// Actualizar modifica un plan existente
func (s *PlanServicio) Actualizar(p *entidades.Plan) error {
	if p.ID == 0 {
		return fmt.Errorf("el id del plan es obligatorio")
	}
	return s.repo.Actualizar(p)
}

// ListarCaracteristicas devuelve las caracteristicas de un plan
func (s *PlanServicio) ListarCaracteristicas(planID int) ([]entidades.CaracteristicaPlan, error) {
	return s.repo.ListarCaracteristicas(planID)
}
