import { useState, useMemo, useCallback } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  ShoppingCart,
  Search,
  Minus,
  Plus,
  CreditCard,
  Banknote,
  Receipt,
  Package,
  X,
  User,
  UserPlus,
  CheckCircle2,
  Phone,
  Mail,
  XCircle,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { cn, formatCurrency, formatNumber, debounce } from '@/shared/helpers';
import { Button } from '@/presentation/components/ui/Button';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { Select } from '@/presentation/components/ui/index';
import { productoRepository } from '@/infrastructure/repositories/catalogoRepository';
import { ventaRepository, metodoPagoRepository, clienteRepository } from '@/infrastructure/repositories/operationsRepository';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import type { Producto } from '@/core/entities/catalogo';
import type { MetodoPago, Cliente, ClienteRequest, VentaItemRequest, VentaPagoRequest } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// POS Page — Point of Sale interface
// ═══════════════════════════════════════════════════════════

interface CartItem {
  producto: Producto;
  cantidad: number;
  precio_unitario: number;
  descuento: number;
}

export function VentasPage() {
  const queryClient = useQueryClient();
  const { usuario } = useAuthStore();
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [cart, setCart] = useState<CartItem[]>([]);
  const [selectedCliente, setSelectedCliente] = useState<Cliente | null>(null);
  const [showPago, setShowPago] = useState(false);
  const [showClienteSearch, setShowClienteSearch] = useState(false);
  const [showSuccess, setShowSuccess] = useState(false);
  const [lastVentaNumero, setLastVentaNumero] = useState('');

  const debouncedSearch = debounce((value: string) => setSearchDebounced(value), 300);
  const handleSearchChange = (value: string) => {
    setSearch(value);
    debouncedSearch(value);
  };

  // Queries
  const { data: productosData } = useQuery({
    queryKey: ['productos-pos', searchDebounced],
    queryFn: () => productoRepository.listar({ search: searchDebounced || undefined, per_page: 20 }),
  });

  const { data: metodosPago } = useQuery({
    queryKey: ['metodos-pago'],
    queryFn: () => metodoPagoRepository.listar(),
  });

  // Cart calculations
  const cartTotals = useMemo(() => {
    const subtotal = cart.reduce(
      (sum, item) => sum + item.precio_unitario * item.cantidad - item.descuento,
      0,
    );
    const impuestos = subtotal * 0.18; // IGV 18%
    const total = subtotal + impuestos;
    return { subtotal, impuestos, total, items: cart.reduce((sum, i) => sum + i.cantidad, 0) };
  }, [cart]);

  // Mutation
  const ventaMutation = useMutation({
    mutationFn: (pagos: VentaPagoRequest[]) => {
      const items: VentaItemRequest[] = cart.map((item) => ({
        producto_id: item.producto.id,
        cantidad: item.cantidad,
        precio_unitario: item.precio_unitario,
        descuento: item.descuento,
      }));
      return ventaRepository.crearDirecta({
        sede_id: usuario?.sede_id ?? 1,
        cliente_id: selectedCliente?.id ?? null,
        tipo_comprobante: 'BOLETA',
        items,
        pagos,
      });
    },
    onSuccess: (venta: { numero: string }) => {
      setLastVentaNumero(venta.numero);
      setShowPago(false);
      setShowSuccess(true);
      setCart([]);
      setSelectedCliente(null);
      queryClient.invalidateQueries({ queryKey: ['productos'] });
    },
    onError: () => toast.error('Error al procesar la venta'),
  });

  const addToCart = (producto: Producto) => {
    setCart((prev) => {
      const existing = prev.find((i) => i.producto.id === producto.id);
      if (existing) {
        return prev.map((i) =>
          i.producto.id === producto.id
            ? { ...i, cantidad: i.cantidad + 1 }
            : i,
        );
      }
      return [
        ...prev,
        { producto, cantidad: 1, precio_unitario: producto.precio_venta, descuento: 0 },
      ];
    });
  };

  const updateQuantity = (productoId: number, delta: number) => {
    setCart((prev) =>
      prev
        .map((i) =>
          i.producto.id === productoId
            ? { ...i, cantidad: Math.max(0, i.cantidad + delta) }
            : i,
        )
        .filter((i) => i.cantidad > 0),
    );
  };

  const removeFromCart = (productoId: number) => {
    setCart((prev) => prev.filter((i) => i.producto.id !== productoId));
  };

  const productos: Producto[] = productosData?.items ?? [];

  return (
    <div className="flex flex-col lg:flex-row gap-4 h-[calc(100vh-7rem)]">
      {/* Left Panel — Products */}
      <div className="flex-1 flex flex-col min-h-0">
        {/* Search */}
        <div className="relative mb-4">
          <Search className="absolute left-3.5 top-1/2 -translate-y-1/2 h-5 w-5 text-surface-400" />
          <input
            type="text"
            value={search}
            onChange={(e) => handleSearchChange(e.target.value)}
            placeholder="Buscar producto por nombre o SKU..."
            className={cn(
              'w-full h-12 rounded-2xl border border-surface-300 bg-white pl-11 pr-4 text-sm',
              'placeholder:text-surface-400',
              'focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500',
              'shadow-card transition-all',
            )}
            autoFocus
          />
        </div>

        {/* Product Grid */}
        <div className="flex-1 overflow-y-auto rounded-2xl">
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5 gap-3">
            {productos.map((producto) => (
              <button
                key={producto.id}
                onClick={() => addToCart(producto)}
                disabled={producto.stock_actual <= 0 && !producto.es_servicio}
                className={cn(
                  'flex flex-col items-center p-3 bg-white rounded-2xl border border-surface-200',
                  'hover:border-primary-300 hover:shadow-card-hover transition-all duration-200',
                  'cursor-pointer text-center group',
                  'disabled:opacity-40 disabled:cursor-not-allowed',
                  'active:scale-95',
                )}
              >
                <div className="w-full h-20 rounded-xl bg-surface-100 flex items-center justify-center mb-2.5 overflow-hidden">
                  {producto.imagen_url ? (
                    <img src={producto.imagen_url} alt="" className="h-full w-full object-cover" />
                  ) : (
                    <Package className="h-7 w-7 text-surface-300 group-hover:text-primary-400 transition-colors" />
                  )}
                </div>
                <p className="text-xs font-medium text-surface-900 truncate w-full">
                  {producto.nombre}
                </p>
                <p className="text-sm font-bold text-primary-600 mt-1">
                  {formatCurrency(producto.precio_venta)}
                </p>
                {!producto.es_servicio && (
                  <p className="text-[10px] text-surface-400 mt-0.5">
                    Stock: {formatNumber(producto.stock_actual)}
                  </p>
                )}
              </button>
            ))}
          </div>
          {productos.length === 0 && !search && (
            <div className="flex items-center justify-center h-full text-surface-400 text-sm">
              Busca un producto para agregarlo al carrito
            </div>
          )}
        </div>
      </div>

      {/* Right Panel — Cart */}
      <div className="w-full lg:w-[380px] xl:w-[420px] flex flex-col bg-white rounded-2xl border border-surface-200 shadow-card overflow-hidden shrink-0">
        {/* Cart Header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-surface-100">
          <div className="flex items-center gap-2.5">
            <ShoppingCart className="h-5 w-5 text-primary-600" />
            <h2 className="text-base font-semibold text-surface-900">Carrito</h2>
            {cart.length > 0 && (
              <span className="flex h-5 min-w-[20px] items-center justify-center rounded-full bg-primary-600 text-[10px] font-bold text-white px-1.5">
                {cartTotals.items}
              </span>
            )}
          </div>
          {/* Client selector */}
          <button
            onClick={() => setShowClienteSearch(true)}
            className={cn(
              'flex items-center gap-1.5 text-xs font-medium transition-colors',
              selectedCliente ? 'text-primary-600 bg-primary-50 px-2.5 py-1 rounded-lg' : 'text-surface-500 hover:text-primary-600',
            )}
          >
            <User className="h-3.5 w-3.5" />
            {selectedCliente ? selectedCliente.nombre : 'Agregar cliente'}
            {selectedCliente && (
              <button
                onClick={(e) => { e.stopPropagation(); setSelectedCliente(null); }}
                className="ml-1 text-surface-400 hover:text-danger-500"
              >
                <XCircle className="h-3.5 w-3.5" />
              </button>
            )}
          </button>
        </div>

        {/* Cart Items */}
        <div className="flex-1 overflow-y-auto divide-y divide-surface-50">
          {cart.length === 0 ? (
            <div className="flex flex-col items-center justify-center h-full py-10 text-center px-4">
              <ShoppingCart className="h-10 w-10 text-surface-200 mb-3" />
              <p className="text-sm text-surface-400">El carrito está vacío</p>
              <p className="text-xs text-surface-300 mt-1">Selecciona productos para agregar</p>
            </div>
          ) : (
            cart.map((item) => (
              <div key={item.producto.id} className="flex items-center gap-3 px-4 py-3">
                <div className="h-10 w-10 rounded-xl bg-surface-100 flex items-center justify-center shrink-0">
                  <Package className="h-4 w-4 text-surface-400" />
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-surface-900 truncate">
                    {item.producto.nombre}
                  </p>
                  <p className="text-xs text-surface-500">
                    {formatCurrency(item.precio_unitario)} c/u
                  </p>
                </div>
                <div className="flex items-center gap-1.5">
                  <button
                    onClick={() => updateQuantity(item.producto.id, -1)}
                    className="flex h-7 w-7 items-center justify-center rounded-lg bg-surface-100 text-surface-600 hover:bg-surface-200 transition-colors"
                  >
                    <Minus className="h-3 w-3" />
                  </button>
                  <span className="w-8 text-center text-sm font-semibold">{item.cantidad}</span>
                  <button
                    onClick={() => updateQuantity(item.producto.id, 1)}
                    className="flex h-7 w-7 items-center justify-center rounded-lg bg-primary-50 text-primary-600 hover:bg-primary-100 transition-colors"
                  >
                    <Plus className="h-3 w-3" />
                  </button>
                </div>
                <div className="text-right w-20 shrink-0">
                  <p className="text-sm font-semibold text-surface-900">
                    {formatCurrency(item.precio_unitario * item.cantidad)}
                  </p>
                </div>
                <button
                  onClick={() => removeFromCart(item.producto.id)}
                  className="text-surface-300 hover:text-danger-500 transition-colors"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            ))
          )}
        </div>

        {/* Cart Summary */}
        <div className="border-t border-surface-100 px-5 py-4 space-y-2.5 bg-surface-50/50">
          <div className="flex justify-between text-sm">
            <span className="text-surface-500">Subtotal</span>
            <span className="font-medium text-surface-700">{formatCurrency(cartTotals.subtotal)}</span>
          </div>
          <div className="flex justify-between text-sm">
            <span className="text-surface-500">IGV (18%)</span>
            <span className="font-medium text-surface-700">{formatCurrency(cartTotals.impuestos)}</span>
          </div>
          <div className="flex justify-between text-lg pt-2 border-t border-surface-200">
            <span className="font-bold text-surface-900">Total</span>
            <span className="font-bold text-primary-600">{formatCurrency(cartTotals.total)}</span>
          </div>
        </div>

        {/* Pay button */}
        <div className="px-4 pb-4">
          <Button
            className="w-full"
            size="lg"
            disabled={cart.length === 0}
            onClick={() => setShowPago(true)}
            leftIcon={<CreditCard className="h-5 w-5" />}
          >
            Cobrar {formatCurrency(cartTotals.total)}
          </Button>
        </div>
      </div>

      {/* Payment Modal */}
      <PagoModal
        isOpen={showPago}
        onClose={() => setShowPago(false)}
        total={cartTotals.total}
        metodosPago={metodosPago ?? []}
        isProcessing={ventaMutation.isPending}
        onConfirm={(pagos) => ventaMutation.mutate(pagos)}
      />

      {/* Client Search Modal */}
      <ClienteSearchModal
        isOpen={showClienteSearch}
        onClose={() => setShowClienteSearch(false)}
        onSelect={(cliente) => {
          setSelectedCliente(cliente);
          setShowClienteSearch(false);
        }}
      />

      {/* Success Modal */}
      <Modal isOpen={showSuccess} onClose={() => setShowSuccess(false)} title="¡Venta Exitosa!" size="sm">
        <div className="text-center py-4">
          <div className="flex h-16 w-16 items-center justify-center rounded-full bg-success-50 mx-auto mb-4">
            <CheckCircle2 className="h-8 w-8 text-success-500" />
          </div>
          <p className="text-lg font-semibold text-surface-900 mb-1">Venta registrada</p>
          <p className="text-sm text-surface-500">N° {lastVentaNumero}</p>
          <Button
            className="mt-6 w-full"
            onClick={() => setShowSuccess(false)}
            leftIcon={<Receipt className="h-4 w-4" />}
          >
            Continuar Vendiendo
          </Button>
        </div>
      </Modal>
    </div>
  );
}

