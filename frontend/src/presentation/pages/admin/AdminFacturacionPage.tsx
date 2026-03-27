import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  FileText,
  DollarSign,
  CheckCircle2,
  Clock,
  AlertCircle,
  XCircle,
} from 'lucide-react';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { SearchInput, Pagination, EmptyState, Select, StatCard } from '@/presentation/components/ui/index';
import { superadminRepository } from '@/infrastructure/repositories/superadminRepository';
import { formatCurrency, formatDate } from '@/shared/helpers';
import type { FacturaEstado } from '@/core/entities/superadmin';

// ═══════════════════════════════════════════════════════════
// Admin Facturación Page — Platform invoice management
// ═══════════════════════════════════════════════════════════

const estadoConfig: Record<FacturaEstado, { label: string; variant: 'success' | 'warning' | 'danger' | 'default'; icon: React.ReactNode }> = {
  pendiente: { label: 'Pendiente', variant: 'warning', icon: <Clock className="h-3.5 w-3.5" /> },
  pagada: { label: 'Pagada', variant: 'success', icon: <CheckCircle2 className="h-3.5 w-3.5" /> },
  vencida: { label: 'Vencida', variant: 'danger', icon: <AlertCircle className="h-3.5 w-3.5" /> },
  cancelada: { label: 'Cancelada', variant: 'default', icon: <XCircle className="h-3.5 w-3.5" /> },
};

