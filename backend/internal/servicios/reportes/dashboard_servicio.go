// Paquete reportes contiene los servicios para el dashboard y reportes
// tanto de tenants individuales como de la plataforma global.
package reportes

import (
	"database/sql"
	"time"

	"github.com/shopflow/backend/internal/config"
	repositorios "github.com/shopflow/backend/internal/repositorios/reportes"
)

// DashboardServicio encapsula la logica de negocio del dashboard de tenant.
// Agrega calculo automatico de periodos y delegacion al repositorio.
type DashboardServicio struct {
	db   *sql.DB
	cfg  *config.Config
	repo *repositorios.DashboardRepositorio
}

// NuevoDashboardServicio crea una nueva instancia de DashboardServicio
func NuevoDashboardServicio(db *sql.DB, cfg *config.Config) *DashboardServicio {
	return &DashboardServicio{
		db:   db,
		cfg:  cfg,
		repo: repositorios.NuevoDashboardRepositorio(db),
	}
}

// ObtenerResumen devuelve las metricas principales del dashboard.
// Si no se proporcionan fechas, usa el periodo del mes actual.
func (s *DashboardServicio) ObtenerResumen(tenantID string, sedeID *int, fechaInicio, fechaFin *time.Time) (*repositorios.ResumenDashboard, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerResumen(tenantID, sedeID, inicio, fin)
}

// ObtenerVentasGrafico devuelve los datos para el grafico de ventas
func (s *DashboardServicio) ObtenerVentasGrafico(tenantID string, sedeID *int, fechaInicio, fechaFin *time.Time) ([]repositorios.PuntoVentaGrafico, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerVentasGrafico(tenantID, sedeID, inicio, fin)
}

// ObtenerVentasPorHora devuelve las ventas agrupadas por hora
func (s *DashboardServicio) ObtenerVentasPorHora(tenantID string, sedeID *int, fechaInicio, fechaFin *time.Time) ([]repositorios.VentaPorHora, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerVentasPorHora(tenantID, sedeID, inicio, fin)
}

// ObtenerVentasPorMetodoPago devuelve las ventas agrupadas por metodo de pago
func (s *DashboardServicio) ObtenerVentasPorMetodoPago(tenantID string, fechaInicio, fechaFin *time.Time) ([]repositorios.VentaPorMetodoPago, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerVentasPorMetodoPago(tenantID, inicio, fin)
}

// ObtenerVentasPorCategoria devuelve las ventas agrupadas por categoria
func (s *DashboardServicio) ObtenerVentasPorCategoria(tenantID string, fechaInicio, fechaFin *time.Time) ([]repositorios.VentaPorCategoria, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerVentasPorCategoria(tenantID, inicio, fin)
}

// ObtenerProductosMasVendidos devuelve los productos mas vendidos del periodo.
// Si limite es 0, usa 10 por defecto.
func (s *DashboardServicio) ObtenerProductosMasVendidos(tenantID string, limite int, fechaInicio, fechaFin *time.Time) ([]repositorios.ProductoMasVendido, error) {
	if limite <= 0 {
		limite = 10
	}
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerProductosMasVendidos(tenantID, limite, inicio, fin)
}

// ObtenerProductosStockCritico devuelve los productos con stock critico
func (s *DashboardServicio) ObtenerProductosStockCritico(tenantID string) ([]repositorios.ProductoStockCritico, error) {
	return s.repo.ObtenerProductosStockCritico(tenantID)
}

// ObtenerProductosSinMovimiento devuelve los productos sin movimiento reciente
func (s *DashboardServicio) ObtenerProductosSinMovimiento(tenantID string) ([]repositorios.ProductoSinMovimiento, error) {
	return s.repo.ObtenerProductosSinMovimiento(tenantID)
}

// ObtenerClientesTop devuelve los mejores clientes.
// Si limite es 0, usa 10 por defecto.
func (s *DashboardServicio) ObtenerClientesTop(tenantID string, limite int) ([]repositorios.ClienteTop, error) {
	if limite <= 0 {
		limite = 10
	}
	return s.repo.ObtenerClientesTop(tenantID, limite)
}

// ObtenerNuevosVsRecurrentes compara clientes nuevos vs recurrentes
func (s *DashboardServicio) ObtenerNuevosVsRecurrentes(tenantID string, fechaInicio, fechaFin *time.Time) (*repositorios.NuevosVsRecurrentes, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerNuevosVsRecurrentes(tenantID, inicio, fin)
}

// ObtenerPedidosResumen devuelve el conteo de pedidos por estado
func (s *DashboardServicio) ObtenerPedidosResumen(tenantID string, sedeID *int) (*repositorios.ResumenPedidos, error) {
	return s.repo.ObtenerPedidosResumen(tenantID, sedeID)
}

// ObtenerComparativa compara el periodo actual con el anterior.
// Si no se proporcionan fechas, compara el mes actual con el mes anterior.
func (s *DashboardServicio) ObtenerComparativa(tenantID string, fechaInicio, fechaFin *time.Time) (*repositorios.Comparativa, error) {
	inicioActual, finActual := obtenerFechasPeriodo(fechaInicio, fechaFin)

	// Calcular el periodo anterior con la misma duracion
	duracion := finActual.Sub(inicioActual)
	inicioAnterior := inicioActual.Add(-duracion)
	finAnterior := inicioActual

	return s.repo.ObtenerComparativa(tenantID, inicioActual, finActual, inicioAnterior, finAnterior)
}

// ObtenerMapaCalorVentas devuelve el mapa de calor de ventas por dia/hora
func (s *DashboardServicio) ObtenerMapaCalorVentas(tenantID string, fechaInicio, fechaFin *time.Time) ([]repositorios.PuntoMapaCalor, error) {
	inicio, fin := obtenerFechasPeriodo(fechaInicio, fechaFin)
	return s.repo.ObtenerMapaCalorVentas(tenantID, inicio, fin)
}

// obtenerFechasPeriodo devuelve fechas de inicio y fin.
// Si los punteros son nil, retorna el primer y ultimo dia del mes actual.
func obtenerFechasPeriodo(fechaInicio, fechaFin *time.Time) (time.Time, time.Time) {
	ahora := time.Now()

	var inicio time.Time
	if fechaInicio != nil {
		inicio = *fechaInicio
	} else {
		// Primer dia del mes actual a las 00:00:00
		inicio = time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, ahora.Location())
	}

	var fin time.Time
	if fechaFin != nil {
		fin = *fechaFin
	} else {
		// Ultimo instante del dia actual
		fin = time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 0, ahora.Location())
	}

	return inicio, fin
}
