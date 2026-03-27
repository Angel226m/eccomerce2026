package catalogo

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	repositorios "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// ProductoServicio encapsula la logica de negocio para la gestion de productos
type ProductoServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.ProductoRepositorio
}

// NuevoProductoServicio crea una nueva instancia de ProductoServicio
func NuevoProductoServicio(db *sql.DB, cfg *config.Config) *ProductoServicio {
	return &ProductoServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoProductoRepositorio(db),
	}
}

// Crear registra un nuevo producto en el catalogo del tenant
func (s *ProductoServicio) Crear(tenantID string, req entidades.NuevoProductoRequest) (*entidades.Producto, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre del producto es obligatorio")
	}
	if req.PrecioVenta <= 0 {
		return nil, fmt.Errorf("el precio de venta debe ser mayor a cero")
	}

	producto := &entidades.Producto{
		TenantID:              tenantID,
		CategoriaID:           req.CategoriaID,
		MarcaID:               req.MarcaID,
		UnidadMedidaID:        req.UnidadMedidaID,
		ImpuestoID:            req.ImpuestoID,
		Nombre:                req.Nombre,
		Descripcion:           req.Descripcion,
		DescripcionCorta:      req.DescripcionCorta,
		CodigoBarras:          req.CodigoBarras,
		CodigoInterno:         req.CodigoInterno,
		CodigoProveedor:       req.CodigoProveedor,
		PrecioCosto:           req.PrecioCosto,
		PrecioVenta:           req.PrecioVenta,
		PrecioMayoreo:         req.PrecioMayoreo,
		CantidadMinimaMayoreo: req.CantidadMinimaMayoreo,
		StockActual:           req.StockActual,
		StockMinimo:           req.StockMinimo,
		StockMaximo:           req.StockMaximo,
		ImagenPrincipalURL:    req.ImagenPrincipalURL,
		PermiteVentaSinStock:  req.PermiteVentaSinStock,
		EsServicio:            req.EsServicio,
		TieneVariantes:        req.TieneVariantes,
		Destacado:             req.Destacado,
		VisiblePortal:         req.VisiblePortal,
		Activo:                true,
	}

	if err := s.repo.Crear(producto); err != nil {
		return nil, fmt.Errorf("error al crear producto: %w", err)
	}

	return producto, nil
}

// ObtenerPorID busca un producto por su ID dentro del tenant
func (s *ProductoServicio) ObtenerPorID(tenantID string, id int64) (*entidades.Producto, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// ObtenerPorCodigoBarras busca un producto por su codigo de barras dentro del tenant
func (s *ProductoServicio) ObtenerPorCodigoBarras(tenantID, codigoBarras string) (*entidades.Producto, error) {
	return s.repo.ObtenerPorCodigoBarras(tenantID, codigoBarras)
}

// Listar devuelve productos del tenant aplicando filtros avanzados y paginacion
func (s *ProductoServicio) Listar(tenantID string, filtros entidades.ProductoFiltros) ([]entidades.Producto, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if filtros.Pagina <= 0 {
		filtros.Pagina = 1
	}
	if filtros.Cantidad <= 0 {
		filtros.Cantidad = 20
	}
	if filtros.Cantidad > 100 {
		filtros.Cantidad = 100
	}

	return s.repo.Listar(tenantID, filtros)
}

// Actualizar modifica los datos de un producto existente (actualizacion parcial)
func (s *ProductoServicio) Actualizar(tenantID string, id int64, req entidades.ActualizarProductoRequest) (*entidades.Producto, error) {
	producto, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales (solo los campos proporcionados)
	if req.CategoriaID != nil {
		producto.CategoriaID = req.CategoriaID
	}
	if req.MarcaID != nil {
		producto.MarcaID = req.MarcaID
	}
	if req.UnidadMedidaID != nil {
		producto.UnidadMedidaID = req.UnidadMedidaID
	}
	if req.ImpuestoID != nil {
		producto.ImpuestoID = req.ImpuestoID
	}
	if req.Nombre != nil {
		producto.Nombre = *req.Nombre
	}
	if req.Descripcion != nil {
		producto.Descripcion = *req.Descripcion
	}
	if req.DescripcionCorta != nil {
		producto.DescripcionCorta = *req.DescripcionCorta
	}
	if req.CodigoBarras != nil {
		producto.CodigoBarras = *req.CodigoBarras
	}
	if req.CodigoInterno != nil {
		producto.CodigoInterno = *req.CodigoInterno
	}
	if req.CodigoProveedor != nil {
		producto.CodigoProveedor = *req.CodigoProveedor
	}
	if req.PrecioCosto != nil {
		producto.PrecioCosto = *req.PrecioCosto
	}
	if req.PrecioVenta != nil {
		producto.PrecioVenta = *req.PrecioVenta
	}
	if req.PrecioMayoreo != nil {
		producto.PrecioMayoreo = req.PrecioMayoreo
	}
	if req.CantidadMinimaMayoreo != nil {
		producto.CantidadMinimaMayoreo = req.CantidadMinimaMayoreo
	}
	if req.StockMinimo != nil {
		producto.StockMinimo = *req.StockMinimo
	}
	if req.StockMaximo != nil {
		producto.StockMaximo = req.StockMaximo
	}
	if req.ImagenPrincipalURL != nil {
		producto.ImagenPrincipalURL = *req.ImagenPrincipalURL
	}
	if req.PermiteVentaSinStock != nil {
		producto.PermiteVentaSinStock = *req.PermiteVentaSinStock
	}
	if req.EsServicio != nil {
		producto.EsServicio = *req.EsServicio
	}
	if req.TieneVariantes != nil {
		producto.TieneVariantes = *req.TieneVariantes
	}
	if req.Destacado != nil {
		producto.Destacado = *req.Destacado
	}
	if req.VisiblePortal != nil {
		producto.VisiblePortal = *req.VisiblePortal
	}
	if req.Activo != nil {
		producto.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(producto); err != nil {
		return nil, err
	}

	return producto, nil
}

// Eliminar realiza un borrado logico del producto
func (s *ProductoServicio) Eliminar(tenantID string, id int64) error {
	return s.repo.Eliminar(tenantID, id)
}
