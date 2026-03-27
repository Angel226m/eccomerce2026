import { useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Zap,
  ShoppingBag,
  Package,
  BarChart3,
  Users,
  Globe,
  ArrowRight,
  CheckCircle2,
  Star,
  TrendingUp,
  CreditCard,
  Layers,
  ChevronRight,
  Sparkles,
  Monitor,
  Smartphone,
  Clock,
  Headphones,
  Award,
  Lock,
  Receipt,
  UserCheck,
  Settings,
  ChevronDown,
  Store,
  Shield,
  Play,
  Minus,
  Plus,
  ArrowUpRight,
  Cpu,
  Database,
  Rocket,
  Heart,
  MessageSquare,
  Truck,
  Repeat,
  Wifi,
} from 'lucide-react';
import { cn } from '@/shared/helpers';

// ═══════════════════════════════════════════════════════════
// Landing Page — Premium marketing page for ShopFlow SaaS
// Dramatically enhanced version with rich animations,
// interactive sections, and conversion-optimized design
// ═══════════════════════════════════════════════════════════

const features = [
  {
    icon: ShoppingBag,
    title: 'Punto de Venta (POS)',
    desc: 'Sistema POS ultrarrápido con generación de tickets, múltiples métodos de pago, cierre de caja automático y modo offline.',
    color: 'from-blue-500 to-blue-600',
    bg: 'bg-blue-50',
    text: 'text-blue-600',
    highlights: ['Tickets digitales', 'Cierre de caja', 'Multi-pago'],
  },
  {
    icon: Package,
    title: 'Inventario Inteligente',
    desc: 'Control de stock multi-almacén en tiempo real con alertas automáticas de reabastecimiento y trazabilidad completa.',
    color: 'from-emerald-500 to-emerald-600',
    bg: 'bg-emerald-50',
    text: 'text-emerald-600',
    highlights: ['Multi-almacén', 'Alertas stock', 'Trazabilidad'],
  },
  {
    icon: BarChart3,
    title: 'Reportes y Analíticas',
    desc: 'Dashboards ejecutivos con métricas en tiempo real, comparativas de períodos, y exportación de datos avanzada.',
    color: 'from-violet-500 to-violet-600',
    bg: 'bg-violet-50',
    text: 'text-violet-600',
    highlights: ['Dashboards', 'Comparativas', 'Exportar'],
  },
  {
    icon: Users,
    title: 'CRM y Clientes',
    desc: 'Gestión completa de clientes con historial de compras, programa de puntos y segmentación inteligente para campañas.',
    color: 'from-amber-500 to-amber-600',
    bg: 'bg-amber-50',
    text: 'text-amber-600',
    highlights: ['Programa puntos', 'Historial', 'Segmentación'],
  },
  {
    icon: Receipt,
    title: 'Pedidos y Facturación',
    desc: 'Gestión de pedidos con seguimiento de estados, facturación electrónica SUNAT y control de cuentas por cobrar.',
    color: 'from-pink-500 to-pink-600',
    bg: 'bg-pink-50',
    text: 'text-pink-600',
    highlights: ['SUNAT', 'Seguimiento', 'Cobranzas'],
  },
  {
    icon: Globe,
    title: 'Multi-sede y Multi-usuario',
    desc: 'Administra todas tus sucursales desde un solo panel con roles personalizados: Admin, Vendedor, Almacenero.',
    color: 'from-sky-500 to-sky-600',
    bg: 'bg-sky-50',
    text: 'text-sky-600',
    highlights: ['Sucursales', 'Roles', 'Centralizado'],
  },
];

const stats = [
  { value: '2,500+', label: 'Negocios activos', icon: TrendingUp },
  { value: '98.5%', label: 'Uptime garantizado', icon: Shield },
  { value: '1M+', label: 'Transacciones/mes', icon: Layers },
  { value: '24/7', label: 'Soporte técnico', icon: Headphones },
];

const plans = [
  {
    name: 'Starter',
    price: 49,
    annualPrice: 39,
    desc: 'Para negocios que están empezando',
    popular: false,
    features: [
      '1 punto de venta',
      'Hasta 500 productos',
      '2 usuarios',
      'Reportes básicos',
      'Soporte por email',
    ],
  },
  {
    name: 'Profesional',
    price: 129,
    annualPrice: 99,
    desc: 'Para negocios en crecimiento',
    popular: true,
    features: [
      '3 puntos de venta',
      'Productos ilimitados',
      '10 usuarios',
      'Reportes avanzados',
      'Facturación electrónica',
      'Soporte prioritario',
      'Multi-almacén',
    ],
  },
  {
    name: 'Enterprise',
    price: 299,
    annualPrice: 249,
    desc: 'Para grandes operaciones',
    popular: false,
    features: [
      'Sedes ilimitadas',
      'Productos ilimitados',
      'Usuarios ilimitados',
      'API Access',
      'Personalización completa',
      'Soporte dedicado 24/7',
      'Multi-almacén avanzado',
      'Integraciones custom',
    ],
  },
];

const testimonials = [
  {
    name: 'María García',
    role: 'Dueña de Boutique Elegance',
    text: 'ShopFlow transformó la gestión de mi boutique. Ahora controlo inventario, ventas y clientes desde un solo lugar. ¡Mis ventas crecieron un 40%!',
    avatar: 'MG',
    color: 'from-pink-500 to-rose-500',
    rating: 5,
  },
  {
    name: 'Carlos Mendoza',
    role: 'Gerente de TechStore',
    text: 'El punto de venta es increíblemente rápido. Mis cajeros lo aprendieron en minutos y los reportes me dan visibilidad total del negocio.',
    avatar: 'CM',
    color: 'from-blue-500 to-indigo-500',
    rating: 5,
  },
  {
    name: 'Ana López',
    role: 'CEO de FreshMarket',
    text: 'Gestionamos 3 sucursales con ShopFlow sin problemas. El control de inventario multi-almacén en tiempo real es un game-changer.',
    avatar: 'AL',
    color: 'from-emerald-500 to-teal-500',
    rating: 5,
  },
  {
    name: 'Roberto Sánchez',
    role: 'Fundador de Electro World',
    text: 'La mejor inversión que hemos hecho. La facturación electrónica y los reportes avanzados nos ahorraron semanas de trabajo manual.',
    avatar: 'RS',
    color: 'from-amber-500 to-orange-500',
    rating: 5,
  },
];

