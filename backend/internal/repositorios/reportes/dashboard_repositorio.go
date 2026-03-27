// Paquete reportes contiene los repositorios y tipos para el dashboard
// y reportes de la plataforma y de cada tenant.
package reportes

import (
	"database/sql"
	"fmt"
	"time"
)

// === Tipos de respuesta para el dashboard de tenant ===

// ResumenDashboard contiene las metricas principales del dashboard
type ResumenDashboard struct {
	VentasTotal          float64 `json:"ventas_total"`
	VariacionVentas      float64 `json:"variacion_ventas"`
	NumeroVentas         int64   `json:"numero_ventas"`
	TicketPromedio       float64 `json:"ticket_promedio"`
	MargenBruto          float64 `json:"margen_bruto"`
	PedidosPendientes    int64   `json:"pedidos_pendientes"`
	PedidosEnPreparacion int64   `json:"pedidos_en_preparacion"`
	PedidosListos        int64   `json:"pedidos_listos"`
	ClientesNuevos       int64   `json:"clientes_nuevos"`
	AlertasStockCritico  int64   `json:"alertas_stock_critico"`
}

// PuntoVentaGrafico representa un punto de datos en el grafico de ventas
type PuntoVentaGrafico struct {
	Fecha string  `json:"fecha"`
	Total float64 `json:"total"`
	Cant  int64   `json:"cantidad"`
}

// VentaPorHora contiene las ventas agrupadas por hora del dia
type VentaPorHora struct {
	Hora  int     `json:"hora"`
	Total float64 `json:"total"`
	Cant  int64   `json:"cantidad"`
}

// VentaPorMetodoPago contiene las ventas agrupadas por metodo de pago
type VentaPorMetodoPago struct {
	MetodoPago string  `json:"metodo_pago"`
	Total      float64 `json:"total"`
	Cant       int64   `json:"cantidad"`
	Porcentaje float64 `json:"porcentaje"`
}

// VentaPorCategoria contiene las ventas agrupadas por categoria de producto
type VentaPorCategoria struct {
	Categoria string  `json:"categoria"`
	Total     float64 `json:"total"`
	Cant      int64   `json:"cantidad"`
	Porcentaje float64 `json:"porcentaje"`
}