export function AdminFacturacionPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [filterEstado, setFilterEstado] = useState('');

  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'facturacion', page, search, filterEstado],
    queryFn: () =>
      superadminRepository.facturacion.list({
        page,
        per_page: 15,
        search,
        estado: filterEstado || undefined,
      }),
  });

  const markPaidMutation = useMutation({
    mutationFn: (id: number) => superadminRepository.facturacion.markPaid(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'facturacion'] });
    },
  });

  const facturas = data?.items ?? [];
  const totalPages = data?.total_pages ?? 1;
  const total = data?.total ?? 0;

  // Quick stats
  const pendientes = facturas.filter((f) => f.estado === 'pendiente');
  const totalPendiente = pendientes.reduce((sum, f) => sum + f.monto, 0);

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Facturación</h1>
        <p className="text-sm text-surface-500 mt-1">
          Control de facturas de la plataforma <span className="inline-flex items-center gap-1 ml-1 text-xs font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">{total} facturas</span>
        </p>
      </div>

      {/* Quick Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <StatCard
          title="Total Facturas"
          value={String(total)}
          icon={<FileText className="h-5 w-5" />}
          iconColor="bg-blue-50 text-blue-600"
        />
        <StatCard
          title="Pendientes"
          value={String(pendientes.length)}
          change={pendientes.length > 0 ? 'Requieren atención' : 'Todo al día'}
          changeType={pendientes.length > 0 ? 'negative' : 'positive'}
          icon={<Clock className="h-5 w-5" />}
          iconColor="bg-amber-50 text-amber-600"
        />
        <StatCard
          title="Monto Pendiente"
          value={formatCurrency(totalPendiente)}
          icon={<DollarSign className="h-5 w-5" />}
          iconColor="bg-emerald-50 text-emerald-600"
        />
      </div>

      {/* Filters */}
      <Card padding="sm">
        <div className="flex flex-col sm:flex-row gap-3">
          <SearchInput
            value={search}
            onChange={(v) => { setSearch(v); setPage(1); }}
            placeholder="Buscar por número de factura, tenant..."
            className="flex-1"
          />
          <Select
            value={filterEstado}
            onChange={(e) => { setFilterEstado(e.target.value); setPage(1); }}
            options={[
              { value: 'pendiente', label: 'Pendientes' },
              { value: 'pagada', label: 'Pagadas' },
              { value: 'vencida', label: 'Vencidas' },
              { value: 'cancelada', label: 'Canceladas' },
            ]}
            placeholder="Todos los estados"
            className="w-44"
          />
        </div>
      </Card>

      {/* Table */}
      <Card padding="none">
        {isLoading ? (
          <div className="p-6 space-y-3">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-14 bg-surface-100 rounded-xl animate-pulse" />
            ))}
          </div>
        ) : facturas.length === 0 ? (
          <EmptyState
            icon={<FileText className="h-8 w-8" />}
            title="Sin facturas"
            description="No se encontraron facturas con los filtros actuales"
          />
        ) : (
          <>
            {/* Desktop table */}
            <div className="hidden md:block overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-surface-100">
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Factura
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Concepto
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Monto
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Estado
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Fecha
                    </th>
                    <th className="text-right text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Acciones
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-surface-100">
                  {facturas.map((factura) => {
                    const config = estadoConfig[factura.estado];
                    return (
                      <tr key={factura.id} className="hover:bg-surface-50 transition-colors">
                        <td className="px-6 py-4">
                          <div>
                            <p className="text-sm font-semibold text-surface-900 font-mono">
                              {factura.numero_factura}
                            </p>
                            <p className="text-xs text-surface-500">
                              Tenant: {factura.tenant_nombre ?? factura.tenant_id.slice(0, 8)}
                            </p>
                          </div>
                        </td>
                        <td className="px-6 py-4">
                          <p className="text-sm text-surface-700 max-w-48 truncate">
                            {factura.concepto}
                          </p>
                        </td>
                        <td className="px-6 py-4">
                          <p className="text-sm font-semibold text-surface-900">
                            {formatCurrency(factura.monto)}
                          </p>
                        </td>
                        <td className="px-6 py-4">
                          <Badge variant={config.variant}>
                            <span className="flex items-center gap-1">
                              {config.icon}
                              {config.label}
                            </span>
                          </Badge>
                        </td>
                        <td className="px-6 py-4">
                          <div>
                            <p className="text-sm text-surface-600">
                              {formatDate(factura.fecha_emision)}
                            </p>
                            <p className="text-xs text-surface-400">
                              Vence: {formatDate(factura.fecha_vencimiento)}
                            </p>
                          </div>
                        </td>
                        <td className="px-6 py-4 text-right">
                          {factura.estado === 'pendiente' || factura.estado === 'vencida' ? (
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => {
                                if (confirm('¿Marcar esta factura como pagada?')) {
                                  markPaidMutation.mutate(factura.id);
                                }
                              }}
                              isLoading={markPaidMutation.isPending}
                            >
                              <CheckCircle2 className="h-3.5 w-3.5 mr-1 text-emerald-500" />
                              Pagada
                            </Button>
                          ) : factura.estado === 'pagada' && factura.fecha_pago ? (
                            <span className="text-xs text-emerald-600">
                              Pagada: {formatDate(factura.fecha_pago)}
                            </span>
                          ) : (
                            <span className="text-xs text-surface-400">—</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>

            {/* Mobile cards */}
            <div className="md:hidden p-4 space-y-3">
              {facturas.map((factura) => {
                const config = estadoConfig[factura.estado];
                return (
                  <div
                    key={factura.id}
                    className="p-4 rounded-xl border border-surface-100 space-y-3"
                  >
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="text-sm font-semibold text-surface-900 font-mono">
                          {factura.numero_factura}
                        </p>
                        <p className="text-xs text-surface-500 mt-0.5">
                          {factura.concepto}
                        </p>
                      </div>
                      <Badge variant={config.variant}>{config.label}</Badge>
                    </div>
                    <div className="flex items-center justify-between">
                      <span className="text-lg font-bold text-surface-900">
                        {formatCurrency(factura.monto)}
                      </span>
                      {(factura.estado === 'pendiente' || factura.estado === 'vencida') && (
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => markPaidMutation.mutate(factura.id)}
                          isLoading={markPaidMutation.isPending}
                        >
                          Marcar Pagada
                        </Button>
                      )}
                    </div>
                    <p className="text-xs text-surface-400">
                      Emitida: {formatDate(factura.fecha_emision)} · Vence: {formatDate(factura.fecha_vencimiento)}
                    </p>
                  </div>
                );
              })}
            </div>

            <Pagination
              page={page}
              totalPages={totalPages}
              onPageChange={setPage}
              total={total}
            />
          </>
        )}
      </Card>
    </div>
  );
}