const faqs = [
  {
    q: '¿Puedo probar ShopFlow sin compromiso?',
    a: 'Sí, ofrecemos 14 días de prueba gratuita con acceso completo a todas las funcionalidades. No se requiere tarjeta de crédito.',
  },
  {
    q: '¿ShopFlow funciona sin internet?',
    a: 'Sí, nuestro sistema cuenta con modo offline que permite registrar ventas y sincroniza automáticamente cuando vuelve la conexión.',
  },
  {
    q: '¿Puedo migrar mis datos desde otro sistema?',
    a: 'Absolutamente. Soportamos importación masiva desde Excel, CSV y migración directa desde los principales sistemas de gestión del mercado.',
  },
  {
    q: '¿Cómo funciona la facturación electrónica?',
    a: 'Estamos integrados con SUNAT para la emisión automática de boletas y facturas electrónicas. Configuramos todo por ti en la implementación.',
  },
  {
    q: '¿Tienen soporte en español?',
    a: 'Sí, todo nuestro equipo de soporte es hispanohablante. Ofrecemos atención por chat, email y teléfono según tu plan.',
  },
  {
    q: '¿Puedo personalizar los roles de usuario?',
    a: 'Sí. ShopFlow viene con roles predefinidos (Admin, Vendedor, Almacenero) y puedes configurar los permisos exactos de cada rol según las necesidades de tu negocio.',
  },
];

const comparisonFeatures = [
  { feature: 'Punto de Venta', shopflow: true, others: true },
  { feature: 'Multi-sede', shopflow: true, others: false },
  { feature: 'Inventario multi-almacén', shopflow: true, others: false },
  { feature: 'Roles y permisos', shopflow: true, others: false },
  { feature: 'Facturación electrónica', shopflow: true, others: true },
  { feature: 'Reportes avanzados', shopflow: true, others: false },
  { feature: 'CRM integrado', shopflow: true, others: false },
  { feature: 'API abierta', shopflow: true, others: false },
  { feature: 'Modo offline', shopflow: true, others: false },
  { feature: 'Tienda online', shopflow: true, others: false },
];

