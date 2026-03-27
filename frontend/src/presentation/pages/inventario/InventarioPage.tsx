import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Warehouse,
  ArrowUpRight,
  ArrowDownLeft,

  Plus,
  Package,
  TrendingUp,
  TrendingDown,
  AlertTriangle,
  Eye,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { SearchInput, Pagination, Select } from '@/presentation/components/ui/index';
import { DataTable, type Column } from '@/presentation/components/ui/DataTable';
import { movimientoRepository } from '@/infrastructure/repositories/operationsRepository';
import { productoRepository } from '@/infrastructure/repositories/catalogoRepository';
import { formatDateTime, debounce } from '@/shared/helpers';
import type { MovimientoInventario } from '@/core/entities';

const TIPOS = [
  { value: '', label: 'Todos los tipos' },
  { value: 'ENTRADA', label: 'Entrada' },
  { value: 'SALIDA', label: 'Salida' },
  { value: 'AJUSTE', label: 'Ajuste' },
];

const TIPO_COLORS: Record<string, string> = {
  ENTRADA: 'success',
  SALIDA: 'danger',
  AJUSTE: 'warning',
};

const TIPO_ICONS: Record<string, React.ReactNode> = {
  ENTRADA: <ArrowDownLeft className="h-3.5 w-3.5" />,
  SALIDA: <ArrowUpRight className="h-3.5 w-3.5" />,
  AJUSTE: <AlertTriangle className="h-3.5 w-3.5" />,
};

const movimientoSchema = z.object({
  producto_id: z.coerce.number().min(1, 'Requerido'),
  tipo: z.string().min(1, 'Requerido'),
  cantidad: z.coerce.number().min(1, 'Mínimo 1'),
  motivo: z.string().min(3, 'Mínimo 3 caracteres'),
  referencia: z.string().optional(),
});

type MovForm = z.infer<typeof movimientoSchema>;

