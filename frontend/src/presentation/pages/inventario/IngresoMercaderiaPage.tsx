import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PackagePlus,
  Plus,
  Eye,
  Truck,
  CheckCircle2,
  Clock,
  AlertTriangle,
  Package,
  FileText,
  Download,
  XCircle,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { SearchInput, Pagination, Select } from '@/presentation/components/ui/index';
import { DataTable, type Column } from '@/presentation/components/ui/DataTable';
import { ingresoMercaderiaRepository } from '@/infrastructure/repositories/operationsRepository';
import { cn, formatCurrency, formatDate, debounce } from '@/shared/helpers';
import type { IngresoMercaderia } from '@/core/entities/personal';

// ═══════════════════════════════════════════════════════════
// Ingreso Mercadería Page — Merchandise receipt management
// ═══════════════════════════════════════════════════════════

const ESTADO_CONFIG: Record<string, { label: string; color: string; icon: React.ReactNode; bg: string }> = {
  PENDIENTE: { label: 'Pendiente', color: 'text-amber-700 bg-amber-50 border-amber-200', icon: <Clock className="h-3.5 w-3.5" />, bg: 'bg-amber-50' },
  RECIBIDO: { label: 'Recibido', color: 'text-emerald-700 bg-emerald-50 border-emerald-200', icon: <CheckCircle2 className="h-3.5 w-3.5" />, bg: 'bg-emerald-50' },
  PARCIAL: { label: 'Parcial', color: 'text-blue-700 bg-blue-50 border-blue-200', icon: <AlertTriangle className="h-3.5 w-3.5" />, bg: 'bg-blue-50' },
  RECHAZADO: { label: 'Rechazado', color: 'text-red-700 bg-red-50 border-red-200', icon: <XCircle className="h-3.5 w-3.5" />, bg: 'bg-red-50' },
};

