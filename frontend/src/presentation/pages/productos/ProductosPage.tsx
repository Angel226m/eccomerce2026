import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Plus,
  Package,
  MoreVertical,
  Edit,
  Trash2,
  Eye,
  AlertTriangle,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { SearchInput, Pagination, EmptyState, Select } from '@/presentation/components/ui/index';
import { Modal } from '@/presentation/components/ui/Modal';
import { productoRepository, categoriaRepository, marcaRepository } from '@/infrastructure/repositories/catalogoRepository';
import { formatCurrency, formatNumber, cn, debounce } from '@/shared/helpers';
import type { Producto, Categoria } from '@/core/entities/catalogo';
import { ProductoForm } from './ProductoForm';

// ═══════════════════════════════════════════════════════════
// Products Page — Beautiful product management
// ═══════════════════════════════════════════════════════════

export function ProductosPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editingProduct, setEditingProduct] = useState<Producto | null>(null);
  const [viewProduct, setViewProduct] = useState<Producto | null>(null);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState<Producto | null>(null);
  const [filterCategoria, setFilterCategoria] = useState('');

  const debouncedSearch = debounce((value: string) => {
    setSearchDebounced(value);
    setPage(1);
  }, 400);

  const handleSearchChange = (value: string) => {
    setSearch(value);
    debouncedSearch(value);
  };

  const { data, isLoading } = useQuery({
    queryKey: ['productos', page, searchDebounced, filterCategoria],
    queryFn: () =>
      productoRepository.listar({
        page,
        per_page: 12,
        search: searchDebounced || undefined,
      }),
  });

  const { data: categorias } = useQuery({
    queryKey: ['categorias-list'],
    queryFn: () => categoriaRepository.listar({ per_page: 100 }),
  });

  const { data: marcas } = useQuery({
    queryKey: ['marcas-list'],
    queryFn: () => marcaRepository.listar({ per_page: 100 }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => productoRepository.eliminar(id),
    onSuccess: () => {
      toast.success('Producto eliminado');
      queryClient.invalidateQueries({ queryKey: ['productos'] });
      setShowDeleteConfirm(null);
    },
    onError: () => toast.error('Error al eliminar'),
  });

  const productos: Producto[] = data?.items ?? [];
  const totalPages = data?.total_pages ?? 1;
  const total = data?.total ?? 0;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Productos</h1>
          <p className="text-surface-500 mt-1 text-sm">
            <span className="inline-flex items-center gap-1 text-xs font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">{total}</span> productos en tu catálogo
          </p>
        </div>
        <Button
          leftIcon={<Plus className="h-4 w-4" />}
          onClick={() => {
            setEditingProduct(null);
            setShowForm(true);
          }}
        >
          Nuevo Producto
        </Button>
      </div>

      {/* Filters */}
      <Card padding="none">
        <div className="p-4 flex flex-col sm:flex-row gap-3 border-b border-surface-100">
          <SearchInput
            value={search}
            onChange={handleSearchChange}
            placeholder="Buscar por nombre, SKU..."
            className="sm:w-80"
          />
          <Select
            options={((categorias?.items ?? []) as Categoria[]).map((c) => ({
              value: c.id,
              label: c.nombre,
            }))}
            placeholder="Todas las categorías"
            value={filterCategoria}
            onChange={(e) => {
              setFilterCategoria(e.target.value);
              setPage(1);
            }}
            className="sm:w-48"
          />
        </div>

        {/* Product Grid */}
        {isLoading ? (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 p-4">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="h-[260px] bg-surface-100 rounded-2xl animate-pulse-soft" />
            ))}
          </div>
        ) : productos.length === 0 ? (
          <EmptyState
            icon={<Package className="h-8 w-8" />}
            title="No hay productos"
            description="Agrega tu primer producto para comenzar a vender"
            action={
              <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setShowForm(true)}>
                Agregar Producto
              </Button>
            }
          />
        ) : (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 p-4">
              {productos.map((producto) => (
                <ProductCard
                  key={producto.id}
                  producto={producto}
                  onView={() => setViewProduct(producto)}
                  onEdit={() => {
                    setEditingProduct(producto);
                    setShowForm(true);
                  }}
                  onDelete={() => setShowDeleteConfirm(producto)}
                />
              ))}
            </div>
            <Pagination
              page={page}
              totalPages={totalPages}
              total={total}
              onPageChange={setPage}
            />
          </>
        )}
      </Card>

      {/* Product Form Modal */}
      <Modal
        isOpen={showForm}
        onClose={() => {
          setShowForm(false);
          setEditingProduct(null);
        }}
        title={editingProduct ? 'Editar Producto' : 'Nuevo Producto'}
        subtitle={editingProduct ? `Editando: ${editingProduct.nombre}` : 'Completa la información del producto'}
        size="lg"
      >
        <ProductoForm
          producto={editingProduct}
          categorias={categorias?.items ?? []}
          marcas={marcas?.items ?? []}
          onSuccess={() => {
            setShowForm(false);
            setEditingProduct(null);
            queryClient.invalidateQueries({ queryKey: ['productos'] });
          }}
          onCancel={() => {
            setShowForm(false);
            setEditingProduct(null);
          }}
        />
      </Modal>

      {/* View Product Modal */}
      <Modal
        isOpen={!!viewProduct}
        onClose={() => setViewProduct(null)}
        title={viewProduct?.nombre ?? ''}
        subtitle={`SKU: ${viewProduct?.sku ?? ''}`}
        size="md"
      >
        {viewProduct && <ProductDetail producto={viewProduct} />}
      </Modal>

      {/* Delete Confirm Modal */}
      <Modal
        isOpen={!!showDeleteConfirm}
        onClose={() => setShowDeleteConfirm(null)}
        title="Eliminar Producto"
        size="sm"
        footer={
          <>
            <Button variant="outline" onClick={() => setShowDeleteConfirm(null)}>
              Cancelar
            </Button>
            <Button
              variant="danger"
              isLoading={deleteMutation.isPending}
              onClick={() => showDeleteConfirm && deleteMutation.mutate(showDeleteConfirm.id)}
            >
              Eliminar
            </Button>
          </>
        }
      >
        <div className="flex items-start gap-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-danger-50 shrink-0">
            <AlertTriangle className="h-5 w-5 text-danger-600" />
          </div>
          <div>
            <p className="text-sm text-surface-700">
              ¿Estás seguro de eliminar <strong>{showDeleteConfirm?.nombre}</strong>? 
              Esta acción no se puede deshacer.
            </p>
          </div>
        </div>
      </Modal>
    </div>
  );
}

