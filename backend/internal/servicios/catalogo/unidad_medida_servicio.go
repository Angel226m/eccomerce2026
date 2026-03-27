package catalogo

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	repositorios "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// UnidadMedidaServicio encapsula la logica de negocio para la gestion de unidades de medida
type UnidadMedidaServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.UnidadMedidaRepositorio
}

// NuevoUnidadMedidaServicio crea una nueva instancia de UnidadMedidaServicio
func NuevoUnidadMedidaServicio(db *sql.DB, cfg *config.Config) *UnidadMedidaServicio {
	return &UnidadMedidaServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoUnidadMedidaRepositorio(db),
	}
}

// Crear registra una nueva unidad de medida en el tenant
func (s *UnidadMedidaServicio) Crear(tenantID string, req entidades.NuevaUnidadMedidaRequest) (*entidades.UnidadMedida, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre de la unidad de medida es obligatorio")
	}
	if req.Abreviatura == "" {
		return nil, fmt.Errorf("la abreviatura de la unidad de medida es obligatoria")
	}

	um := &entidades.UnidadMedida{
		TenantID:    tenantID,
		Nombre:      req.Nombre,
		Abreviatura: req.Abreviatura,
		Tipo:        req.Tipo,
		Activo:      true,
	}

	if err := s.repo.Crear(um); err != nil {
		return nil, fmt.Errorf("error al crear unidad de medida: %w", err)
	}

	return um, nil
}

// ObtenerPorID busca una unidad de medida por su ID dentro del tenant
func (s *UnidadMedidaServicio) ObtenerPorID(tenantID string, id int) (*entidades.UnidadMedida, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve las unidades de medida del tenant con paginacion
func (s *UnidadMedidaServicio) Listar(tenantID string, pagina, limite int) ([]entidades.UnidadMedida, int64, error) {
	todas, err := s.repo.Listar(tenantID, false)
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(todas))
	inicio := (pagina - 1) * limite
	if inicio >= len(todas) {
		return []entidades.UnidadMedida{}, total, nil
	}
	fin := inicio + limite
	if fin > len(todas) {
		fin = len(todas)
	}

	return todas[inicio:fin], total, nil
}

// Actualizar modifica los datos de una unidad de medida existente (actualizacion parcial)
func (s *UnidadMedidaServicio) Actualizar(tenantID string, id int, req entidades.ActualizarUnidadMedidaRequest) (*entidades.UnidadMedida, error) {
	um, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("unidad de medida no encontrada: %w", err)
	}

	if req.Nombre != nil {
		um.Nombre = *req.Nombre
	}
	if req.Abreviatura != nil {
		um.Abreviatura = *req.Abreviatura
	}
	if req.Tipo != nil {
		um.Tipo = *req.Tipo
	}
	if req.Activo != nil {
		um.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(um); err != nil {
		return nil, fmt.Errorf("error al actualizar unidad de medida: %w", err)
	}

	return um, nil
}

// Eliminar desactiva una unidad de medida (borrado logico)
func (s *UnidadMedidaServicio) Eliminar(tenantID string, id int) error {
	return s.repo.CambiarEstado(tenantID, id, false)
}
