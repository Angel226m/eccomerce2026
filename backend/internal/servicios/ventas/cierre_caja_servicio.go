// Paquete ventas contiene la logica de negocio del modulo de ventas.
// Este archivo gestiona la logica de apertura y cierre de caja.
package ventas

import (
	"database/sql"
	"errors"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/ventas"
	repoVentas "github.com/shopflow/backend/internal/repositorios/ventas"
)

// CierreCajaServicio contiene la logica de negocio para la gestion de cierres de caja.
type CierreCajaServicio struct {
	db             *sql.DB
	cfg            *config.Config
	cierreCajaRepo *repoVentas.CierreCajaRepositorio
}

// NuevoCierreCajaServicio crea una nueva instancia del servicio de cierres de caja.
func NuevoCierreCajaServicio(db *sql.DB, cfg *config.Config) *CierreCajaServicio {
	return &CierreCajaServicio{
		db:             db,
		cfg:            cfg,
		cierreCajaRepo: repoVentas.NuevoCierreCajaRepositorio(db),
	}
}

// ObtenerPorID retorna un cierre de caja por su ID.
func (s *CierreCajaServicio) ObtenerPorID(tenantID string, id int64) (*entidades.CierreCaja, error) {
	return s.cierreCajaRepo.ObtenerPorID(id, tenantID)
}

// AbrirCaja abre una nueva sesion de caja para un usuario y sede.
// Valida que el usuario no tenga una caja abierta previamente.
func (s *CierreCajaServicio) AbrirCaja(tenantID string, req entidades.AbrirCajaRequest, usuarioID, sedeID int) (*entidades.CierreCaja, error) {
	// Verificar que el usuario no tenga una caja abierta en la misma sede
	cajaExistente, err := s.cierreCajaRepo.ObtenerCajaAbierta(usuarioID, sedeID, tenantID)
	if err == nil && cajaExistente != nil {
		return nil, errors.New("ya existe una caja abierta para este usuario en esta sede, debe cerrarla primero")
	}

	// Crear el nuevo cierre de caja (apertura)
	cierreCaja := &entidades.CierreCaja{
		TenantID:     tenantID,
		SedeID:       sedeID,
		UsuarioID:    usuarioID,
		MontoInicial: req.MontoInicial,
		Notas:        req.Notas,
	}

	if err := s.cierreCajaRepo.Crear(cierreCaja); err != nil {
		return nil, err
	}

	return cierreCaja, nil
}

// CerrarCaja cierra una caja abierta calculando el monto del sistema
// y la diferencia con el monto declarado por el usuario.
func (s *CierreCajaServicio) CerrarCaja(cajaID int64, tenantID string, montoDeclarado float64) (*entidades.CierreCaja, error) {
	// Verificar que la caja existe y esta abierta
	caja, err := s.cierreCajaRepo.ObtenerPorID(cajaID, tenantID)
	if err != nil {
		return nil, err
	}

	if caja.Estado != "abierto" {
		return nil, errors.New("la caja ya se encuentra cerrada")
	}

	// Cerrar la caja con el monto declarado
	if err := s.cierreCajaRepo.Cerrar(cajaID, tenantID, montoDeclarado); err != nil {
		return nil, err
	}

	// Obtener la caja actualizada para retornar los valores calculados
	cajaActualizada, err := s.cierreCajaRepo.ObtenerPorID(cajaID, tenantID)
	if err != nil {
		return nil, err
	}

	return cajaActualizada, nil
}

// ObtenerCajaAbierta busca la caja abierta del usuario en una sede.
func (s *CierreCajaServicio) ObtenerCajaAbierta(usuarioID, sedeID int, tenantID string) (*entidades.CierreCaja, error) {
	return s.cierreCajaRepo.ObtenerCajaAbierta(usuarioID, sedeID, tenantID)
}

// Listar obtiene una lista paginada de cierres de caja con filtro opcional por sede.
func (s *CierreCajaServicio) Listar(tenantID string, sedeID *int, pagina, limite int) ([]entidades.CierreCaja, int64, error) {
	// Validar parametros de paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.cierreCajaRepo.Listar(tenantID, sedeID, pagina, limite)
}
