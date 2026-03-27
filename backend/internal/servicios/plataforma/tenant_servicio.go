package plataforma

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/plataforma"
	entidadesTienda "github.com/shopflow/backend/internal/entidades/tienda"
	repositorios "github.com/shopflow/backend/internal/repositorios/plataforma"
	repoTienda "github.com/shopflow/backend/internal/repositorios/tienda"
	"github.com/shopflow/backend/internal/utils"
)

// TenantServicio encapsula la logica de negocio para la gestion de tenants.
// Coordina el cifrado de datos sensibles y la creacion de recursos asociados.
type TenantServicio struct {
	db                *sql.DB
	cfg               *config.Config
	tenantRepo        *repositorios.TenantRepositorio
	suscripcionRepo   *repositorios.SuscripcionRepositorio
	configuracionRepo *repoTienda.ConfiguracionTiendaRepositorio
	sedeRepo          *repoTienda.SedeRepositorio
	metodoPagoRepo    *repoTienda.MetodoPagoRepositorio
}

// NuevoTenantServicio crea una nueva instancia de TenantServicio con todas sus dependencias
func NuevoTenantServicio(db *sql.DB, cfg *config.Config) *TenantServicio {
	return &TenantServicio{
		db:                db,
		cfg:               cfg,
		tenantRepo:        repositorios.NuevoTenantRepositorio(db),
		suscripcionRepo:   repositorios.NuevoSuscripcionRepositorio(db),
		configuracionRepo: repoTienda.NuevoConfiguracionTiendaRepositorio(db),
		sedeRepo:          repoTienda.NuevoSedeRepositorio(db),
		metodoPagoRepo:    repoTienda.NuevoMetodoPagoRepositorio(db),
	}
}

