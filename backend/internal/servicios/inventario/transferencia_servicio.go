package inventario

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	repositorios "github.com/shopflow/backend/internal/repositorios/inventario"
)

// TransferenciaStockServicio encapsula la logica de negocio para transferencias de stock entre sedes
type TransferenciaStockServicio struct {
	db             *sql.DB
	cfg            *config.Config
	repo           *repositorios.TransferenciaStockRepositorio
	movimientoRepo *repositorios.MovimientoInventarioRepositorio
}

// NuevoTransferenciaStockServicio crea una nueva instancia de TransferenciaStockServicio
func NuevoTransferenciaStockServicio(db *sql.DB, cfg *config.Config) *TransferenciaStockServicio {
	return &TransferenciaStockServicio{
		db:             db,
		cfg:            cfg,
		repo:           repositorios.NuevoTransferenciaStockRepositorio(db),
		movimientoRepo: repositorios.NuevoMovimientoInventarioRepositorio(db),
	}
}

// Crear registra una nueva transferencia de stock entre sedes
func (s *TransferenciaStockServicio) Crear(tenantID string, userID int, req entidades.NuevaTransferenciaRequest) (*entidades.TransferenciaStock, error) {
	if req.SedeOrigenID == req.SedeDestinoID {
		return nil, fmt.Errorf("la sede de origen y destino no pueden ser la misma")
	}

	if len(req.Detalles) == 0 {
		return nil, fmt.Errorf("la transferencia debe tener al menos un detalle")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	transferencia := &entidades.TransferenciaStock{
		TenantID:      tenantID,
		SedeOrigenID:  req.SedeOrigenID,
		SedeDestinoID: req.SedeDestinoID,
		UsuarioID:     userID,
		Estado:        "pendiente",
		Notas:         req.Notas,
	}

	if err := s.repo.Crear(transferencia); err != nil {
		return nil, fmt.Errorf("error al crear transferencia: %w", err)
	}

	for _, d := range req.Detalles {
		detalle := &entidades.DetalleTransferencia{
			TenantID:        tenantID,
			TransferenciaID: transferencia.ID,
			ProductoID:      d.ProductoID,
			VarianteID:      d.VarianteID,
			Cantidad:        d.Cantidad,
		}
		if err := s.repo.CrearDetalle(detalle); err != nil {
			return nil, fmt.Errorf("error al crear detalle de transferencia: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error al confirmar transaccion: %w", err)
	}

	return transferencia, nil
}

// ObtenerPorID busca una transferencia por su ID
func (s *TransferenciaStockServicio) ObtenerPorID(tenantID string, id int64) (*entidades.TransferenciaStock, error) {
	return s.repo.ObtenerPorID(tenantID, id)
}

// Listar devuelve las transferencias del tenant con paginacion
func (s *TransferenciaStockServicio) Listar(tenantID string, pagina, limite int) ([]entidades.TransferenciaStock, int64, error) {
	return s.repo.Listar(tenantID, pagina, limite)
}

// Actualizar modifica una transferencia pendiente
func (s *TransferenciaStockServicio) Actualizar(tenantID string, id int64, req entidades.NuevaTransferenciaRequest) (*entidades.TransferenciaStock, error) {
	transferencia, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}
	if transferencia.Estado != "pendiente" {
		return nil, fmt.Errorf("solo se pueden editar transferencias en estado pendiente")
	}

	transferencia.SedeOrigenID = req.SedeOrigenID
	transferencia.SedeDestinoID = req.SedeDestinoID
	transferencia.Notas = req.Notas

	if err := s.repo.Actualizar(transferencia); err != nil {
		return nil, err
	}
	return transferencia, nil
}

// CambiarEstado cambia el estado de una transferencia
func (s *TransferenciaStockServicio) CambiarEstado(tenantID string, id int64, req entidades.CambiarEstadoTransferenciaRequest) error {
	transferencia, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return err
	}

	// Validar transiciones de estado
	transicionesValidas := map[string][]string{
		"pendiente":    {"en_transito", "cancelada"},
		"en_transito":  {"recibida", "cancelada"},
	}

	estados, ok := transicionesValidas[transferencia.Estado]
	if !ok {
		return fmt.Errorf("la transferencia en estado '%s' no puede cambiar de estado", transferencia.Estado)
	}

	valido := false
	for _, e := range estados {
		if e == req.NuevoEstado {
			valido = true
			break
		}
	}
	if !valido {
		return fmt.Errorf("no se puede cambiar de '%s' a '%s'", transferencia.Estado, req.NuevoEstado)
	}

	return s.repo.ActualizarEstado(tenantID, id, req.NuevoEstado)
}

// Eliminar elimina una transferencia pendiente
func (s *TransferenciaStockServicio) Eliminar(tenantID string, id int64) error {
	transferencia, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return err
	}
	if transferencia.Estado != "pendiente" {
		return fmt.Errorf("solo se pueden eliminar transferencias en estado pendiente")
	}
	return s.repo.Eliminar(tenantID, id)
}
