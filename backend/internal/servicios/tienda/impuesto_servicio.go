package tienda

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	repositorios "github.com/shopflow/backend/internal/repositorios/tienda"
)

// ImpuestoServicio encapsula la logica de negocio para la gestion de impuestos
type ImpuestoServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.ImpuestoRepositorio
}

// NuevoImpuestoServicio crea una nueva instancia de ImpuestoServicio
func NuevoImpuestoServicio(db *sql.DB, cfg *config.Config) *ImpuestoServicio {
	return &ImpuestoServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoImpuestoRepositorio(db),
	}
}

// Crear registra un nuevo impuesto para el tenant
func (s *ImpuestoServicio) Crear(tenantID string, req entidades.NuevoImpuestoRequest) (*entidades.Impuesto, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre del impuesto es obligatorio")
	}
	if req.Porcentaje < 0 {
		return nil, fmt.Errorf("el porcentaje del impuesto no puede ser negativo")
	}

	imp := &entidades.Impuesto{
		TenantID:   tenantID,
		Nombre:     req.Nombre,
		Codigo:     req.Codigo,
		Porcentaje: req.Porcentaje,
		EsDefault:  req.EsDefault,
		Activo:     true,
	}

	if err := s.repo.Crear(imp); err != nil {
		return nil, fmt.Errorf("error al crear impuesto: %w", err)
	}
	return imp, nil
}

// ObtenerPorID devuelve un impuesto por su identificador
func (s *ImpuestoServicio) ObtenerPorID(tenantID string, id int) (*entidades.Impuesto, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve los impuestos del tenant con paginacion
func (s *ImpuestoServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Impuesto, int64, error) {
	todos, err := s.repo.Listar(tenantID, false)
	if err != nil {
		return nil, 0, err
	}
	total := int64(len(todos))

	inicio := (pagina - 1) * limite
	if inicio >= len(todos) {
		return []entidades.Impuesto{}, total, nil
	}
	fin := inicio + limite
	if fin > len(todos) {
		fin = len(todos)
	}
	return todos[inicio:fin], total, nil
}

// Actualizar modifica un impuesto existente
func (s *ImpuestoServicio) Actualizar(tenantID string, id int, req entidades.ActualizarImpuestoRequest) (*entidades.Impuesto, error) {
	imp, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.Nombre != nil {
		imp.Nombre = *req.Nombre
	}
	if req.Codigo != nil {
		imp.Codigo = *req.Codigo
	}
	if req.Porcentaje != nil {
		imp.Porcentaje = *req.Porcentaje
	}
	if req.EsDefault != nil {
		imp.EsDefault = *req.EsDefault
	}
	if req.Activo != nil {
		imp.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(imp); err != nil {
		return nil, err
	}
	return imp, nil
}

// Eliminar desactiva un impuesto (borrado logico)
func (s *ImpuestoServicio) Eliminar(tenantID string, id int) error {
	return s.repo.CambiarEstado(tenantID, id, false)
}

// CambiarEstado activa o desactiva un impuesto
func (s *ImpuestoServicio) CambiarEstado(tenantID string, id int, activo bool) error {
	return s.repo.CambiarEstado(tenantID, id, activo)
}
