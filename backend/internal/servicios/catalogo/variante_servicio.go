package catalogo

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	repositorios "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// VarianteProductoServicio encapsula la logica de negocio para la gestion de variantes de productos
type VarianteProductoServicio struct {
	db           *sql.DB
	cfg          *config.Config
	repo         *repositorios.VarianteRepositorio
	productoRepo *repositorios.ProductoRepositorio
}

// NuevoVarianteProductoServicio crea una nueva instancia de VarianteProductoServicio
func NuevoVarianteProductoServicio(db *sql.DB, cfg *config.Config) *VarianteProductoServicio {
	return &VarianteProductoServicio{
		db:           db,
		cfg:          cfg,
		repo:         repositorios.NuevoVarianteRepositorio(db),
		productoRepo: repositorios.NuevoProductoRepositorio(db),
	}
}

// Crear registra una nueva variante de producto, verificando que el producto exista
func (s *VarianteProductoServicio) Crear(tenantID string, productoID int, req entidades.NuevaVarianteRequest) (*entidades.VarianteProducto, error) {
	// Verificar que el producto existe
	_, err := s.productoRepo.ObtenerPorID(tenantID, int64(productoID))
	if err != nil {
		return nil, fmt.Errorf("producto con id %d no encontrado", productoID)
	}

	variante := &entidades.VarianteProducto{
		TenantID:        tenantID,
		ProductoID:      int64(productoID),
		Nombre:          req.Nombre,
		TipoVariante:    req.TipoVariante,
		Valor:           req.Valor,
		CodigoBarras:    req.CodigoBarras,
		CodigoInterno:   req.CodigoInterno,
		PrecioAdicional: req.PrecioAdicional,
		StockActual:     req.StockActual,
		StockMinimo:     req.StockMinimo,
		ImagenURL:       req.ImagenURL,
		Activo:          true,
	}

	if err := s.repo.Crear(variante); err != nil {
		return nil, fmt.Errorf("error al crear variante: %w", err)
	}

	return variante, nil
}

// ObtenerPorID busca una variante de producto por su ID
func (s *VarianteProductoServicio) ObtenerPorID(tenantID string, productoID, id int) (*entidades.VarianteProducto, error) {
	return s.repo.ObtenerPorID(tenantID, int64(productoID), int64(id))
}

// ListarPorProducto devuelve todas las variantes activas de un producto
func (s *VarianteProductoServicio) ListarPorProducto(tenantID string, productoID int) ([]entidades.VarianteProducto, error) {
	return s.repo.ListarPorProducto(tenantID, int64(productoID))
}

// Actualizar modifica los datos de una variante existente (actualizacion parcial)
func (s *VarianteProductoServicio) Actualizar(tenantID string, productoID, id int, req entidades.ActualizarVarianteRequest) (*entidades.VarianteProducto, error) {
	variante, err := s.repo.ObtenerPorID(tenantID, int64(productoID), int64(id))
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales
	if req.Nombre != nil {
		variante.Nombre = *req.Nombre
	}
	if req.TipoVariante != nil {
		variante.TipoVariante = *req.TipoVariante
	}
	if req.Valor != nil {
		variante.Valor = *req.Valor
	}
	if req.CodigoBarras != nil {
		variante.CodigoBarras = *req.CodigoBarras
	}
	if req.CodigoInterno != nil {
		variante.CodigoInterno = *req.CodigoInterno
	}
	if req.PrecioAdicional != nil {
		variante.PrecioAdicional = *req.PrecioAdicional
	}
	if req.StockMinimo != nil {
		variante.StockMinimo = *req.StockMinimo
	}
	if req.ImagenURL != nil {
		variante.ImagenURL = *req.ImagenURL
	}
	if req.Activo != nil {
		variante.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(variante); err != nil {
		return nil, err
	}

	return variante, nil
}

// Eliminar realiza un borrado logico de la variante
func (s *VarianteProductoServicio) Eliminar(tenantID string, productoID, id int) error {
	return s.repo.Eliminar(tenantID, int64(productoID), int64(id))
}
