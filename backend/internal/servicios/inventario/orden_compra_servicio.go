package inventario

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	repositorios "github.com/shopflow/backend/internal/repositorios/inventario"
)

// OrdenCompraServicio encapsula la logica de negocio para la gestion de ordenes de compra.
// Coordina la creacion de ordenes con sus detalles y la generacion de numeros secuenciales.
type OrdenCompraServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.OrdenCompraRepositorio
}

// NuevoOrdenCompraServicio crea una nueva instancia de OrdenCompraServicio
func NuevoOrdenCompraServicio(db *sql.DB, cfg *config.Config) *OrdenCompraServicio {
	return &OrdenCompraServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoOrdenCompraRepositorio(db),
	}
}

// Crear registra una nueva orden de compra con sus detalles.
// Genera automaticamente el numero de orden con formato OC-YYYY-NNNNNN.
// Calcula subtotales por linea y totales de la orden.
func (s *OrdenCompraServicio) Crear(tenantID string, req entidades.NuevaOrdenCompraRequest, usuarioID int) (*entidades.OrdenCompra, error) {
	// Validar que la orden tenga al menos un detalle
	if len(req.Detalles) == 0 {
		return nil, fmt.Errorf("la orden de compra debe tener al menos un detalle")
	}

	// Iniciar transaccion para operacion multi-tabla
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	// Generar numero de orden secuencial: OC-YYYY-NNNNNN
	numeroOrden, err := s.generarNumeroOrden(tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al generar numero de orden: %w", err)
	}

	// Calcular subtotales y totales de la orden a partir de los detalles
	var subtotal float64
	for _, d := range req.Detalles {
		descuento := d.PrecioUnitario * d.CantidadPedida * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.CantidadPedida) - descuento
		subtotal += lineaSubtotal
	}

	// Calcular IGV (18%) sobre el subtotal
	igv := subtotal * 0.18
	total := subtotal + igv

	// Construir la entidad orden de compra
	orden := &entidades.OrdenCompra{
		TenantID:            tenantID,
		ProveedorID:         req.ProveedorID,
		SedeID:              req.SedeID,
		UsuarioCreadorID:    usuarioID,
		NumeroOrden:         numeroOrden,
		Estado:              "borrador",
		FechaEmision:        time.Now(),
		FechaEsperada:       req.FechaEsperada,
		Subtotal:            subtotal,
		IGV:                 igv,
		Total:               total,
		Notas:               req.Notas,
		DocumentoReferencia: req.DocumentoReferencia,
	}

	// Insertar la orden de compra
	if err := s.repo.Crear(tx, orden); err != nil {
		return nil, fmt.Errorf("error al crear orden de compra: %w", err)
	}

	// Crear los detalles de la orden
	var detalles []entidades.DetalleOrdenCompra
	for _, d := range req.Detalles {
		descuento := d.PrecioUnitario * d.CantidadPedida * (d.DescuentoPorcentaje / 100)
		lineaSubtotal := (d.PrecioUnitario * d.CantidadPedida) - descuento

		detalle := entidades.DetalleOrdenCompra{
			TenantID:            tenantID,
			OrdenID:             orden.ID,
			ProductoID:          d.ProductoID,
			VarianteID:          d.VarianteID,
			CantidadPedida:      d.CantidadPedida,
			CantidadRecibida:    0,
			PrecioUnitario:      d.PrecioUnitario,
			DescuentoPorcentaje: d.DescuentoPorcentaje,
			Subtotal:            lineaSubtotal,
			Notas:               d.Notas,
		}

		if err := s.repo.CrearDetalle(tx, &detalle); err != nil {
			return nil, fmt.Errorf("error al crear detalle de orden: %w", err)
		}
		detalles = append(detalles, detalle)
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error al confirmar transaccion: %w", err)
	}

	orden.Detalles = detalles
	return orden, nil
}

// ObtenerPorID busca una orden de compra por su ID incluyendo detalles
func (s *OrdenCompraServicio) ObtenerPorID(tenantID string, id int64) (*entidades.OrdenCompra, error) {
	// Obtener la orden de compra principal
	orden, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return nil, err
	}

	// Obtener los detalles de la orden
	detalles, err := s.repo.ListarDetalles(id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener detalles de orden: %w", err)
	}
	orden.Detalles = detalles

	return orden, nil
}