export function InventarioPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [tipoFilter, setTipoFilter] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [detail, setDetail] = useState<MovimientoInventario | null>(null);

  const debouncedSearch = debounce((v: string) => {
    setSearchDebounced(v);
    setPage(1);
  }, 400);

  const { data, isLoading } = useQuery({
    queryKey: ['movimientos', page, searchDebounced, tipoFilter],
    queryFn: () =>
      movimientoRepository.listar({
        page,
        per_page: 20,
        search: searchDebounced || undefined,
        tipo: tipoFilter || undefined,
      } as any),
  });

  const { data: productosData } = useQuery({
    queryKey: ['productos-select'],
    queryFn: () => productoRepository.listar({ page: 1, per_page: 200 }),
    staleTime: 60_000,
  });

  const columns: Column<MovimientoInventario>[] = [
    {
      key: 'producto',
      header: 'Producto',
      render: (m) => (
        <div className="flex items-center gap-3">
          <div className={`flex h-9 w-9 items-center justify-center rounded-lg shrink-0 ${
            m.tipo === 'ENTRADA' ? 'bg-success-50 text-success-600' :
            m.tipo === 'SALIDA' ? 'bg-danger-50 text-danger-600' :
            'bg-warning-50 text-warning-600'
          }`}>
            {TIPO_ICONS[m.tipo] ?? <Package className="h-4 w-4" />}
          </div>
          <div>
            <p className="text-sm font-medium text-surface-900">{m.producto_nombre ?? `#${m.producto_id}`}</p>
            <p className="text-xs text-surface-500">{formatDateTime(m.created_at)}</p>
          </div>
        </div>
      ),
    },
    {
      key: 'tipo',
      header: 'Tipo',
      render: (m) => (
        <Badge variant={TIPO_COLORS[m.tipo] as any ?? 'info'}>
          {m.tipo.charAt(0).toUpperCase() + m.tipo.slice(1)}
        </Badge>
      ),
    },
    {
      key: 'cantidad',
      header: 'Cantidad',
      render: (m) => (
        <div className="flex items-center gap-1.5">
          {m.tipo === 'ENTRADA' ? (
            <TrendingUp className="h-4 w-4 text-success-500" />
          ) : m.tipo === 'SALIDA' ? (
            <TrendingDown className="h-4 w-4 text-danger-500" />
          ) : null}
          <span className={`text-sm font-semibold ${
            m.tipo === 'ENTRADA' ? 'text-success-600' :
            m.tipo === 'SALIDA' ? 'text-danger-600' :
            'text-surface-900'
          }`}>
            {m.tipo === 'ENTRADA' ? '+' : m.tipo === 'SALIDA' ? '-' : ''}{m.cantidad}
          </span>
        </div>
      ),
    },
    {
      key: 'motivo',
      header: 'Motivo',
      hideOnMobile: true,
      render: (m) => (
        <span className="text-sm text-surface-600 line-clamp-1">{m.motivo}</span>
      ),
    },
    {
      key: 'acciones',
      header: '',
      className: 'w-16',
      render: (m) => (
        <Button variant="ghost" size="icon" onClick={() => setDetail(m)}>
          <Eye className="h-4 w-4" />
        </Button>
      ),
    },
  ];

  // Quick stats
  const movimientos: MovimientoInventario[] = data?.items ?? [];
  const entradas = movimientos.filter((m) => m.tipo === 'ENTRADA').length;
  const salidas = movimientos.filter((m) => m.tipo === 'SALIDA').length;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Inventario</h1>
          <p className="text-surface-500 mt-1 text-sm">Movimientos y control de stock</p>
        </div>
        <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setShowForm(true)}>
          Nuevo Movimiento
        </Button>
      </div>

      {/* Mini stats */}
      <div className="grid grid-cols-3 gap-4">
        <div className="flex items-center gap-3 rounded-xl bg-white border border-surface-100 p-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-surface-50 text-surface-600">
            <Warehouse className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xl font-bold text-surface-900">{data?.total ?? 0}</p>
            <p className="text-xs text-surface-500">Movimientos</p>
          </div>
        </div>
        <div className="flex items-center gap-3 rounded-xl bg-white border border-surface-100 p-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-success-50 text-success-600">
            <ArrowDownLeft className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xl font-bold text-success-600">{entradas}</p>
            <p className="text-xs text-surface-500">Entradas</p>
          </div>
        </div>
        <div className="flex items-center gap-3 rounded-xl bg-white border border-surface-100 p-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-danger-50 text-danger-600">
            <ArrowUpRight className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xl font-bold text-danger-600">{salidas}</p>
            <p className="text-xs text-surface-500">Salidas</p>
          </div>
        </div>
      </div>

      {/* Table */}
      <Card padding="none">
        <div className="flex flex-col sm:flex-row gap-3 p-4 border-b border-surface-100">
          <SearchInput
            value={search}
            onChange={(v) => { setSearch(v); debouncedSearch(v); }}
            placeholder="Buscar movimientos..."
            className="flex-1 max-w-sm"
          />
          <Select
            options={TIPOS}
            value={tipoFilter}
            onChange={(e) => { setTipoFilter(e.target.value); setPage(1); }}
            className="w-48"
          />
        </div>
        <DataTable
          columns={columns}
          data={movimientos}
          isLoading={isLoading}
          keyExtractor={(m) => m.id}
          emptyMessage="No hay movimientos de inventario"
          emptyIcon={<Warehouse className="h-8 w-8" />}
        />
        <Pagination page={page} totalPages={data?.total_pages ?? 1} total={data?.total} onPageChange={setPage} />
      </Card>

      {/* New Movement Modal */}
      <Modal isOpen={showForm} onClose={() => setShowForm(false)} title="Nuevo Movimiento" size="md">
        <MovimientoForm
          productos={productosData?.items ?? []}
          onSuccess={() => {
            setShowForm(false);
            queryClient.invalidateQueries({ queryKey: ['movimientos'] });
          }}
          onCancel={() => setShowForm(false)}
        />
      </Modal>

      {/* Detail Modal */}
      <Modal isOpen={!!detail} onClose={() => setDetail(null)} title="Detalle de Movimiento" size="sm">
        {detail && (
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <p className="text-surface-500 text-xs mb-1">Producto</p>
                <p className="font-medium text-surface-900">{detail.producto_nombre ?? `#${detail.producto_id}`}</p>
              </div>
              <div>
                <p className="text-surface-500 text-xs mb-1">Tipo</p>
                <Badge variant={TIPO_COLORS[detail.tipo] as any ?? 'info'}>
                  {detail.tipo.charAt(0).toUpperCase() + detail.tipo.slice(1)}
                </Badge>
              </div>
              <div>
                <p className="text-surface-500 text-xs mb-1">Cantidad</p>
                <p className="font-bold text-lg text-surface-900">{detail.cantidad}</p>
              </div>
              <div>
                <p className="text-surface-500 text-xs mb-1">Fecha</p>
                <p className="font-medium text-surface-900">{formatDateTime(detail.created_at)}</p>
              </div>
            </div>
            <div>
              <p className="text-surface-500 text-xs mb-1">Motivo</p>
              <p className="text-sm text-surface-700 bg-surface-50 p-3 rounded-lg">{detail.motivo}</p>
            </div>
            {detail.referencia && (
              <div>
                <p className="text-surface-500 text-xs mb-1">Referencia</p>
                <p className="text-sm text-surface-700">{detail.referencia}</p>
              </div>
            )}
          </div>
        )}
      </Modal>
    </div>
  );
}

// ── Movement Form ──
function MovimientoForm({
  productos,
  onSuccess,
  onCancel,
}: {
  productos: { id: number; nombre: string }[];
  onSuccess: () => void;
  onCancel: () => void;
}) {
  const { register, handleSubmit, formState: { errors } } = useForm<MovForm>({
    resolver: zodResolver(movimientoSchema),
    defaultValues: { tipo: 'ENTRADA', cantidad: 1 },
  });

  const mutation = useMutation({
    mutationFn: (data: MovForm) => movimientoRepository.registrar(data as any),
    onSuccess: () => { toast.success('Movimiento registrado'); onSuccess(); },
    onError: () => toast.error('Error al registrar'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <Select
        label="Producto"
        options={productos.map((p) => ({ value: String(p.id), label: p.nombre }))}
        error={errors.producto_id?.message}
        {...register('producto_id')}
      />
      <Select
        label="Tipo de Movimiento"
        options={[
          { value: 'ENTRADA', label: 'Entrada' },
          { value: 'SALIDA', label: 'Salida' },
          { value: 'AJUSTE', label: 'Ajuste' },
        ]}
        error={errors.tipo?.message}
        {...register('tipo')}
      />
      <Input label="Cantidad" type="number" min={1} error={errors.cantidad?.message} {...register('cantidad')} />
      <Input label="Motivo" placeholder="Compra a proveedor, ajuste, etc." error={errors.motivo?.message} {...register('motivo')} />
      <Input label="Referencia" placeholder="Factura, guía, etc. (opcional)" error={errors.referencia?.message} {...register('referencia')} />
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>Registrar</Button>
      </div>
    </form>
  );
}