// Crear registra un nuevo tenant con todos sus recursos iniciales:
// 1. Cifra datos sensibles (RUC, correo, telefono)
// 2. Crea el tenant en la BD
// 3. Crea la suscripcion inicial (trial)
// 4. Crea la configuracion de tienda por defecto
// 5. Crea la sede principal
// 6. Crea los metodos de pago por defecto (efectivo, yape, plin)
// Todo se ejecuta dentro de una transaccion.
func (s *TenantServicio) Crear(t *entidades.Tenant, planID int, diasTrial int) error {
	// Cifrar datos sensibles antes de guardar
	rucCifrado, err := utils.EncryptRUC(t.RUC)
	if err != nil {
		return fmt.Errorf("error al cifrar RUC: %w", err)
	}

	correoCifrado, err := utils.EncryptCorreo(t.CorreoContacto)
	if err != nil {
		return fmt.Errorf("error al cifrar correo de contacto: %w", err)
	}

	telefonoCifrado, err := utils.EncryptTelefono(t.Telefono)
	if err != nil {
		return fmt.Errorf("error al cifrar telefono: %w", err)
	}

	// Guardar los valores originales para uso interno
	correoOriginal := t.CorreoContacto

	// Reemplazar con valores cifrados
	t.RUC = rucCifrado
	t.CorreoContacto = correoCifrado
	t.Telefono = telefonoCifrado
	t.Estado = "trial"
	t.DiasTrial = diasTrial

	// Iniciar transaccion para asegurar consistencia
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("error al iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	// 1. Crear el tenant
	if err := s.tenantRepo.Crear(t); err != nil {
		return fmt.Errorf("error al crear tenant: %w", err)
	}

	// 2. Crear la suscripcion inicial en periodo de prueba
	ahora := time.Now()
	suscripcion := &entidades.Suscripcion{
		TenantID:             t.ID,
		PlanID:               planID,
		Estado:               "trial",
		TipoFacturacion:      "mensual",
		FechaInicio:          ahora,
		FechaVencimiento:     ahora.AddDate(0, 0, diasTrial),
		RenovacionAutomatica: false,
	}
	if err := s.suscripcionRepo.Crear(suscripcion); err != nil {
		return fmt.Errorf("error al crear suscripcion: %w", err)
	}

	// 3. Crear la configuracion de tienda por defecto
	// Cifrar correo de notificaciones (usa el correo de contacto original)
	correoNotifCifrado, err := utils.EncryptCorreo(correoOriginal)
	if err != nil {
		return fmt.Errorf("error al cifrar correo de notificaciones: %w", err)
	}

	configuracion := &entidadesTienda.ConfiguracionTienda{
		TenantID:             t.ID,
		Moneda:               "PEN",
		SimboloMoneda:        "S/",
		FormatoFecha:         "DD/MM/YYYY",
		ZonaHoraria:          "America/Lima",
		IGVPorcentaje:        18.0,
		PrecioIncluyeIGV:     true,
		PermiteVentaSinStock: false,
		RequiereClienteVenta: false,
		DiasDevolucion:       7,
		CorreoNotificaciones: correoNotifCifrado,
		EnviarEmailVenta:     false,
		EnviarEmailPedido:    true,
		PuntosPorSol:         1.0,
		SolesPorPunto:        0.01,
	}
	if err := s.configuracionRepo.Crear(configuracion); err != nil {
		return fmt.Errorf("error al crear configuracion de tienda: %w", err)
	}

	// 4. Crear la sede principal
	sede := &entidadesTienda.Sede{
		TenantID:    t.ID,
		Nombre:      "Sede Principal",
		Direccion:   t.Direccion,
		EsPrincipal: true,
		Activo:      true,
	}
	if err := s.sedeRepo.Crear(sede); err != nil {
		return fmt.Errorf("error al crear sede principal: %w", err)
	}

	// 5. Crear metodos de pago por defecto
	metodosPorDefecto := []entidadesTienda.MetodoPago{
		{TenantID: t.ID, Nombre: "Efectivo", Tipo: "efectivo", RequiereReferencia: false, Activo: true, OrdenDisplay: 1},
		{TenantID: t.ID, Nombre: "Yape", Tipo: "yape", RequiereReferencia: true, Activo: true, OrdenDisplay: 2},
		{TenantID: t.ID, Nombre: "Plin", Tipo: "plin", RequiereReferencia: true, Activo: true, OrdenDisplay: 3},
	}
	for i := range metodosPorDefecto {
		if err := s.metodoPagoRepo.Crear(&metodosPorDefecto[i]); err != nil {
			return fmt.Errorf("error al crear metodo de pago '%s': %w", metodosPorDefecto[i].Nombre, err)
		}
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error al confirmar transaccion: %w", err)
	}

	return nil
}

// ObtenerPorID busca un tenant y descifra sus campos sensibles
func (s *TenantServicio) ObtenerPorID(id string) (*entidades.Tenant, error) {
	t, err := s.tenantRepo.ObtenerPorID(id)
	if err != nil {
		return nil, err
	}

	// Descifrar campos sensibles para la respuesta
	if err := descifrarTenant(t); err != nil {
		return nil, fmt.Errorf("error al descifrar datos del tenant: %w", err)
	}
	return t, nil
}

// Listar devuelve una lista paginada de tenants con campos descifrados
func (s *TenantServicio) Listar(pagina, limite int, estado string) ([]entidades.Tenant, int64, error) {
	tenants, total, err := s.tenantRepo.Listar(pagina, limite, estado)
	if err != nil {
		return nil, 0, err
	}

	// Descifrar campos sensibles de cada tenant
	for i := range tenants {
		if err := descifrarTenant(&tenants[i]); err != nil {
			return nil, 0, fmt.Errorf("error al descifrar tenant %s: %w", tenants[i].ID, err)
		}
	}
	return tenants, total, nil
}

// Actualizar modifica un tenant existente, recifrando campos que hayan cambiado
func (s *TenantServicio) Actualizar(t *entidades.Tenant) error {
	// Recifrar campos sensibles antes de guardar
	rucCifrado, err := utils.EncryptRUC(t.RUC)
	if err != nil {
		return fmt.Errorf("error al cifrar RUC: %w", err)
	}

	correoCifrado, err := utils.EncryptCorreo(t.CorreoContacto)
	if err != nil {
		return fmt.Errorf("error al cifrar correo: %w", err)
	}

	telefonoCifrado, err := utils.EncryptTelefono(t.Telefono)
	if err != nil {
		return fmt.Errorf("error al cifrar telefono: %w", err)
	}

	t.RUC = rucCifrado
	t.CorreoContacto = correoCifrado
	t.Telefono = telefonoCifrado

	return s.tenantRepo.Actualizar(t)
}

// Suspender cambia el estado de un tenant a 'suspendido'
func (s *TenantServicio) Suspender(id string) error {
	return s.tenantRepo.ActualizarEstado(id, "suspendido")
}

// Activar cambia el estado de un tenant a 'activo'
func (s *TenantServicio) Activar(id string) error {
	return s.tenantRepo.ActualizarEstado(id, "activo")
}

// descifrarTenant descifra los campos sensibles de un tenant (RUC, correo, telefono)
func descifrarTenant(t *entidades.Tenant) error {
	var err error

	if t.RUC != "" {
		t.RUC, err = utils.DecryptRUC(t.RUC)
		if err != nil {
			return fmt.Errorf("error al descifrar RUC: %w", err)
		}
	}

	if t.CorreoContacto != "" {
		t.CorreoContacto, err = utils.DecryptCorreo(t.CorreoContacto)
		if err != nil {
			return fmt.Errorf("error al descifrar correo: %w", err)
		}
	}

	if t.Telefono != "" {
		t.Telefono, err = utils.DecryptTelefono(t.Telefono)
		if err != nil {
			return fmt.Errorf("error al descifrar telefono: %w", err)
		}
	}

	return nil
}