// ProductoMasVendido representa un producto con su cantidad vendida
type ProductoMasVendido struct {
	ProductoID int     `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	SKU        string  `json:"sku"`
	Cantidad   int64   `json:"cantidad"`
	Total      float64 `json:"total"`
	ImagenURL  string  `json:"imagen_url,omitempty"`
}

// ProductoStockCritico representa un producto con stock por debajo del minimo
type ProductoStockCritico struct {
	ProductoID  int    `json:"producto_id"`
	Nombre      string `json:"nombre"`
	SKU         string `json:"sku"`
	StockActual int    `json:"stock_actual"`
	StockMinimo int    `json:"stock_minimo"`
	SedeNombre  string `json:"sede_nombre,omitempty"`
}

// ProductoSinMovimiento representa un producto sin movimientos recientes
type ProductoSinMovimiento struct {
	ProductoID      int        `json:"producto_id"`
	Nombre          string     `json:"nombre"`
	SKU             string     `json:"sku"`
	StockActual     int        `json:"stock_actual"`
	UltimoMovimiento *time.Time `json:"ultimo_movimiento,omitempty"`
	DiasInactivo    int        `json:"dias_inactivo"`
}

// ClienteTop representa un cliente con mayor volumen de compras
type ClienteTop struct {
	ClienteID   int     `json:"cliente_id"`
	Nombre      string  `json:"nombre"`
	Correo      string  `json:"correo,omitempty"`
	TotalCompras float64 `json:"total_compras"`
	NumCompras  int64   `json:"num_compras"`
}

// NuevosVsRecurrentes comparacion de clientes nuevos vs recurrentes en un periodo
type NuevosVsRecurrentes struct {
	Nuevos      int64 `json:"nuevos"`
	Recurrentes int64 `json:"recurrentes"`
}

// ResumenPedidos contiene el conteo de pedidos por estado
type ResumenPedidos struct {
	Pendientes    int64 `json:"pendientes"`
	EnPreparacion int64 `json:"en_preparacion"`
	Listos        int64 `json:"listos"`
	Entregados    int64 `json:"entregados"`
	Cancelados    int64 `json:"cancelados"`
	Total         int64 `json:"total"`
}

// Comparativa contiene la comparacion entre dos periodos
type Comparativa struct {
	PeriodoActual   ResumenComparativa `json:"periodo_actual"`
	PeriodoAnterior ResumenComparativa `json:"periodo_anterior"`
	VariacionVentas float64            `json:"variacion_ventas"`
	VariacionTicket float64            `json:"variacion_ticket"`
}

// ResumenComparativa contiene los datos de un periodo para comparativa
type ResumenComparativa struct {
	Ventas         float64 `json:"ventas"`
	NumeroVentas   int64   `json:"numero_ventas"`
	TicketPromedio float64 `json:"ticket_promedio"`
	FechaInicio    string  `json:"fecha_inicio"`
	FechaFin       string  `json:"fecha_fin"`
}

// PuntoMapaCalor representa un punto en el mapa de calor de ventas (dia/hora)
type PuntoMapaCalor struct {
	DiaSemana int     `json:"dia_semana"`
	Hora      int     `json:"hora"`
	Total     float64 `json:"total"`
	Cant      int64   `json:"cantidad"`
}

// === Repositorio ===

// DashboardRepositorio gestiona las consultas complejas del dashboard de tenant
type DashboardRepositorio struct {
	db *sql.DB
}

// NuevoDashboardRepositorio crea una nueva instancia de DashboardRepositorio
func NuevoDashboardRepositorio(db *sql.DB) *DashboardRepositorio {
	return &DashboardRepositorio{db: db}
}

// ObtenerResumen obtiene las metricas principales del dashboard:
// ventas totales, ticket promedio, pedidos pendientes, clientes nuevos, alertas de stock.
func (r *DashboardRepositorio) ObtenerResumen(tenantID string, sedeID *int, fechaInicio, fechaFin time.Time) (*ResumenDashboard, error) {
	resumen := &ResumenDashboard{}

	// Consulta de ventas totales, numero de ventas, ticket promedio y margen bruto
	ventasQuery := `
		SELECT
			COALESCE(SUM(total), 0),
			COUNT(*),
			COALESCE(AVG(total), 0),
			COALESCE(SUM(total) - SUM(COALESCE(costo_total, 0)), 0)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'`
	args := []interface{}{tenantID, fechaInicio, fechaFin}
	argIdx := 4

	// Filtrar por sede si se especifica
	if sedeID != nil {
		ventasQuery += fmt.Sprintf(" AND sede_id = $%d", argIdx)
		args = append(args, *sedeID)
		argIdx++
	}

	err := r.db.QueryRow(ventasQuery, args...).Scan(
		&resumen.VentasTotal,
		&resumen.NumeroVentas,
		&resumen.TicketPromedio,
		&resumen.MargenBruto,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener resumen de ventas: %w", err)
	}

	// Calcular variacion respecto al periodo anterior (misma duracion)
	duracion := fechaFin.Sub(fechaInicio)
	fechaInicioAnterior := fechaInicio.Add(-duracion)
	fechaFinAnterior := fechaInicio

	var ventasAnterior float64
	ventasAntQuery := `
		SELECT COALESCE(SUM(total), 0)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'`
	err = r.db.QueryRow(ventasAntQuery, tenantID, fechaInicioAnterior, fechaFinAnterior).Scan(&ventasAnterior)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas del periodo anterior: %w", err)
	}

	// Calcular porcentaje de variacion
	if ventasAnterior > 0 {
		resumen.VariacionVentas = ((resumen.VentasTotal - ventasAnterior) / ventasAnterior) * 100
	}

	// Consulta de pedidos pendientes, en preparacion y listos
	pedidosQuery := `
		SELECT
			COALESCE(SUM(CASE WHEN estado = 'pendiente' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'en_preparacion' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'listo' THEN 1 ELSE 0 END), 0)
		FROM pedidos
		WHERE tenant_id = $1`
	pedidosArgs := []interface{}{tenantID}
	if sedeID != nil {
		pedidosQuery += " AND sede_id = $2"
		pedidosArgs = append(pedidosArgs, *sedeID)
	}

	err = r.db.QueryRow(pedidosQuery, pedidosArgs...).Scan(
		&resumen.PedidosPendientes,
		&resumen.PedidosEnPreparacion,
		&resumen.PedidosListos,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener resumen de pedidos: %w", err)
	}

	// Clientes nuevos en el periodo
	clientesQuery := `
		SELECT COUNT(*)
		FROM clientes
		WHERE tenant_id = $1
		  AND created_at >= $2 AND created_at <= $3`
	err = r.db.QueryRow(clientesQuery, tenantID, fechaInicio, fechaFin).Scan(&resumen.ClientesNuevos)
	if err != nil {
		return nil, fmt.Errorf("error al obtener clientes nuevos: %w", err)
	}

	// Alertas de stock critico (productos con stock <= stock minimo)
	stockQuery := `
		SELECT COUNT(*)
		FROM inventario_sede i
		JOIN productos p ON p.id = i.producto_id
		WHERE p.tenant_id = $1
		  AND i.stock_actual <= i.stock_minimo
		  AND p.activo = true AND p.eliminado = false`
	err = r.db.QueryRow(stockQuery, tenantID).Scan(&resumen.AlertasStockCritico)
	if err != nil {
		return nil, fmt.Errorf("error al obtener alertas de stock: %w", err)
	}

	return resumen, nil
}

