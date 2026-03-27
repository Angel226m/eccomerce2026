package tienda

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	repositorios "github.com/shopflow/backend/internal/repositorios/tienda"
)

// MetodoPagoServicio encapsula la logica de negocio para la gestion de metodos de pago
type MetodoPagoServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.MetodoPagoRepositorio
}

// NuevoMetodoPagoServicio crea una nueva instancia de MetodoPagoServicio
func NuevoMetodoPagoServicio(db *sql.DB, cfg *config.Config) *MetodoPagoServicio {
	return &MetodoPagoServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoMetodoPagoRepositorio(db),
	}
}

// Crear registra un nuevo metodo de pago para el tenant
func (s *MetodoPagoServicio) Crear(tenantID string, req entidades.NuevoMetodoPagoRequest) (*entidades.MetodoPago, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre del metodo de pago es obligatorio")
	}
	if req.Tipo == "" {
		return nil, fmt.Errorf("el tipo del metodo de pago es obligatorio")
	}

	m := &entidades.MetodoPago{
		TenantID:           tenantID,
		Nombre:             req.Nombre,
		Tipo:               req.Tipo,
		RequiereReferencia: req.RequiereReferencia,
		NumeroCuenta:       req.NumeroCuenta,
		OrdenDisplay:       req.OrdenDisplay,
		Activo:             true,
	}

	if err := s.repo.Crear(m); err != nil {
		return nil, fmt.Errorf("error al crear metodo de pago: %w", err)
	}
	return m, nil
}

// ObtenerPorID devuelve un metodo de pago por su identificador
func (s *MetodoPagoServicio) ObtenerPorID(tenantID string, id int) (*entidades.MetodoPago, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve los metodos de pago del tenant con paginacion
func (s *MetodoPagoServicio) Listar(tenantID string, pagina, limite int) ([]entidades.MetodoPago, int64, error) {
	todos, err := s.repo.Listar(tenantID, false)
	if err != nil {
		return nil, 0, err
	}
	total := int64(len(todos))

	inicio := (pagina - 1) * limite
	if inicio >= len(todos) {
		return []entidades.MetodoPago{}, total, nil
	}
	fin := inicio + limite
	if fin > len(todos) {
		fin = len(todos)
	}
	return todos[inicio:fin], total, nil
}

// Actualizar modifica un metodo de pago existente
func (s *MetodoPagoServicio) Actualizar(tenantID string, id int, req entidades.ActualizarMetodoPagoRequest) (*entidades.MetodoPago, error) {
	m, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.Nombre != nil {
		m.Nombre = *req.Nombre
	}
	if req.Tipo != nil {
		m.Tipo = *req.Tipo
	}
	if req.RequiereReferencia != nil {
		m.RequiereReferencia = *req.RequiereReferencia
	}
	if req.NumeroCuenta != nil {
		m.NumeroCuenta = *req.NumeroCuenta
	}
	if req.OrdenDisplay != nil {
		m.OrdenDisplay = *req.OrdenDisplay
	}
	if req.Activo != nil {
		m.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(m); err != nil {
		return nil, err
	}
	return m, nil
}

// Eliminar desactiva un metodo de pago (borrado logico)
func (s *MetodoPagoServicio) Eliminar(tenantID string, id int) error {
	return s.repo.CambiarEstado(tenantID, id, false)
}

// CambiarEstado activa o desactiva un metodo de pago
func (s *MetodoPagoServicio) CambiarEstado(tenantID string, id int, activo bool) error {
	return s.repo.CambiarEstado(tenantID, id, activo)
}
