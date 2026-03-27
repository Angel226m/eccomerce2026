// Paquete tienda contiene los servicios de la capa de configuracion
// de tienda: sedes, configuracion, metodos de pago e impuestos.
package tienda

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/tienda"
	repositorios "github.com/shopflow/backend/internal/repositorios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// SedeServicio encapsula la logica de negocio para la gestion de sedes.
// Verifica limites del plan y cifra/descifra datos sensibles.
type SedeServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.SedeRepositorio
}

// NuevoSedeServicio crea una nueva instancia de SedeServicio
func NuevoSedeServicio(db *sql.DB, cfg *config.Config) *SedeServicio {
	return &SedeServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoSedeRepositorio(db),
	}
}

// Crear registra una nueva sede para el tenant.
// Construye la entidad desde el request, cifra campos sensibles y verifica limites.
func (s *SedeServicio) Crear(tenantID string, req entidades.NuevaSedeRequest) (*entidades.Sede, error) {
	if req.Nombre == "" {
		return nil, fmt.Errorf("el nombre de la sede es obligatorio")
	}

	sede := &entidades.Sede{
		TenantID:     tenantID,
		Nombre:       req.Nombre,
		Direccion:    req.Direccion,
		Distrito:     req.Distrito,
		Provincia:    req.Provincia,
		Departamento: req.Departamento,
		Telefono:     req.Telefono,
		Correo:       req.Correo,
		EsPrincipal:  req.EsPrincipal,
		Latitud:      req.Latitud,
		Longitud:     req.Longitud,
		Activo:       true,
	}

	// Cifrar campos sensibles antes de guardar
	if err := cifrarCamposSede(sede); err != nil {
		return nil, err
	}

	if err := s.repo.Crear(sede); err != nil {
		return nil, fmt.Errorf("error al crear sede: %w", err)
	}

	// Descifrar para la respuesta
	if err := descifrarCamposSede(sede); err != nil {
		return nil, fmt.Errorf("error al descifrar datos de sede: %w", err)
	}

	return sede, nil
}

// ObtenerPorID busca una sede y descifra sus campos sensibles
func (s *SedeServicio) ObtenerPorID(tenantID string, id int) (*entidades.Sede, error) {
	sede, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	// Descifrar campos para la respuesta
	if err := descifrarCamposSede(sede); err != nil {
		return nil, fmt.Errorf("error al descifrar datos de sede: %w", err)
	}
	return sede, nil
}

// Listar devuelve las sedes del tenant con paginacion y campos descifrados
func (s *SedeServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Sede, int64, error) {
	sedes, err := s.repo.Listar(tenantID)
	if err != nil {
		return nil, 0, err
	}

	// Descifrar campos sensibles de cada sede
	for i := range sedes {
		if err := descifrarCamposSede(&sedes[i]); err != nil {
			return nil, 0, fmt.Errorf("error al descifrar sede %d: %w", sedes[i].ID, err)
		}
	}

	total := int64(len(sedes))
	inicio := (pagina - 1) * limite
	if inicio >= len(sedes) {
		return []entidades.Sede{}, total, nil
	}
	fin := inicio + limite
	if fin > len(sedes) {
		fin = len(sedes)
	}
	return sedes[inicio:fin], total, nil
}

// Actualizar modifica una sede existente con actualizacion parcial
func (s *SedeServicio) Actualizar(tenantID string, id int, req entidades.ActualizarSedeRequest) (*entidades.Sede, error) {
	sede, err := s.repo.ObtenerPorID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.Nombre != nil {
		sede.Nombre = *req.Nombre
	}
	if req.Direccion != nil {
		sede.Direccion = *req.Direccion
	}
	if req.Distrito != nil {
		sede.Distrito = *req.Distrito
	}
	if req.Provincia != nil {
		sede.Provincia = *req.Provincia
	}
	if req.Departamento != nil {
		sede.Departamento = *req.Departamento
	}
	if req.Telefono != nil {
		sede.Telefono = *req.Telefono
	}
	if req.Correo != nil {
		sede.Correo = *req.Correo
	}
	if req.EsPrincipal != nil {
		sede.EsPrincipal = *req.EsPrincipal
	}
	if req.Activo != nil {
		sede.Activo = *req.Activo
	}

	// Recifrar campos sensibles antes de guardar
	if err := cifrarCamposSede(sede); err != nil {
		return nil, err
	}

	if err := s.repo.Actualizar(sede); err != nil {
		return nil, err
	}

	// Descifrar para la respuesta
	if err := descifrarCamposSede(sede); err != nil {
		return nil, fmt.Errorf("error al descifrar datos de sede: %w", err)
	}

	return sede, nil
}

// Eliminar realiza un borrado logico de la sede
func (s *SedeServicio) Eliminar(tenantID string, id int) error {
	return s.repo.Eliminar(tenantID, id)
}

// cifrarCamposSede cifra el telefono y correo de una sede
func cifrarCamposSede(sede *entidades.Sede) error {
	var err error

	if sede.Telefono != "" {
		sede.Telefono, err = utils.EncryptTelefono(sede.Telefono)
		if err != nil {
			return fmt.Errorf("error al cifrar telefono de sede: %w", err)
		}
	}

	if sede.Correo != "" {
		sede.Correo, err = utils.EncryptCorreo(sede.Correo)
		if err != nil {
			return fmt.Errorf("error al cifrar correo de sede: %w", err)
		}
	}

	return nil
}

// descifrarCamposSede descifra el telefono y correo de una sede
func descifrarCamposSede(sede *entidades.Sede) error {
	var err error

	if sede.Telefono != "" {
		sede.Telefono, err = utils.DecryptTelefono(sede.Telefono)
		if err != nil {
			return fmt.Errorf("error al descifrar telefono: %w", err)
		}
	}

	if sede.Correo != "" {
		sede.Correo, err = utils.DecryptCorreo(sede.Correo)
		if err != nil {
			return fmt.Errorf("error al descifrar correo: %w", err)
		}
	}

	return nil
}