// ObtenerVentasGrafico devuelve las ventas agrupadas por fecha para el grafico principal.
// Agrupa automaticamente por dia, semana o mes segun el rango de fechas.
func (r *DashboardRepositorio) ObtenerVentasGrafico(tenantID string, sedeID *int, fechaInicio, fechaFin time.Time) ([]PuntoVentaGrafico, error) {
	// Determinar agrupacion segun la duracion del periodo
	dias := int(fechaFin.Sub(fechaInicio).Hours() / 24)
	var agrupacion string
	switch {
	case dias <= 31:
		agrupacion = "DATE(fecha_venta)"
	case dias <= 90:
		agrupacion = "DATE_TRUNC('week', fecha_venta)"
	default:
		agrupacion = "DATE_TRUNC('month', fecha_venta)"
	}

	query := fmt.Sprintf(`
		SELECT %s AS periodo,
			   COALESCE(SUM(total), 0),
			   COUNT(*)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'`, agrupacion)
	args := []interface{}{tenantID, fechaInicio, fechaFin}
	argIdx := 4

	if sedeID != nil {
		query += fmt.Sprintf(" AND sede_id = $%d", argIdx)
		args = append(args, *sedeID)
	}
	query += fmt.Sprintf(" GROUP BY %s ORDER BY %s ASC", agrupacion, agrupacion)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas para grafico: %w", err)
	}
	defer rows.Close()

	var puntos []PuntoVentaGrafico
	for rows.Next() {
		var p PuntoVentaGrafico
		var fecha time.Time
		if err := rows.Scan(&fecha, &p.Total, &p.Cant); err != nil {
			return nil, fmt.Errorf("error al escanear punto de venta: %w", err)
		}
		p.Fecha = fecha.Format("2006-01-02")
		puntos = append(puntos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar puntos de venta: %w", err)
	}
	return puntos, nil
}

