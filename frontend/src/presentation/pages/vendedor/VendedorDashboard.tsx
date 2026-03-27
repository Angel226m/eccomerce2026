import { useState, useMemo } from 'react';
import { Link } from 'react-router-dom';
import {
  ShoppingCart,
  TrendingUp,
  DollarSign,
  Clock,
  Star,
  Target,
  Award,
  ArrowUpRight,
  BarChart3,
  Users,
  Package,
  ChevronRight,
  Flame,
  Zap,
  CalendarDays,
  Warehouse,
  AlertTriangle,
  Eye,
  Search,
  Plus,
  Edit,
  Phone,
  Mail,
  CheckCircle2,
  BoxIcon,
} from 'lucide-react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import toast from 'react-hot-toast';
import { cn, formatCurrency, formatNumber } from '@/shared/helpers';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import { Button } from '@/presentation/components/ui/Button';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { Select } from '@/presentation/components/ui/index';
import { productoRepository } from '@/infrastructure/repositories/catalogoRepository';
import { clienteRepository } from '@/infrastructure/repositories/operationsRepository';
import { demoVentas, demoProductos } from '@/infrastructure/demo/demoData';
import type { Producto } from '@/core/entities/catalogo';
import type { Cliente, ClienteRequest } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Vendedor Dashboard — Interactive seller interface
// Sales performance, stock visibility, client management, POS
// ═══════════════════════════════════════════════════════════

type TabKey = 'resumen' | 'stock' | 'clientes';

const clienteSchema = z.object({
  tipo_documento: z.enum(['DNI', 'RUC', 'CE', 'PASAPORTE']),
  numero_documento: z.string().min(8, 'Mínimo 8 caracteres'),
  nombre: z.string().min(2, 'Requerido'),
  email: z.string().email('Email inválido').optional().or(z.literal('')),
  telefono: z.string().optional(),
  direccion: z.string().optional(),
});
type ClienteForm = z.infer<typeof clienteSchema>;