// ── Product Card ──
function ProductCard({
  producto,
  onView,
  onEdit,
  onDelete,
}: {
  producto: Producto;
  onView: () => void;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const [showMenu, setShowMenu] = useState(false);
  const isLowStock = producto.stock_actual <= producto.stock_minimo && !producto.es_servicio;

  return (
    <div className="group bg-white rounded-2xl border border-surface-200 overflow-hidden hover:shadow-card-hover transition-all duration-300 hover:-translate-y-0.5">
      {/* Image */}
      <div className="relative h-40 bg-gradient-to-br from-surface-100 to-surface-50 flex items-center justify-center overflow-hidden">
        {producto.imagen_url ? (
          <img
            src={producto.imagen_url}
            alt={producto.nombre}
            className="h-full w-full object-cover"
            loading="lazy"
          />
        ) : (
          <Package className="h-12 w-12 text-surface-300" />
        )}
        {/* Status badges */}
        <div className="absolute top-2 left-2 flex gap-1.5">
          {!producto.activo && (
            <Badge variant="danger">Inactivo</Badge>
          )}
          {isLowStock && (
            <Badge variant="warning" dot>Stock bajo</Badge>
          )}
          {producto.es_servicio && (
            <Badge variant="primary">Servicio</Badge>
          )}
        </div>
        {/* Actions */}
        <div className="absolute top-2 right-2">
          <div className="relative">
            <button
              onClick={() => setShowMenu(!showMenu)}
              className="flex h-8 w-8 items-center justify-center rounded-lg bg-white/90 backdrop-blur-sm text-surface-600 hover:bg-white shadow-sm transition-all opacity-0 group-hover:opacity-100"
            >
              <MoreVertical className="h-4 w-4" />
            </button>
            {showMenu && (
              <>
                <div className="fixed inset-0 z-10" onClick={() => setShowMenu(false)} />
                <div className="absolute right-0 top-10 w-36 bg-white rounded-xl border border-surface-200 shadow-lg py-1 z-20 animate-scale-in">
                  <button
                    onClick={() => { onView(); setShowMenu(false); }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-surface-700 hover:bg-surface-50"
                  >
                    <Eye className="h-3.5 w-3.5" /> Ver
                  </button>
                  <button
                    onClick={() => { onEdit(); setShowMenu(false); }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-surface-700 hover:bg-surface-50"
                  >
                    <Edit className="h-3.5 w-3.5" /> Editar
                  </button>
                  <button
                    onClick={() => { onDelete(); setShowMenu(false); }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-danger-600 hover:bg-danger-50"
                  >
                    <Trash2 className="h-3.5 w-3.5" /> Eliminar
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      </div>

      {/* Info */}
      <div className="p-4">
        <div className="flex items-start justify-between gap-2">
          <div className="min-w-0">
            <h3 className="text-sm font-semibold text-surface-900 truncate">{producto.nombre}</h3>
            <p className="text-xs text-surface-500 mt-0.5">
              {producto.categoria_nombre || 'Sin categoría'}
              {producto.marca_nombre && ` · ${producto.marca_nombre}`}
            </p>
          </div>
        </div>
        <div className="flex items-end justify-between mt-3">
          <div>
            <p className="text-lg font-bold text-primary-600">
              {formatCurrency(producto.precio_venta)}
            </p>
            <p className="text-[10px] text-surface-400">
              Costo: {formatCurrency(producto.precio_compra)}
            </p>
          </div>
          {!producto.es_servicio && (
            <div className="text-right">
              <p
                className={cn(
                  'text-sm font-semibold',
                  isLowStock ? 'text-warning-600' : 'text-surface-700',
                )}
              >
                {formatNumber(producto.stock_actual)}
              </p>
              <p className="text-[10px] text-surface-400">en stock</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// ── Product Detail ──
function ProductDetail({ producto }: { producto: Producto }) {
  const margin = producto.precio_venta > 0
    ? ((producto.precio_venta - producto.precio_compra) / producto.precio_venta) * 100
    : 0;

  return (
    <div className="space-y-5">
      <div className="grid grid-cols-2 gap-4">
        <InfoField label="Precio Venta" value={formatCurrency(producto.precio_venta)} />
        <InfoField label="Precio Compra" value={formatCurrency(producto.precio_compra)} />
        <InfoField label="Margen" value={`${margin.toFixed(1)}%`} />
        <InfoField label="Stock Actual" value={formatNumber(producto.stock_actual)} />
        <InfoField label="Stock Mínimo" value={formatNumber(producto.stock_minimo)} />
        <InfoField label="SKU" value={producto.sku} />
        <InfoField label="Código Barras" value={producto.codigo_barras || '—'} />
        <InfoField label="Categoría" value={producto.categoria_nombre || '—'} />
        <InfoField label="Marca" value={producto.marca_nombre || '—'} />
        <InfoField label="Impuesto" value={producto.impuesto_nombre ? `${producto.impuesto_nombre} (${producto.impuesto_porcentaje}%)` : '—'} />
      </div>
      {producto.descripcion && (
        <div>
          <p className="text-xs font-medium text-surface-500 mb-1">Descripción</p>
          <p className="text-sm text-surface-700">{producto.descripcion}</p>
        </div>
      )}
    </div>
  );
}

function InfoField({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs font-medium text-surface-500 mb-0.5">{label}</p>
      <p className="text-sm font-semibold text-surface-900">{value}</p>
    </div>
  );
}
