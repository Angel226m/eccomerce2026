package clientes

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/clientes"
	repositorios "github.com/shopflow/backend/internal/repositorios/clientes"
)

// DireccionServicio encapsula la logica de negocio para la gestion de
// direcciones de clientes. Soporta multiples direcciones por cliente
// con una direccion marcada como principal.
type DireccionServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.DireccionClienteRepositorio
}

// NuevoDireccionServicio crea una nueva instancia de DireccionServicio
func NuevoDireccionServicio(db *sql.DB, cfg *config.Config) *DireccionServicio {
	return &DireccionServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoDireccionClienteRepositorio(db),
	}
}

// Crear registra una nueva direccion para un cliente.
// Si se marca como principal, la direccion principal anterior se desmarca automaticamente.
func (s *DireccionServicio) Crear(tenantID string, req entidades.NuevaDireccionRequest) (*entidades.DireccionCliente, error) {
	// Validar campos obligatorios
	if req.ClienteID == 0 {
		return nil, fmt.Errorf("el cliente es obligatorio")
	}
	if req.Direccion == "" {
		return nil, fmt.Errorf("la direccion es obligatoria")
	}

	// Construir la entidad direccion
	direccion := &entidades.DireccionCliente{
		TenantID:     tenantID,
		ClienteID:    req.ClienteID,
		Alias:        req.Alias,
		Direccion:    req.Direccion,
		Referencia:   req.Referencia,
		Distrito:     req.Distrito,
		Provincia:    req.Provincia,
		Departamento: req.Departamento,
		CodigoPostal: req.CodigoPostal,
		Latitud:      req.Latitud,
		Longitud:     req.Longitud,
		EsPrincipal:  req.EsPrincipal,
		Activo:       true,
	}

	if err := s.repo.Crear(direccion); err != nil {
		return nil, fmt.Errorf("error al crear direccion: %w", err)
	}

	return direccion, nil
}

// ObtenerPorID busca una direccion por su ID, cliente y tenant
func (s *DireccionServicio) ObtenerPorID(tenantID string, id, clienteID int64) (*entidades.DireccionCliente, error) {
	return s.repo.ObtenerPorID(id, clienteID, tenantID)
}

// ListarPorCliente devuelve todas las direcciones activas de un cliente,
// ordenadas con la principal primero
func (s *DireccionServicio) ListarPorCliente(tenantID string, clienteID int64) ([]entidades.DireccionCliente, error) {
	return s.repo.ListarPorCliente(clienteID, tenantID)
}

// Actualizar modifica los datos de una direccion existente (actualizacion parcial).
// Si se marca como principal, la direccion principal anterior se desmarca automaticamente.
func (s *DireccionServicio) Actualizar(tenantID string, id, clienteID int64, req entidades.ActualizarDireccionRequest) (*entidades.DireccionCliente, error) {
	// Obtener la direccion actual de la base de datos
	direccion, err := s.repo.ObtenerPorID(id, clienteID, tenantID)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales (solo los campos proporcionados)
	if req.Alias != nil {
		direccion.Alias = *req.Alias
	}
	if req.Direccion != nil {
		direccion.Direccion = *req.Direccion
	}
	if req.Referencia != nil {
		direccion.Referencia = *req.Referencia
	}
	if req.Distrito != nil {
		direccion.Distrito = *req.Distrito
	}
	if req.Provincia != nil {
		direccion.Provincia = *req.Provincia
	}
	if req.Departamento != nil {
		direccion.Departamento = *req.Departamento
	}
	if req.CodigoPostal != nil {
		direccion.CodigoPostal = *req.CodigoPostal
	}
	if req.Latitud != nil {
		direccion.Latitud = req.Latitud
	}
	if req.Longitud != nil {
		direccion.Longitud = req.Longitud
	}
	if req.EsPrincipal != nil {
		direccion.EsPrincipal = *req.EsPrincipal
	}
	if req.Activo != nil {
		direccion.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(direccion); err != nil {
		return nil, err
	}

	return direccion, nil
}

// Eliminar realiza un borrado logico de la direccion marcandola como inactiva
func (s *DireccionServicio) Eliminar(tenantID string, id, clienteID int64) error {
	return s.repo.Eliminar(id, clienteID, tenantID)
}
