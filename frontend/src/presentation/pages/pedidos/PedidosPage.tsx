import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  ShoppingCart,
  Eye,
  ChevronRight,
  Clock,
  CheckCircle,
  XCircle,
  Truck,
  Package,
  RefreshCw,
  DollarSign,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { SearchInput, Pagination, Select } from '@/presentation/components/ui/index';
import { DataTable, type Column } from '@/presentation/components/ui/DataTable';
import { pedidoRepository } from '@/infrastructure/repositories/operationsRepository';
import { formatCurrency, formatDateTime, debounce, getStatusColor, getStatusLabel } from '@/shared/helpers';
import type { Pedido, PedidoEstado } from '@/core/entities';

const ESTADOS = [
  { value: '', label: 'Todos los estados' },
  { value: 'BORRADOR', label: 'Borrador' },
  { value: 'CONFIRMADO', label: 'Confirmado' },
  { value: 'EN_PROCESO', label: 'En Proceso' },
  { value: 'LISTO', label: 'Listo' },
  { value: 'ENTREGADO', label: 'Entregado' },
  { value: 'CANCELADO', label: 'Cancelado' },
];

const ESTADO_ICONS: Record<string, React.ReactNode> = {
  BORRADOR: <Clock className="h-3.5 w-3.5" />,
  CONFIRMADO: <CheckCircle className="h-3.5 w-3.5" />,
  EN_PROCESO: <Package className="h-3.5 w-3.5" />,
  LISTO: <Truck className="h-3.5 w-3.5" />,
  ENTREGADO: <CheckCircle className="h-3.5 w-3.5" />,
  CANCELADO: <XCircle className="h-3.5 w-3.5" />,
};

