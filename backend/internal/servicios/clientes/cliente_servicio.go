// Paquete clientes contiene la logica de negocio del modulo de clientes.
// Coordina operaciones entre repositorios y aplica reglas de negocio
// como cifrado de datos personales y gestion de puntos de fidelidad.
package clientes

import (
	"database/sql"
	"fmt"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/clientes"
	repositorios "github.com/shopflow/backend/internal/repositorios/clientes"
	"github.com/shopflow/backend/internal/utils"
)

// ClienteServicio encapsula la logica de negocio para la gestion de clientes.
// Maneja el cifrado/descifrado de datos sensibles (documento, correo, celular)
// y la gestion de puntos de fidelidad (acumulacion y canje).
type ClienteServicio struct {
	db         *sql.DB
	cfg        *config.Config
	repo       *repositorios.ClienteRepositorio
	puntosRepo *repositorios.MovimientoPuntosRepositorio
}

// NuevoClienteServicio crea una nueva instancia de ClienteServicio
func NuevoClienteServicio(db *sql.DB, cfg *config.Config) *ClienteServicio {
	return &ClienteServicio{
		db:         db,
		cfg:        cfg,
		repo:       repositorios.NuevoClienteRepositorio(db),
		puntosRepo: repositorios.NuevoMovimientoPuntosRepositorio(db),
	}
}

// Crear registra un nuevo cliente cifrando sus datos sensibles antes de persistirlos.
// Campos cifrados: numero_documento (deterministico), correo (deterministico),
// numero_celular (aleatorio). Opcionalmente hashea la contrasena si crea cuenta de portal.
func (s *ClienteServicio) Crear(tenantID string, req entidades.NuevoClienteRequest) (*entidades.Cliente, error) {
	// Validar campos obligatorios
	if req.TipoDocumento == "" {
		return nil, fmt.Errorf("el tipo de documento es obligatorio")
	}
	if req.NumeroDocumento == "" {
		return nil, fmt.Errorf("el numero de documento es obligatorio")
	}

	// Cifrar el numero de documento (deterministico para permitir busquedas)
	documentoCifrado, err := utils.EncryptFast(req.NumeroDocumento)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar numero de documento: %w", err)
	}

	// Verificar que no exista otro cliente con el mismo documento en el tenant
	_, err = s.repo.ObtenerPorDocumento(req.TipoDocumento, documentoCifrado, tenantID)
	if err == nil {
		return nil, fmt.Errorf("ya existe un cliente con ese documento")
	}

	// Cifrar el correo (deterministico para permitir busquedas)
	correoCifrado, err := utils.EncryptFast(req.Correo)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar correo: %w", err)
	}

	// Cifrar el numero de celular (aleatorio, no permite busquedas directas)
	celularCifrado, err := utils.EncryptSecure(req.NumeroCelular)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar numero de celular: %w", err)
	}

	// Hashear la contrasena si el cliente crea cuenta de portal
	var hashContrasena string
	tieneCuenta := req.CrearCuenta
	if tieneCuenta && req.Contrasena != "" {
		hashContrasena, err = utils.HashPassword(req.Contrasena)
		if err != nil {
			return nil, fmt.Errorf("error al procesar contrasena: %w", err)
		}
	}

	// Construir la entidad con datos cifrados
	cliente := &entidades.Cliente{
		TenantID:          tenantID,
		TipoDocumento:     req.TipoDocumento,
		NumeroDocumento:   documentoCifrado,
		Nombres:           req.Nombres,
		Apellidos:         req.Apellidos,
		RazonSocial:       req.RazonSocial,
		Correo:            correoCifrado,
		NumeroCelular:     celularCifrado,
		Sexo:              req.Sexo,
		Contrasena:        hashContrasena,
		TieneCuentaPortal: tieneCuenta,
		Activo:            true,
	}

	if err := s.repo.Crear(cliente); err != nil {
		return nil, fmt.Errorf("error al crear cliente: %w", err)
	}

	// Limpiar contrasena y descifrar campos sensibles para la respuesta
	cliente.Contrasena = ""
	if err := descifrarCamposCliente(cliente); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del cliente: %w", err)
	}

	return cliente, nil
}

