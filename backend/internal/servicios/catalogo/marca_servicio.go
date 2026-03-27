package catalogo

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	repositorios "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// MarcaServicio encapsula la logica de negocio para la gestion de marcas
type MarcaServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.MarcaRepositorio
}

// NuevoMarcaServicio crea una nueva instancia de MarcaServicio
func NuevoMarcaServicio(db *sql.DB, cfg *config.Config) *MarcaServicio {
	return &MarcaServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoMarcaRepositorio(db),
	}
}

// Crear registra una nueva marca en el tenant
func (s *MarcaServicio) Crear(tenantID string, req entidades.NuevaMarcaRequest) (*entidades.Marca, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre de la marca es obligatorio")
	}

	marca := &entidades.Marca{
		TenantID:    tenantID,
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
		LogoURL:     req.LogoURL,
		SitioWeb:    req.SitioWeb,
		Activo:      true,
	}

	if err := s.repo.Crear(marca); err != nil {
		return nil, fmt.Errorf("error al crear marca: %w", err)
	}

	return marca, nil
}

// ObtenerPorID busca una marca por su ID dentro del tenant
func (s *MarcaServicio) ObtenerPorID(tenantID string, id int) (*entidades.Marca, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve las marcas del tenant con paginacion
func (s *MarcaServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Marca, int64, error) {
	return s.repo.Listar(tenantID, pagina, limite)
}

// Actualizar modifica los datos de una marca existente (actualizacion parcial)
func (s *MarcaServicio) Actualizar(tenantID string, id int, req entidades.ActualizarMarcaRequest) (*entidades.Marca, error) {
	marca, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.Nombre != nil {
		marca.Nombre = *req.Nombre
	}
	if req.Descripcion != nil {
		marca.Descripcion = *req.Descripcion
	}
	if req.LogoURL != nil {
		marca.LogoURL = *req.LogoURL
	}
	if req.SitioWeb != nil {
		marca.SitioWeb = *req.SitioWeb
	}
	if req.Activo != nil {
		marca.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(marca); err != nil {
		return nil, err
	}

	return marca, nil
}

// Eliminar realiza un borrado logico de la marca
func (s *MarcaServicio) Eliminar(tenantID string, id int) error {
	return s.repo.Eliminar(tenantID, id)
}
