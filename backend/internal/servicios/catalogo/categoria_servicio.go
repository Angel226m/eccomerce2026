// Paquete catalogo contiene los servicios del modulo de catalogo de productos.
package catalogo

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	repositorios "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// CategoriaServicio encapsula la logica de negocio para la gestion de categorias
type CategoriaServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.CategoriaRepositorio
}

// NuevoCategoriaServicio crea una nueva instancia de CategoriaServicio
func NuevoCategoriaServicio(db *sql.DB, cfg *config.Config) *CategoriaServicio {
	return &CategoriaServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoCategoriaRepositorio(db),
	}
}

// Crear registra una nueva categoria en el tenant
func (s *CategoriaServicio) Crear(tenantID string, req entidades.NuevaCategoriaRequest) (*entidades.Categoria, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre de la categoria es obligatorio")
	}

	categoria := &entidades.Categoria{
		TenantID:         tenantID,
		CategoriaPadreID: req.CategoriaPadreID,
		Nombre:           req.Nombre,
		Descripcion:      req.Descripcion,
		ImagenURL:        req.ImagenURL,
		Slug:             req.Slug,
		Orden:            req.Orden,
		Activo:           true,
	}

	if err := s.repo.Crear(categoria); err != nil {
		return nil, fmt.Errorf("error al crear categoria: %w", err)
	}

	return categoria, nil
}

// ObtenerPorID busca una categoria por su ID dentro del tenant
func (s *CategoriaServicio) ObtenerPorID(tenantID string, id int) (*entidades.Categoria, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve las categorias del tenant con paginacion
func (s *CategoriaServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Categoria, int64, error) {
	return s.repo.Listar(tenantID, pagina, limite)
}

// Actualizar modifica los datos de una categoria existente (actualizacion parcial)
func (s *CategoriaServicio) Actualizar(tenantID string, id int, req entidades.ActualizarCategoriaRequest) (*entidades.Categoria, error) {
	// Obtener la categoria actual
	categoria, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales
	if req.Nombre != nil {
		categoria.Nombre = *req.Nombre
	}
	if req.Descripcion != nil {
		categoria.Descripcion = *req.Descripcion
	}
	if req.ImagenURL != nil {
		categoria.ImagenURL = *req.ImagenURL
	}
	if req.Slug != nil {
		categoria.Slug = *req.Slug
	}
	if req.Orden != nil {
		categoria.Orden = *req.Orden
	}
	if req.Activo != nil {
		categoria.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(categoria); err != nil {
		return nil, err
	}

	return categoria, nil
}

// Eliminar realiza un borrado logico de la categoria
func (s *CategoriaServicio) Eliminar(tenantID string, id int) error {
	return s.repo.Eliminar(tenantID, id)
}
