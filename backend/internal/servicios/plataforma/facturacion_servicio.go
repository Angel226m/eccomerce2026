package plataforma

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	repositorios "github.com/shopflow/backend/internal/repositorios/plataforma"
)

// FacturacionServicio encapsula la logica de negocio para la facturacion de la plataforma
type FacturacionServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.FacturaPlataformaRepositorio
}

// NuevoFacturacionServicio crea una nueva instancia de FacturacionServicio
func NuevoFacturacionServicio(db *sql.DB, cfg *config.Config) *FacturacionServicio {
	return &FacturacionServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoFacturaPlataformaRepositorio(db),
	}
}

// Listar devuelve las facturas de la plataforma con filtros y paginacion
func (s *FacturacionServicio) Listar(filtros map[string]interface{}, pagina, limite int) ([]entidades.FacturaPlataforma, int64, error) {
	facturas, total, err := s.repo.ListarTodas(pagina, limite)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar facturas: %w", err)
	}
	return facturas, total, nil
}

// MarcarPagada marca una factura como pagada
func (s *FacturacionServicio) MarcarPagada(id int64) error {
	return s.repo.MarcarPagada(id)
}