// ObtenerVentasPorHora devuelve las ventas agrupadas por hora del dia
func (r *DashboardRepositorio) ObtenerVentasPorHora(tenantID string, sedeID *int, fechaInicio, fechaFin time.Time) ([]VentaPorHora, error) {
	query := `
		SELECT EXTRACT(HOUR FROM fecha_venta)::int AS hora,
			   COALESCE(SUM(total), 0),
			   COUNT(*)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'`
	args := []interface{}{tenantID, fechaInicio, fechaFin}
	argIdx := 4

	if sedeID != nil {
		query += fmt.Sprintf(" AND sede_id = $%d", argIdx)
		args = append(args, *sedeID)
	}
	query += " GROUP BY EXTRACT(HOUR FROM fecha_venta) ORDER BY hora ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas por hora: %w", err)
	}
	defer rows.Close()

	var ventas []VentaPorHora
	for rows.Next() {
		var v VentaPorHora
		if err := rows.Scan(&v.Hora, &v.Total, &v.Cant); err != nil {
			return nil, fmt.Errorf("error al escanear venta por hora: %w", err)
		}
		ventas = append(ventas, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar ventas por hora: %w", err)
	}
	return ventas, nil
}

// ObtenerVentasPorMetodoPago devuelve las ventas agrupadas por metodo de pago
func (r *DashboardRepositorio) ObtenerVentasPorMetodoPago(tenantID string, fechaInicio, fechaFin time.Time) ([]VentaPorMetodoPago, error) {
	query := `
		SELECT mp.nombre,
			   COALESCE(SUM(pv.monto), 0),
			   COUNT(*)
		FROM pagos_venta pv
		JOIN metodos_pago mp ON mp.id = pv.metodo_pago_id
		JOIN ventas v ON v.id = pv.venta_id
		WHERE v.tenant_id = $1
		  AND v.fecha_venta >= $2 AND v.fecha_venta <= $3
		  AND v.estado = 'completada'
		GROUP BY mp.nombre
		ORDER BY SUM(pv.monto) DESC`

	rows, err := r.db.Query(query, tenantID, fechaInicio, fechaFin)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas por metodo de pago: %w", err)
	}
	defer rows.Close()

	var ventas []VentaPorMetodoPago
	var totalGeneral float64

	for rows.Next() {
		var v VentaPorMetodoPago
		if err := rows.Scan(&v.MetodoPago, &v.Total, &v.Cant); err != nil {
			return nil, fmt.Errorf("error al escanear venta por metodo: %w", err)
		}
		totalGeneral += v.Total
		ventas = append(ventas, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar ventas por metodo: %w", err)
	}

	// Calcular porcentaje de cada metodo respecto al total
	if totalGeneral > 0 {
		for i := range ventas {
			ventas[i].Porcentaje = (ventas[i].Total / totalGeneral) * 100
		}
	}

	return ventas, nil
}

// ObtenerVentasPorCategoria devuelve las ventas agrupadas por categoria de producto
func (r *DashboardRepositorio) ObtenerVentasPorCategoria(tenantID string, fechaInicio, fechaFin time.Time) ([]VentaPorCategoria, error) {
	query := `
		SELECT COALESCE(c.nombre, 'Sin categoria'),
			   COALESCE(SUM(dv.subtotal), 0),
			   COALESCE(SUM(dv.cantidad), 0)
		FROM detalle_venta dv
		JOIN ventas v ON v.id = dv.venta_id
		JOIN productos p ON p.id = dv.producto_id
		LEFT JOIN categorias c ON c.id = p.categoria_id
		WHERE v.tenant_id = $1
		  AND v.fecha_venta >= $2 AND v.fecha_venta <= $3
		  AND v.estado = 'completada'
		GROUP BY c.nombre
		ORDER BY SUM(dv.subtotal) DESC`

	rows, err := r.db.Query(query, tenantID, fechaInicio, fechaFin)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas por categoria: %w", err)
	}
	defer rows.Close()

	var ventas []VentaPorCategoria
	var totalGeneral float64

	for rows.Next() {
		var v VentaPorCategoria
		if err := rows.Scan(&v.Categoria, &v.Total, &v.Cant); err != nil {
			return nil, fmt.Errorf("error al escanear venta por categoria: %w", err)
		}
		totalGeneral += v.Total
		ventas = append(ventas, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar ventas por categoria: %w", err)
	}

	// Calcular porcentaje de cada categoria respecto al total
	if totalGeneral > 0 {
		for i := range ventas {
			ventas[i].Porcentaje = (ventas[i].Total / totalGeneral) * 100
		}
	}

	return ventas, nil
}

