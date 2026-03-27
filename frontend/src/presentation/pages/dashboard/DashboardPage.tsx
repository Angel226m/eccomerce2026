import { useQuery } from '@tanstack/react-query';
import {
  DollarSign,
  ShoppingBag,
  TrendingUp,
  Users,
  Package,
  AlertTriangle,
  ArrowUpRight,
  ArrowDownRight,
} from 'lucide-react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  BarChart,
  Bar,
} from 'recharts';
import { Card, CardHeader } from '@/presentation/components/ui/Card';
import { StatCard } from '@/presentation/components/ui/index';
import { dashboardRepository } from '@/infrastructure/repositories/dashboardRepository';
import { formatCurrency, formatNumber } from '@/shared/helpers';
import type { VentaPorCategoria, ProductoMasVendido, ClienteTop } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Dashboard Page — Main analytics view
// ═══════════════════════════════════════════════════════════

const CHART_COLORS = ['#3b82f6', '#0ea5e9', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'];

export function DashboardPage() {
  const { data: resumen, isLoading: loadingResumen } = useQuery({
    queryKey: ['dashboard', 'resumen'],
    queryFn: () => dashboardRepository.resumen(),
  });

  const { data: comparativa } = useQuery({
    queryKey: ['dashboard', 'comparativa'],
    queryFn: () => dashboardRepository.comparativa(),
  });

  const { data: ventasGrafico } = useQuery({
    queryKey: ['dashboard', 'ventas-grafico'],
    queryFn: () => dashboardRepository.ventasGrafico(),
  });

  const { data: ventasPorCategoria } = useQuery({
    queryKey: ['dashboard', 'ventas-por-categoria'],
    queryFn: () => dashboardRepository.ventasPorCategoria(),
  });

  const { data: productosMasVendidos } = useQuery({
    queryKey: ['dashboard', 'productos-mas-vendidos'],
    queryFn: () => dashboardRepository.productosMasVendidos({ limit: 5 }),
  });

  const { data: ventasPorHora } = useQuery({
    queryKey: ['dashboard', 'ventas-por-hora'],
    queryFn: () => dashboardRepository.ventasPorHora(),
  });

  const { data: clientesTop } = useQuery({
    queryKey: ['dashboard', 'clientes-top'],
    queryFn: () => dashboardRepository.clientesTop({ limit: 5 }),
  });

  const variacionVentas = comparativa?.variacion_ventas ?? 0;
  const variacionTx = comparativa?.variacion_transacciones ?? 0;
  const variacionTicket = comparativa?.variacion_ticket ?? 0;

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Dashboard</h1>
          <p className="text-surface-500 mt-1 text-sm">
            Resumen general de tu negocio
          </p>
        </div>
        <div className="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-full bg-success-50 border border-emerald-100">
          <span className="h-2 w-2 rounded-full bg-emerald-500 animate-pulse-soft" />
          <span className="text-xs font-semibold text-emerald-700">Tienda activa</span>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {loadingResumen ? (
          Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="h-[120px] bg-white rounded-2xl border border-surface-200 animate-pulse-soft" />
          ))
        ) : (
          <>
            <StatCard
              title="Ventas Totales"
              value={formatCurrency(resumen?.total_ventas ?? 0)}
              change={`${variacionVentas >= 0 ? '+' : ''}${variacionVentas.toFixed(1)}% vs periodo anterior`}
              changeType={variacionVentas >= 0 ? 'positive' : 'negative'}
              icon={<DollarSign className="h-5 w-5" />}
              iconColor="bg-success-50 text-success-600"
            />
            <StatCard
              title="Transacciones"
              value={formatNumber(resumen?.total_transacciones ?? 0)}
              change={`${variacionTx >= 0 ? '+' : ''}${variacionTx.toFixed(1)}% vs periodo anterior`}
              changeType={variacionTx >= 0 ? 'positive' : 'negative'}
              icon={<ShoppingBag className="h-5 w-5" />}
              iconColor="bg-primary-50 text-primary-600"
            />
            <StatCard
              title="Ticket Promedio"
              value={formatCurrency(resumen?.ticket_promedio ?? 0)}
              change={`${variacionTicket >= 0 ? '+' : ''}${variacionTicket.toFixed(1)}% vs periodo anterior`}
              changeType={variacionTicket >= 0 ? 'positive' : 'negative'}
              icon={<TrendingUp className="h-5 w-5" />}
              iconColor="bg-accent-50 text-accent-600"
            />
            <StatCard
              title="Clientes"
              value={formatNumber(resumen?.total_clientes ?? 0)}
              icon={<Users className="h-5 w-5" />}
              iconColor="bg-warning-50 text-warning-600"
            />
          </>
        )}
      </div>

      {/* Charts Row 1 */}
      <div className="grid grid-cols-1 xl:grid-cols-3 gap-4 lg:gap-6">
        {/* Sales chart — 2 cols */}
        <Card className="xl:col-span-2" padding="none">
          <div className="p-5 lg:p-6">
            <CardHeader title="Ventas por Día" subtitle="Últimos 30 días" />
          </div>
          <div className="h-[300px] px-2 pb-4">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={ventasGrafico ?? []}>
                <defs>
                  <linearGradient id="colorVentas" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.2} />
                    <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" vertical={false} />
                <XAxis
                  dataKey="fecha"
                  tick={{ fontSize: 11, fill: '#94a3b8' }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(v: string) => {
                    const d = new Date(v);
                    return `${d.getDate()}/${d.getMonth() + 1}`;
                  }}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: '#94a3b8' }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(v: number) => `S/${v >= 1000 ? `${(v / 1000).toFixed(0)}k` : v}`}
                />
                <Tooltip
                  contentStyle={{
                    borderRadius: '12px',
                    border: '1px solid #e2e8f0',
                    boxShadow: '0 4px 16px rgba(0,0,0,0.08)',
                    fontSize: '13px',
                  }}
                  formatter={(value: number) => [formatCurrency(value), 'Ventas']}
                  labelFormatter={(label: string) => new Date(label).toLocaleDateString('es-PE')}
                />
                <Area
                  type="monotone"
                  dataKey="total"
                  stroke="#3b82f6"
                  strokeWidth={2.5}
                  fillOpacity={1}
                  fill="url(#colorVentas)"
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </Card>

        {/* Sales by category — 1 col */}
        <Card padding="none">
          <div className="p-5 lg:p-6">
            <CardHeader title="Ventas por Categoría" />
          </div>
          <div className="h-[240px] px-4">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={ventasPorCategoria ?? []}
                  cx="50%"
                  cy="50%"
                  innerRadius={55}
                  outerRadius={90}
                  paddingAngle={4}
                  dataKey="total"
                  nameKey="nombre"
                >
                  {(ventasPorCategoria ?? ([] as VentaPorCategoria[])).map((_, index) => (
                    <Cell key={index} fill={CHART_COLORS[index % CHART_COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip
                  contentStyle={{ borderRadius: '12px', border: '1px solid #e2e8f0', fontSize: '13px' }}
                  formatter={(value: number) => [formatCurrency(value), 'Total']}
                />
              </PieChart>
            </ResponsiveContainer>
          </div>
          {/* Legend */}
          <div className="px-5 pb-5 space-y-2">
            {(ventasPorCategoria ?? ([] as VentaPorCategoria[])).slice(0, 4).map((cat, i) => (
              <div key={cat.categoria_id} className="flex items-center justify-between text-sm">
                <div className="flex items-center gap-2">
                  <span
                    className="h-2.5 w-2.5 rounded-full"
                    style={{ backgroundColor: CHART_COLORS[i % CHART_COLORS.length] }}
                  />
                  <span className="text-surface-600 truncate">{cat.nombre}</span>
                </div>
                <span className="font-medium text-surface-900">{cat.porcentaje.toFixed(1)}%</span>
              </div>
            ))}
          </div>
        </Card>
      </div>

      {/* Charts Row 2 */}
      <div className="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-4 lg:gap-6">
        {/* Sales by hour */}
        <Card padding="none">
          <div className="p-5 lg:p-6">
            <CardHeader title="Ventas por Hora" subtitle="Patrón horario de ventas" />
          </div>
          <div className="h-[250px] px-2 pb-4">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={ventasPorHora ?? []}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" vertical={false} />
                <XAxis
                  dataKey="hora"
                  tick={{ fontSize: 11, fill: '#94a3b8' }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(v: number) => `${v}h`}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: '#94a3b8' }}
                  axisLine={false}
                  tickLine={false}
                />
                <Tooltip
                  contentStyle={{ borderRadius: '12px', border: '1px solid #e2e8f0', fontSize: '13px' }}
                  formatter={(value: number) => [formatCurrency(value), 'Total']}
                  labelFormatter={(label: number) => `${label}:00 - ${label}:59`}
                />
                <Bar dataKey="total" fill="#0ea5e9" radius={[6, 6, 0, 0]} barSize={20} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </Card>

        {/* Top Products */}
        <Card padding="none">
          <div className="p-5 lg:p-6 border-b border-surface-100">
            <CardHeader
              title="Productos Más Vendidos"
              icon={<Package className="h-5 w-5" />}
            />
          </div>
          <div className="divide-y divide-surface-50">
            {(productosMasVendidos ?? ([] as ProductoMasVendido[])).map((prod, i) => (
              <div key={prod.producto_id} className="flex items-center gap-4 px-5 py-3.5 hover:bg-surface-50/50 transition-colors">
                <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-surface-100 text-sm font-bold text-surface-500">
                  {i + 1}
                </span>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-surface-900 truncate">{prod.nombre}</p>
                  <p className="text-xs text-surface-500">{formatNumber(prod.cantidad_total)} unidades</p>
                </div>
                <span className="text-sm font-semibold text-surface-900">
                  {formatCurrency(prod.total_vendido)}
                </span>
              </div>
            ))}
            {(!productosMasVendidos || productosMasVendidos.length === 0) && (
              <div className="py-10 text-center text-sm text-surface-400">
                Sin datos disponibles
              </div>
            )}
          </div>
        </Card>

        {/* Top Customers */}
        <Card padding="none">
          <div className="p-5 lg:p-6 border-b border-surface-100">
            <CardHeader
              title="Mejores Clientes"
              icon={<Users className="h-5 w-5" />}
            />
          </div>
          <div className="divide-y divide-surface-50">
            {(clientesTop ?? ([] as ClienteTop[])).map((client) => (
              <div key={client.cliente_id} className="flex items-center gap-4 px-5 py-3.5 hover:bg-surface-50/50 transition-colors">
                <div className="flex h-9 w-9 items-center justify-center rounded-full gradient-primary text-white text-xs font-bold shrink-0">
                  {client.nombre.charAt(0)}
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-surface-900 truncate">{client.nombre}</p>
                  <p className="text-xs text-surface-500">{client.cantidad_compras} compras</p>
                </div>
                <div className="text-right">
                  <p className="text-sm font-semibold text-surface-900">
                    {formatCurrency(client.total_compras)}
                  </p>
                </div>
              </div>
            ))}
            {(!clientesTop || clientesTop.length === 0) && (
              <div className="py-10 text-center text-sm text-surface-400">
                Sin datos disponibles
              </div>
            )}
          </div>
        </Card>
      </div>

      {/* Quick alerts */}
      <Card>
        <CardHeader
          title="Alertas Rápidas"
          icon={<AlertTriangle className="h-5 w-5 text-warning-500" />}
        />
        <div className="mt-4 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          <div className="flex items-center gap-3 p-3 rounded-xl bg-warning-50 border border-warning-500/10">
            <ArrowDownRight className="h-5 w-5 text-warning-600 shrink-0" />
            <div>
              <p className="text-sm font-medium text-warning-800">Stock Bajo</p>
              <p className="text-xs text-warning-600">Revisa productos con stock crítico</p>
            </div>
          </div>
          <div className="flex items-center gap-3 p-3 rounded-xl bg-primary-50 border border-primary-500/10">
            <ArrowUpRight className="h-5 w-5 text-primary-600 shrink-0" />
            <div>
              <p className="text-sm font-medium text-primary-800">Pedidos Pendientes</p>
              <p className="text-xs text-primary-600">Hay pedidos esperando confirmación</p>
            </div>
          </div>
          <div className="flex items-center gap-3 p-3 rounded-xl bg-success-50 border border-success-500/10">
            <TrendingUp className="h-5 w-5 text-success-600 shrink-0" />
            <div>
              <p className="text-sm font-medium text-success-700">Buen Rendimiento</p>
              <p className="text-xs text-success-600">Las ventas están por encima del promedio</p>
            </div>
          </div>
        </div>
      </Card>
    </div>
  );
}