export function VendedorDashboard() {
  const { usuario } = useAuthStore();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState<TabKey>('resumen');
  const [stockSearch, setStockSearch] = useState('');
  const [clienteSearch, setClienteSearch] = useState('');
  const [showClienteForm, setShowClienteForm] = useState(false);
  const [editingCliente, setEditingCliente] = useState<Cliente | null>(null);
  const [selectedProduct, setSelectedProduct] = useState<Producto | null>(null);

  // ─── Data queries ───
  const { data: productosData } = useQuery({
    queryKey: ['productos-vendedor'],
    queryFn: () => productoRepository.listar({ page: 1, per_page: 200 }),
    staleTime: 60000,
  });

  const { data: clientesData } = useQuery({
    queryKey: ['clientes-vendedor', clienteSearch],
    queryFn: () => clienteRepository.listar({ page: 1, per_page: 50, search: clienteSearch || undefined }),
    staleTime: 30000,
  });

  const productos: Producto[] = productosData?.items ?? [];
  const clientes: Cliente[] = clientesData?.items ?? [];

  // ─── Client mutations ───
  const clienteMutation = useMutation({
    mutationFn: (data: ClienteRequest) =>
      editingCliente ? clienteRepository.actualizar(editingCliente.id, data) : clienteRepository.crear(data),
    onSuccess: () => {
      toast.success(editingCliente ? 'Cliente actualizado' : 'Cliente creado');
      setShowClienteForm(false);
      setEditingCliente(null);
      clienteForm.reset();
      queryClient.invalidateQueries({ queryKey: ['clientes-vendedor'] });
    },
    onError: () => toast.error('Error al guardar cliente'),
  });

  const clienteForm = useForm<ClienteForm>({
    resolver: zodResolver(clienteSchema),
    defaultValues: { tipo_documento: 'DNI', numero_documento: '', nombre: '', email: '', telefono: '', direccion: '' },
  });

  const openEditCliente = (c: Cliente) => {
    setEditingCliente(c);
    clienteForm.reset({
      tipo_documento: c.tipo_documento as ClienteForm['tipo_documento'],
      numero_documento: c.numero_documento,
      nombre: c.nombre,
      email: c.email || '',
      telefono: c.telefono || '',
      direccion: c.direccion || '',
    });
    setShowClienteForm(true);
  };

  const openNewCliente = () => {
    setEditingCliente(null);
    clienteForm.reset({ tipo_documento: 'DNI', numero_documento: '', nombre: '', email: '', telefono: '', direccion: '' });
    setShowClienteForm(true);
  };

  const onSubmitCliente = (data: ClienteForm) => {
    clienteMutation.mutate({
      ...data,
      activo: true,
    } as unknown as ClienteRequest);
  };

  // ─── Stats ───
  const stats = useMemo(() => ({
    ventasHoy: 5, montoHoy: 8597, ticketPromedio: 1719.4, clientesAtendidos: 4,
    metaDiaria: 12000, metaMensual: 250000, ventasMes: 85, montoMes: 185400,
    comisionMes: 5562, ranking: 2, totalVendedores: 4, racha: 12,
  }), []);

  const metaDiariaProgress = Math.min((stats.montoHoy / stats.metaDiaria) * 100, 100);
  const metaMensualProgress = Math.min((stats.montoMes / stats.metaMensual) * 100, 100);

  // ─── Stock analysis ───
  const stockStats = useMemo(() => {
    const total = productos.length;
    const sinStock = productos.filter(p => p.stock_actual <= 0).length;
    const stockBajo = productos.filter(p => p.stock_actual > 0 && p.stock_actual <= (p.stock_minimo || 5)).length;
    const normal = total - sinStock - stockBajo;
    const valorTotal = productos.reduce((acc, p) => acc + (p.precio_venta * p.stock_actual), 0);
    return { total, sinStock, stockBajo, normal, valorTotal };
  }, [productos]);

  const filteredStock = useMemo(() => {
    if (!stockSearch) return productos;
    const q = stockSearch.toLowerCase();
    return productos.filter(p =>
      p.nombre.toLowerCase().includes(q) ||
      p.sku?.toLowerCase().includes(q) ||
      p.marca_nombre?.toLowerCase().includes(q)
    );
  }, [productos, stockSearch]);

  const recentSales = demoVentas.slice(0, 4);
  const topProducts = demoProductos.slice(0, 5);

  const hour = new Date().getHours();
  const greeting = hour < 12 ? 'Buenos días' : hour < 18 ? 'Buenas tardes' : 'Buenas noches';

  // ═══════════════════════════════════════════
  // TABS CONFIG
  // ═══════════════════════════════════════════
  const tabs: { key: TabKey; label: string; icon: typeof ShoppingCart; badge?: number }[] = [
    { key: 'resumen', label: 'Resumen', icon: BarChart3 },
    { key: 'stock', label: 'Stock', icon: Warehouse, badge: stockStats.sinStock + stockStats.stockBajo },
    { key: 'clientes', label: 'Clientes', icon: Users, badge: clientes.length },
  ];

  return (
    <div className="space-y-6">
      {/* ═══ Header ═══ */}
      <div className="flex flex-col lg:flex-row lg:items-end lg:justify-between gap-4">
        <div>
          <p className="text-sm text-surface-500 font-medium">{greeting}</p>
          <h1 className="text-2xl font-extrabold text-surface-900 tracking-tight">
            {usuario?.nombre || 'Vendedor'} 👋
          </h1>
          <p className="text-sm text-surface-400 mt-0.5">
            {new Date().toLocaleDateString('es-PE', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' })}
          </p>
        </div>
        <Link
          to="/ventas"
          className="inline-flex items-center gap-2.5 px-6 py-3 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-bold rounded-2xl shadow-lg shadow-blue-500/25 hover:shadow-xl hover:from-blue-700 hover:to-blue-600 transition-all text-sm"
        >
          <ShoppingCart className="h-4.5 w-4.5" />
          Abrir Punto de Venta
          <ArrowUpRight className="h-4 w-4 ml-1" />
        </Link>
      </div>

      {/* ═══ Tab Navigation ═══ */}
      <div className="flex items-center gap-1 bg-surface-100 rounded-2xl p-1">
        {tabs.map(tab => (
          <button
            key={tab.key}
            onClick={() => setActiveTab(tab.key)}
            className={cn(
              'flex items-center gap-2 flex-1 justify-center py-2.5 px-4 rounded-xl text-sm font-bold transition-all',
              activeTab === tab.key
                ? 'bg-white text-surface-900 shadow-sm'
                : 'text-surface-500 hover:text-surface-700',
            )}
          >
            <tab.icon className="h-4 w-4" />
            {tab.label}
            {tab.badge != null && tab.badge > 0 && (
              <span className={cn(
                'text-[10px] px-1.5 py-0.5 rounded-full font-bold',
                activeTab === tab.key ? 'bg-blue-100 text-blue-700' : 'bg-surface-200 text-surface-600',
              )}>
                {tab.badge}
              </span>
            )}
          </button>
        ))}
      </div>

      {/* ═══════════════════════════════════════════ */}
      {/* TAB: RESUMEN                                */}
      {/* ═══════════════════════════════════════════ */}
      {activeTab === 'resumen' && (
        <>
          {/* Quick Stats */}
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            {[
              { label: 'Ventas Hoy', value: stats.ventasHoy.toString(), sub: formatCurrency(stats.montoHoy), icon: ShoppingCart, color: 'blue' },
              { label: 'Ticket Promedio', value: formatCurrency(stats.ticketPromedio), sub: `${stats.clientesAtendidos} clientes`, icon: DollarSign, color: 'emerald' },
              { label: 'Comisión Mes', value: formatCurrency(stats.comisionMes), sub: `${stats.ventasMes} ventas`, icon: Award, color: 'amber' },
              { label: 'Ranking', value: `#${stats.ranking}`, sub: `de ${stats.totalVendedores} vendedores`, icon: Star, color: 'purple' },
            ].map(card => (
              <div key={card.label} className="bg-white rounded-2xl border border-surface-200 p-4 hover:shadow-lg hover:-translate-y-0.5 transition-all duration-300">
                <div className="flex items-center justify-between mb-3">
                  <div className={cn(
                    'flex h-10 w-10 items-center justify-center rounded-xl',
                    card.color === 'blue' && 'bg-blue-50 text-blue-600',
                    card.color === 'emerald' && 'bg-emerald-50 text-emerald-600',
                    card.color === 'amber' && 'bg-amber-50 text-amber-600',
                    card.color === 'purple' && 'bg-purple-50 text-purple-600',
                  )}>
                    <card.icon className="h-5 w-5" />
                  </div>
                  {card.label === 'Ranking' && stats.ranking <= 2 && (
                    <span className="text-xs font-bold text-amber-600 bg-amber-50 px-2 py-0.5 rounded-full">🏆 Top</span>
                  )}
                </div>
                <p className="text-2xl font-extrabold text-surface-900">{card.value}</p>
                <p className="text-xs text-surface-400 mt-0.5">{card.sub}</p>
              </div>
            ))}
          </div>

          {/* Progress Bars */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="bg-white rounded-2xl border border-surface-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-blue-50 text-blue-600">
                    <Target className="h-5 w-5" />
                  </div>
                  <div>
                    <h3 className="text-sm font-bold text-surface-900">Meta Diaria</h3>
                    <p className="text-xs text-surface-400">Progreso de hoy</p>
                  </div>
                </div>
                <div className="text-right">
                  <p className="text-sm font-extrabold text-surface-900">{formatCurrency(stats.montoHoy)}</p>
                  <p className="text-xs text-surface-400">de {formatCurrency(stats.metaDiaria)}</p>
                </div>
              </div>
              <div className="relative h-3 bg-surface-100 rounded-full overflow-hidden">
                <div
                  className={cn(
                    'absolute inset-y-0 left-0 rounded-full transition-all duration-1000',
                    metaDiariaProgress >= 100 ? 'bg-gradient-to-r from-emerald-500 to-emerald-400' : 'bg-gradient-to-r from-blue-600 to-sky-500',
                  )}
                  style={{ width: `${metaDiariaProgress}%` }}
                />
              </div>
              <div className="flex items-center justify-between mt-2">
                <span className="text-xs font-bold text-blue-600">{metaDiariaProgress.toFixed(0)}%</span>
                <span className="text-xs text-surface-400 flex items-center gap-1">
                  <Flame className="h-3 w-3 text-orange-500" /> Racha: {stats.racha} días
                </span>
              </div>
            </div>

            <div className="bg-white rounded-2xl border border-surface-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-purple-50 text-purple-600">
                    <CalendarDays className="h-5 w-5" />
                  </div>
                  <div>
                    <h3 className="text-sm font-bold text-surface-900">Meta Mensual</h3>
                    <p className="text-xs text-surface-400">{new Date().toLocaleDateString('es-PE', { month: 'long', year: 'numeric' })}</p>
                  </div>
                </div>
                <div className="text-right">
                  <p className="text-sm font-extrabold text-surface-900">{formatCurrency(stats.montoMes)}</p>
                  <p className="text-xs text-surface-400">de {formatCurrency(stats.metaMensual)}</p>
                </div>
              </div>
              <div className="relative h-3 bg-surface-100 rounded-full overflow-hidden">
                <div
                  className={cn(
                    'absolute inset-y-0 left-0 rounded-full transition-all duration-1000',
                    metaMensualProgress >= 100 ? 'bg-gradient-to-r from-emerald-500 to-emerald-400' : 'bg-gradient-to-r from-purple-600 to-violet-500',
                  )}
                  style={{ width: `${metaMensualProgress}%` }}
                />
              </div>
              <div className="flex items-center justify-between mt-2">
                <span className="text-xs font-bold text-purple-600">{metaMensualProgress.toFixed(0)}%</span>
                <span className="text-xs text-surface-400">
                  Faltan {formatCurrency(Math.max(stats.metaMensual - stats.montoMes, 0))}
                </span>
              </div>
            </div>
          </div>

          {/* Quick Actions */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            {[
              { label: 'Nueva Venta', icon: ShoppingCart, href: '/ventas', color: 'from-blue-600 to-blue-500' },
              { label: 'Mis Ventas', icon: BarChart3, href: '/historial-ventas', color: 'from-emerald-600 to-emerald-500' },
              { label: 'Pedidos', icon: Package, href: '/pedidos', color: 'from-amber-600 to-amber-500' },
              { label: 'Clientes', icon: Users, href: '/clientes', color: 'from-purple-600 to-purple-500' },
            ].map(action => (
              <Link
                key={action.label}
                to={action.href}
                className="group flex items-center gap-3 p-4 bg-white rounded-2xl border border-surface-200 hover:shadow-lg hover:-translate-y-0.5 transition-all duration-300"
              >
                <div className={cn('flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br text-white shadow-sm', action.color)}>
                  <action.icon className="h-5 w-5" />
                </div>
                <span className="text-sm font-bold text-surface-700 group-hover:text-surface-900 transition-colors">{action.label}</span>
                <ChevronRight className="h-4 w-4 text-surface-300 ml-auto group-hover:translate-x-0.5 transition-transform" />
              </Link>
            ))}
          </div>

          {/* Recent Sales + Top Products */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="bg-white rounded-2xl border border-surface-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-sm font-bold text-surface-900 flex items-center gap-2">
                  <Clock className="h-4 w-4 text-blue-500" /> Últimas Ventas
                </h3>
                <Link to="/historial-ventas" className="text-xs text-blue-600 font-semibold hover:underline">Ver todas</Link>
              </div>
              <div className="space-y-3">
                {recentSales.map(v => (
                  <div key={v.id} className="flex items-center justify-between p-3 bg-surface-50 rounded-xl">
                    <div className="flex items-center gap-3">
                      <div className={cn(
                        'h-8 w-8 flex items-center justify-center rounded-lg text-xs font-bold',
                        v.estado === 'COMPLETADA' ? 'bg-emerald-50 text-emerald-600' : 'bg-red-50 text-red-600',
                      )}>
                        {v.estado === 'COMPLETADA' ? '✓' : '✕'}
                      </div>
                      <div>
                        <p className="text-sm font-semibold text-surface-900">{v.numero}</p>
                        <p className="text-xs text-surface-400">{v.cliente_nombre}</p>
                      </div>
                    </div>
                    <p className="text-sm font-bold text-surface-900">{formatCurrency(v.total)}</p>
                  </div>
                ))}
              </div>
            </div>

            <div className="bg-white rounded-2xl border border-surface-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-sm font-bold text-surface-900 flex items-center gap-2">
                  <TrendingUp className="h-4 w-4 text-emerald-500" /> Productos Estrella
                </h3>
                <Link to="/productos" className="text-xs text-blue-600 font-semibold hover:underline">Ver catálogo</Link>
              </div>
              <div className="space-y-3">
                {topProducts.map((p, idx) => (
                  <div key={p.id} className="flex items-center gap-3 p-3 bg-surface-50 rounded-xl cursor-pointer hover:bg-surface-100 transition-colors" onClick={() => setSelectedProduct(p)}>
                    <div className="h-8 w-8 flex items-center justify-center rounded-lg bg-white border border-surface-200 text-xs font-extrabold text-surface-400 shrink-0">
                      #{idx + 1}
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-semibold text-surface-900 truncate">{p.nombre}</p>
                      <p className="text-xs text-surface-400">{p.marca_nombre}</p>
                    </div>
                    <div className="text-right shrink-0">
                      <p className="text-sm font-bold text-surface-900">{formatCurrency(p.precio_venta)}</p>
                      <p className={cn('text-xs font-medium', p.stock_actual > 10 ? 'text-emerald-600' : 'text-amber-600')}>
                        Stock: {p.stock_actual}
                      </p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* Motivational Footer */}
          <div className="bg-gradient-to-r from-blue-600 via-blue-700 to-sky-600 rounded-2xl p-6 text-white text-center">
            <Zap className="h-8 w-8 mx-auto mb-2 text-blue-200" />
            <h3 className="text-lg font-extrabold mb-1">¡Sigue así, {usuario?.nombre?.split(' ')[0]}!</h3>
            <p className="text-sm text-blue-100/70 max-w-md mx-auto">
              Estás en el top {stats.ranking} de vendedores este mes. {metaDiariaProgress >= 100 ? '¡Meta diaria cumplida! 🎉' : `Solo faltan ${formatCurrency(stats.metaDiaria - stats.montoHoy)} para tu meta de hoy.`}
            </p>
          </div>
        </>
      )}

      {/* ═══════════════════════════════════════════ */}
      {/* TAB: STOCK                                  */}
      {/* ═══════════════════════════════════════════ */}
      {activeTab === 'stock' && (
        <>
          {/* Stock summary cards */}
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            {[
              { label: 'Total Productos', value: formatNumber(stockStats.total), icon: BoxIcon, color: 'blue', bg: 'bg-blue-50 text-blue-600' },
              { label: 'Stock Normal', value: formatNumber(stockStats.normal), icon: CheckCircle2, color: 'emerald', bg: 'bg-emerald-50 text-emerald-600' },
              { label: 'Stock Bajo', value: formatNumber(stockStats.stockBajo), icon: AlertTriangle, color: 'amber', bg: 'bg-amber-50 text-amber-600' },
              { label: 'Sin Stock', value: formatNumber(stockStats.sinStock), icon: AlertTriangle, color: 'red', bg: 'bg-red-50 text-red-600' },
            ].map(card => (
              <div key={card.label} className="bg-white rounded-2xl border border-surface-200 p-4">
                <div className={cn('flex h-10 w-10 items-center justify-center rounded-xl mb-3', card.bg)}>
                  <card.icon className="h-5 w-5" />
                </div>
                <p className="text-2xl font-extrabold text-surface-900">{card.value}</p>
                <p className="text-xs text-surface-400 mt-0.5">{card.label}</p>
              </div>
            ))}
          </div>

          {/* Value card */}
          <div className="bg-gradient-to-r from-emerald-600 to-teal-500 rounded-2xl p-5 text-white flex items-center justify-between">
            <div>
              <p className="text-sm text-emerald-100">Valor total del inventario disponible</p>
              <p className="text-3xl font-extrabold">{formatCurrency(stockStats.valorTotal)}</p>
            </div>
            <Warehouse className="h-12 w-12 text-emerald-200/50" />
          </div>

          {/* Search & Table */}
          <div className="bg-white rounded-2xl border border-surface-200 p-5">
            <div className="flex items-center justify-between mb-4 gap-4">
              <h3 className="text-sm font-bold text-surface-900 shrink-0">Inventario Disponible</h3>
              <div className="relative flex-1 max-w-sm">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
                <input
                  type="text"
                  placeholder="Buscar producto, SKU o marca..."
                  value={stockSearch}
                  onChange={e => setStockSearch(e.target.value)}
                  className="w-full pl-10 pr-4 py-2.5 text-sm bg-surface-50 border border-surface-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/30 focus:border-blue-400 transition-all"
                />
              </div>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-left text-xs text-surface-500 border-b border-surface-100">
                    <th className="pb-3 font-semibold">Producto</th>
                    <th className="pb-3 font-semibold">SKU</th>
                    <th className="pb-3 font-semibold text-center">Stock</th>
                    <th className="pb-3 font-semibold text-center">Mín.</th>
                    <th className="pb-3 font-semibold text-right">Precio</th>
                    <th className="pb-3 font-semibold text-center">Estado</th>
                    <th className="pb-3 font-semibold text-center">Acción</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-surface-50">
                  {filteredStock.map(p => {
                    const estado = p.stock_actual <= 0 ? 'sin-stock' : p.stock_actual <= (p.stock_minimo || 5) ? 'bajo' : 'normal';
                    return (
                      <tr key={p.id} className="hover:bg-surface-50 transition-colors">
                        <td className="py-3">
                          <div className="flex items-center gap-3">
                            {p.imagen_url ? (
                              <img src={p.imagen_url} alt="" className="h-9 w-9 rounded-lg object-cover" />
                            ) : (
                              <div className="h-9 w-9 rounded-lg bg-surface-100 flex items-center justify-center">
                                <Package className="h-4 w-4 text-surface-400" />
                              </div>
                            )}
                            <div>
                              <p className="font-semibold text-surface-900 truncate max-w-[200px]">{p.nombre}</p>
                              <p className="text-xs text-surface-400">{p.marca_nombre}</p>
                            </div>
                          </div>
                        </td>
                        <td className="py-3 text-surface-500 font-mono text-xs">{p.sku || '—'}</td>
                        <td className="py-3 text-center font-bold text-surface-900">{formatNumber(p.stock_actual)}</td>
                        <td className="py-3 text-center text-surface-400">{p.stock_minimo || 5}</td>
                        <td className="py-3 text-right font-semibold">{formatCurrency(p.precio_venta)}</td>
                        <td className="py-3 text-center">
                          <span className={cn(
                            'text-[10px] font-bold px-2 py-1 rounded-full',
                            estado === 'normal' && 'bg-emerald-50 text-emerald-700',
                            estado === 'bajo' && 'bg-amber-50 text-amber-700',
                            estado === 'sin-stock' && 'bg-red-50 text-red-700',
                          )}>
                            {estado === 'normal' ? 'OK' : estado === 'bajo' ? 'BAJO' : 'AGOTADO'}
                          </span>
                        </td>
                        <td className="py-3 text-center">
                          <button
                            onClick={() => setSelectedProduct(p)}
                            title="Ver detalle"
                            className="p-1.5 rounded-lg hover:bg-surface-100 text-surface-400 hover:text-blue-600 transition-colors"
                          >
                            <Eye className="h-4 w-4" />
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                  {filteredStock.length === 0 && (
                    <tr><td colSpan={7} className="py-8 text-center text-surface-400 text-sm">No se encontraron productos</td></tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </>
      )}

      {/* ═══════════════════════════════════════════ */}
      {/* TAB: CLIENTES                               */}
      {/* ═══════════════════════════════════════════ */}
      {activeTab === 'clientes' && (
        <>
          <div className="flex items-center justify-between gap-4">
            <div className="relative flex-1 max-w-sm">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
              <input
                type="text"
                placeholder="Buscar por nombre o documento..."
                value={clienteSearch}
                onChange={e => setClienteSearch(e.target.value)}
                className="w-full pl-10 pr-4 py-2.5 text-sm bg-surface-50 border border-surface-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500/30 focus:border-blue-400 transition-all"
              />
            </div>
            <Button onClick={openNewCliente} className="gap-2">
              <Plus className="h-4 w-4" /> Nuevo Cliente
            </Button>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {clientes.map(c => (
              <div key={c.id} className="bg-white rounded-2xl border border-surface-200 p-5 hover:shadow-lg transition-all group">
                <div className="flex items-start justify-between mb-3">
                  <div className="flex items-center gap-3">
                    <div className="h-11 w-11 rounded-full bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center text-white font-bold text-sm">
                      {c.nombre.substring(0, 2).toUpperCase()}
                    </div>
                    <div>
                      <p className="font-bold text-surface-900">{c.nombre}</p>
                      <p className="text-xs text-surface-400">{c.tipo_documento}: {c.numero_documento}</p>
                    </div>
                  </div>
                  <button
                    onClick={() => openEditCliente(c)}
                    className="p-1.5 rounded-lg opacity-0 group-hover:opacity-100 hover:bg-surface-100 text-surface-400 hover:text-blue-600 transition-all"
                    title="Editar"
                  >
                    <Edit className="h-4 w-4" />
                  </button>
                </div>
                <div className="space-y-1.5 text-xs text-surface-500">
                  {c.email && (
                    <p className="flex items-center gap-2"><Mail className="h-3.5 w-3.5 text-surface-400" /> {c.email}</p>
                  )}
                  {c.telefono && (
                    <p className="flex items-center gap-2"><Phone className="h-3.5 w-3.5 text-surface-400" /> {c.telefono}</p>
                  )}
                </div>
                <div className="flex items-center justify-between mt-4 pt-3 border-t border-surface-100 text-xs">
                  <span className={cn('font-bold', c.activo ? 'text-emerald-600' : 'text-red-500')}>
                    {c.activo ? 'Activo' : 'Inactivo'}
                  </span>
                  <span className="text-surface-400">
                    {c.puntos_acumulados ? `${formatNumber(c.puntos_acumulados)} puntos` : 'Sin puntos'}
                  </span>
                </div>
              </div>
            ))}
            {clientes.length === 0 && (
              <div className="col-span-full text-center py-12 text-surface-400">
                <Users className="h-10 w-10 mx-auto mb-2 text-surface-300" />
                <p className="font-medium">No se encontraron clientes</p>
                <p className="text-sm mt-1">Crea uno nuevo para comenzar</p>
              </div>
            )}
          </div>
        </>
      )}

      {/* ═══════════════════════════════════════════ */}
      {/* MODAL: Cliente Form                         */}
      {/* ═══════════════════════════════════════════ */}
      <Modal
        isOpen={showClienteForm}
        onClose={() => { setShowClienteForm(false); setEditingCliente(null); }}
        title={editingCliente ? 'Editar Cliente' : 'Nuevo Cliente'}
        size="lg"
      >
        <form onSubmit={clienteForm.handleSubmit(onSubmitCliente)} className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <Select
              label="Tipo Doc."
              {...clienteForm.register('tipo_documento')}
              options={[
                { value: 'DNI', label: 'DNI' },
                { value: 'RUC', label: 'RUC' },
                { value: 'CE', label: 'CE' },
                { value: 'PASAPORTE', label: 'Pasaporte' },
              ]}
              error={clienteForm.formState.errors.tipo_documento?.message}
            />
            <Input
              label="Nro. Documento"
              {...clienteForm.register('numero_documento')}
              error={clienteForm.formState.errors.numero_documento?.message}
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Nombre Completo"
              {...clienteForm.register('nombre')}
              error={clienteForm.formState.errors.nombre?.message}
            />
            <Input
              label="Email"
              type="email"
              {...clienteForm.register('email')}
              error={clienteForm.formState.errors.email?.message}
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <Input
              label="Teléfono"
              {...clienteForm.register('telefono')}
              error={clienteForm.formState.errors.telefono?.message}
            />
            <Input
              label="Dirección"
              {...clienteForm.register('direccion')}
              error={clienteForm.formState.errors.direccion?.message}
            />
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <Button type="button" variant="ghost" onClick={() => { setShowClienteForm(false); setEditingCliente(null); }}>
              Cancelar
            </Button>
            <Button type="submit" isLoading={clienteMutation.isPending}>
              {editingCliente ? 'Guardar Cambios' : 'Crear Cliente'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* ═══════════════════════════════════════════ */}
      {/* MODAL: Product Detail                       */}
      {/* ═══════════════════════════════════════════ */}
      <Modal
        isOpen={!!selectedProduct}
        onClose={() => setSelectedProduct(null)}
        title="Detalle del Producto"
        size="lg"
      >
        {selectedProduct && (
          <div className="space-y-4">
            <div className="flex items-start gap-4">
              {selectedProduct.imagen_url ? (
                <img src={selectedProduct.imagen_url} alt="" className="h-24 w-24 rounded-2xl object-cover border border-surface-200" />
              ) : (
                <div className="h-24 w-24 rounded-2xl bg-surface-100 flex items-center justify-center">
                  <Package className="h-10 w-10 text-surface-300" />
                </div>
              )}
              <div className="flex-1">
                <h3 className="text-lg font-bold text-surface-900">{selectedProduct.nombre}</h3>
                <p className="text-sm text-surface-500 mt-0.5">{selectedProduct.marca_nombre} &bull; {selectedProduct.categoria_nombre}</p>
                {selectedProduct.sku && (
                  <p className="text-xs text-surface-400 font-mono mt-1">SKU: {selectedProduct.sku}</p>
                )}
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div className="bg-surface-50 rounded-xl p-3 text-center">
                <p className="text-xs text-surface-400">Precio Compra</p>
                <p className="text-lg font-bold text-surface-900">{formatCurrency(selectedProduct.precio_compra)}</p>
              </div>
              <div className="bg-surface-50 rounded-xl p-3 text-center">
                <p className="text-xs text-surface-400">Precio Venta</p>
                <p className="text-lg font-bold text-blue-600">{formatCurrency(selectedProduct.precio_venta)}</p>
              </div>
              <div className="bg-surface-50 rounded-xl p-3 text-center">
                <p className="text-xs text-surface-400">Margen</p>
                <p className="text-lg font-bold text-emerald-600">
                  {selectedProduct.precio_compra > 0
                    ? `${(((selectedProduct.precio_venta - selectedProduct.precio_compra) / selectedProduct.precio_compra) * 100).toFixed(1)}%`
                    : '—'}
                </p>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="bg-surface-50 rounded-xl p-3">
                <p className="text-xs text-surface-400 mb-1">Stock Actual</p>
                <div className="flex items-center gap-2">
                  <p className={cn(
                    'text-2xl font-extrabold',
                    selectedProduct.stock_actual <= 0 ? 'text-red-600' :
                    selectedProduct.stock_actual <= (selectedProduct.stock_minimo || 5) ? 'text-amber-600' : 'text-emerald-600',
                  )}>
                    {formatNumber(selectedProduct.stock_actual)}
                  </p>
                  <span className="text-xs text-surface-400">/ mín. {selectedProduct.stock_minimo || 5}</span>
                </div>
              </div>
              <div className="bg-surface-50 rounded-xl p-3">
                <p className="text-xs text-surface-400 mb-1">Valor en Inventario</p>
                <p className="text-2xl font-extrabold text-surface-900">
                  {formatCurrency(selectedProduct.precio_venta * selectedProduct.stock_actual)}
                </p>
              </div>
            </div>

            {selectedProduct.descripcion && (
              <div>
                <p className="text-xs text-surface-400 mb-1">Descripción</p>
                <p className="text-sm text-surface-600">{selectedProduct.descripcion}</p>
              </div>
            )}

            <div className="flex justify-end pt-2">
              <Link
                to="/ventas"
                className="inline-flex items-center gap-2 px-5 py-2.5 bg-blue-600 text-white text-sm font-bold rounded-xl hover:bg-blue-700 transition-colors"
                onClick={() => setSelectedProduct(null)}
              >
                <ShoppingCart className="h-4 w-4" /> Vender este producto
              </Link>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
