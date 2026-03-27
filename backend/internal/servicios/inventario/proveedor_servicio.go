// Paquete inventario contiene la logica de negocio del modulo de inventario.
// Coordina operaciones entre repositorios y aplica reglas de negocio
// como cifrado de datos sensibles de proveedores.
package inventario

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	repositorios "github.com/shopflow/backend/internal/repositorios/inventario"
	"github.com/shopflow/backend/internal/utils"
)

// ProveedorServicio encapsula la logica de negocio para la gestion de proveedores.
// Maneja el cifrado/descifrado de datos sensibles (RUC, correo, telefono, cuenta bancaria).
type ProveedorServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.ProveedorRepositorio
}

// NuevoProveedorServicio crea una nueva instancia de ProveedorServicio
func NuevoProveedorServicio(db *sql.DB, cfg *config.Config) *ProveedorServicio {
	return &ProveedorServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoProveedorRepositorio(db),
	}
}

// Crear registra un nuevo proveedor cifrando sus datos sensibles antes de persistirlos.
// Campos cifrados: RUC (deterministico), correo (deterministico),
// telefono (aleatorio), cuenta bancaria (deterministico).
func (s *ProveedorServicio) Crear(tenantID string, req entidades.NuevoProveedorRequest) (*entidades.Proveedor, error) {
	// Validar campos obligatorios
	if req.RazonSocial == "" {
		return nil, fmt.Errorf("la razon social es obligatoria")
	}
	if req.RUC == "" {
		return nil, fmt.Errorf("el RUC es obligatorio")
	}

	// Cifrar el RUC (deterministico para permitir busquedas exactas)
	rucCifrado, err := utils.EncryptFast(req.RUC)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar RUC: %w", err)
	}

	// Cifrar el correo (deterministico para permitir busquedas exactas)
	correoCifrado, err := utils.EncryptFast(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar correo: %w", err)
	}

	// Cifrar el telefono (aleatorio, no permite busquedas directas)
	telefonoCifrado, err := utils.EncryptSecure(req.Telefono)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar telefono: %w", err)
	}

	// Cifrar la cuenta bancaria (deterministico para permitir busquedas)
	cuentaCifrada, err := utils.EncryptFast(req.CuentaBancaria)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar cuenta bancaria: %w", err)
	}

	// Construir la entidad con datos cifrados
	proveedor := &entidades.Proveedor{
		TenantID:       tenantID,
		RazonSocial:    req.RazonSocial,
		RUC:            rucCifrado,
		Correo:         correoCifrado,
		Telefono:       telefonoCifrado,
		Direccion:      req.Direccion,
		Distrito:       req.Distrito,
		Ciudad:         req.Ciudad,
		ContactoNombre: req.ContactoNombre,
		ContactoCargo:  req.ContactoCargo,
		CondicionPago:  req.CondicionPago,
		CuentaBancaria: cuentaCifrada,
		Banco:          req.Banco,
		Activo:         true,
	}

	if err := s.repo.Crear(proveedor); err != nil {
		return nil, fmt.Errorf("error al crear proveedor: %w", err)
	}

	// Descifrar campos sensibles para la respuesta
	if err := descifrarCamposProveedor(proveedor); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del proveedor: %w", err)
	}

	return proveedor, nil
}

// ObtenerPorID busca un proveedor por su ID y descifra sus datos sensibles para la respuesta
func (s *ProveedorServicio) ObtenerPorID(tenantID string, id int) (*entidades.Proveedor, error) {
	proveedor, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Descifrar campos sensibles para la respuesta
	if err := descifrarCamposProveedor(proveedor); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del proveedor: %w", err)
	}

	return proveedor, nil
}

// Listar devuelve los proveedores del tenant con paginacion, descifrando datos sensibles
func (s *ProveedorServicio) Listar(tenantID string, pagina, limite int) ([]entidades.Proveedor, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	proveedores, total, err := s.repo.Listar(tenantID, pagina, limite)
	if err != nil {
		return nil, 0, err
	}

	// Descifrar campos sensibles de cada proveedor
	for i := range proveedores {
		if err := descifrarCamposProveedor(&proveedores[i]); err != nil {
			return nil, 0, fmt.Errorf("error al descifrar proveedor %d: %w", proveedores[i].ID, err)
		}
	}

	return proveedores, total, nil
}

// Actualizar modifica los datos de un proveedor existente, recifrando campos sensibles si cambian
func (s *ProveedorServicio) Actualizar(tenantID string, id int, req entidades.ActualizarProveedorRequest) (*entidades.Proveedor, error) {
	// Obtener el proveedor actual de la base de datos
	proveedor, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales (solo los campos proporcionados)
	if req.RazonSocial != nil {
		proveedor.RazonSocial = *req.RazonSocial
	}
	if req.RUC != nil {
		// Recifrar el nuevo RUC
		rucCifrado, err := utils.EncryptFast(*req.RUC)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar RUC: %w", err)
		}
		proveedor.RUC = rucCifrado
	}
	if req.Correo != nil {
		// Recifrar el nuevo correo
		correoCifrado, err := utils.EncryptFast(*req.Correo)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar correo: %w", err)
		}
		proveedor.Correo = correoCifrado
	}
	if req.Telefono != nil {
		// Recifrar el nuevo telefono
		telefonoCifrado, err := utils.EncryptSecure(*req.Telefono)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar telefono: %w", err)
		}
		proveedor.Telefono = telefonoCifrado
	}
	if req.Direccion != nil {
		proveedor.Direccion = *req.Direccion
	}
	if req.CondicionPago != nil {
		proveedor.CondicionPago = *req.CondicionPago
	}
	if req.Activo != nil {
		proveedor.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(proveedor); err != nil {
		return nil, err
	}

	// Descifrar campos sensibles para la respuesta
	if err := descifrarCamposProveedor(proveedor); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del proveedor: %w", err)
	}

	return proveedor, nil
}

// Eliminar realiza un borrado logico del proveedor
func (s *ProveedorServicio) Eliminar(tenantID string, id int) error {
	return s.repo.Eliminar(id, tenantID)
}

// descifrarCamposProveedor descifra RUC, correo, telefono y cuenta bancaria de un proveedor
func descifrarCamposProveedor(p *entidades.Proveedor) error {
	var err error

	// Descifrar RUC (cifrado deterministico)
	if p.RUC != "" {
		p.RUC, err = utils.DecryptFast(p.RUC)
		if err != nil {
			return fmt.Errorf("error al descifrar RUC: %w", err)
		}
	}

	// Descifrar correo (cifrado deterministico)
	if p.Correo != "" {
		p.Correo, err = utils.DecryptFast(p.Correo)
		if err != nil {
			return fmt.Errorf("error al descifrar correo: %w", err)
		}
	}

	// Descifrar telefono (cifrado aleatorio)
	if p.Telefono != "" {
		p.Telefono, err = utils.DecryptSecure(p.Telefono)
		if err != nil {
			return fmt.Errorf("error al descifrar telefono: %w", err)
		}
	}

	// Descifrar cuenta bancaria (cifrado deterministico)
	if p.CuentaBancaria != "" {
		p.CuentaBancaria, err = utils.DecryptFast(p.CuentaBancaria)
		if err != nil {
			return fmt.Errorf("error al descifrar cuenta bancaria: %w", err)
		}
	}

	return nil
}