// ObtenerPorID busca un cliente por su ID y descifra sus datos sensibles para la respuesta
func (s *ClienteServicio) ObtenerPorID(tenantID string, id int64) (*entidades.Cliente, error) {
	cliente, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Limpiar contrasena y descifrar campos sensibles
	cliente.Contrasena = ""
	if err := descifrarCamposCliente(cliente); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del cliente: %w", err)
	}

	return cliente, nil
}

// ObtenerPorDocumento busca un cliente por tipo y numero de documento.
// Cifra el documento antes de la busqueda ya que esta almacenado cifrado en BD.
func (s *ClienteServicio) ObtenerPorDocumento(tenantID, tipoDoc, numDoc string) (*entidades.Cliente, error) {
	// Cifrar el documento para buscar en la base de datos
	documentoCifrado, err := utils.EncryptFast(numDoc)
	if err != nil {
		return nil, fmt.Errorf("error al cifrar documento para busqueda: %w", err)
	}

	cliente, err := s.repo.ObtenerPorDocumento(tipoDoc, documentoCifrado, tenantID)
	if err != nil {
		return nil, err
	}

	// Limpiar contrasena y descifrar campos sensibles
	cliente.Contrasena = ""
	if err := descifrarCamposCliente(cliente); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del cliente: %w", err)
	}

	return cliente, nil
}

// Listar devuelve los clientes del tenant con paginacion y busqueda, descifrando datos sensibles
func (s *ClienteServicio) Listar(tenantID string, pagina, limite int, busqueda string, activo *bool) ([]entidades.Cliente, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	clientes, total, err := s.repo.Listar(tenantID, pagina, limite, busqueda, activo)
	if err != nil {
		return nil, 0, err
	}

	// Descifrar campos sensibles de cada cliente
	for i := range clientes {
		clientes[i].Contrasena = ""
		if err := descifrarCamposCliente(&clientes[i]); err != nil {
			return nil, 0, fmt.Errorf("error al descifrar cliente %d: %w", clientes[i].ID, err)
		}
	}

	return clientes, total, nil
}

// Actualizar modifica los datos de un cliente existente, recifrando campos sensibles si cambian
func (s *ClienteServicio) Actualizar(tenantID string, id int64, req entidades.ActualizarClienteRequest) (*entidades.Cliente, error) {
	// Obtener el cliente actual de la base de datos
	cliente, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Aplicar cambios parciales (solo los campos proporcionados)
	if req.Nombres != nil {
		cliente.Nombres = *req.Nombres
	}
	if req.Apellidos != nil {
		cliente.Apellidos = *req.Apellidos
	}
	if req.RazonSocial != nil {
		cliente.RazonSocial = *req.RazonSocial
	}
	if req.Correo != nil {
		// Recifrar el nuevo correo
		correoCifrado, err := utils.EncryptFast(*req.Correo)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar correo: %w", err)
		}
		cliente.Correo = correoCifrado
	}
	if req.NumeroCelular != nil {
		// Recifrar el nuevo celular
		celularCifrado, err := utils.EncryptSecure(*req.NumeroCelular)
		if err != nil {
			return nil, fmt.Errorf("error al cifrar celular: %w", err)
		}
		cliente.NumeroCelular = celularCifrado
	}
	if req.Activo != nil {
		cliente.Activo = *req.Activo
	}

	if err := s.repo.Actualizar(cliente); err != nil {
		return nil, err
	}

	// Limpiar contrasena y descifrar campos sensibles para la respuesta
	cliente.Contrasena = ""
	if err := descifrarCamposCliente(cliente); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del cliente: %w", err)
	}

	return cliente, nil
}

// Eliminar realiza un borrado logico del cliente
func (s *ClienteServicio) Eliminar(tenantID string, id int64) error {
	return s.repo.Eliminar(id, tenantID)
}