export function LandingPage() {
  const [billingAnnual, setBillingAnnual] = useState(false);
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  return (
    <div className="min-h-screen bg-white">
      {/* ═══════════════════════════════════════════════
          Navigation Bar — Enhanced with storefront link
      ═══════════════════════════════════════════════ */}
      <nav className="fixed top-0 left-0 right-0 z-50 bg-white/80 backdrop-blur-xl border-b border-surface-100/80">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            {/* Logo */}
            <div className="flex items-center gap-2.5">
              <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-sky-500 shadow-md shadow-blue-500/20">
                <Zap className="h-4.5 w-4.5 text-white" />
              </div>
              <span className="text-xl font-extrabold tracking-tight text-surface-900">ShopFlow</span>
              <span className="text-[10px] font-bold bg-blue-100 text-blue-700 px-2 py-0.5 rounded-full uppercase tracking-wider hidden sm:inline">SaaS</span>
            </div>

            {/* Nav links - desktop */}
            <div className="hidden md:flex items-center gap-8">
              <a href="#features" className="text-sm font-medium text-surface-600 hover:text-surface-900 transition-colors">Funciones</a>
              <a href="#pricing" className="text-sm font-medium text-surface-600 hover:text-surface-900 transition-colors">Precios</a>
              <a href="#testimonials" className="text-sm font-medium text-surface-600 hover:text-surface-900 transition-colors">Testimonios</a>
              <a href="#faq" className="text-sm font-medium text-surface-600 hover:text-surface-900 transition-colors">FAQ</a>
              <Link to="/tienda" className="text-sm font-medium text-blue-600 hover:text-blue-700 transition-colors flex items-center gap-1">
                <Store className="h-3.5 w-3.5" /> Tienda Demo
              </Link>
            </div>

            {/* CTA buttons */}
            <div className="flex items-center gap-3">
              <Link
                to="/login"
                className="text-sm font-semibold text-surface-700 hover:text-surface-900 transition-colors hidden sm:block"
              >
                Iniciar sesión
              </Link>
              <Link
                to="/register"
                className="inline-flex items-center gap-2 px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-blue-500 rounded-xl shadow-md shadow-blue-500/20 hover:shadow-lg hover:shadow-blue-500/30 hover:from-blue-700 hover:to-blue-600 transition-all duration-300"
              >
                Empezar gratis
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
              {/* Mobile menu */}
              <button
                onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
                className="md:hidden p-2 -mr-2 text-surface-600"
              >
                <div className="space-y-1.5">
                  <div className={cn('w-5 h-0.5 bg-current transition-all', mobileMenuOpen && 'rotate-45 translate-y-2')} />
                  <div className={cn('w-5 h-0.5 bg-current transition-all', mobileMenuOpen && 'opacity-0')} />
                  <div className={cn('w-5 h-0.5 bg-current transition-all', mobileMenuOpen && '-rotate-45 -translate-y-2')} />
                </div>
              </button>
            </div>
          </div>

          {/* Mobile menu dropdown */}
          {mobileMenuOpen && (
            <div className="md:hidden py-4 border-t border-surface-100 animate-fade-in">
              <div className="space-y-1">
                {[
                  { href: '#features', label: 'Funciones' },
                  { href: '#pricing', label: 'Precios' },
                  { href: '#testimonials', label: 'Testimonios' },
                  { href: '#faq', label: 'FAQ' },
                ].map(link => (
                  <a
                    key={link.href}
                    href={link.href}
                    onClick={() => setMobileMenuOpen(false)}
                    className="block px-3 py-2.5 text-sm font-medium text-surface-600 hover:bg-surface-50 rounded-xl"
                  >
                    {link.label}
                  </a>
                ))}
                <Link
                  to="/tienda"
                  className="flex items-center gap-2 px-3 py-2.5 text-sm font-medium text-blue-600 hover:bg-blue-50 rounded-xl"
                >
                  <Store className="h-4 w-4" /> Tienda Online Demo
                </Link>
                <Link
                  to="/login"
                  className="block px-3 py-2.5 text-sm font-medium text-surface-600 hover:bg-surface-50 rounded-xl"
                >
                  Iniciar sesión
                </Link>
              </div>
            </div>
          )}
        </div>
      </nav>

      {/* ═══════════════════════════════════════════════
          Hero Section — Dramatically improved
      ═══════════════════════════════════════════════ */}
      <section className="relative pt-32 pb-20 lg:pt-40 lg:pb-32 overflow-hidden">
        {/* Rich background */}
        <div className="absolute inset-0">
          <div className="absolute top-0 left-1/4 w-[600px] h-[600px] bg-blue-100/40 rounded-full blur-3xl animate-pulse-soft" />
          <div className="absolute bottom-0 right-1/4 w-[500px] h-[500px] bg-sky-100/30 rounded-full blur-3xl animate-pulse-soft" style={{ animationDelay: '1s' }} />
          <div className="absolute top-1/3 right-1/3 w-[300px] h-[300px] bg-violet-100/20 rounded-full blur-3xl animate-pulse-soft" style={{ animationDelay: '0.5s' }} />
          <div
            className="absolute inset-0 opacity-[0.02]"
            style={{
              backgroundImage: `radial-gradient(circle, #3b82f6 1px, transparent 1px)`,
              backgroundSize: '48px 48px',
            }}
          />
        </div>

        <div className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-4xl mx-auto">
            {/* Badge */}
            <div className="inline-flex items-center gap-2 px-4 py-2 bg-blue-50 border border-blue-100 rounded-full text-sm font-medium text-blue-700 mb-8 animate-fade-in">
              <Sparkles className="h-4 w-4 text-blue-500" />
              Plataforma #1 en gestión empresarial en LATAM
              <ChevronRight className="h-3.5 w-3.5" />
            </div>

            {/* Heading */}
            <h1 className="text-4xl sm:text-5xl lg:text-6xl xl:text-7xl font-extrabold tracking-tight text-surface-900 leading-[1.08] mb-6 animate-fade-in">
              Gestiona todo tu
              <br className="hidden sm:block" />
              negocio desde{' '}
              <span className="relative">
                <span className="bg-gradient-to-r from-blue-600 via-blue-500 to-sky-500 bg-clip-text text-transparent">
                  un solo lugar
                </span>
                <svg className="absolute -bottom-2 left-0 w-full" viewBox="0 0 300 12" preserveAspectRatio="none">
                  <path d="M0 8 Q75 0 150 8 Q225 16 300 8" fill="none" stroke="url(#underline-gradient)" strokeWidth="3" strokeLinecap="round" />
                  <defs>
                    <linearGradient id="underline-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
                      <stop offset="0%" stopColor="#2563eb" />
                      <stop offset="100%" stopColor="#0ea5e9" />
                    </linearGradient>
                  </defs>
                </svg>
              </span>
            </h1>

            {/* Subtitle */}
            <p className="text-lg sm:text-xl text-surface-500 max-w-2xl mx-auto leading-relaxed mb-10 animate-fade-in">
              Punto de venta, inventario, CRM, reportes, facturación y tienda online.
              Todo integrado en una plataforma moderna que escala contigo.
            </p>

            {/* CTA Buttons */}
            <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-12 animate-fade-in">
              <Link
                to="/register"
                className="group inline-flex items-center gap-2.5 px-8 py-4 text-base font-bold text-white bg-gradient-to-r from-blue-600 to-blue-500 rounded-2xl shadow-xl shadow-blue-500/25 hover:shadow-2xl hover:shadow-blue-500/30 hover:from-blue-700 hover:to-blue-600 transition-all duration-300 hover:-translate-y-0.5"
              >
                Comenzar prueba gratuita
                <ArrowRight className="h-5 w-5 group-hover:translate-x-0.5 transition-transform" />
              </Link>
              <Link
                to="/login"
                className="group inline-flex items-center gap-2 px-8 py-4 text-base font-semibold text-surface-700 bg-white border border-surface-200 rounded-2xl shadow-sm hover:shadow-md hover:border-surface-300 transition-all duration-300"
              >
                <Play className="h-4 w-4 text-blue-500" />
                Ver demostración en vivo
              </Link>
            </div>

            {/* Trust signals */}
            <div className="flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-sm text-surface-400 animate-fade-in">
              {['14 días gratis', 'Sin tarjeta requerida', 'Cancela cuando quieras', 'Soporte en español'].map(t => (
                <span key={t} className="flex items-center gap-1.5">
                  <CheckCircle2 className="h-4 w-4 text-emerald-500" /> {t}
                </span>
              ))}
            </div>
          </div>

          {/* Dashboard Preview — Enhanced with floating elements */}
          <div className="mt-16 lg:mt-20 relative max-w-5xl mx-auto animate-slide-up">
            {/* Floating badges */}
            <div className="absolute -left-4 lg:-left-12 top-1/4 z-20 hidden lg:block animate-pulse-soft">
              <div className="bg-white rounded-2xl shadow-xl p-3 border border-surface-100">
                <div className="flex items-center gap-2.5">
                  <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-50">
                    <TrendingUp className="h-4 w-4 text-emerald-600" />
                  </div>
                  <div>
                    <p className="text-xs font-bold text-surface-900">+40%</p>
                    <p className="text-[10px] text-surface-400">Ventas</p>
                  </div>
                </div>
              </div>
            </div>
            <div className="absolute -right-4 lg:-right-12 top-1/3 z-20 hidden lg:block animate-pulse-soft" style={{ animationDelay: '0.8s' }}>
              <div className="bg-white rounded-2xl shadow-xl p-3 border border-surface-100">
                <div className="flex items-center gap-2.5">
                  <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-blue-50">
                    <Users className="h-4 w-4 text-blue-600" />
                  </div>
                  <div>
                    <p className="text-xs font-bold text-surface-900">2,547</p>
                    <p className="text-[10px] text-surface-400">Clientes</p>
                  </div>
                </div>
              </div>
            </div>
            <div className="absolute -right-2 lg:-right-8 bottom-1/4 z-20 hidden lg:block animate-pulse-soft" style={{ animationDelay: '1.5s' }}>
              <div className="bg-white rounded-2xl shadow-xl p-3 border border-surface-100">
                <div className="flex items-center gap-2.5">
                  <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-50">
                    <Star className="h-4 w-4 text-amber-500 fill-amber-500" />
                  </div>
                  <div>
                    <p className="text-xs font-bold text-surface-900">4.9/5</p>
                    <p className="text-[10px] text-surface-400">Rating</p>
                  </div>
                </div>
              </div>
            </div>

            <div className="relative rounded-2xl overflow-hidden shadow-2xl shadow-surface-900/10 border border-surface-200/60 bg-surface-50">
              {/* Browser bar */}
              <div className="px-4 py-3 bg-surface-100 border-b border-surface-200 flex items-center gap-2">
                <div className="flex gap-1.5">
                  <div className="w-3 h-3 rounded-full bg-red-400" />
                  <div className="w-3 h-3 rounded-full bg-amber-400" />
                  <div className="w-3 h-3 rounded-full bg-emerald-400" />
                </div>
                <div className="flex-1 mx-4">
                  <div className="bg-white rounded-lg px-4 py-1.5 text-xs text-surface-400 font-medium max-w-md mx-auto text-center flex items-center justify-center gap-1.5">
                    <Lock className="h-3 w-3 text-emerald-500" />
                    app.shopflow.com/dashboard
                  </div>
                </div>
              </div>
              {/* Mock dashboard */}
              <div className="p-6 bg-gradient-to-br from-surface-50 to-white">
                <div className="grid grid-cols-4 gap-4 mb-6">
                  {[
                    { label: 'Ventas Hoy', val: 'S/ 12,450', change: '+12.5%', color: 'text-emerald-600', bg: 'bg-emerald-50', up: true },
                    { label: 'Transacciones', val: '156', change: '+8.3%', color: 'text-blue-600', bg: 'bg-blue-50', up: true },
                    { label: 'Ticket Promedio', val: 'S/ 79.80', change: '+3.2%', color: 'text-violet-600', bg: 'bg-violet-50', up: true },
                    { label: 'Clientes Nuevos', val: '23', change: '+18%', color: 'text-amber-600', bg: 'bg-amber-50', up: true },
                  ].map((stat) => (
                    <div key={stat.label} className="rounded-xl bg-white border border-surface-200/60 p-4 shadow-sm">
                      <div className="flex items-center justify-between mb-1">
                        <p className="text-[10px] font-semibold text-surface-400 uppercase tracking-wider">{stat.label}</p>
                        <span className="text-[10px] font-bold text-emerald-600 bg-emerald-50 px-1.5 py-0.5 rounded">{stat.change}</span>
                      </div>
                      <p className={cn('text-xl font-extrabold', stat.color)}>{stat.val}</p>
                    </div>
                  ))}
                </div>
                <div className="grid grid-cols-3 gap-4">
                  <div className="col-span-2 h-40 rounded-xl bg-white border border-surface-200/60 p-4 shadow-sm">
                    <p className="text-xs font-semibold text-surface-700 mb-3">Ventas por Día</p>
                    <div className="flex items-end gap-2 h-24">
                      {[40, 65, 45, 80, 55, 90, 70, 95, 60, 85, 75, 100].map((h, i) => (
                        <div key={i} className="flex-1 bg-gradient-to-t from-blue-500 to-sky-400 rounded-t-sm opacity-80 hover:opacity-100 transition-opacity" style={{ height: `${h}%` }} />
                      ))}
                    </div>
                  </div>
                  <div className="h-40 rounded-xl bg-white border border-surface-200/60 p-4 shadow-sm">
                    <p className="text-xs font-semibold text-surface-700 mb-3">Top Productos</p>
                    <div className="space-y-2.5">
                      {['iPhone 15 Pro', 'AirPods Pro 2', 'MacBook Air M3', 'Galaxy S24 Ultra'].map((prod, i) => (
                        <div key={prod} className="flex items-center gap-2">
                          <div className="w-1.5 h-1.5 rounded-full bg-blue-500" style={{ opacity: 1 - i * 0.2 }} />
                          <span className="text-[10px] text-surface-600 truncate flex-1">{prod}</span>
                          <span className="text-[9px] font-bold text-surface-400">{45 - i * 8}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div className="absolute -inset-4 bg-gradient-to-r from-blue-600/5 via-transparent to-sky-600/5 rounded-3xl -z-10 blur-2xl" />
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Trusted By — Logo Cloud
      ═══════════════════════════════════════════════ */}
      <section className="py-12 bg-surface-50/50 border-y border-surface-100">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <p className="text-center text-xs font-semibold text-surface-400 uppercase tracking-widest mb-8">
            Confían en nosotros empresas de todos los tamaños
          </p>
          <div className="flex flex-wrap items-center justify-center gap-8 lg:gap-14">
            {['TechStore Pro', 'Boutique Elegance', 'FreshMarket', 'ElectroWorld', 'Moda Express', 'PetShop Amigos'].map(name => (
              <div key={name} className="flex items-center gap-2 text-surface-300 hover:text-surface-500 transition-colors">
                <div className="h-6 w-6 rounded-lg bg-surface-200/60 flex items-center justify-center">
                  <Zap className="h-3 w-3" />
                </div>
                <span className="text-sm font-bold tracking-tight">{name}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Stats Bar — Animated
      ═══════════════════════════════════════════════ */}
      <section className="py-16 bg-gradient-to-br from-blue-600 via-blue-700 to-sky-600 relative overflow-hidden">
        <div className="absolute inset-0">
          <div className="absolute top-0 right-0 w-96 h-96 bg-white/5 rounded-full -translate-y-1/2 translate-x-1/2" />
          <div className="absolute bottom-0 left-0 w-72 h-72 bg-sky-400/10 rounded-full translate-y-1/2 -translate-x-1/2" />
        </div>
        <div className="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-8">
            {stats.map((stat) => (
              <div key={stat.label} className="text-center">
                <div className="inline-flex h-14 w-14 items-center justify-center rounded-2xl bg-white/10 backdrop-blur-sm text-white mb-3 border border-white/10">
                  <stat.icon className="h-6 w-6" />
                </div>
                <p className="text-3xl sm:text-4xl font-extrabold text-white tracking-tight">{stat.value}</p>
                <p className="text-sm text-blue-100/60 mt-1">{stat.label}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Features Section — Enhanced cards
      ═══════════════════════════════════════════════ */}
      <section id="features" className="py-20 lg:py-28">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-3xl mx-auto mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-blue-50 rounded-full text-xs font-semibold text-blue-700 uppercase tracking-wider mb-4">
              <Settings className="h-3.5 w-3.5" /> Funcionalidades completas
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              Todo lo que necesitas para{' '}
              <span className="bg-gradient-to-r from-blue-600 to-sky-500 bg-clip-text text-transparent">
                gestionar tu negocio
              </span>
            </h2>
            <p className="text-lg text-surface-500 leading-relaxed">
              Desde el punto de venta hasta reportes avanzados, ShopFlow integra todas las herramientas
              en una plataforma moderna, potente y fácil de usar.
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {features.map((feature) => (
              <div
                key={feature.title}
                className="group relative bg-white rounded-2xl border border-surface-200 p-6 hover:shadow-xl hover:shadow-surface-900/5 hover:-translate-y-1 transition-all duration-300"
              >
                <div className={cn('inline-flex h-12 w-12 items-center justify-center rounded-2xl mb-4', feature.bg, feature.text)}>
                  <feature.icon className="h-6 w-6" />
                </div>
                <h3 className="text-lg font-bold text-surface-900 mb-2">{feature.title}</h3>
                <p className="text-sm text-surface-500 leading-relaxed mb-4">{feature.desc}</p>
                {/* Feature highlights */}
                <div className="flex flex-wrap gap-2">
                  {feature.highlights.map(h => (
                    <span key={h} className={cn('text-[10px] font-semibold px-2 py-0.5 rounded-full', feature.bg, feature.text)}>
                      {h}
                    </span>
                  ))}
                </div>
                <div className={cn(
                  'absolute inset-x-0 bottom-0 h-1 rounded-b-2xl bg-gradient-to-r opacity-0 group-hover:opacity-100 transition-opacity duration-300',
                  feature.color,
                )} />
              </div>
            ))}
          </div>

          {/* Extra feature: Online Store */}
          <div className="mt-12 relative bg-gradient-to-r from-blue-50 via-sky-50 to-violet-50 rounded-3xl border border-blue-100 p-8 lg:p-12 overflow-hidden">
            <div className="absolute top-0 right-0 w-64 h-64 bg-blue-200/20 rounded-full -translate-y-1/2 translate-x-1/2 blur-3xl" />
            <div className="relative flex flex-col lg:flex-row items-center gap-8">
              <div className="flex-1">
                <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-blue-100 rounded-full text-xs font-semibold text-blue-700 uppercase tracking-wider mb-4">
                  <Sparkles className="h-3.5 w-3.5" /> Nuevo
                </div>
                <h3 className="text-2xl lg:text-3xl font-extrabold text-surface-900 mb-3">
                  Tu tienda online integrada
                </h3>
                <p className="text-surface-500 leading-relaxed mb-6 max-w-lg">
                  Publica tus productos online y recibe pedidos directamente en ShopFlow. Carrito de compras,
                  pasarela de pagos y sincronización automática de inventario.
                </p>
                <Link
                  to="/tienda"
                  className="inline-flex items-center gap-2.5 px-6 py-3 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-bold rounded-xl shadow-lg shadow-blue-500/25 hover:shadow-xl transition-all text-sm"
                >
                  <Store className="h-4 w-4" /> Ver tienda demo
                  <ArrowUpRight className="h-3.5 w-3.5" />
                </Link>
              </div>
              <div className="w-full lg:w-[350px] shrink-0">
                <div className="bg-white rounded-2xl shadow-xl border border-surface-200 p-4">
                  <div className="flex items-center gap-2 mb-3">
                    <div className="h-6 w-6 rounded-lg bg-blue-500 flex items-center justify-center">
                      <Zap className="h-3 w-3 text-white" />
                    </div>
                    <span className="text-xs font-bold text-surface-900">TechStore Pro</span>
                    <span className="text-[9px] bg-emerald-50 text-emerald-600 font-bold px-1.5 py-0.5 rounded ml-auto">Online</span>
                  </div>
                  <div className="space-y-2">
                    {['iPhone 15 Pro', 'AirPods Pro 2', 'MacBook Air M3'].map((p, i) => (
                      <div key={p} className="flex items-center gap-3 p-2 bg-surface-50 rounded-xl">
                        <div className="h-10 w-10 rounded-lg bg-surface-200/50 flex items-center justify-center shrink-0">
                          <Package className="h-4 w-4 text-surface-300" />
                        </div>
                        <div className="flex-1 min-w-0">
                          <p className="text-xs font-semibold text-surface-900 truncate">{p}</p>
                          <p className="text-[10px] text-surface-400">S/ {[4999, 899, 5499][i]}</p>
                        </div>
                        <ShoppingBag className="h-3.5 w-3.5 text-blue-500 shrink-0" />
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          How it Works — Enhanced steps
      ═══════════════════════════════════════════════ */}
      <section className="py-20 lg:py-28 bg-gradient-to-b from-surface-50 to-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-3xl mx-auto mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-emerald-50 rounded-full text-xs font-semibold text-emerald-700 uppercase tracking-wider mb-4">
              <Rocket className="h-3.5 w-3.5" /> Cómo funciona
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              Empieza en 3 simples pasos
            </h2>
            <p className="text-lg text-surface-500">
              Configura tu negocio en ShopFlow en menos de 5 minutos. Sin complicaciones.
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-8 lg:gap-12">
            {[
              {
                step: '01',
                icon: UserCheck,
                title: 'Crea tu cuenta',
                desc: 'Regístrate con tus datos y los de tu negocio. Obtén 14 días de acceso gratuito a todas las funciones sin restricciones.',
                color: 'from-blue-500 to-blue-600',
              },
              {
                step: '02',
                icon: Settings,
                title: 'Configura tu tienda',
                desc: 'Agrega tus productos, categorías y precios. Importa desde Excel, configura métodos de pago y personaliza tu marca.',
                color: 'from-violet-500 to-violet-600',
              },
              {
                step: '03',
                icon: TrendingUp,
                title: 'Empieza a vender',
                desc: 'Tu negocio está listo. Registra ventas, gestiona inventario, atiende clientes y ve crecer tu negocio en tiempo real.',
                color: 'from-emerald-500 to-emerald-600',
              },
            ].map((item, idx) => (
              <div key={item.step} className="text-center group relative">
                {/* Connector line */}
                {idx < 2 && (
                  <div className="hidden md:block absolute top-8 left-[60%] w-[80%] h-0.5 bg-gradient-to-r from-surface-200 to-surface-200/0" />
                )}
                <div className="relative inline-flex mb-6">
                  <div className={cn(
                    'flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br text-white shadow-lg transition-all duration-300 group-hover:scale-110 group-hover:shadow-xl',
                    item.color,
                  )}>
                    <item.icon className="h-7 w-7" />
                  </div>
                  <span className="absolute -top-2 -right-2 flex h-7 w-7 items-center justify-center rounded-full bg-white border-2 border-surface-200 text-xs font-extrabold text-surface-900 shadow-sm">
                    {item.step}
                  </span>
                </div>
                <h3 className="text-xl font-bold text-surface-900 mb-2">{item.title}</h3>
                <p className="text-sm text-surface-500 leading-relaxed max-w-xs mx-auto">{item.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Comparison Table — ShopFlow vs Others
      ═══════════════════════════════════════════════ */}
      <section className="py-20 lg:py-28">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-rose-50 rounded-full text-xs font-semibold text-rose-700 uppercase tracking-wider mb-4">
              <Award className="h-3.5 w-3.5" /> Comparativa
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              ¿Por qué elegir{' '}
              <span className="bg-gradient-to-r from-blue-600 to-sky-500 bg-clip-text text-transparent">ShopFlow</span>?
            </h2>
            <p className="text-lg text-surface-500">
              Compara nuestras funcionalidades con soluciones tradicionales
            </p>
          </div>

          <div className="bg-white rounded-2xl border border-surface-200 overflow-hidden shadow-sm">
            <div className="grid grid-cols-3 bg-surface-50 border-b border-surface-200 p-4">
              <span className="text-sm font-bold text-surface-900">Funcionalidad</span>
              <span className="text-sm font-bold text-blue-600 text-center flex items-center justify-center gap-1.5">
                <Zap className="h-3.5 w-3.5" /> ShopFlow
              </span>
              <span className="text-sm font-bold text-surface-400 text-center">Otros</span>
            </div>
            {comparisonFeatures.map((row, idx) => (
              <div key={row.feature} className={cn('grid grid-cols-3 p-4 border-b border-surface-100 last:border-0', idx % 2 === 0 && 'bg-surface-50/30')}>
                <span className="text-sm text-surface-700">{row.feature}</span>
                <span className="text-center">
                  {row.shopflow ? (
                    <CheckCircle2 className="h-5 w-5 text-emerald-500 mx-auto" />
                  ) : (
                    <Minus className="h-5 w-5 text-surface-300 mx-auto" />
                  )}
                </span>
                <span className="text-center">
                  {row.others ? (
                    <CheckCircle2 className="h-5 w-5 text-surface-300 mx-auto" />
                  ) : (
                    <Minus className="h-5 w-5 text-surface-200 mx-auto" />
                  )}
                </span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Pricing Section — Enhanced with toggle
      ═══════════════════════════════════════════════ */}
      <section id="pricing" className="py-20 lg:py-28 bg-surface-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-3xl mx-auto mb-12">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-amber-50 rounded-full text-xs font-semibold text-amber-700 uppercase tracking-wider mb-4">
              <Star className="h-3.5 w-3.5" /> Precios transparentes
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              Planes para cada etapa de{' '}
              <span className="bg-gradient-to-r from-blue-600 to-sky-500 bg-clip-text text-transparent">
                tu negocio
              </span>
            </h2>
            <p className="text-lg text-surface-500">
              Todos los planes incluyen 14 días de prueba gratuita. Sin compromiso.
            </p>
          </div>

          {/* Billing toggle */}
          <div className="flex items-center justify-center gap-4 mb-12">
            <span className={cn('text-sm font-semibold transition-colors', !billingAnnual ? 'text-surface-900' : 'text-surface-400')}>Mensual</span>
            <button
              onClick={() => setBillingAnnual(!billingAnnual)}
              className={cn(
                'relative w-14 h-7 rounded-full transition-colors duration-300',
                billingAnnual ? 'bg-blue-600' : 'bg-surface-300',
              )}
            >
              <div className={cn(
                'absolute top-0.5 w-6 h-6 bg-white rounded-full shadow-sm transition-transform duration-300',
                billingAnnual ? 'translate-x-7.5' : 'translate-x-0.5',
              )} />
            </button>
            <span className={cn('text-sm font-semibold transition-colors', billingAnnual ? 'text-surface-900' : 'text-surface-400')}>
              Anual
              <span className="ml-1.5 text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-full">-20%</span>
            </span>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-8 max-w-5xl mx-auto">
            {plans.map((plan) => (
              <div
                key={plan.name}
                className={cn(
                  'relative bg-white rounded-2xl border-2 p-8 transition-all duration-300 hover:shadow-xl hover:-translate-y-1',
                  plan.popular
                    ? 'border-blue-500 shadow-xl shadow-blue-500/10'
                    : 'border-surface-200 hover:border-surface-300',
                )}
              >
                {plan.popular && (
                  <div className="absolute -top-3.5 left-1/2 -translate-x-1/2">
                    <span className="bg-gradient-to-r from-blue-600 to-sky-500 text-white text-xs font-bold px-4 py-1.5 rounded-full shadow-md shadow-blue-500/25 flex items-center gap-1.5 whitespace-nowrap">
                      <Star className="h-3 w-3" /> Más popular
                    </span>
                  </div>
                )}
                <div className="text-center mb-6">
                  <h3 className="text-lg font-bold text-surface-900">{plan.name}</h3>
                  <p className="text-xs text-surface-500 mt-1">{plan.desc}</p>
                  <div className="mt-4">
                    <span className="text-4xl font-extrabold text-surface-900">
                      S/{billingAnnual ? plan.annualPrice : plan.price}
                    </span>
                    <span className="text-sm text-surface-400 ml-1">/mes</span>
                  </div>
                  {billingAnnual && (
                    <p className="text-xs text-emerald-600 font-semibold mt-1">
                      Ahorras S/{(plan.price - plan.annualPrice) * 12}/año
                    </p>
                  )}
                </div>
                <div className="space-y-3 mb-8">
                  {plan.features.map((f) => (
                    <div key={f} className="flex items-center gap-2.5 text-sm">
                      <CheckCircle2 className={cn('h-4 w-4 shrink-0', plan.popular ? 'text-blue-500' : 'text-emerald-500')} />
                      <span className="text-surface-600">{f}</span>
                    </div>
                  ))}
                </div>
                <Link
                  to="/register"
                  className={cn(
                    'block w-full text-center py-3 px-4 rounded-xl text-sm font-bold transition-all duration-300',
                    plan.popular
                      ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30'
                      : 'bg-surface-100 text-surface-700 hover:bg-surface-200',
                  )}
                >
                  Empezar prueba gratis
                </Link>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Testimonials — Enhanced with wider cards
      ═══════════════════════════════════════════════ */}
      <section id="testimonials" className="py-20 lg:py-28">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-3xl mx-auto mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-violet-50 rounded-full text-xs font-semibold text-violet-700 uppercase tracking-wider mb-4">
              <Heart className="h-3.5 w-3.5" /> Lo que dicen
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              Miles de negocios confían en ShopFlow
            </h2>
            <p className="text-lg text-surface-500">
              Historia de éxito de emprendedores que transformaron su negocio
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {testimonials.map((t) => (
              <div key={t.name} className="bg-white rounded-2xl border border-surface-200 p-6 hover:shadow-xl hover:-translate-y-0.5 transition-all duration-300">
                <div className="flex gap-1 mb-4">
                  {Array.from({ length: t.rating }).map((_, i) => (
                    <Star key={i} className="h-4 w-4 fill-amber-400 text-amber-400" />
                  ))}
                </div>
                <p className="text-sm text-surface-600 leading-relaxed mb-6 italic">"{t.text}"</p>
                <div className="flex items-center gap-3 pt-4 border-t border-surface-100">
                  <div className={cn('flex h-11 w-11 items-center justify-center rounded-xl bg-gradient-to-br text-white text-sm font-bold shadow-sm', t.color)}>
                    {t.avatar}
                  </div>
                  <div>
                    <p className="text-sm font-bold text-surface-900">{t.name}</p>
                    <p className="text-xs text-surface-500">{t.role}</p>
                  </div>
                  <MessageSquare className="h-5 w-5 text-surface-200 ml-auto" />
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Technology Section — Rich
      ═══════════════════════════════════════════════ */}
      <section className="py-16 bg-surface-50 border-y border-surface-100">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-10">
            <h3 className="text-xl font-extrabold text-surface-900 mb-2">Tecnología de última generación</h3>
            <p className="text-sm text-surface-500">Construido con las mejores herramientas para rendimiento y confiabilidad</p>
          </div>
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-8 gap-4">
            {[
              { icon: Monitor, label: 'Web App' },
              { icon: Smartphone, label: 'Responsive' },
              { icon: Lock, label: 'Seguro' },
              { icon: Clock, label: 'Tiempo Real' },
              { icon: Wifi, label: 'Offline' },
              { icon: Cpu, label: 'Rápido' },
              { icon: Database, label: 'Escalable' },
              { icon: Repeat, label: 'Confiable' },
            ].map(tech => (
              <div key={tech.label} className="flex flex-col items-center gap-2 p-4 bg-white rounded-2xl border border-surface-200 hover:shadow-md hover:-translate-y-0.5 transition-all duration-300">
                <tech.icon className="h-6 w-6 text-blue-500" />
                <span className="text-xs font-semibold text-surface-600">{tech.label}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          FAQ Section — Accordion
      ═══════════════════════════════════════════════ */}
      <section id="faq" className="py-20 lg:py-28">
        <div className="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-16">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-sky-50 rounded-full text-xs font-semibold text-sky-700 uppercase tracking-wider mb-4">
              <MessageSquare className="h-3.5 w-3.5" /> Preguntas frecuentes
            </div>
            <h2 className="text-3xl sm:text-4xl font-extrabold text-surface-900 tracking-tight mb-4">
              ¿Tienes preguntas?
            </h2>
            <p className="text-lg text-surface-500">
              Aquí respondemos las dudas más comunes
            </p>
          </div>

          <div className="space-y-3">
            {faqs.map((faq, idx) => (
              <div
                key={idx}
                className={cn(
                  'bg-white rounded-2xl border transition-all duration-300',
                  openFaq === idx ? 'border-blue-200 shadow-md shadow-blue-500/5' : 'border-surface-200',
                )}
              >
                <button
                  onClick={() => setOpenFaq(openFaq === idx ? null : idx)}
                  className="flex items-center justify-between w-full p-5 text-left"
                >
                  <span className="text-sm font-bold text-surface-900 pr-4">{faq.q}</span>
                  <div className={cn(
                    'flex h-7 w-7 items-center justify-center rounded-full shrink-0 transition-all duration-300',
                    openFaq === idx ? 'bg-blue-100 text-blue-600 rotate-0' : 'bg-surface-100 text-surface-400',
                  )}>
                    {openFaq === idx ? <Minus className="h-3.5 w-3.5" /> : <Plus className="h-3.5 w-3.5" />}
                  </div>
                </button>
                {openFaq === idx && (
                  <div className="px-5 pb-5 -mt-1 animate-fade-in">
                    <p className="text-sm text-surface-500 leading-relaxed">{faq.a}</p>
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Final CTA — More dramatic
      ═══════════════════════════════════════════════ */}
      <section className="py-20 lg:py-28">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="relative overflow-hidden rounded-3xl bg-gradient-to-br from-blue-600 via-blue-700 to-sky-600 px-8 py-16 lg:px-16 lg:py-20 text-center">
            <div className="absolute inset-0">
              <div className="absolute top-10 left-10 w-72 h-72 bg-white/5 rounded-full blur-3xl animate-pulse-soft" />
              <div className="absolute bottom-10 right-10 w-96 h-96 bg-sky-400/10 rounded-full blur-3xl animate-pulse-soft" style={{ animationDelay: '1s' }} />
              <div
                className="absolute inset-0 opacity-[0.03]"
                style={{
                  backgroundImage: `radial-gradient(circle, white 1px, transparent 1px)`,
                  backgroundSize: '32px 32px',
                }}
              />
            </div>

            <div className="relative z-10">
              <div className="inline-flex items-center gap-2 px-4 py-2 bg-white/10 backdrop-blur-sm rounded-full text-sm font-medium text-blue-100 mb-6 border border-white/10">
                <Rocket className="h-4 w-4" /> Empieza hoy, crece mañana
              </div>
              <h2 className="text-3xl sm:text-4xl lg:text-5xl font-extrabold text-white tracking-tight mb-4">
                ¿Listo para transformar
                <br />
                tu negocio?
              </h2>
              <p className="text-lg text-blue-100/80 max-w-xl mx-auto mb-10">
                Únete a más de 2,500 negocios que ya gestionan sus operaciones con ShopFlow.
                Empieza tu prueba gratuita hoy — sin tarjeta, sin compromiso.
              </p>
              <div className="flex flex-col sm:flex-row items-center justify-center gap-4">
                <Link
                  to="/register"
                  className="group inline-flex items-center gap-2.5 px-8 py-4 text-base font-bold text-blue-700 bg-white rounded-2xl shadow-xl hover:shadow-2xl transition-all duration-300 hover:-translate-y-0.5"
                >
                  Comenzar prueba gratuita
                  <ArrowRight className="h-5 w-5 group-hover:translate-x-0.5 transition-transform" />
                </Link>
                <Link
                  to="/login"
                  className="inline-flex items-center gap-2 px-8 py-4 text-base font-semibold text-white border-2 border-white/20 rounded-2xl hover:bg-white/10 transition-all duration-300"
                >
                  Ver demostración
                </Link>
              </div>
              <div className="flex flex-wrap items-center justify-center gap-6 mt-8 text-sm text-blue-200/60">
                {['14 días gratis', 'Sin tarjeta', 'Cancela cuando quieras'].map(t => (
                  <span key={t} className="flex items-center gap-1.5">
                    <CheckCircle2 className="h-4 w-4 text-blue-300" /> {t}
                  </span>
                ))}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ═══════════════════════════════════════════════
          Footer — Enhanced
      ═══════════════════════════════════════════════ */}
      <footer className="bg-surface-900 text-white py-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="grid grid-cols-2 md:grid-cols-5 gap-8 lg:gap-12 mb-12">
            {/* Brand */}
            <div className="col-span-2">
              <div className="flex items-center gap-2.5 mb-4">
                <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-500 to-sky-500">
                  <Zap className="h-4.5 w-4.5 text-white" />
                </div>
                <span className="text-lg font-extrabold tracking-tight">ShopFlow</span>
              </div>
              <p className="text-sm text-surface-400 leading-relaxed mb-4 max-w-xs">
                La plataforma todo-en-uno para gestionar tu negocio de forma inteligente. Desde S/49/mes.
              </p>
              <div className="flex gap-2">
                {['twitter', 'linkedin', 'instagram', 'facebook'].map(s => (
                  <a key={s} href="#" className="flex h-9 w-9 items-center justify-center rounded-xl bg-surface-800 hover:bg-blue-600 transition-colors text-xs font-bold uppercase">
                    {s.charAt(0).toUpperCase()}
                  </a>
                ))}
              </div>
            </div>

            {/* Producto */}
            <div>
              <h4 className="text-sm font-semibold mb-4 text-surface-300 uppercase tracking-wider">Producto</h4>
              <ul className="space-y-2.5">
                {['Funciones', 'Precios', 'Integraciones', 'Changelog', 'Roadmap'].map(l => (
                  <li key={l}><a href="#" className="text-sm text-surface-400 hover:text-white transition-colors">{l}</a></li>
                ))}
              </ul>
            </div>

            {/* Empresa */}
            <div>
              <h4 className="text-sm font-semibold mb-4 text-surface-300 uppercase tracking-wider">Empresa</h4>
              <ul className="space-y-2.5">
                {['Sobre nosotros', 'Blog', 'Carreras', 'Partners', 'Contacto'].map(l => (
                  <li key={l}><a href="#" className="text-sm text-surface-400 hover:text-white transition-colors">{l}</a></li>
                ))}
              </ul>
            </div>

            {/* Legal */}
            <div>
              <h4 className="text-sm font-semibold mb-4 text-surface-300 uppercase tracking-wider">Legal</h4>
              <ul className="space-y-2.5">
                {['Términos', 'Privacidad', 'Cookies', 'SLA', 'GDPR'].map(l => (
                  <li key={l}><a href="#" className="text-sm text-surface-400 hover:text-white transition-colors">{l}</a></li>
                ))}
              </ul>
            </div>
          </div>

          <div className="pt-8 border-t border-surface-800 flex flex-col sm:flex-row items-center justify-between gap-4">
            <p className="text-sm text-surface-500">© 2026 ShopFlow. Todos los derechos reservados.</p>
            <div className="flex items-center gap-2 text-xs text-surface-500">
              Hecho con <span className="text-red-400">♥</span> para emprendedores latinoamericanos
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}
