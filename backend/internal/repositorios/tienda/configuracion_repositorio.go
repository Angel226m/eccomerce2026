package tienda

import (
	"database/sql"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/tienda"
)

// ConfiguracionTiendaRepositorio gestiona el acceso a datos de la configuracion
// general de cada tienda (moneda, impuestos, notificaciones, etc.)
type ConfiguracionTiendaRepositorio struct {
	db *sql.DB
}

// NuevoConfiguracionTiendaRepositorio crea una nueva instancia de ConfiguracionTiendaRepositorio
func NuevoConfiguracionTiendaRepositorio(db *sql.DB) *ConfiguracionTiendaRepositorio {
	return &ConfiguracionTiendaRepositorio{db: db}
}

// ObtenerPorTenant busca la configuracion de tienda de un tenant especifico
func (r *ConfiguracionTiendaRepositorio) ObtenerPorTenant(tenantID string) (*entidades.ConfiguracionTienda, error) {
	query := `
		SELECT id, tenant_id, moneda, simbolo_moneda, formato_fecha,
			   zona_horaria, igv_porcentaje, precio_incluye_igv,
			   permite_venta_sin_stock, requiere_cliente_venta,
			   dias_devolucion, mensaje_ticket, correo_notificaciones,
			   enviar_email_venta, enviar_email_pedido,
			   puntos_por_sol, soles_por_punto, updated_at
		FROM configuracion_tienda
		WHERE tenant_id = $1`

	cfg := &entidades.ConfiguracionTienda{}
	err := r.db.QueryRow(query, tenantID).Scan(
		&cfg.ID, &cfg.TenantID, &cfg.Moneda, &cfg.SimboloMoneda, &cfg.FormatoFecha,
		&cfg.ZonaHoraria, &cfg.IGVPorcentaje, &cfg.PrecioIncluyeIGV,
		&cfg.PermiteVentaSinStock, &cfg.RequiereClienteVenta,
		&cfg.DiasDevolucion, &cfg.MensajeTicket, &cfg.CorreoNotificaciones,
		&cfg.EnviarEmailVenta, &cfg.EnviarEmailPedido,
		&cfg.PuntosPorSol, &cfg.SolesPorPunto, &cfg.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("configuracion no encontrada para tenant %s", tenantID)
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener configuracion: %w", err)
	}
	return cfg, nil
}

// Actualizar modifica la configuracion de tienda existente
func (r *ConfiguracionTiendaRepositorio) Actualizar(cfg *entidades.ConfiguracionTienda) error {
	query := `
		UPDATE configuracion_tienda SET
			moneda = $1, simbolo_moneda = $2, formato_fecha = $3,
			zona_horaria = $4, igv_porcentaje = $5, precio_incluye_igv = $6,
			permite_venta_sin_stock = $7, requiere_cliente_venta = $8,
			dias_devolucion = $9, mensaje_ticket = $10, correo_notificaciones = $11,
			enviar_email_venta = $12, enviar_email_pedido = $13,
			puntos_por_sol = $14, soles_por_punto = $15, updated_at = NOW()
		WHERE tenant_id = $16`

	resultado, err := r.db.Exec(
		query,
		cfg.Moneda, cfg.SimboloMoneda, cfg.FormatoFecha,
		cfg.ZonaHoraria, cfg.IGVPorcentaje, cfg.PrecioIncluyeIGV,
		cfg.PermiteVentaSinStock, cfg.RequiereClienteVenta,
		cfg.DiasDevolucion, cfg.MensajeTicket, cfg.CorreoNotificaciones,
		cfg.EnviarEmailVenta, cfg.EnviarEmailPedido,
		cfg.PuntosPorSol, cfg.SolesPorPunto, cfg.TenantID,
	)
	if err != nil {
		return fmt.Errorf("error al actualizar configuracion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar actualizacion: %w", err)
	}
	if filas == 0 {
		return fmt.Errorf("configuracion no encontrada para tenant %s", cfg.TenantID)
	}
	return nil
}

// Crear inserta una nueva configuracion de tienda.
// Se usa al momento de registrar un nuevo tenant.
func (r *ConfiguracionTiendaRepositorio) Crear(cfg *entidades.ConfiguracionTienda) error {
	query := `
		INSERT INTO configuracion_tienda (
			tenant_id, moneda, simbolo_moneda, formato_fecha,
			zona_horaria, igv_porcentaje, precio_incluye_igv,
			permite_venta_sin_stock, requiere_cliente_venta,
			dias_devolucion, mensaje_ticket, correo_notificaciones,
			enviar_email_venta, enviar_email_pedido,
			puntos_por_sol, soles_por_punto, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9,
			$10, $11, $12,
			$13, $14,
			$15, $16, NOW()
		) RETURNING id, updated_at`

	return r.db.QueryRow(
		query,
		cfg.TenantID, cfg.Moneda, cfg.SimboloMoneda, cfg.FormatoFecha,
		cfg.ZonaHoraria, cfg.IGVPorcentaje, cfg.PrecioIncluyeIGV,
		cfg.PermiteVentaSinStock, cfg.RequiereClienteVenta,
		cfg.DiasDevolucion, cfg.MensajeTicket, cfg.CorreoNotificaciones,
		cfg.EnviarEmailVenta, cfg.EnviarEmailPedido,
		cfg.PuntosPorSol, cfg.SolesPorPunto,
	).Scan(&cfg.ID, &cfg.UpdatedAt)
}
