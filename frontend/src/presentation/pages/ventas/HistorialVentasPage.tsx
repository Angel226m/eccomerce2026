import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { BarChart3, Eye } from 'lucide-react';
import { Card } from '@/presentation/components/ui/Card';
import { Badge } from '@/presentation/components/ui/Badge';
import { DataTable, type Column } from '@/presentation/components/ui/DataTable';
import { SearchInput, Pagination } from '@/presentation/components/ui/index';
import { Modal } from '@/presentation/components/ui/Modal';
import { Button } from '@/presentation/components/ui/Button';
import { ventaRepository } from '@/infrastructure/repositories/operationsRepository';
import { formatCurrency, formatDateTime, getStatusColor, getStatusLabel, debounce } from '@/shared/helpers';
import type { Venta } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Sales History Page
// ═══════════════════════════════════════════════════════════

export function HistorialVentasPage() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [selectedVenta, setSelectedVenta] = useState<Venta | null>(null);

  const debouncedSearch = debounce((v: string) => {
    setSearchDebounced(v);
    setPage(1);
  }, 400);

  const { data, isLoading } = useQuery({
    queryKey: ['ventas-historial', page, searchDebounced],
    queryFn: () => ventaRepository.listar({ page, per_page: 15, search: searchDebounced || undefined }),
  });

  const columns: Column<Venta>[] = [
    {
      key: 'numero',
      header: 'N° Venta',
      render: (v) => <span className="font-mono text-sm font-semibold text-surface-900">{v.numero}</span>,
    },
    {
      key: 'fecha',
      header: 'Fecha',
      render: (v) => <span className="text-sm text-surface-600">{formatDateTime(v.created_at)}</span>,
      hideOnMobile: true,
    },
    {
      key: 'cliente',
      header: 'Cliente',
      render: (v) => <span className="text-sm text-surface-700">{v.cliente_nombre || 'Público'}</span>,
      hideOnMobile: true,
    },
    {
      key: 'total',
      header: 'Total',
      render: (v) => <span className="text-sm font-semibold text-surface-900">{formatCurrency(v.total)}</span>,
    },
    {
      key: 'estado',
      header: 'Estado',
      render: (v) => (
        <Badge variant="custom" className={getStatusColor(v.estado)}>
          {getStatusLabel(v.estado)}
        </Badge>
      ),
    },
    {
      key: 'acciones',
      header: '',
      render: (v) => (
        <Button variant="ghost" size="icon" onClick={() => setSelectedVenta(v)}>
          <Eye className="h-4 w-4" />
        </Button>
      ),
      className: 'w-12',
    },
  ];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Historial de Ventas</h1>
        <p className="text-surface-500 mt-1 text-sm">Consulta y gestiona todas tus ventas</p>
      </div>

      <Card padding="none">
        <div className="p-4 border-b border-surface-100">
          <SearchInput
            value={search}
            onChange={(v) => { setSearch(v); debouncedSearch(v); }}
            placeholder="Buscar por número de venta..."
            className="max-w-sm"
          />
        </div>
        <DataTable
          columns={columns}
          data={data?.items ?? []}
          isLoading={isLoading}
          keyExtractor={(v) => v.id}
          emptyMessage="No hay ventas registradas"
          emptyIcon={<BarChart3 className="h-8 w-8" />}
        />
        <Pagination
          page={page}
          totalPages={data?.total_pages ?? 1}
          total={data?.total}
          onPageChange={setPage}
        />
      </Card>

      <Modal
        isOpen={!!selectedVenta}
        onClose={() => setSelectedVenta(null)}
        title={`Venta ${selectedVenta?.numero ?? ''}`}
        size="lg"
      >
        {selectedVenta && <VentaDetail venta={selectedVenta} />}
      </Modal>
    </div>
  );
}

function VentaDetail({ venta }: { venta: Venta }) {
  return (
    <div className="space-y-5">
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
        <div>
          <p className="text-xs text-surface-500">Fecha</p>
          <p className="text-sm font-medium">{formatDateTime(venta.created_at)}</p>
        </div>
        <div>
          <p className="text-xs text-surface-500">Cliente</p>
          <p className="text-sm font-medium">{venta.cliente_nombre || 'Público General'}</p>
        </div>
        <div>
          <p className="text-xs text-surface-500">Vendedor</p>
          <p className="text-sm font-medium">{venta.usuario_nombre || '—'}</p>
        </div>
        <div>
          <p className="text-xs text-surface-500">Estado</p>
          <Badge variant="custom" className={getStatusColor(venta.estado)}>
            {getStatusLabel(venta.estado)}
          </Badge>
        </div>
      </div>

      {venta.items && venta.items.length > 0 && (
        <div>
          <p className="text-sm font-semibold text-surface-900 mb-2">Productos</p>
          <div className="border border-surface-200 rounded-xl overflow-hidden">
            <table className="w-full text-sm">
              <thead className="bg-surface-50 text-surface-500 text-xs uppercase">
                <tr>
                  <th className="px-3 py-2 text-left">Producto</th>
                  <th className="px-3 py-2 text-right">Cant.</th>
                  <th className="px-3 py-2 text-right">Precio</th>
                  <th className="px-3 py-2 text-right">Subtotal</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {venta.items.map((item) => (
                  <tr key={item.id}>
                    <td className="px-3 py-2">{item.producto_nombre}</td>
                    <td className="px-3 py-2 text-right">{item.cantidad}</td>
                    <td className="px-3 py-2 text-right">{formatCurrency(item.precio_unitario)}</td>
                    <td className="px-3 py-2 text-right font-medium">{formatCurrency(item.subtotal)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <div className="bg-surface-50 rounded-xl p-4 space-y-2">
        <div className="flex justify-between text-sm">
          <span className="text-surface-500">Subtotal</span>
          <span>{formatCurrency(venta.subtotal)}</span>
        </div>
        <div className="flex justify-between text-sm">
          <span className="text-surface-500">Impuestos</span>
          <span>{formatCurrency(venta.impuesto_total)}</span>
        </div>
        {venta.descuento_total > 0 && (
          <div className="flex justify-between text-sm">
            <span className="text-surface-500">Descuento</span>
            <span className="text-danger-600">-{formatCurrency(venta.descuento_total)}</span>
          </div>
        )}
        <div className="flex justify-between text-lg font-bold pt-2 border-t border-surface-200">
          <span>Total</span>
          <span className="text-primary-600">{formatCurrency(venta.total)}</span>
        </div>
      </div>
    </div>
  );
}