export function PedidosPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [estadoFilter, setEstadoFilter] = useState('');
  const [detail, setDetail] = useState<Pedido | null>(null);
  const [cambioEstado, setCambioEstado] = useState<{ pedido: Pedido; nuevoEstado: string } | null>(null);

  const debouncedSearch = debounce((v: string) => {
    setSearchDebounced(v);
    setPage(1);
  }, 400);

  const { data, isLoading } = useQuery({
    queryKey: ['pedidos', page, searchDebounced, estadoFilter],
    queryFn: () =>
      pedidoRepository.listar({
        page,
        per_page: 15,
        search: searchDebounced || undefined,
      }),
  });

  const cambiarEstadoMutation = useMutation({
    mutationFn: ({ id, estado }: { id: number; estado: string }) =>
      pedidoRepository.cambiarEstado(id, estado),
    onSuccess: () => {
      toast.success('Estado actualizado');
      queryClient.invalidateQueries({ queryKey: ['pedidos'] });
      setCambioEstado(null);
    },
    onError: () => toast.error('Error al actualizar estado'),
  });

  const convertirVentaMutation = useMutation({
    mutationFn: (id: number) => pedidoRepository.convertirAVenta(id),
    onSuccess: () => {
      toast.success('Pedido convertido a venta');
      queryClient.invalidateQueries({ queryKey: ['pedidos'] });
      setDetail(null);
    },
    onError: () => toast.error('Error al convertir a venta'),
  });

  const columns: Column<Pedido>[] = [
    {
      key: 'numero',
      header: 'Pedido',
      render: (p) => (
        <div>
          <p className="text-sm font-semibold text-surface-900">#{p.numero}</p>
          <p className="text-xs text-surface-500">{formatDateTime(p.created_at)}</p>
        </div>
      ),
    },
    {
      key: 'cliente',
      header: 'Cliente',
      hideOnMobile: true,
      render: (p) => (
        <span className="text-sm text-surface-700">{p.cliente_nombre || 'Cliente General'}</span>
      ),
    },
    {
      key: 'estado',
      header: 'Estado',
      render: (p) => (
        <Badge variant={getStatusColor(p.estado) as any}>
          <span className="flex items-center gap-1">
            {ESTADO_ICONS[p.estado]}
            {getStatusLabel(p.estado)}
          </span>
        </Badge>
      ),
    },
    {
      key: 'total',
      header: 'Total',
      render: (p) => (
        <span className="text-sm font-semibold text-surface-900">{formatCurrency(p.total)}</span>
      ),
    },
    {
      key: 'items',
      header: 'Items',
      hideOnMobile: true,
      render: (p) => (
        <span className="text-sm text-surface-600">{p.items?.length ?? 0} prod.</span>
      ),
    },
    {
      key: 'acciones',
      header: '',
      className: 'w-28',
      render: (p) => (
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="icon" onClick={() => setDetail(p)}>
            <Eye className="h-4 w-4" />
          </Button>
          {p.estado !== 'ENTREGADO' && p.estado !== 'CANCELADO' && (
            <Button variant="ghost" size="icon" onClick={() => handleNextState(p)}>
              <ChevronRight className="h-4 w-4 text-primary-600" />
            </Button>
          )}
        </div>
      ),
    },
  ];

  function handleNextState(p: Pedido) {
    const FLOW: Record<string, string> = {
      BORRADOR: 'CONFIRMADO',
      CONFIRMADO: 'EN_PROCESO',
      EN_PROCESO: 'LISTO',
      LISTO: 'ENTREGADO',
    };
    const next = FLOW[p.estado];
    if (next) setCambioEstado({ pedido: p, nuevoEstado: next });
  }

  const pedidos: Pedido[] = data?.items ?? [];
  const pendientes = pedidos.filter((p) => p.estado === 'BORRADOR').length;
  const enProceso = pedidos.filter((p) => (['CONFIRMADO', 'EN_PROCESO'] as PedidoEstado[]).includes(p.estado)).length;

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Pedidos</h1>
          <p className="text-surface-500 mt-1 text-sm">Gestiona y da seguimiento a los pedidos</p>
        </div>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
        <MiniStat label="Total" value={data?.total ?? 0} icon={<ShoppingCart className="h-4 w-4" />} color="primary" />
        <MiniStat label="Pendientes" value={pendientes} icon={<Clock className="h-4 w-4" />} color="warning" />
        <MiniStat label="En Proceso" value={enProceso} icon={<RefreshCw className="h-4 w-4" />} color="info" />
        <MiniStat label="Entregados" value={pedidos.filter((p) => p.estado === 'ENTREGADO').length} icon={<CheckCircle className="h-4 w-4" />} color="success" />
      </div>

      <Card padding="none">
        <div className="flex flex-col sm:flex-row gap-3 p-4 border-b border-surface-100">
          <SearchInput value={search} onChange={(v) => { setSearch(v); debouncedSearch(v); }} placeholder="Buscar pedidos..." className="flex-1 max-w-sm" />
          <Select options={ESTADOS} value={estadoFilter} onChange={(e) => { setEstadoFilter(e.target.value); setPage(1); }} className="w-48" />
        </div>
        <DataTable columns={columns} data={pedidos} isLoading={isLoading} keyExtractor={(p) => p.id} emptyMessage="No hay pedidos" emptyIcon={<ShoppingCart className="h-8 w-8" />} onRowClick={setDetail} />
        <Pagination page={page} totalPages={data?.total_pages ?? 1} total={data?.total} onPageChange={setPage} />
      </Card>

      <Modal isOpen={!!detail} onClose={() => setDetail(null)} title={`Pedido #${detail?.numero ?? ''}`} size="lg"
        footer={detail && detail.estado === 'LISTO' ? (
          <Button leftIcon={<DollarSign className="h-4 w-4" />} isLoading={convertirVentaMutation.isPending} onClick={() => detail && convertirVentaMutation.mutate(detail.id)}>Convertir a Venta</Button>
        ) : undefined}
      >
        {detail && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center gap-3">
              <Badge variant={getStatusColor(detail.estado) as any} className="text-sm">{ESTADO_ICONS[detail.estado]} {getStatusLabel(detail.estado)}</Badge>
              <span className="text-xs text-surface-500">{formatDateTime(detail.created_at)}</span>
              {detail.cliente_nombre && <span className="text-sm text-surface-700">• {detail.cliente_nombre}</span>}
            </div>
            <div className="rounded-xl border border-surface-100 overflow-hidden">
              <table className="w-full text-sm">
                <thead className="bg-surface-50 text-surface-500 text-xs uppercase">
                  <tr><th className="text-left p-3">Producto</th><th className="text-center p-3">Cant.</th><th className="text-right p-3">Precio</th><th className="text-right p-3">Subtotal</th></tr>
                </thead>
                <tbody className="divide-y divide-surface-100">
                  {detail.items?.map((it, i) => (
                    <tr key={i}><td className="p-3 font-medium text-surface-800">{it.producto_nombre}</td><td className="p-3 text-center">{it.cantidad}</td><td className="p-3 text-right">{formatCurrency(it.precio_unitario)}</td><td className="p-3 text-right font-medium">{formatCurrency(it.subtotal)}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
            <div className="flex justify-end">
              <div className="w-64 space-y-1 text-sm">
                <div className="flex justify-between"><span className="text-surface-500">Subtotal</span><span>{formatCurrency(detail.subtotal)}</span></div>
                {detail.descuento_total > 0 && <div className="flex justify-between text-danger-600"><span>Descuento</span><span>-{formatCurrency(detail.descuento_total)}</span></div>}
                <div className="flex justify-between text-surface-500"><span>Impuesto</span><span>{formatCurrency(detail.impuesto_total)}</span></div>
                <div className="flex justify-between font-bold text-surface-900 pt-1 border-t border-surface-200"><span>Total</span><span className="text-lg">{formatCurrency(detail.total)}</span></div>
              </div>
            </div>
            {detail.notas && <div className="flex items-start gap-2 p-3 bg-surface-50 rounded-lg text-sm text-surface-600"><Package className="h-4 w-4 mt-0.5 shrink-0" />{detail.notas}</div>}
          </div>
        )}
      </Modal>

      <Modal isOpen={!!cambioEstado} onClose={() => setCambioEstado(null)} title="Cambiar Estado" size="sm"
        footer={<><Button variant="outline" onClick={() => setCambioEstado(null)}>Cancelar</Button><Button isLoading={cambiarEstadoMutation.isPending} onClick={() => cambioEstado && cambiarEstadoMutation.mutate({ id: cambioEstado.pedido.id, estado: cambioEstado.nuevoEstado })}>Confirmar</Button></>}
      >
        {cambioEstado && (
          <p className="text-sm text-surface-700">¿Cambiar el pedido <strong>#{cambioEstado.pedido.numero}</strong> de{' '}<Badge variant={getStatusColor(cambioEstado.pedido.estado) as any}>{getStatusLabel(cambioEstado.pedido.estado)}</Badge> a{' '}<Badge variant={getStatusColor(cambioEstado.nuevoEstado) as any}>{getStatusLabel(cambioEstado.nuevoEstado)}</Badge>?</p>
        )}
      </Modal>
    </div>
  );
}

function MiniStat({ label, value, icon, color }: { label: string; value: number; icon: React.ReactNode; color: 'primary' | 'warning' | 'info' | 'success' }) {
  const colors = { primary: 'bg-primary-50 text-primary-600', warning: 'bg-warning-50 text-warning-600', info: 'bg-blue-50 text-blue-600', success: 'bg-success-50 text-success-600' };
  return (
    <div className="flex items-center gap-3 rounded-xl bg-white border border-surface-100 p-4">
      <div className={`flex h-10 w-10 items-center justify-center rounded-lg ${colors[color]}`}>{icon}</div>
      <div><p className="text-2xl font-bold text-surface-900">{value}</p><p className="text-xs text-surface-500">{label}</p></div>
    </div>
  );
}