// ObtenerProductosMasVendidos devuelve los productos con mayor cantidad vendida
func (r *DashboardRepositorio) ObtenerProductosMasVendidos(tenantID string, limite int, fechaInicio, fechaFin time.Time) ([]ProductoMasVendido, error) {
	query := `
		SELECT p.id, p.nombre, p.sku,
			   SUM(dv.cantidad) AS total_cantidad,
			   SUM(dv.subtotal) AS total_monto,
			   COALESCE(p.imagen_url, '')
		FROM detalle_venta dv
		JOIN ventas v ON v.id = dv.venta_id
		JOIN productos p ON p.id = dv.producto_id
		WHERE v.tenant_id = $1
		  AND v.fecha_venta >= $2 AND v.fecha_venta <= $3
		  AND v.estado = 'completada'
		GROUP BY p.id, p.nombre, p.sku, p.imagen_url
		ORDER BY total_cantidad DESC
		LIMIT $4`

	rows, err := r.db.Query(query, tenantID, fechaInicio, fechaFin, limite)
	if err != nil {
		return nil, fmt.Errorf("error al obtener productos mas vendidos: %w", err)
	}
	defer rows.Close()

	var productos []ProductoMasVendido
	for rows.Next() {
		var p ProductoMasVendido
		if err := rows.Scan(&p.ProductoID, &p.Nombre, &p.SKU, &p.Cantidad, &p.Total, &p.ImagenURL); err != nil {
			return nil, fmt.Errorf("error al escanear producto mas vendido: %w", err)
		}
		productos = append(productos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar productos mas vendidos: %w", err)
	}
	return productos, nil
}

// ObtenerProductosStockCritico devuelve los productos cuyo stock actual
// es menor o igual al stock minimo configurado
func (r *DashboardRepositorio) ObtenerProductosStockCritico(tenantID string) ([]ProductoStockCritico, error) {
	query := `
		SELECT p.id, p.nombre, p.sku,
			   i.stock_actual, i.stock_minimo,
			   COALESCE(s.nombre, '')
		FROM inventario_sede i
		JOIN productos p ON p.id = i.producto_id
		LEFT JOIN sedes s ON s.id = i.sede_id
		WHERE p.tenant_id = $1
		  AND i.stock_actual <= i.stock_minimo
		  AND p.activo = true AND p.eliminado = false
		ORDER BY (i.stock_actual - i.stock_minimo) ASC`

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener productos con stock critico: %w", err)
	}
	defer rows.Close()

	var productos []ProductoStockCritico
	for rows.Next() {
		var p ProductoStockCritico
		if err := rows.Scan(&p.ProductoID, &p.Nombre, &p.SKU, &p.StockActual, &p.StockMinimo, &p.SedeNombre); err != nil {
			return nil, fmt.Errorf("error al escanear producto stock critico: %w", err)
		}
		productos = append(productos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar productos stock critico: %w", err)
	}
	return productos, nil
}

// ObtenerProductosSinMovimiento devuelve los productos sin movimientos de inventario
// en los ultimos 30 dias
func (r *DashboardRepositorio) ObtenerProductosSinMovimiento(tenantID string) ([]ProductoSinMovimiento, error) {
	query := `
		SELECT p.id, p.nombre, p.sku,
			   COALESCE(i.stock_actual, 0),
			   MAX(m.created_at),
			   COALESCE(EXTRACT(DAY FROM NOW() - MAX(m.created_at))::int, 999)
		FROM productos p
		LEFT JOIN inventario_sede i ON i.producto_id = p.id
		LEFT JOIN movimientos_inventario m ON m.producto_id = p.id
		WHERE p.tenant_id = $1
		  AND p.activo = true AND p.eliminado = false
		GROUP BY p.id, p.nombre, p.sku, i.stock_actual
		HAVING MAX(m.created_at) IS NULL
		   OR MAX(m.created_at) < NOW() - INTERVAL '30 days'
		ORDER BY MAX(m.created_at) ASC NULLS FIRST`

	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener productos sin movimiento: %w", err)
	}
	defer rows.Close()

	var productos []ProductoSinMovimiento
	for rows.Next() {
		var p ProductoSinMovimiento
		if err := rows.Scan(
			&p.ProductoID, &p.Nombre, &p.SKU,
			&p.StockActual, &p.UltimoMovimiento, &p.DiasInactivo,
		); err != nil {
			return nil, fmt.Errorf("error al escanear producto sin movimiento: %w", err)
		}
		productos = append(productos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar productos sin movimiento: %w", err)
	}
	return productos, nil
}

// ObtenerClientesTop devuelve los clientes con mayor volumen total de compras
func (r *DashboardRepositorio) ObtenerClientesTop(tenantID string, limite int) ([]ClienteTop, error) {
	query := `
		SELECT c.id, c.nombre, c.correo,
			   COALESCE(SUM(v.total), 0) AS total_compras,
			   COUNT(v.id) AS num_compras
		FROM clientes c
		LEFT JOIN ventas v ON v.cliente_id = c.id AND v.estado = 'completada'
		WHERE c.tenant_id = $1 AND c.eliminado = false
		GROUP BY c.id, c.nombre, c.correo
		HAVING COUNT(v.id) > 0
		ORDER BY total_compras DESC
		LIMIT $2`

	rows, err := r.db.Query(query, tenantID, limite)
	if err != nil {
		return nil, fmt.Errorf("error al obtener clientes top: %w", err)
	}
	defer rows.Close()

	var clientes []ClienteTop
	for rows.Next() {
		var c ClienteTop
		if err := rows.Scan(&c.ClienteID, &c.Nombre, &c.Correo, &c.TotalCompras, &c.NumCompras); err != nil {
			return nil, fmt.Errorf("error al escanear cliente top: %w", err)
		}
		clientes = append(clientes, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar clientes top: %w", err)
	}
	return clientes, nil
}

// ObtenerNuevosVsRecurrentes compara la cantidad de clientes nuevos vs recurrentes
// en un periodo. Un cliente es recurrente si tiene compras previas al periodo.
func (r *DashboardRepositorio) ObtenerNuevosVsRecurrentes(tenantID string, fechaInicio, fechaFin time.Time) (*NuevosVsRecurrentes, error) {
	query := `
		SELECT
			COUNT(DISTINCT CASE
				WHEN c.created_at >= $2 AND c.created_at <= $3 THEN c.id
			END) AS nuevos,
			COUNT(DISTINCT CASE
				WHEN c.created_at < $2 THEN c.id
			END) AS recurrentes
		FROM ventas v
		JOIN clientes c ON c.id = v.cliente_id
		WHERE v.tenant_id = $1
		  AND v.fecha_venta >= $2 AND v.fecha_venta <= $3
		  AND v.estado = 'completada'
		  AND v.cliente_id IS NOT NULL`

	resultado := &NuevosVsRecurrentes{}
	err := r.db.QueryRow(query, tenantID, fechaInicio, fechaFin).Scan(
		&resultado.Nuevos,
		&resultado.Recurrentes,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener nuevos vs recurrentes: %w", err)
	}
	return resultado, nil
}

// ObtenerPedidosResumen devuelve un conteo de pedidos agrupados por estado
func (r *DashboardRepositorio) ObtenerPedidosResumen(tenantID string, sedeID *int) (*ResumenPedidos, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN estado = 'pendiente' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'en_preparacion' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'listo' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'entregado' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN estado = 'cancelado' THEN 1 ELSE 0 END), 0),
			COUNT(*)
		FROM pedidos
		WHERE tenant_id = $1`
	args := []interface{}{tenantID}

	if sedeID != nil {
		query += " AND sede_id = $2"
		args = append(args, *sedeID)
	}

	resumen := &ResumenPedidos{}
	err := r.db.QueryRow(query, args...).Scan(
		&resumen.Pendientes,
		&resumen.EnPreparacion,
		&resumen.Listos,
		&resumen.Entregados,
		&resumen.Cancelados,
		&resumen.Total,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener resumen de pedidos: %w", err)
	}
	return resumen, nil
}

// ObtenerComparativa compara dos periodos de tiempo en terminos de ventas
func (r *DashboardRepositorio) ObtenerComparativa(tenantID string, inicioActual, finActual, inicioAnterior, finAnterior time.Time) (*Comparativa, error) {
	// Consulta parametrizada que extrae resumen de ventas para un periodo dado
	resumenQuery := `
		SELECT COALESCE(SUM(total), 0),
			   COUNT(*),
			   COALESCE(AVG(total), 0)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'`

	comp := &Comparativa{}

	// Periodo actual
	err := r.db.QueryRow(resumenQuery, tenantID, inicioActual, finActual).Scan(
		&comp.PeriodoActual.Ventas,
		&comp.PeriodoActual.NumeroVentas,
		&comp.PeriodoActual.TicketPromedio,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener comparativa periodo actual: %w", err)
	}
	comp.PeriodoActual.FechaInicio = inicioActual.Format("2006-01-02")
	comp.PeriodoActual.FechaFin = finActual.Format("2006-01-02")

	// Periodo anterior
	err = r.db.QueryRow(resumenQuery, tenantID, inicioAnterior, finAnterior).Scan(
		&comp.PeriodoAnterior.Ventas,
		&comp.PeriodoAnterior.NumeroVentas,
		&comp.PeriodoAnterior.TicketPromedio,
	)
	if err != nil {
		return nil, fmt.Errorf("error al obtener comparativa periodo anterior: %w", err)
	}
	comp.PeriodoAnterior.FechaInicio = inicioAnterior.Format("2006-01-02")
	comp.PeriodoAnterior.FechaFin = finAnterior.Format("2006-01-02")

	// Calcular variaciones porcentuales
	if comp.PeriodoAnterior.Ventas > 0 {
		comp.VariacionVentas = ((comp.PeriodoActual.Ventas - comp.PeriodoAnterior.Ventas) / comp.PeriodoAnterior.Ventas) * 100
	}
	if comp.PeriodoAnterior.TicketPromedio > 0 {
		comp.VariacionTicket = ((comp.PeriodoActual.TicketPromedio - comp.PeriodoAnterior.TicketPromedio) / comp.PeriodoAnterior.TicketPromedio) * 100
	}

	return comp, nil
}