// ── Payment Modal ──
function PagoModal({
  isOpen,
  onClose,
  total,
  metodosPago,
  isProcessing,
  onConfirm,
}: {
  isOpen: boolean;
  onClose: () => void;
  total: number;
  metodosPago: MetodoPago[];
  isProcessing: boolean;
  onConfirm: (pagos: VentaPagoRequest[]) => void;
}) {
  const [selectedMetodo, setSelectedMetodo] = useState<number | null>(null);
  const [montoRecibido, setMontoRecibido] = useState('');

  const monto = parseFloat(montoRecibido) || 0;
  const cambio = monto - total;
  const efectivoMetodo = metodosPago.find((m) => m.tipo === 'EFECTIVO' || m.nombre.toLowerCase().includes('efectivo'));

  const handleConfirm = () => {
    const metodoId = selectedMetodo ?? efectivoMetodo?.id ?? metodosPago[0]?.id;
    if (!metodoId) return;
    onConfirm([{ metodo_pago_id: metodoId, monto: total }]);
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Procesar Pago" size="md">
      <div className="space-y-5">
        {/* Total */}
        <div className="text-center py-4 bg-primary-50 rounded-2xl">
          <p className="text-sm text-primary-600 font-medium">Total a cobrar</p>
          <p className="text-3xl font-bold text-primary-700 mt-1">{formatCurrency(total)}</p>
        </div>

        {/* Payment methods */}
        <div>
          <p className="text-sm font-medium text-surface-700 mb-3">Método de pago</p>
          <div className="grid grid-cols-2 gap-2">
            {metodosPago.map((metodo) => (
              <button
                key={metodo.id}
                onClick={() => setSelectedMetodo(metodo.id)}
                className={cn(
                  'flex items-center gap-2.5 p-3 rounded-xl border-2 transition-all',
                  selectedMetodo === metodo.id || (!selectedMetodo && metodo.id === efectivoMetodo?.id)
                    ? 'border-primary-500 bg-primary-50'
                    : 'border-surface-200 hover:border-surface-300',
                )}
              >
                {metodo.nombre.toLowerCase().includes('efectivo') ? (
                  <Banknote className="h-5 w-5 text-success-600" />
                ) : (
                  <CreditCard className="h-5 w-5 text-primary-600" />
                )}
                <span className="text-sm font-medium">{metodo.nombre}</span>
              </button>
            ))}
          </div>
        </div>

        {/* Amount received (for cash) */}
        <Input
          label="Monto recibido"
          type="number"
          step="0.01"
          placeholder={total.toFixed(2)}
          value={montoRecibido}
          onChange={(e) => setMontoRecibido(e.target.value)}
          leftIcon={<span className="text-sm font-medium">S/</span>}
        />

        {/* Change */}
        {monto > 0 && (
          <div className={cn(
            'flex items-center justify-between p-3 rounded-xl',
            cambio >= 0 ? 'bg-success-50' : 'bg-danger-50',
          )}>
            <span className="text-sm font-medium text-surface-700">Cambio</span>
            <span className={cn(
              'text-lg font-bold',
              cambio >= 0 ? 'text-success-700' : 'text-danger-700',
            )}>
              {formatCurrency(Math.max(0, cambio))}
            </span>
          </div>
        )}

        {/* Confirm */}
        <Button
          className="w-full"
          size="lg"
          isLoading={isProcessing}
          onClick={handleConfirm}
          disabled={monto > 0 && monto < total}
        >
          Confirmar Pago
        </Button>
      </div>
    </Modal>
  );
}

