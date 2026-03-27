import { useState, useMemo } from 'react';
import { Link } from 'react-router-dom';
import {
  ShoppingCart,
  Search,
  Star,
  Heart,
  Eye,
  Package,
  Phone,
  Mail,
  MapPin,
  Clock,
  Zap,
  Grid3X3,
  List,
  X,
  Plus,
  Minus,
  Truck,
  Shield,
  RotateCcw,
  CreditCard,
  Instagram,
  Facebook,
  CheckCircle,
  Banknote,
  ArrowLeft,
  Store,
  User,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { cn, formatCurrency } from '@/shared/helpers';
import { demoProductos, demoCategorias, demoStorefrontConfig } from '@/infrastructure/demo/demoData';
import type { Producto } from '@/core/entities/catalogo';

// ═══════════════════════════════════════════════════════════
// Tienda Online — Customer-facing storefront
// ═══════════════════════════════════════════════════════════

interface CartItem {
  producto: Producto;
  cantidad: number;
}

export function TiendaOnlinePage() {
  const [search, setSearch] = useState('');
  const [selectedCat, setSelectedCat] = useState<number | null>(null);
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [cart, setCart] = useState<CartItem[]>([]);
  const [showCart, setShowCart] = useState(false);
  const [viewProduct, setViewProduct] = useState<Producto | null>(null);
  const [wishlist, setWishlist] = useState<number[]>([]);
  const [showCheckout, setShowCheckout] = useState(false);
  const [orderComplete, setOrderComplete] = useState(false);

  const config = demoStorefrontConfig;
  const productos = demoProductos;
  const categorias = demoCategorias;

  const filtered = useMemo(() => {
    let items = productos.filter(p => p.activo && p.stock_actual > 0);
    if (search) {
      const q = search.toLowerCase();
      items = items.filter(p => p.nombre.toLowerCase().includes(q) || p.descripcion?.toLowerCase().includes(q));
    }
    if (selectedCat) items = items.filter(p => p.categoria_id === selectedCat);
    return items;
  }, [productos, search, selectedCat]);

  const addToCart = (producto: Producto) => {
    setCart(prev => {
      const existing = prev.find(c => c.producto.id === producto.id);
      if (existing) return prev.map(c => c.producto.id === producto.id ? { ...c, cantidad: c.cantidad + 1 } : c);
      return [...prev, { producto, cantidad: 1 }];
    });
  };

  const removeFromCart = (id: number) => setCart(prev => prev.filter(c => c.producto.id !== id));

  const updateQty = (id: number, delta: number) => {
    setCart(prev => prev.map(c => {
      if (c.producto.id !== id) return c;
      const newQty = c.cantidad + delta;
      return newQty <= 0 ? c : { ...c, cantidad: newQty };
    }));
  };

  const toggleWishlist = (id: number) => {
    setWishlist(prev => prev.includes(id) ? prev.filter(i => i !== id) : [...prev, id]);
  };

  const cartTotal = cart.reduce((sum, c) => sum + c.producto.precio_venta * c.cantidad, 0);
  const cartCount = cart.reduce((sum, c) => sum + c.cantidad, 0);

  return (
    <div className="min-h-screen bg-white">
      {/* ═══ Top Bar ═══ */}
      <div className="bg-surface-900 text-white text-xs py-2">
        <div className="max-w-7xl mx-auto px-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <span className="flex items-center gap-1"><Truck className="h-3 w-3" /> Envío gratis desde S/199</span>
            <span className="hidden sm:flex items-center gap-1"><RotateCcw className="h-3 w-3" /> 30 días de devolución</span>
          </div>
          <div className="flex items-center gap-4">
            <a href={`tel:${config.telefono}`} className="flex items-center gap-1 hover:text-blue-300 transition-colors">
              <Phone className="h-3 w-3" /> {config.telefono}
            </a>
            <span className="hidden sm:flex items-center gap-1"><Clock className="h-3 w-3" /> {config.horario}</span>
          </div>
        </div>
      </div>

      {/* ═══ Navbar ═══ */}
      <nav className="sticky top-0 z-50 bg-white/95 backdrop-blur-xl border-b border-surface-100 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 flex items-center justify-between h-16">
          {/* Logo */}
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-sky-500 shadow-md shadow-blue-500/20">
              <Zap className="h-4.5 w-4.5 text-white" />
            </div>
            <div>
              <span className="text-lg font-extrabold tracking-tight text-surface-900">{config.nombre}</span>
              <p className="text-[9px] text-surface-400 -mt-0.5 font-medium">Tienda Online</p>
            </div>
          </div>

          {/* Search */}
          <div className="hidden md:flex flex-1 max-w-xl mx-8">
            <div className="relative w-full">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
              <input
                type="text"
                value={search}
                onChange={e => setSearch(e.target.value)}
                placeholder="Buscar productos..."
                className="w-full pl-10 pr-4 py-2.5 text-sm rounded-xl border border-surface-200 bg-surface-50 focus:bg-white focus:border-primary-400 focus:ring-2 focus:ring-primary-100 transition-all outline-none"
              />
            </div>
          </div>

          {/* Right actions */}
          <div className="flex items-center gap-3">
            <button
              className="relative p-2 rounded-xl hover:bg-surface-50 transition-colors text-surface-600"
              onClick={() => setShowCart(true)}
            >
              <ShoppingCart className="h-5 w-5" />
              {cartCount > 0 && (
                <span className="absolute -top-0.5 -right-0.5 flex h-5 w-5 items-center justify-center rounded-full bg-blue-600 text-white text-[10px] font-bold">
                  {cartCount}
                </span>
              )}
            </button>
            <Link
              to="/login"
              className="hidden sm:inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-blue-500 rounded-xl shadow-sm hover:shadow-md transition-all"
            >
              Iniciar sesión
            </Link>
          </div>
        </div>
      </nav>

      {/* ═══ Hero Banner ═══ */}
      <section className="relative bg-gradient-to-br from-blue-600 via-blue-700 to-sky-600 py-12 lg:py-16 overflow-hidden">
        <div className="absolute inset-0">
          <div className="absolute top-0 right-0 w-96 h-96 bg-white/5 rounded-full -translate-y-1/2 translate-x-1/2" />
          <div className="absolute bottom-0 left-0 w-72 h-72 bg-sky-400/10 rounded-full translate-y-1/2 -translate-x-1/2" />
        </div>
        <div className="relative max-w-7xl mx-auto px-4 text-center">
          <h1 className="text-3xl sm:text-4xl lg:text-5xl font-extrabold text-white tracking-tight mb-4">
            Tecnología que inspira
          </h1>
          <p className="text-blue-100/80 text-lg max-w-xl mx-auto mb-6">
            Encuentra los mejores productos Apple, Samsung, Logitech y más. Envío rápido y garantía oficial.
          </p>
          <div className="flex flex-wrap items-center justify-center gap-6 text-sm text-blue-100/60">
            <span className="flex items-center gap-1.5"><Truck className="h-4 w-4" /> Envío gratis</span>
            <span className="flex items-center gap-1.5"><Shield className="h-4 w-4" /> Garantía oficial</span>
            <span className="flex items-center gap-1.5"><CreditCard className="h-4 w-4" /> Pago seguro</span>
            <span className="flex items-center gap-1.5"><RotateCcw className="h-4 w-4" /> Devolución fácil</span>
          </div>
        </div>
      </section>

      {/* ═══ Categories ═══ */}
      <section className="py-6 border-b border-surface-100 bg-surface-50">
        <div className="max-w-7xl mx-auto px-4">
          <div className="flex items-center gap-3 overflow-x-auto pb-1 scrollbar-none">
            <button
              onClick={() => setSelectedCat(null)}
              className={cn(
                'shrink-0 px-4 py-2 rounded-xl text-sm font-medium transition-all',
                !selectedCat ? 'bg-blue-600 text-white shadow-md shadow-blue-500/20' : 'bg-white text-surface-600 border border-surface-200 hover:border-surface-300',
              )}
            >
              Todos
            </button>
            {categorias.map(cat => (
              <button
                key={cat.id}
                onClick={() => setSelectedCat(cat.id === selectedCat ? null : cat.id)}
                className={cn(
                  'shrink-0 px-4 py-2 rounded-xl text-sm font-medium transition-all',
                  selectedCat === cat.id ? 'bg-blue-600 text-white shadow-md shadow-blue-500/20' : 'bg-white text-surface-600 border border-surface-200 hover:border-surface-300',
                )}
              >
                {cat.nombre}
              </button>
            ))}
          </div>
        </div>
      </section>

      {/* ═══ Products Grid ═══ */}
      <section className="py-8 lg:py-12">
        <div className="max-w-7xl mx-auto px-4">
          {/* Results header */}
          <div className="flex items-center justify-between mb-6">
            <p className="text-sm text-surface-500">
              <span className="font-semibold text-surface-900">{filtered.length}</span> productos encontrados
            </p>
            <div className="flex items-center gap-2">
              <button onClick={() => setViewMode('grid')} className={cn('p-2 rounded-lg', viewMode === 'grid' ? 'bg-surface-100 text-surface-900' : 'text-surface-400')}>
                <Grid3X3 className="h-4 w-4" />
              </button>
              <button onClick={() => setViewMode('list')} className={cn('p-2 rounded-lg', viewMode === 'list' ? 'bg-surface-100 text-surface-900' : 'text-surface-400')}>
                <List className="h-4 w-4" />
              </button>
            </div>
          </div>

          {/* Mobile search */}
          <div className="md:hidden mb-4">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
              <input
                type="text"
                value={search}
                onChange={e => setSearch(e.target.value)}
                placeholder="Buscar productos..."
                className="w-full pl-10 pr-4 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-primary-400 focus:ring-2 focus:ring-primary-100 transition-all outline-none"
              />
            </div>
          </div>

          {filtered.length === 0 ? (
            <div className="text-center py-16">
              <Package className="h-16 w-16 text-surface-200 mx-auto mb-4" />
              <h3 className="text-lg font-bold text-surface-700 mb-1">No se encontraron productos</h3>
              <p className="text-sm text-surface-400">Intenta con otra búsqueda o categoría</p>
            </div>
          ) : (
            <div className={cn(
              viewMode === 'grid'
                ? 'grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4 lg:gap-6'
                : 'space-y-4',
            )}>
              {filtered.map(producto => (
                viewMode === 'grid' ? (
                  <ProductCardGrid
                    key={producto.id}
                    producto={producto}
                    onAddToCart={addToCart}
                    onView={setViewProduct}
                    isInWishlist={wishlist.includes(producto.id)}
                    onToggleWishlist={() => toggleWishlist(producto.id)}
                  />
                ) : (
                  <ProductCardList
                    key={producto.id}
                    producto={producto}
                    onAddToCart={addToCart}
                    onView={setViewProduct}
                  />
                )
              ))}
            </div>
          )}
        </div>
      </section>

      {/* ═══ Features ═══ */}
      <section className="py-12 bg-surface-50 border-t border-surface-100">
        <div className="max-w-7xl mx-auto px-4">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-6">
            {[
              { icon: Truck, title: 'Envío Gratis', desc: 'En compras desde S/199' },
              { icon: Shield, title: 'Garantía Oficial', desc: 'Todos nuestros productos' },
              { icon: CreditCard, title: 'Pago Seguro', desc: 'Tarjeta, Yape, Plin' },
              { icon: RotateCcw, title: 'Devoluciones', desc: '30 días sin preguntas' },
            ].map(f => (
              <div key={f.title} className="flex items-center gap-3 p-4 bg-white rounded-2xl border border-surface-200">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-blue-50 text-blue-600 shrink-0">
                  <f.icon className="h-5 w-5" />
                </div>
                <div>
                  <p className="text-sm font-bold text-surface-900">{f.title}</p>
                  <p className="text-xs text-surface-500">{f.desc}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══ Footer ═══ */}
      <footer className="bg-surface-900 text-white py-12">
        <div className="max-w-7xl mx-auto px-4">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8 mb-8">
            <div>
              <div className="flex items-center gap-2.5 mb-3">
                <div className="flex h-8 w-8 items-center justify-center rounded-xl bg-gradient-to-br from-blue-500 to-sky-500">
                  <Zap className="h-4 w-4 text-white" />
                </div>
                <span className="text-lg font-extrabold">{config.nombre}</span>
              </div>
              <p className="text-sm text-surface-400 leading-relaxed">{config.descripcion}</p>
            </div>
            <div>
              <h4 className="text-sm font-semibold mb-3 text-surface-300 uppercase tracking-wider">Contacto</h4>
              <div className="space-y-2 text-sm text-surface-400">
                <p className="flex items-center gap-2"><MapPin className="h-4 w-4 shrink-0" />{config.direccion}</p>
                <p className="flex items-center gap-2"><Phone className="h-4 w-4 shrink-0" />{config.telefono}</p>
                <p className="flex items-center gap-2"><Mail className="h-4 w-4 shrink-0" />{config.email}</p>
              </div>
            </div>
            <div>
              <h4 className="text-sm font-semibold mb-3 text-surface-300 uppercase tracking-wider">Síguenos</h4>
              <div className="flex items-center gap-3">
                <a href={config.redes_sociales.facebook} className="flex h-10 w-10 items-center justify-center rounded-xl bg-surface-800 hover:bg-blue-600 transition-colors">
                  <Facebook className="h-5 w-5" />
                </a>
                <a href={config.redes_sociales.instagram} className="flex h-10 w-10 items-center justify-center rounded-xl bg-surface-800 hover:bg-pink-600 transition-colors">
                  <Instagram className="h-5 w-5" />
                </a>
              </div>
            </div>
          </div>
          <div className="pt-6 border-t border-surface-800 text-center text-xs text-surface-500">
            © 2026 {config.nombre}. Powered by <span className="text-blue-400 font-semibold">ShopFlow</span>
          </div>
        </div>
      </footer>

      {/* ═══ Cart Drawer ═══ */}
      {showCart && (
        <>
          <div className="fixed inset-0 bg-surface-950/40 backdrop-blur-sm z-50" onClick={() => setShowCart(false)} />
          <div className="fixed right-0 top-0 bottom-0 w-full max-w-md bg-white z-50 shadow-2xl flex flex-col animate-slide-in-right">
            <div className="flex items-center justify-between p-4 border-b border-surface-100">
              <h2 className="text-lg font-bold text-surface-900 flex items-center gap-2">
                <ShoppingCart className="h-5 w-5 text-blue-600" />
                Carrito ({cartCount})
              </h2>
              <button onClick={() => setShowCart(false)} className="p-2 hover:bg-surface-100 rounded-xl transition-colors">
                <X className="h-5 w-5 text-surface-500" />
              </button>
            </div>
            <div className="flex-1 overflow-y-auto p-4">
              {cart.length === 0 ? (
                <div className="text-center py-12">
                  <ShoppingCart className="h-12 w-12 text-surface-200 mx-auto mb-3" />
                  <p className="text-surface-500 font-medium">Tu carrito está vacío</p>
                  <p className="text-sm text-surface-400 mt-1">Agrega productos para comenzar</p>
                </div>
              ) : (
                <div className="space-y-3">
                  {cart.map(item => (
                    <div key={item.producto.id} className="flex items-center gap-3 p-3 bg-surface-50 rounded-xl">
                      <div className="flex h-16 w-16 items-center justify-center rounded-xl bg-white border border-surface-200 shrink-0">
                        <Package className="h-6 w-6 text-surface-300" />
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-semibold text-surface-900 truncate">{item.producto.nombre}</p>
                        <p className="text-sm font-bold text-blue-600">{formatCurrency(item.producto.precio_venta)}</p>
                        <div className="flex items-center gap-2 mt-1">
                          <button onClick={() => updateQty(item.producto.id, -1)} className="h-6 w-6 flex items-center justify-center rounded-md bg-surface-200 hover:bg-surface-300 transition-colors">
                            <Minus className="h-3 w-3" />
                          </button>
                          <span className="text-sm font-bold w-6 text-center">{item.cantidad}</span>
                          <button onClick={() => updateQty(item.producto.id, 1)} className="h-6 w-6 flex items-center justify-center rounded-md bg-surface-200 hover:bg-surface-300 transition-colors">
                            <Plus className="h-3 w-3" />
                          </button>
                        </div>
                      </div>
                      <button onClick={() => removeFromCart(item.producto.id)} className="p-1 text-surface-300 hover:text-danger-500 transition-colors">
                        <X className="h-4 w-4" />
                      </button>
                    </div>
                  ))}
                </div>
              )}
            </div>
            {cart.length > 0 && (
              <div className="p-4 border-t border-surface-100 space-y-3">
                <div className="flex justify-between items-center">
                  <span className="text-surface-500">Total</span>
                  <span className="text-xl font-extrabold text-surface-900">{formatCurrency(cartTotal)}</span>
                </div>
                <button
                  onClick={() => { setShowCart(false); setShowCheckout(true); }}
                  className="w-full py-3 px-4 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-bold rounded-xl shadow-lg shadow-blue-500/25 hover:shadow-xl transition-all text-sm"
                >
                  Proceder al pago
                </button>
                <button onClick={() => setShowCart(false)} className="w-full py-2.5 text-sm font-medium text-surface-600 hover:text-surface-900 transition-colors">
                  Seguir comprando
                </button>
              </div>
            )}
          </div>
        </>
      )}

      {/* ═══ Product Detail Modal ═══ */}
      {viewProduct && (
        <>
          <div className="fixed inset-0 bg-surface-950/40 backdrop-blur-sm z-50" onClick={() => setViewProduct(null)} />
          <div className="fixed inset-4 sm:inset-auto sm:top-1/2 sm:left-1/2 sm:-translate-x-1/2 sm:-translate-y-1/2 sm:w-full sm:max-w-2xl bg-white rounded-2xl z-50 shadow-2xl overflow-y-auto max-h-[90vh] animate-scale-in">
            <div className="p-6">
              <button onClick={() => setViewProduct(null)} className="absolute top-4 right-4 p-2 hover:bg-surface-100 rounded-xl">
                <X className="h-5 w-5 text-surface-500" />
              </button>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
                <div className="flex items-center justify-center bg-surface-50 rounded-2xl p-8 min-h-[200px]">
                  <Package className="h-24 w-24 text-surface-200" />
                </div>
                <div>
                  <div className="flex items-center gap-2 mb-2">
                    {viewProduct.categoria_nombre && (
                      <span className="text-xs font-semibold text-blue-700 bg-blue-50 px-2 py-0.5 rounded-full">{viewProduct.categoria_nombre}</span>
                    )}
                    {viewProduct.marca_nombre && (
                      <span className="text-xs font-semibold text-surface-500 bg-surface-100 px-2 py-0.5 rounded-full">{viewProduct.marca_nombre}</span>
                    )}
                  </div>
                  <h2 className="text-xl font-extrabold text-surface-900 mb-2">{viewProduct.nombre}</h2>
                  <p className="text-sm text-surface-500 mb-4 leading-relaxed">{viewProduct.descripcion}</p>
                  <div className="flex items-center gap-1 mb-4">
                    {[1,2,3,4,5].map(i => (
                      <Star key={i} className={cn('h-4 w-4', i <= 4 ? 'fill-amber-400 text-amber-400' : 'fill-surface-200 text-surface-200')} />
                    ))}
                    <span className="text-xs text-surface-400 ml-1">(4.0)</span>
                  </div>
                  <p className="text-3xl font-extrabold text-surface-900 mb-1">{formatCurrency(viewProduct.precio_venta)}</p>
                  <p className="text-sm text-surface-400 mb-4">
                    <span className={cn('font-medium', viewProduct.stock_actual > 5 ? 'text-emerald-600' : 'text-amber-600')}>
                      {viewProduct.stock_actual > 5 ? '✅ En stock' : `⚠️ Últimas ${viewProduct.stock_actual} unidades`}
                    </span>
                  </p>
                  <div className="flex gap-3">
                    <button
                      onClick={() => { addToCart(viewProduct); setViewProduct(null); setShowCart(true); }}
                      className="flex-1 py-3 px-4 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-bold rounded-xl shadow-lg shadow-blue-500/25 hover:shadow-xl transition-all text-sm flex items-center justify-center gap-2"
                    >
                      <ShoppingCart className="h-4 w-4" /> Agregar al carrito
                    </button>
                    <button
                      onClick={() => toggleWishlist(viewProduct.id)}
                      className={cn('p-3 rounded-xl border transition-all', wishlist.includes(viewProduct.id) ? 'bg-red-50 border-red-200 text-red-500' : 'border-surface-200 text-surface-400 hover:border-surface-300')}
                    >
                      <Heart className={cn('h-5 w-5', wishlist.includes(viewProduct.id) && 'fill-current')} />
                    </button>
                  </div>
                  <div className="mt-6 space-y-2 text-xs text-surface-500">
                    <p className="flex items-center gap-2"><Truck className="h-3.5 w-3.5" /> Envío gratis a todo el país</p>
                    <p className="flex items-center gap-2"><Shield className="h-3.5 w-3.5" /> Garantía oficial del fabricante</p>
                    <p className="flex items-center gap-2"><RotateCcw className="h-3.5 w-3.5" /> 30 días para devoluciones</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </>
      )}

      {/* ═══ Checkout Modal ═══ */}
      {showCheckout && (
        <CheckoutModal
          cart={cart}
          cartTotal={cartTotal}
          onClose={() => setShowCheckout(false)}
          onComplete={() => {
            setShowCheckout(false);
            setOrderComplete(true);
            setCart([]);
          }}
        />
      )}

      {/* ═══ Order Success ═══ */}
      {orderComplete && (
        <>
          <div className="fixed inset-0 bg-surface-950/40 backdrop-blur-sm z-50" onClick={() => setOrderComplete(false)} />
          <div className="fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-full max-w-md bg-white rounded-2xl z-50 shadow-2xl p-8 text-center animate-scale-in">
            <div className="flex h-20 w-20 items-center justify-center rounded-full bg-emerald-50 mx-auto mb-4">
              <CheckCircle className="h-10 w-10 text-emerald-500" />
            </div>
            <h2 className="text-2xl font-extrabold text-surface-900 mb-2">¡Pedido Confirmado!</h2>
            <p className="text-sm text-surface-500 mb-1">Tu pedido ha sido registrado exitosamente.</p>
            <p className="text-xs text-surface-400 mb-6">Recibirás un email de confirmación con los detalles de tu compra.</p>
            <p className="text-lg font-bold text-surface-900 bg-surface-50 rounded-xl py-3 px-4 mb-6">
              Pedido N° <span className="text-blue-600">PED-{String(Date.now()).slice(-6)}</span>
            </p>
            <button
              onClick={() => setOrderComplete(false)}
              className="w-full py-3 px-4 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-bold rounded-xl shadow-lg shadow-blue-500/25 hover:shadow-xl transition-all text-sm"
            >
              Seguir Comprando
            </button>
          </div>
        </>
      )}
    </div>
  );
}

// ── Checkout Modal ──
type CheckoutStep = 'info' | 'delivery' | 'payment' | 'confirm';

function CheckoutModal({
  cart,
  cartTotal,
  onClose,
  onComplete,
}: {
  cart: CartItem[];
  cartTotal: number;
  onClose: () => void;
  onComplete: () => void;
}) {
  const [step, setStep] = useState<CheckoutStep>('info');
  const [customerInfo, setCustomerInfo] = useState({
    nombres: '', apellidos: '', email: '', telefono: '', documento: '',
  });
  const [deliveryType, setDeliveryType] = useState<'envio' | 'recojo'>('envio');
  const [address, setAddress] = useState('');
  const [paymentMethod, setPaymentMethod] = useState<'tarjeta' | 'yape' | 'transferencia' | 'efectivo'>('tarjeta');
  const [isProcessing, setIsProcessing] = useState(false);

  const envio = deliveryType === 'envio' ? (cartTotal >= 199 ? 0 : 15) : 0;
  const total = cartTotal + envio;

  const canContinue = () => {
    if (step === 'info') return customerInfo.nombres && customerInfo.email && customerInfo.telefono;
    if (step === 'delivery') return deliveryType === 'recojo' || address.length > 5;
    return true;
  };

  const handleNext = () => {
    if (step === 'info') setStep('delivery');
    else if (step === 'delivery') setStep('payment');
    else if (step === 'payment') setStep('confirm');
    else if (step === 'confirm') {
      setIsProcessing(true);
      setTimeout(() => {
        setIsProcessing(false);
        toast.success('¡Pedido realizado con éxito!');
        onComplete();
      }, 1500);
    }
  };

  const handleBack = () => {
    if (step === 'delivery') setStep('info');
    else if (step === 'payment') setStep('delivery');
    else if (step === 'confirm') setStep('payment');
  };

  const steps: { key: CheckoutStep; label: string }[] = [
    { key: 'info', label: 'Datos' },
    { key: 'delivery', label: 'Entrega' },
    { key: 'payment', label: 'Pago' },
    { key: 'confirm', label: 'Confirmar' },
  ];
  const currentIdx = steps.findIndex(s => s.key === step);

  return (
    <>
      <div className="fixed inset-0 bg-surface-950/40 backdrop-blur-sm z-50" onClick={onClose} />
      <div className="fixed inset-2 sm:inset-auto sm:top-1/2 sm:left-1/2 sm:-translate-x-1/2 sm:-translate-y-1/2 sm:w-full sm:max-w-lg bg-white rounded-2xl z-50 shadow-2xl flex flex-col max-h-[90vh] animate-scale-in">
        {/* Header */}
        <div className="flex items-center justify-between p-5 border-b border-surface-100">
          <div className="flex items-center gap-3">
            {step !== 'info' && (
              <button onClick={handleBack} className="p-1.5 rounded-lg hover:bg-surface-100 transition-colors">
                <ArrowLeft className="h-4 w-4 text-surface-500" />
              </button>
            )}
            <h2 className="text-lg font-bold text-surface-900">Checkout</h2>
          </div>
          <button onClick={onClose} className="p-2 hover:bg-surface-100 rounded-xl transition-colors">
            <X className="h-5 w-5 text-surface-500" />
          </button>
        </div>

        {/* Steps indicator */}
        <div className="flex items-center gap-2 px-5 py-3 bg-surface-50 border-b border-surface-100">
          {steps.map((s, i) => (
            <div key={s.key} className="flex items-center gap-2 flex-1">
              <div className={cn(
                'flex h-6 w-6 items-center justify-center rounded-full text-[10px] font-bold shrink-0',
                i < currentIdx ? 'bg-emerald-500 text-white' :
                i === currentIdx ? 'bg-blue-600 text-white' : 'bg-surface-200 text-surface-400',
              )}>
                {i < currentIdx ? '✓' : i + 1}
              </div>
              <span className={cn('text-xs font-medium', i <= currentIdx ? 'text-surface-900' : 'text-surface-400')}>
                {s.label}
              </span>
              {i < steps.length - 1 && <div className={cn('flex-1 h-0.5 rounded-full', i < currentIdx ? 'bg-emerald-500' : 'bg-surface-200')} />}
            </div>
          ))}
        </div>

        {/* Step Content */}
        <div className="flex-1 overflow-y-auto p-5 space-y-4">
          {step === 'info' && (
            <>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="text-xs font-medium text-surface-700 mb-1 block">Nombres *</label>
                  <input
                    type="text"
                    value={customerInfo.nombres}
                    onChange={e => setCustomerInfo(p => ({ ...p, nombres: e.target.value }))}
                    className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all"
                    placeholder="Juan"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-surface-700 mb-1 block">Apellidos</label>
                  <input
                    type="text"
                    value={customerInfo.apellidos}
                    onChange={e => setCustomerInfo(p => ({ ...p, apellidos: e.target.value }))}
                    className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all"
                    placeholder="Pérez"
                  />
                </div>
              </div>
              <div>
                <label className="text-xs font-medium text-surface-700 mb-1 block">Email *</label>
                <input
                  type="email"
                  value={customerInfo.email}
                  onChange={e => setCustomerInfo(p => ({ ...p, email: e.target.value }))}
                  className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all"
                  placeholder="juan@email.com"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="text-xs font-medium text-surface-700 mb-1 block">Teléfono *</label>
                  <input
                    type="tel"
                    value={customerInfo.telefono}
                    onChange={e => setCustomerInfo(p => ({ ...p, telefono: e.target.value }))}
                    className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all"
                    placeholder="999 999 999"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-surface-700 mb-1 block">DNI / RUC</label>
                  <input
                    type="text"
                    value={customerInfo.documento}
                    onChange={e => setCustomerInfo(p => ({ ...p, documento: e.target.value }))}
                    className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all"
                    placeholder="12345678"
                  />
                </div>
              </div>
            </>
          )}

          {step === 'delivery' && (
            <>
              <div className="grid grid-cols-2 gap-3">
                <button
                  onClick={() => setDeliveryType('envio')}
                  className={cn(
                    'flex flex-col items-center gap-2 p-4 rounded-xl border-2 transition-all',
                    deliveryType === 'envio' ? 'border-blue-500 bg-blue-50' : 'border-surface-200 hover:border-surface-300',
                  )}
                >
                  <Truck className={cn('h-6 w-6', deliveryType === 'envio' ? 'text-blue-600' : 'text-surface-400')} />
                  <span className="text-sm font-bold text-surface-900">Delivery</span>
                  <span className="text-xs text-surface-400">{cartTotal >= 199 ? 'Gratis' : 'S/ 15.00'}</span>
                </button>
                <button
                  onClick={() => setDeliveryType('recojo')}
                  className={cn(
                    'flex flex-col items-center gap-2 p-4 rounded-xl border-2 transition-all',
                    deliveryType === 'recojo' ? 'border-blue-500 bg-blue-50' : 'border-surface-200 hover:border-surface-300',
                  )}
                >
                  <Store className={cn('h-6 w-6', deliveryType === 'recojo' ? 'text-blue-600' : 'text-surface-400')} />
                  <span className="text-sm font-bold text-surface-900">Recojo en tienda</span>
                  <span className="text-xs text-surface-400">Gratis</span>
                </button>
              </div>
              {deliveryType === 'envio' && (
                <div>
                  <label className="text-xs font-medium text-surface-700 mb-1 block">Dirección de envío *</label>
                  <textarea
                    value={address}
                    onChange={e => setAddress(e.target.value)}
                    className="w-full px-3 py-2.5 text-sm rounded-xl border border-surface-200 focus:border-blue-400 focus:ring-2 focus:ring-blue-100 outline-none transition-all resize-none"
                    rows={3}
                    placeholder="Av. Javier Prado 1234, San Isidro, Lima"
                  />
                </div>
              )}
              {deliveryType === 'recojo' && (
                <div className="p-4 bg-blue-50 rounded-xl">
                  <p className="text-sm font-semibold text-blue-900 mb-1">Recojo en tienda</p>
                  <p className="text-xs text-blue-700 flex items-center gap-1.5"><MapPin className="h-3.5 w-3.5" /> {demoStorefrontConfig.direccion}</p>
                  <p className="text-xs text-blue-700 flex items-center gap-1.5 mt-1"><Clock className="h-3.5 w-3.5" /> {demoStorefrontConfig.horario}</p>
                </div>
              )}
            </>
          )}

          {step === 'payment' && (
            <div className="space-y-3">
              {[
                { key: 'tarjeta' as const, label: 'Tarjeta de crédito/débito', icon: CreditCard, desc: 'Visa, Mastercard, AMEX' },
                { key: 'yape' as const, label: 'Yape / Plin', icon: Phone, desc: 'Pago con billetera digital' },
                { key: 'transferencia' as const, label: 'Transferencia bancaria', icon: Banknote, desc: 'BCP, Interbank, BBVA' },
                { key: 'efectivo' as const, label: 'Pago contra entrega', icon: Banknote, desc: 'Solo para delivery' },
              ].map(m => (
                <button
                  key={m.key}
                  onClick={() => setPaymentMethod(m.key)}
                  className={cn(
                    'w-full flex items-center gap-3 p-4 rounded-xl border-2 transition-all text-left',
                    paymentMethod === m.key ? 'border-blue-500 bg-blue-50' : 'border-surface-200 hover:border-surface-300',
                  )}
                >
                  <div className={cn('flex h-10 w-10 items-center justify-center rounded-xl', paymentMethod === m.key ? 'bg-blue-100 text-blue-600' : 'bg-surface-100 text-surface-400')}>
                    <m.icon className="h-5 w-5" />
                  </div>
                  <div>
                    <p className="text-sm font-semibold text-surface-900">{m.label}</p>
                    <p className="text-xs text-surface-400">{m.desc}</p>
                  </div>
                </button>
              ))}
            </div>
          )}

          {step === 'confirm' && (
            <>
              <div className="bg-surface-50 rounded-xl p-4 space-y-2">
                <h4 className="text-xs font-bold text-surface-500 uppercase tracking-wider mb-2">Resumen del pedido</h4>
                {cart.map(item => (
                  <div key={item.producto.id} className="flex items-center justify-between text-sm">
                    <span className="text-surface-700 truncate max-w-[200px]">{item.producto.nombre} <span className="text-surface-400">x{item.cantidad}</span></span>
                    <span className="font-semibold text-surface-900">{formatCurrency(item.producto.precio_venta * item.cantidad)}</span>
                  </div>
                ))}
                <div className="border-t border-surface-200 pt-2 mt-2 space-y-1">
                  <div className="flex justify-between text-sm">
                    <span className="text-surface-500">Subtotal</span>
                    <span className="text-surface-700">{formatCurrency(cartTotal)}</span>
                  </div>
                  <div className="flex justify-between text-sm">
                    <span className="text-surface-500">Envío</span>
                    <span className={cn('font-medium', envio === 0 ? 'text-emerald-600' : 'text-surface-700')}>
                      {envio === 0 ? 'Gratis' : formatCurrency(envio)}
                    </span>
                  </div>
                  <div className="flex justify-between text-base font-bold pt-1 border-t border-surface-200">
                    <span className="text-surface-900">Total</span>
                    <span className="text-blue-600">{formatCurrency(total)}</span>
                  </div>
                </div>
              </div>

              <div className="bg-surface-50 rounded-xl p-4 space-y-1.5 text-sm">
                <h4 className="text-xs font-bold text-surface-500 uppercase tracking-wider mb-2">Datos del cliente</h4>
                <p className="text-surface-700"><User className="h-3.5 w-3.5 inline mr-1.5 text-surface-400" />{customerInfo.nombres} {customerInfo.apellidos}</p>
                <p className="text-surface-700"><Mail className="h-3.5 w-3.5 inline mr-1.5 text-surface-400" />{customerInfo.email}</p>
                <p className="text-surface-700"><Phone className="h-3.5 w-3.5 inline mr-1.5 text-surface-400" />{customerInfo.telefono}</p>
              </div>

              <div className="bg-surface-50 rounded-xl p-4 text-sm">
                <h4 className="text-xs font-bold text-surface-500 uppercase tracking-wider mb-2">Entrega & Pago</h4>
                <p className="text-surface-700">{deliveryType === 'envio' ? `📦 Delivery a: ${address}` : '🏪 Recojo en tienda'}</p>
                <p className="text-surface-700 mt-1">💳 {paymentMethod === 'tarjeta' ? 'Tarjeta' : paymentMethod === 'yape' ? 'Yape/Plin' : paymentMethod === 'transferencia' ? 'Transferencia' : 'Contra entrega'}</p>
              </div>
            </>
          )}
        </div>

        {/* Footer */}
        <div className="p-5 border-t border-surface-100 bg-surface-50/50">
          <div className="flex justify-between items-center mb-3">
            <span className="text-sm text-surface-500">Total</span>
            <span className="text-lg font-extrabold text-surface-900">{formatCurrency(total)}</span>
          </div>
          <button
            onClick={handleNext}
            disabled={!canContinue() || isProcessing}
            className={cn(
              'w-full py-3 px-4 font-bold rounded-xl shadow-lg transition-all text-sm flex items-center justify-center gap-2',
              canContinue() && !isProcessing
                ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-blue-500/25 hover:shadow-xl'
                : 'bg-surface-200 text-surface-400 cursor-not-allowed shadow-none',
            )}
          >
            {isProcessing ? (
              <>
                <div className="h-4 w-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                Procesando...
              </>
            ) : step === 'confirm' ? (
              <>Confirmar Pedido</>
            ) : (
              <>Continuar</>
            )}
          </button>
        </div>
      </div>
    </>
  );
}

// ── Product Card (Grid) ──
function ProductCardGrid({ producto, onAddToCart, onView, isInWishlist, onToggleWishlist }: {
  producto: Producto;
  onAddToCart: (p: Producto) => void;
  onView: (p: Producto) => void;
  isInWishlist: boolean;
  onToggleWishlist: () => void;
}) {
  return (
    <div className="group bg-white rounded-2xl border border-surface-200 overflow-hidden hover:shadow-xl hover:-translate-y-1 transition-all duration-300">
      {/* Image */}
      <div className="relative bg-surface-50 p-6 flex items-center justify-center min-h-[160px] cursor-pointer" onClick={() => onView(producto)}>
        <Package className="h-16 w-16 text-surface-200 group-hover:scale-110 transition-transform duration-300" />
        {/* Wishlist */}
        <button
          onClick={(e) => { e.stopPropagation(); onToggleWishlist(); }}
          className={cn(
            'absolute top-3 right-3 p-2 rounded-full transition-all',
            isInWishlist ? 'bg-red-50 text-red-500' : 'bg-white/80 text-surface-300 opacity-0 group-hover:opacity-100',
          )}
        >
          <Heart className={cn('h-4 w-4', isInWishlist && 'fill-current')} />
        </button>
        {/* Quick view */}
        <button
          onClick={() => onView(producto)}
          className="absolute bottom-3 left-1/2 -translate-x-1/2 px-3 py-1.5 bg-white/90 backdrop-blur-sm text-surface-700 text-xs font-semibold rounded-full shadow-sm opacity-0 group-hover:opacity-100 transition-all flex items-center gap-1"
        >
          <Eye className="h-3 w-3" /> Ver detalle
        </button>
        {/* Stock badge */}
        {producto.stock_actual <= 5 && (
          <span className="absolute top-3 left-3 bg-amber-500 text-white text-[10px] font-bold px-2 py-0.5 rounded-full">
            Últimas {producto.stock_actual}
          </span>
        )}
      </div>
      {/* Info */}
      <div className="p-4">
        <div className="flex items-center gap-1 mb-1">
          {[1,2,3,4,5].map(i => (
            <Star key={i} className={cn('h-3 w-3', i <= 4 ? 'fill-amber-400 text-amber-400' : 'fill-surface-200 text-surface-200')} />
          ))}
        </div>
        {producto.marca_nombre && (
          <p className="text-[10px] font-semibold text-surface-400 uppercase tracking-wider">{producto.marca_nombre}</p>
        )}
        <h3 className="text-sm font-bold text-surface-900 mt-0.5 line-clamp-2 min-h-[40px]">{producto.nombre}</h3>
        <div className="mt-2 flex items-center justify-between">
          <p className="text-lg font-extrabold text-surface-900">{formatCurrency(producto.precio_venta)}</p>
        </div>
        <button
          onClick={() => onAddToCart(producto)}
          className="mt-3 w-full py-2.5 text-sm font-bold text-white bg-gradient-to-r from-blue-600 to-blue-500 rounded-xl shadow-sm hover:shadow-md hover:from-blue-700 hover:to-blue-600 transition-all flex items-center justify-center gap-2"
        >
          <ShoppingCart className="h-3.5 w-3.5" /> Agregar
        </button>
      </div>
    </div>
  );
}

// ── Product Card (List) ──
function ProductCardList({ producto, onAddToCart, onView }: {
  producto: Producto;
  onAddToCart: (p: Producto) => void;
  onView: (p: Producto) => void;
}) {
  return (
    <div className="flex items-center gap-4 bg-white rounded-2xl border border-surface-200 p-4 hover:shadow-lg transition-all duration-300 cursor-pointer" onClick={() => onView(producto)}>
      <div className="flex h-20 w-20 items-center justify-center bg-surface-50 rounded-xl shrink-0">
        <Package className="h-8 w-8 text-surface-200" />
      </div>
      <div className="flex-1 min-w-0">
        {producto.marca_nombre && (
          <p className="text-[10px] font-semibold text-surface-400 uppercase tracking-wider">{producto.marca_nombre}</p>
        )}
        <h3 className="text-sm font-bold text-surface-900">{producto.nombre}</h3>
        <p className="text-xs text-surface-500 mt-0.5 line-clamp-1">{producto.descripcion}</p>
        <div className="flex items-center gap-1 mt-1">
          {[1,2,3,4,5].map(i => (
            <Star key={i} className={cn('h-3 w-3', i <= 4 ? 'fill-amber-400 text-amber-400' : 'fill-surface-200 text-surface-200')} />
          ))}
        </div>
      </div>
      <div className="text-right shrink-0">
        <p className="text-lg font-extrabold text-surface-900">{formatCurrency(producto.precio_venta)}</p>
        <button
          onClick={(e) => { e.stopPropagation(); onAddToCart(producto); }}
          className="mt-2 px-4 py-2 text-xs font-bold text-white bg-gradient-to-r from-blue-600 to-blue-500 rounded-xl shadow-sm hover:shadow-md transition-all flex items-center gap-1.5"
        >
          <ShoppingCart className="h-3 w-3" /> Agregar
        </button>
      </div>
    </div>
  );
}