// ObtenerMapaCalorVentas devuelve un mapa de calor de ventas por dia de semana y hora.
// Utiliza EXTRACT(dow) para el dia (0=Domingo) y EXTRACT(hour) para la hora.
func (r *DashboardRepositorio) ObtenerMapaCalorVentas(tenantID string, fechaInicio, fechaFin time.Time) ([]PuntoMapaCalor, error) {
	query := `
		SELECT EXTRACT(DOW FROM fecha_venta)::int AS dia_semana,
			   EXTRACT(HOUR FROM fecha_venta)::int AS hora,
			   COALESCE(SUM(total), 0),
			   COUNT(*)
		FROM ventas
		WHERE tenant_id = $1
		  AND fecha_venta >= $2 AND fecha_venta <= $3
		  AND estado = 'completada'
		GROUP BY EXTRACT(DOW FROM fecha_venta), EXTRACT(HOUR FROM fecha_venta)
		ORDER BY dia_semana, hora`

	rows, err := r.db.Query(query, tenantID, fechaInicio, fechaFin)
	if err != nil {
		return nil, fmt.Errorf("error al obtener mapa de calor: %w", err)
	}
	defer rows.Close()

	var puntos []PuntoMapaCalor
	for rows.Next() {
		var p PuntoMapaCalor
		if err := rows.Scan(&p.DiaSemana, &p.Hora, &p.Total, &p.Cant); err != nil {
			return nil, fmt.Errorf("error al escanear punto mapa de calor: %w", err)
		}
		puntos = append(puntos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar mapa de calor: %w", err)
	}
	return puntos, nil
}