// ── Client Search Modal with inline creation ──
const clienteQuickSchema = z.object({
  tipo_documento: z.enum(['DNI', 'RUC', 'CE', 'PASAPORTE']),
  numero_documento: z.string().min(8, 'Mínimo 8 caracteres'),
  nombre: z.string().min(2, 'Requerido'),
  email: z.string().email('Email inválido').optional().or(z.literal('')),
  telefono: z.string().optional(),
});
type ClienteQuickForm = z.infer<typeof clienteQuickSchema>;

function ClienteSearchModal({
  isOpen,
  onClose,
  onSelect,
}: {
  isOpen: boolean;
  onClose: () => void;
  onSelect: (cliente: Cliente) => void;
}) {
  const queryClient = useQueryClient();
  const [searchTerm, setSearchTerm] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [showForm, setShowForm] = useState(false);

  const debouncedFn = useMemo(
    () => debounce((val: string) => setSearchDebounced(val), 300),
    [],
  );
  const handleSearch = useCallback((val: string) => {
    setSearchTerm(val);
    debouncedFn(val);
  }, [debouncedFn]);

  const { data: clientesData, isLoading } = useQuery({
    queryKey: ['clientes-pos-search', searchDebounced],
    queryFn: () => clienteRepository.listar({ page: 1, per_page: 10, search: searchDebounced || undefined }),
    enabled: isOpen,
  });

  const form = useForm<ClienteQuickForm>({
    resolver: zodResolver(clienteQuickSchema),
    defaultValues: { tipo_documento: 'DNI', numero_documento: '', nombre: '', email: '', telefono: '' },
  });

  const createMutation = useMutation({
    mutationFn: (data: ClienteRequest) => clienteRepository.crear(data),
    onSuccess: (cliente) => {
      toast.success('Cliente creado');
      queryClient.invalidateQueries({ queryKey: ['clientes-pos-search'] });
      setShowForm(false);
      form.reset();
      onSelect(cliente);
    },
    onError: () => toast.error('Error al crear cliente'),
  });

  const onSubmit = (data: ClienteQuickForm) => {
    createMutation.mutate({
      ...data,
      activo: true,
    } as ClienteRequest);
  };

  const clientes = clientesData?.data ?? [];

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Buscar Cliente" size="lg">
      <div className="space-y-4">
        {!showForm ? (
          <>
            {/* Search */}
            <div className="flex items-center gap-3">
              <div className="relative flex-1">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
                <input
                  type="text"
                  placeholder="Buscar por nombre, documento, email..."
                  value={searchTerm}
                  onChange={(e) => handleSearch(e.target.value)}
                  className="w-full pl-10 pr-4 py-2.5 text-sm bg-surface-50 border border-surface-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500 transition-all"
                  autoFocus
                />
              </div>
              <Button variant="outline" onClick={() => setShowForm(true)} className="gap-1.5 shrink-0">
                <UserPlus className="h-4 w-4" /> Nuevo
              </Button>
            </div>

            {/* Results */}
            <div className="max-h-[300px] overflow-y-auto space-y-2">
              {isLoading && (
                <div className="py-6 text-center text-surface-400 text-sm">Buscando...</div>
              )}
              {!isLoading && clientes.map((c) => (
                <button
                  key={c.id}
                  onClick={() => onSelect(c)}
                  className="w-full flex items-center gap-3 p-3 bg-surface-50 rounded-xl hover:bg-primary-50 hover:border-primary-200 border border-transparent transition-all text-left"
                >
                  <div className="h-10 w-10 rounded-full bg-gradient-to-br from-primary-500 to-primary-600 flex items-center justify-center text-white font-bold text-xs shrink-0">
                    {c.nombre.substring(0, 2).toUpperCase()}
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-semibold text-surface-900 truncate">
                      {c.nombre}
                    </p>
                    <p className="text-xs text-surface-400">{c.tipo_documento}: {c.numero_documento}</p>
                  </div>
                  <div className="shrink-0 text-right text-xs text-surface-400 space-y-0.5">
                    {c.email && <p className="flex items-center gap-1 justify-end"><Mail className="h-3 w-3" /> {c.email}</p>}
                    {c.telefono && <p className="flex items-center gap-1 justify-end"><Phone className="h-3 w-3" /> {c.telefono}</p>}
                  </div>
                </button>
              ))}
              {!isLoading && clientes.length === 0 && searchDebounced && (
                <div className="py-8 text-center">
                  <User className="h-8 w-8 mx-auto text-surface-300 mb-2" />
                  <p className="text-sm text-surface-400">No se encontraron clientes</p>
                  <Button variant="ghost" size="sm" onClick={() => setShowForm(true)} className="mt-2 gap-1.5">
                    <UserPlus className="h-4 w-4" /> Crear nuevo cliente
                  </Button>
                </div>
              )}
              {!isLoading && clientes.length === 0 && !searchDebounced && (
                <div className="py-8 text-center text-surface-400 text-sm">
                  Escribe para buscar un cliente
                </div>
              )}
            </div>
          </>
        ) : (
          /* Quick create form */
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <div className="flex items-center gap-2 mb-2">
              <button type="button" onClick={() => setShowForm(false)} className="text-surface-400 hover:text-surface-600">
                <X className="h-5 w-5" />
              </button>
              <h3 className="text-sm font-bold text-surface-900">Crear Cliente Rápido</h3>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <Select
                label="Tipo Doc."
                {...form.register('tipo_documento')}
                options={[
                  { value: 'DNI', label: 'DNI' },
                  { value: 'RUC', label: 'RUC' },
                  { value: 'CE', label: 'CE' },
                  { value: 'PASAPORTE', label: 'Pasaporte' },
                ]}
                error={form.formState.errors.tipo_documento?.message}
              />
              <Input
                label="Nro. Documento"
                {...form.register('numero_documento')}
                error={form.formState.errors.numero_documento?.message}
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <Input
                label="Nombre Completo"
                {...form.register('nombre')}
                error={form.formState.errors.nombre?.message}
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <Input
                label="Email"
                type="email"
                {...form.register('email')}
                error={form.formState.errors.email?.message}
              />
              <Input
                label="Teléfono"
                {...form.register('telefono')}
                error={form.formState.errors.telefono?.message}
              />
            </div>
            <div className="flex justify-end gap-3 pt-2">
              <Button type="button" variant="ghost" onClick={() => setShowForm(false)}>Cancelar</Button>
              <Button type="submit" isLoading={createMutation.isPending}>Crear y Seleccionar</Button>
            </div>
          </form>
        )}
      </div>
    </Modal>
  );
}