// Listar devuelve una lista paginada de ordenes de compra del tenant
func (s *OrdenCompraServicio) Listar(tenantID string, pagina, limite int) ([]entidades.OrdenCompra, int64, error) {
	// Aplicar valores por defecto a la paginacion
	if pagina < 1 {
		pagina = 1
	}
	if limite < 1 || limite > 100 {
		limite = 20
	}

	return s.repo.Listar(tenantID, pagina, limite)
}

// CambiarEstado actualiza el estado de una orden de compra existente.
// Valida las transiciones de estado permitidas segun el flujo de negocio.
func (s *OrdenCompraServicio) CambiarEstado(tenantID string, id int64, req entidades.CambiarEstadoOrdenRequest, usuarioID int) error {
	// Obtener la orden actual para validar la transicion de estado
	orden, err := s.repo.ObtenerPorID(id, tenantID)
	if err != nil {
		return err
	}

	// Validar transiciones de estado permitidas
	if err := validarTransicionEstadoOrden(orden.Estado, req.NuevoEstado); err != nil {
		return err
	}

	// Iniciar transaccion para la actualizacion
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("error al iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	// Asignar usuario receptor si la orden se esta recibiendo
	var usuarioReceptorID *int
	if req.NuevoEstado == "recibida" || req.NuevoEstado == "recibida_parcial" {
		usuarioReceptorID = &usuarioID
	}

	// Actualizar el estado de la orden
	if err := s.repo.ActualizarEstado(tx, id, tenantID, req.NuevoEstado, usuarioReceptorID); err != nil {
		return err
	}

	// Confirmar la transaccion
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error al confirmar transaccion: %w", err)
	}

	return nil
}

// generarNumeroOrden genera un numero secuencial con formato OC-YYYY-NNNNNN
// para la tabla ordenes_compra utilizando el campo numero_orden.
func (s *OrdenCompraServicio) generarNumeroOrden(tenantID string) (string, error) {
	anioActual := time.Now().Year()
	prefijo := "OC"

	// Patron para buscar el ultimo numero del anio actual
	patron := fmt.Sprintf("%s-%d-%%", prefijo, anioActual)

	// Consulta para obtener el numero maximo actual y calcular el siguiente
	var siguiente int
	err := s.db.QueryRow(`
		SELECT COALESCE(
			MAX(
				CAST(
					SUBSTRING(numero_orden FROM 'OC-[0-9]{4}-([0-9]+)')
					AS INTEGER
				)
			), 0
		) + 1
		FROM ordenes_compra
		WHERE tenant_id = $1
		AND numero_orden LIKE $2`, tenantID, patron).Scan(&siguiente)
	if err != nil {
		return "", fmt.Errorf("error al generar numero de orden de compra: %w", err)
	}

	// Formatear con 6 digitos rellenados con ceros: OC-2026-000001
	return fmt.Sprintf("%s-%d-%06d", prefijo, anioActual, siguiente), nil
}

// validarTransicionEstadoOrden verifica que la transicion de estado sea valida
// segun el flujo de negocio de las ordenes de compra.
func validarTransicionEstadoOrden(estadoActual, nuevoEstado string) error {
	// Definir transiciones permitidas por estado actual
	transicionesPermitidas := map[string][]string{
		"borrador":        {"enviada", "cancelada"},
		"enviada":         {"confirmada", "cancelada"},
		"confirmada":      {"en_transito", "cancelada"},
		"en_transito":     {"recibida_parcial", "recibida", "cancelada"},
		"recibida_parcial": {"recibida", "cancelada"},
	}

	// Verificar que la transicion sea valida
	permitidos, existe := transicionesPermitidas[estadoActual]
	if !existe {
		return fmt.Errorf("la orden en estado '%s' no permite cambios de estado", estadoActual)
	}

	for _, permitido := range permitidos {
		if nuevoEstado == permitido {
			return nil
		}
	}

	return fmt.Errorf("no se puede cambiar de estado '%s' a '%s'", estadoActual, nuevoEstado)
}