export function IngresoMercaderiaPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [estadoFilter, setEstadoFilter] = useState('');
  const [viewIngreso, setViewIngreso] = useState<IngresoMercaderia | null>(null);
  const [showCreate, setShowCreate] = useState(false);

  const debouncedSearch = debounce((v: string) => { setSearchDebounced(v); setPage(1); }, 400);

  const { data, isLoading } = useQuery({
    queryKey: ['ingresos-mercaderia', page, searchDebounced, estadoFilter],
    queryFn: () => ingresoMercaderiaRepository.listar({ page, per_page: 10, search: searchDebounced || undefined }),
  });

  const confirmarMutation = useMutation({
    mutationFn: (id: number) => ingresoMercaderiaRepository.confirmar(id),
    onSuccess: () => {
      toast.success('Ingreso confirmado correctamente');
      queryClient.invalidateQueries({ queryKey: ['ingresos-mercaderia'] });
      setViewIngreso(null);
    },
  });

  const ingresos = data?.items ?? [];
  const totalPages = data?.total_pages ?? 1;
  const total = data?.total ?? 0;

  const filteredIngresos = estadoFilter ? ingresos.filter(i => i.estado === estadoFilter) : ingresos;

  // Stats
  const totalRecibidos = ingresos.filter(i => i.estado === 'RECIBIDO').length;
  const totalPendientes = ingresos.filter(i => i.estado === 'PENDIENTE').length;
  const totalParciales = ingresos.filter(i => i.estado === 'PARCIAL').length;
  const montoTotal = ingresos.reduce((sum, i) => sum + i.total, 0);

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Ingreso de Mercadería</h1>
          <p className="text-surface-500 mt-1 text-sm">
            Registro y seguimiento de recepciones de productos
          </p>
        </div>
        <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setShowCreate(true)}>
          Nuevo Ingreso
        </Button>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {[
          { label: 'Total Ingresos', value: total, icon: PackagePlus, color: 'text-blue-600', bg: 'bg-blue-50' },
          { label: 'Recibidos', value: totalRecibidos, icon: CheckCircle2, color: 'text-emerald-600', bg: 'bg-emerald-50' },
          { label: 'Pendientes', value: totalPendientes, icon: Clock, color: 'text-amber-600', bg: 'bg-amber-50' },
          { label: 'Monto Total', value: formatCurrency(montoTotal), icon: FileText, color: 'text-violet-600', bg: 'bg-violet-50' },
        ].map((stat) => (
          <Card key={stat.label} className="p-4">
            <div className="flex items-center gap-3">
              <div className={cn('flex h-10 w-10 items-center justify-center rounded-xl', stat.bg, stat.color)}>
                <stat.icon className="h-5 w-5" />
              </div>
              <div>
                <p className="text-xl font-extrabold text-surface-900">{stat.value}</p>
                <p className="text-xs text-surface-500">{stat.label}</p>
              </div>
            </div>
          </Card>
        ))}
      </div>

      {/* Filters */}
      <Card className="p-4">
        <div className="flex flex-col sm:flex-row gap-3">
          <div className="flex-1">
            <SearchInput
              value={search}
              onChange={(v) => { setSearch(v); debouncedSearch(v); }}
              placeholder="Buscar por número, proveedor..."
            />
          </div>
          <Select
            value={estadoFilter}
            onChange={setEstadoFilter}
            options={[
              { value: '', label: 'Todos los estados' },
              { value: 'PENDIENTE', label: '⏳ Pendiente' },
              { value: 'RECIBIDO', label: '✅ Recibido' },
              { value: 'PARCIAL', label: '⚠️ Parcial' },
              { value: 'RECHAZADO', label: '❌ Rechazado' },
            ]}
          />
        </div>
      </Card>

      {/* Ingresos List */}
      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="h-[100px] bg-white rounded-2xl border border-surface-200 animate-pulse-soft" />
          ))}
        </div>
      ) : filteredIngresos.length === 0 ? (
        <Card className="p-12 text-center">
          <PackagePlus className="h-12 w-12 text-surface-300 mx-auto mb-3" />
          <p className="text-surface-500 font-medium">No hay ingresos de mercadería</p>
          <p className="text-sm text-surface-400 mt-1">Registra un nuevo ingreso para empezar</p>
        </Card>
      ) : (
        <div className="space-y-3">
          {filteredIngresos.map((ingreso) => {
            const estadoInfo = ESTADO_CONFIG[ingreso.estado] || ESTADO_CONFIG.PENDIENTE;
            return (
              <Card key={ingreso.id} className="p-5 hover:shadow-lg transition-all duration-300 cursor-pointer" onClick={() => setViewIngreso(ingreso)}>
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                  <div className="flex items-center gap-4">
                    <div className={cn('flex h-12 w-12 items-center justify-center rounded-2xl shrink-0', estadoInfo.bg)}>
                      <Truck className={cn('h-6 w-6', estadoInfo.color.split(' ')[0])} />
                    </div>
                    <div>
                      <div className="flex items-center gap-2">
                        <h3 className="font-bold text-surface-900">{ingreso.numero}</h3>
                        <span className={cn('inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-semibold border', estadoInfo.color)}>
                          {estadoInfo.icon}
                          {estadoInfo.label}
                        </span>
                      </div>
                      <p className="text-sm text-surface-500 mt-0.5">
                        <span className="font-medium text-surface-700">{ingreso.proveedor_nombre}</span>
                        {' · '}{ingreso.sede_nombre}
                        {' · '}{formatDate(ingreso.fecha_recepcion)}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-6 text-right">
                    <div>
                      <p className="text-xs text-surface-400">Items</p>
                      <p className="text-sm font-bold text-surface-700">{ingreso.items.length} productos</p>
                    </div>
                    <div>
                      <p className="text-xs text-surface-400">Total</p>
                      <p className="text-lg font-extrabold text-surface-900">{formatCurrency(ingreso.total)}</p>
                    </div>
                    <Button size="sm" variant="ghost" onClick={(e) => { e.stopPropagation(); setViewIngreso(ingreso); }}>
                      <Eye className="h-4 w-4" />
                    </Button>
                  </div>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      {totalPages > 1 && <Pagination currentPage={page} totalPages={totalPages} onPageChange={setPage} />}

      {/* Detail Modal */}
      <Modal
        isOpen={!!viewIngreso}
        onClose={() => setViewIngreso(null)}
        title={`Ingreso ${viewIngreso?.numero || ''}`}
        size="lg"
      >
        {viewIngreso && (
          <div className="space-y-6">
            {/* Info header */}
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-4">
              {[
                { label: 'Proveedor', value: viewIngreso.proveedor_nombre },
                { label: 'Sede', value: viewIngreso.sede_nombre },
                { label: 'Estado', value: ESTADO_CONFIG[viewIngreso.estado]?.label || viewIngreso.estado },
                { label: 'Documento', value: `${viewIngreso.tipo_documento} ${viewIngreso.numero_documento || ''}` },
                { label: 'Fecha Recepción', value: formatDate(viewIngreso.fecha_recepcion) },
                { label: 'Registrado por', value: viewIngreso.usuario_nombre },
              ].map(item => (
                <div key={item.label}>
                  <p className="text-xs font-semibold text-surface-400 uppercase tracking-wider">{item.label}</p>
                  <p className="text-sm font-medium text-surface-900 mt-0.5">{item.value}</p>
                </div>
              ))}
            </div>

            {/* Items table */}
            <div>
              <h4 className="text-sm font-bold text-surface-700 mb-3">Detalle de Productos</h4>
              <div className="overflow-x-auto rounded-xl border border-surface-200">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="bg-surface-50 border-b border-surface-200">
                      <th className="text-left px-4 py-3 font-semibold text-surface-600">Producto</th>
                      <th className="text-center px-4 py-3 font-semibold text-surface-600">Esperado</th>
                      <th className="text-center px-4 py-3 font-semibold text-surface-600">Recibido</th>
                      <th className="text-right px-4 py-3 font-semibold text-surface-600">P. Unit.</th>
                      <th className="text-right px-4 py-3 font-semibold text-surface-600">Subtotal</th>
                    </tr>
                  </thead>
                  <tbody>
                    {viewIngreso.items.map((item) => (
                      <tr key={item.id} className="border-b border-surface-100 last:border-0">
                        <td className="px-4 py-3">
                          <div className="flex items-center gap-2">
                            <Package className="h-4 w-4 text-surface-400 shrink-0" />
                            <span className="font-medium text-surface-900">{item.producto_nombre}</span>
                          </div>
                        </td>
                        <td className="text-center px-4 py-3 text-surface-600">{item.cantidad_esperada}</td>
                        <td className="text-center px-4 py-3">
                          <span className={cn(
                            'font-bold',
                            item.cantidad_recibida >= item.cantidad_esperada ? 'text-emerald-600' :
                            item.cantidad_recibida > 0 ? 'text-amber-600' : 'text-surface-400',
                          )}>
                            {item.cantidad_recibida}
                          </span>
                        </td>
                        <td className="text-right px-4 py-3 text-surface-600">{formatCurrency(item.precio_unitario)}</td>
                        <td className="text-right px-4 py-3 font-bold text-surface-900">{formatCurrency(item.subtotal)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Totals */}
            <div className="bg-surface-50 rounded-xl p-4 space-y-2">
              <div className="flex justify-between text-sm">
                <span className="text-surface-500">Subtotal</span>
                <span className="font-medium text-surface-700">{formatCurrency(viewIngreso.subtotal)}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-surface-500">IGV (18%)</span>
                <span className="font-medium text-surface-700">{formatCurrency(viewIngreso.impuesto_total)}</span>
              </div>
              <hr className="border-surface-200" />
              <div className="flex justify-between text-base">
                <span className="font-bold text-surface-900">Total</span>
                <span className="font-extrabold text-surface-900">{formatCurrency(viewIngreso.total)}</span>
              </div>
            </div>

            {viewIngreso.notas && (
              <div className="bg-amber-50 border border-amber-200 rounded-xl p-3">
                <p className="text-xs font-semibold text-amber-700 mb-1">Notas</p>
                <p className="text-sm text-amber-800">{viewIngreso.notas}</p>
              </div>
            )}

            {/* Actions */}
            {viewIngreso.estado === 'PENDIENTE' && (
              <div className="flex justify-end gap-3 pt-2">
                <Button variant="ghost" onClick={() => setViewIngreso(null)}>Cerrar</Button>
                <Button
                  leftIcon={<CheckCircle2 className="h-4 w-4" />}
                  onClick={() => confirmarMutation.mutate(viewIngreso.id)}
                  loading={confirmarMutation.isPending}
                >
                  Confirmar Recepción
                </Button>
              </div>
            )}
          </div>
        )}
      </Modal>

      {/* Create placeholder */}
      <Modal
        isOpen={showCreate}
        onClose={() => setShowCreate(false)}
        title="Nuevo Ingreso de Mercadería"
        size="lg"
      >
        <div className="text-center py-8">
          <PackagePlus className="h-16 w-16 text-primary-300 mx-auto mb-4" />
          <h3 className="text-lg font-bold text-surface-900 mb-2">Registrar Nuevo Ingreso</h3>
          <p className="text-sm text-surface-500 max-w-sm mx-auto mb-6">
            Selecciona el proveedor, los productos recibidos y las cantidades para registrar el ingreso de mercadería.
          </p>
          <div className="space-y-4 max-w-md mx-auto text-left">
            <div className="flex items-center gap-3 p-3 bg-surface-50 rounded-xl">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-100 text-blue-600 shrink-0 text-sm font-bold">1</div>
              <p className="text-sm text-surface-700">Seleccionar proveedor y tipo de documento</p>
            </div>
            <div className="flex items-center gap-3 p-3 bg-surface-50 rounded-xl">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-100 text-blue-600 shrink-0 text-sm font-bold">2</div>
              <p className="text-sm text-surface-700">Agregar productos con cantidades y precios</p>
            </div>
            <div className="flex items-center gap-3 p-3 bg-surface-50 rounded-xl">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-100 text-blue-600 shrink-0 text-sm font-bold">3</div>
              <p className="text-sm text-surface-700">Confirmar recepción y actualizar inventario</p>
            </div>
          </div>
          <div className="flex justify-center gap-3 mt-6">
            <Button variant="ghost" onClick={() => setShowCreate(false)}>Cancelar</Button>
            <Button onClick={() => { setShowCreate(false); toast.success('Funcionalidad en desarrollo'); }}>
              Continuar
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
