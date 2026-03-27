import { useQuery } from '@tanstack/react-query';
import {
  Building2,
  TrendingUp,
  DollarSign,
  Users,
  AlertTriangle,
  Clock,
  ArrowUpRight,
  Activity,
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
import { superadminRepository } from '@/infrastructure/repositories/superadminRepository';
import { formatCurrency, formatNumber } from '@/shared/helpers';

// ═══════════════════════════════════════════════════════════
// Admin Dashboard — Platform overview & metrics
// ═══════════════════════════════════════════════════════════

const CHART_COLORS = ['#3b82f6', '#0ea5e9', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'];

export function AdminDashboardPage() {
  const { data: resumen, isLoading } = useQuery({
    queryKey: ['admin', 'dashboard', 'resumen'],
    queryFn: () => superadminRepository.dashboard.resumen(),
  });

  const { data: ingresos } = useQuery({
    queryKey: ['admin', 'dashboard', 'ingresos'],
    queryFn: () => superadminRepository.dashboard.ingresos({ meses: 12 }),
  });

  const { data: tenantsPorPlan } = useQuery({
    queryKey: ['admin', 'dashboard', 'tenants-por-plan'],
    queryFn: () => superadminRepository.dashboard.tenantsPorPlan(),
  });

  const { data: crecimiento } = useQuery({
    queryKey: ['admin', 'dashboard', 'crecimiento'],
    queryFn: () => superadminRepository.dashboard.tenantsPorPeriodo({ meses: 12 }),
  });

  const { data: actividad } = useQuery({
    queryKey: ['admin', 'dashboard', 'actividad'],
    queryFn: () => superadminRepository.dashboard.actividadReciente(),
  });

  if (isLoading) {
    return (
      <div className="space-y-6 animate-pulse">
        <div className="h-8 w-48 bg-surface-200 rounded-lg" />
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="h-28 bg-surface-100 rounded-2xl" />
          ))}
        </div>
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <div className="h-80 bg-surface-100 rounded-2xl" />
          <div className="h-80 bg-surface-100 rounded-2xl" />
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Panel de Administración</h1>
          <p className="text-sm text-surface-500 mt-1">Vista general de la plataforma <span className="text-gradient font-semibold">ShopFlow</span></p>
        </div>
        <div className="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-full bg-primary-50 border border-primary-100">
          <span className="h-2 w-2 rounded-full bg-emerald-500 animate-pulse-soft" />
          <span className="text-xs font-semibold text-primary-700">Sistema activo</span>
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Tenants Activos"
          value={formatNumber(resumen?.tenants_activos ?? 0)}
          change={`${resumen?.tenants_total ?? 0} totales`}
          changeType="neutral"
          icon={<Building2 className="h-5 w-5" />}
          iconColor="bg-blue-50 text-blue-600"
        />
        <StatCard
          title="MRR"
          value={formatCurrency(resumen?.mrr ?? 0)}
          change={`ARR: ${formatCurrency(resumen?.arr ?? 0)}`}
          changeType="positive"
          icon={<DollarSign className="h-5 w-5" />}
          iconColor="bg-emerald-50 text-emerald-600"
        />
        <StatCard
          title="En Trial"
          value={formatNumber(resumen?.tenants_trial ?? 0)}
          change="Periodo de prueba"
          changeType="neutral"
          icon={<Clock className="h-5 w-5" />}
          iconColor="bg-amber-50 text-amber-600"
        />
        <StatCard
          title="Suspendidos"
          value={formatNumber(resumen?.tenants_suspendidos ?? 0)}
          change={`${resumen?.tenants_cancelados ?? 0} cancelados`}
          changeType={resumen?.tenants_suspendidos ? 'negative' : 'neutral'}
          icon={<AlertTriangle className="h-5 w-5" />}
          iconColor="bg-red-50 text-red-600"
        />
      </div>

      {/* Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Ingresos Chart */}
        <Card>
          <CardHeader
            title="Ingresos Mensuales"
            subtitle="Últimos 12 meses"
            icon={<TrendingUp className="h-5 w-5" />}
          />
          <div className="mt-4 h-64">
            {ingresos && ingresos.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={ingresos}>
                  <defs>
                    <linearGradient id="ingresoGrad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.2} />
                      <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" stroke="#f1f5f9" />
                  <XAxis
                    dataKey="fecha"
                    tick={{ fontSize: 11, fill: '#94a3b8' }}
                    tickFormatter={(v: string) => v.slice(5)}
                  />
                  <YAxis tick={{ fontSize: 11, fill: '#94a3b8' }} />
                  <Tooltip
                    contentStyle={{
                      borderRadius: '12px',
                      border: '1px solid #e2e8f0',
                      boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
                    }}
                    formatter={(value: number) => [formatCurrency(value), 'Ingresos']}
                  />
                  <Area
                    type="monotone"
                    dataKey="monto"
                    stroke="#3b82f6"
                    strokeWidth={2}
                    fill="url(#ingresoGrad)"
                  />
                </AreaChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex items-center justify-center h-full text-surface-400 text-sm">
                Sin datos de ingresos
              </div>
            )}
          </div>
        </Card>

        {/* Tenants por Plan */}
        <Card>
          <CardHeader
            title="Distribución por Plan"
            subtitle="Tenants activos por plan"
            icon={<Users className="h-5 w-5" />}
          />
          <div className="mt-4 h-64">
            {tenantsPorPlan && tenantsPorPlan.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={tenantsPorPlan}
                    cx="50%"
                    cy="50%"
                    innerRadius={55}
                    outerRadius={85}
                    paddingAngle={4}
                    dataKey="cantidad"
                    nameKey="plan"
                  >
                    {tenantsPorPlan.map((_entry, index) => (
                      <Cell key={index} fill={CHART_COLORS[index % CHART_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{
                      borderRadius: '12px',
                      border: '1px solid #e2e8f0',
                      boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
                    }}
                  />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex items-center justify-center h-full text-surface-400 text-sm">
                Sin datos disponibles
              </div>
            )}
            {/* Legend */}
            {tenantsPorPlan && tenantsPorPlan.length > 0 && (
              <div className="flex flex-wrap gap-3 justify-center mt-2">
                {tenantsPorPlan.map((item, index) => (
                  <div key={item.plan_id} className="flex items-center gap-1.5 text-xs text-surface-600">
                    <span
                      className="h-2.5 w-2.5 rounded-full"
                      style={{ backgroundColor: CHART_COLORS[index % CHART_COLORS.length] }}
                    />
                    {item.plan} ({item.cantidad})
                  </div>
                ))}
              </div>
            )}
          </div>
        </Card>
      </div>

      {/* Growth + Activity */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Crecimiento de Tenants */}
        <Card>
          <CardHeader
            title="Crecimiento de Tenants"
            subtitle="Nuevos tenants por mes"
            icon={<ArrowUpRight className="h-5 w-5" />}
          />
          <div className="mt-4 h-64">
            {crecimiento && crecimiento.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={crecimiento}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#f1f5f9" />
                  <XAxis
                    dataKey="fecha"
                    tick={{ fontSize: 11, fill: '#94a3b8' }}
                    tickFormatter={(v: string) => v.slice(5)}
                  />
                  <YAxis tick={{ fontSize: 11, fill: '#94a3b8' }} />
                  <Tooltip
                    contentStyle={{
                      borderRadius: '12px',
                      border: '1px solid #e2e8f0',
                      boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
                    }}
                  />
                  <Bar
                    dataKey="nuevos"
                    fill="#3b82f6"
                    radius={[6, 6, 0, 0]}
                    name="Nuevos"
                  />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex items-center justify-center h-full text-surface-400 text-sm">
                Sin datos de crecimiento
              </div>
            )}
          </div>
        </Card>

        {/* Actividad Reciente */}
        <Card>
          <CardHeader
            title="Actividad Reciente"
            subtitle="Últimos 7 días"
            icon={<Activity className="h-5 w-5" />}
          />
          <div className="mt-4">
            {actividad && actividad.length > 0 ? (
              <div className="space-y-3">
                {actividad.map((item, index) => (
                  <div
                    key={index}
                    className="flex items-center justify-between px-4 py-3 rounded-xl bg-surface-50 hover:bg-surface-100 transition-colors"
                  >
                    <div className="flex items-center gap-3">
                      <div className="h-8 w-8 rounded-xl bg-gradient-to-br from-primary-500 to-accent-500 text-white flex items-center justify-center shadow-sm">
                        <Building2 className="h-4 w-4" />
                      </div>
                      <div>
                        <p className="text-sm font-medium text-surface-900">
                          {item.fecha}
                        </p>
                        <p className="text-xs text-surface-500">
                          {item.nuevos} nuevos registros
                        </p>
                      </div>
                    </div>
                    <span className="text-sm font-semibold text-surface-900">
                      {formatNumber(item.total)} total
                    </span>
                  </div>
                ))}
              </div>
            ) : (
              <div className="flex flex-col items-center justify-center py-12 text-surface-300">
                <div className="h-14 w-14 rounded-2xl bg-surface-50 flex items-center justify-center mb-3">
                  <Activity className="h-7 w-7" />
                </div>
                <p className="text-sm font-medium">Sin actividad reciente</p>
              </div>
            )}
          </div>
        </Card>
      </div>
    </div>
  );
}