// AcumularPuntos incrementa los puntos de fidelidad del cliente y registra el movimiento.
// Regla general: 1 punto por cada unidad monetaria gastada.
func (s *ClienteServicio) AcumularPuntos(tenantID string, clienteID int64, puntos int, referenciaTipo string, referenciaID *int64, motivo string) error {
	// Validar la cantidad de puntos
	if puntos <= 0 {
		return fmt.Errorf("la cantidad de puntos a acumular debe ser mayor a cero")
	}

	// Obtener los puntos actuales del cliente
	cliente, err := s.repo.ObtenerPorID(clienteID, tenantID)
	if err != nil {
		return fmt.Errorf("error al obtener cliente: %w", err)
	}

	// Calcular puntos resultantes
	puntosAnteriores := cliente.PuntosFidelidad
	puntosResultantes := puntosAnteriores + puntos

	// Actualizar los puntos del cliente
	if err := s.repo.ActualizarPuntos(clienteID, tenantID, puntosResultantes); err != nil {
		return fmt.Errorf("error al actualizar puntos del cliente: %w", err)
	}

	// Registrar el movimiento de puntos (inmutable)
	movimiento := &entidades.MovimientoPuntos{
		TenantID:          tenantID,
		ClienteID:         clienteID,
		Tipo:              "acumulacion",
		Puntos:            puntos,
		PuntosAnteriores:  puntosAnteriores,
		PuntosResultantes: puntosResultantes,
		ReferenciaTipo:    referenciaTipo,
		ReferenciaID:      referenciaID,
		Motivo:            motivo,
	}

	if err := s.puntosRepo.Crear(movimiento); err != nil {
		return fmt.Errorf("error al registrar movimiento de puntos: %w", err)
	}

	return nil
}

// CanjearPuntos descuenta puntos de fidelidad del cliente y registra el movimiento.
// Valida que el cliente tenga suficientes puntos antes de realizar el canje.
func (s *ClienteServicio) CanjearPuntos(tenantID string, clienteID int64, puntos int, referenciaTipo string, referenciaID *int64, motivo string) error {
	// Validar la cantidad de puntos
	if puntos <= 0 {
		return fmt.Errorf("la cantidad de puntos a canjear debe ser mayor a cero")
	}

	// Obtener los puntos actuales del cliente
	cliente, err := s.repo.ObtenerPorID(clienteID, tenantID)
	if err != nil {
		return fmt.Errorf("error al obtener cliente: %w", err)
	}

	// Validar que el cliente tenga suficientes puntos
	puntosAnteriores := cliente.PuntosFidelidad
	if puntosAnteriores < puntos {
		return fmt.Errorf("puntos insuficientes: disponibles %d, solicitados %d", puntosAnteriores, puntos)
	}

	// Calcular puntos resultantes
	puntosResultantes := puntosAnteriores - puntos

	// Actualizar los puntos del cliente
	if err := s.repo.ActualizarPuntos(clienteID, tenantID, puntosResultantes); err != nil {
		return fmt.Errorf("error al actualizar puntos del cliente: %w", err)
	}

	// Registrar el movimiento de puntos (inmutable)
	movimiento := &entidades.MovimientoPuntos{
		TenantID:          tenantID,
		ClienteID:         clienteID,
		Tipo:              "canje",
		Puntos:            -puntos,
		PuntosAnteriores:  puntosAnteriores,
		PuntosResultantes: puntosResultantes,
		ReferenciaTipo:    referenciaTipo,
		ReferenciaID:      referenciaID,
		Motivo:            motivo,
	}

	if err := s.puntosRepo.Crear(movimiento); err != nil {
		return fmt.Errorf("error al registrar movimiento de puntos: %w", err)
	}

	return nil
}

// descifrarCamposCliente descifra numero de documento, correo y celular de un cliente
func descifrarCamposCliente(c *entidades.Cliente) error {
	var err error

	// Descifrar numero de documento (cifrado deterministico)
	if c.NumeroDocumento != "" {
		c.NumeroDocumento, err = utils.DecryptFast(c.NumeroDocumento)
		if err != nil {
			return fmt.Errorf("error al descifrar numero de documento: %w", err)
		}
	}

	// Descifrar correo (cifrado deterministico)
	if c.Correo != "" {
		c.Correo, err = utils.DecryptFast(c.Correo)
		if err != nil {
			return fmt.Errorf("error al descifrar correo: %w", err)
		}
	}

	// Descifrar numero de celular (cifrado aleatorio)
	if c.NumeroCelular != "" {
		c.NumeroCelular, err = utils.DecryptSecure(c.NumeroCelular)
		if err != nil {
			return fmt.Errorf("error al descifrar numero de celular: %w", err)
		}
	}

	return nil
}
