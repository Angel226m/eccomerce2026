import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Eye,
  EyeOff,
  ArrowRight,
  ShoppingBag,
  BarChart3,
  Users,
  Package,
  Shield,
  Zap,
  Globe,
  CheckCircle2,
  ShieldCheck,
  Sparkles,
  TrendingUp,
  CreditCard,
  Layers,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Button } from '@/presentation/components/ui/Button';
import { Input } from '@/presentation/components/ui/Input';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import { cn } from '@/shared/helpers';

// ═══════════════════════════════════════════════════════════
// Login Page — Premium SaaS login with demo credentials
// ═══════════════════════════════════════════════════════════

const loginSchema = z.object({
  email: z.string().email('Email inválido'),
  contrasena: z.string().min(6, 'La contraseña debe tener al menos 6 caracteres'),
  remember_me: z.boolean().optional(),
});

const superAdminSchema = z.object({
  correo: z.string().email('Email inválido'),
  contrasena: z.string().min(6, 'La contraseña debe tener al menos 6 caracteres'),
});

type LoginForm = z.infer<typeof loginSchema>;
type SuperAdminForm = z.infer<typeof superAdminSchema>;

const features = [
  { icon: ShoppingBag, title: 'Punto de Venta', desc: 'POS rápido e intuitivo con tickets digitales' },
  { icon: Package, title: 'Inventario', desc: 'Control de stock multi-almacén en tiempo real' },
  { icon: BarChart3, title: 'Reportes', desc: 'Analíticas avanzadas y dashboards ejecutivos' },
  { icon: Users, title: 'CRM', desc: 'Gestión de clientes y programa de fidelización' },
  { icon: Globe, title: 'Multi-sede', desc: 'Administra todas tus sucursales centralizadamente' },
  { icon: Shield, title: 'Seguro', desc: 'Encriptación end-to-end y control por roles' },
];

const metrics = [
  { icon: TrendingUp, value: '2,500+', label: 'Negocios activos' },
  { icon: CreditCard, value: '98.5%', label: 'Uptime garantizado' },
  { icon: Layers, value: '24/7', label: 'Soporte técnico' },
];

export function LoginPage() {
  const navigate = useNavigate();
  const { login, loginSuperAdmin, isLoading } = useAuthStore();
  const [showPassword, setShowPassword] = useState(false);
  const [isSuperAdmin, setIsSuperAdmin] = useState(false);

  const tenantForm = useForm<LoginForm>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: 'tienda@gmail.com',
      contrasena: 'tienda123',
      remember_me: false,
    },
  });

  const saForm = useForm<SuperAdminForm>({
    resolver: zodResolver(superAdminSchema),
    defaultValues: {
      correo: 'adminsaas123@gmail.com',
      contrasena: 'adminsaas123',
    },
  });

  const onTenantLogin = async (data: LoginForm) => {
    try {
      await login(data);
      toast.success('¡Bienvenido a ShopFlow!');
      navigate('/dashboard');
    } catch {
      toast.error('Credenciales incorrectas');
    }
  };

  const onSuperAdminLogin = async (data: SuperAdminForm) => {
    try {
      await loginSuperAdmin(data);
      toast.success('¡Bienvenido, Administrador!');
      navigate('/admin/dashboard');
    } catch {
      toast.error('Credenciales de administrador incorrectas');
    }
  };

  return (
    <div className="min-h-screen flex bg-white">
      {/* ═══ Left Panel — Premium SaaS branding ═══ */}
      <div className="hidden lg:flex lg:w-1/2 xl:w-[55%] relative overflow-hidden bg-gradient-to-br from-blue-600 via-blue-700 to-sky-600">
        {/* Animated decorative elements */}
        <div className="absolute inset-0">
          <div className="absolute top-20 -left-20 w-96 h-96 bg-white/5 rounded-full blur-3xl animate-pulse-soft" />
          <div className="absolute bottom-20 right-10 w-[500px] h-[500px] bg-sky-400/10 rounded-full blur-3xl animate-pulse-soft" style={{ animationDelay: '1s' }} />
          <div className="absolute top-1/2 left-1/3 w-72 h-72 bg-blue-300/10 rounded-full blur-2xl animate-pulse-soft" style={{ animationDelay: '0.5s' }} />
          <div
            className="absolute inset-0 opacity-[0.03]"
            style={{
              backgroundImage: `radial-gradient(circle, white 1px, transparent 1px)`,
              backgroundSize: '40px 40px',
            }}
          />
        </div>

        <div className="relative z-10 flex flex-col justify-between px-10 xl:px-14 py-10 text-white w-full">
          {/* Logo */}
          <div className="flex items-center gap-3">
            <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-white/15 backdrop-blur-md border border-white/20 shadow-lg">
              <Zap className="h-6 w-6" />
            </div>
            <div>
              <span className="text-2xl font-bold tracking-tight">ShopFlow</span>
              <span className="ml-2 text-[10px] font-semibold bg-white/20 px-2.5 py-1 rounded-full uppercase tracking-wider">SaaS</span>
            </div>
          </div>

          {/* Hero */}
          <div className="flex-1 flex flex-col justify-center -mt-4">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 bg-white/10 backdrop-blur-sm rounded-full w-fit text-sm font-medium mb-6 border border-white/10">
              <Sparkles className="h-4 w-4 text-yellow-300" />
              Plataforma #1 en gestión empresarial
            </div>

            <h1 className="text-4xl xl:text-[3.25rem] font-extrabold leading-[1.1] mb-5 tracking-tight">
              La plataforma
              <br />
              todo-en-uno
              <br />
              <span className="bg-gradient-to-r from-blue-200 to-sky-200 bg-clip-text text-transparent">
                para tu negocio
              </span>
            </h1>
            <p className="text-base text-blue-100/70 max-w-md leading-relaxed mb-10">
              Sistema de gestión empresarial que integra punto de venta,
              inventario inteligente, CRM y reportes avanzados —
              diseñado para escalar con tu negocio.
            </p>

            {/* Feature grid */}
            <div className="grid grid-cols-2 gap-2.5 max-w-lg">
              {features.map((f) => (
                <div
                  key={f.title}
                  className="group flex items-start gap-3 p-3 rounded-xl bg-white/[0.06] backdrop-blur-sm border border-white/[0.08] hover:bg-white/[0.1] hover:border-white/[0.15] transition-all duration-300"
                >
                  <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-white/10 group-hover:bg-white/15 transition-colors">
                    <f.icon className="h-4 w-4" />
                  </div>
                  <div>
                    <p className="text-sm font-semibold">{f.title}</p>
                    <p className="text-[10px] text-blue-200/60 leading-snug mt-0.5">{f.desc}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Metrics bar */}
          <div className="flex gap-8 pt-6 border-t border-white/10">
            {metrics.map((m) => (
              <div key={m.label} className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white/10">
                  <m.icon className="h-4 w-4 text-blue-200" />
                </div>
                <div>
                  <p className="text-xl font-bold">{m.value}</p>
                  <p className="text-[11px] text-blue-200/50">{m.label}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* ═══ Right Panel — Login Form ═══ */}
      <div className="w-full lg:w-1/2 xl:w-[45%] flex items-center justify-center p-6 sm:p-8 bg-surface-50/50">
        <div className="w-full max-w-md animate-fade-in">
          {/* Mobile logo */}
          <div className="flex items-center gap-3 mb-8 lg:hidden">
            <div className="flex h-11 w-11 items-center justify-center rounded-xl gradient-primary shadow-lg">
              <Zap className="h-5 w-5 text-white" />
            </div>
            <div>
              <span className="text-xl font-bold text-surface-900">ShopFlow</span>
              <span className="text-xs text-primary-600 ml-1.5 font-medium">SaaS</span>
            </div>
          </div>

          {/* Toggle: Tenant vs SuperAdmin */}
          <div className="flex mb-8 bg-white rounded-2xl p-1.5 shadow-sm border border-surface-200/60">
            <button
              type="button"
              onClick={() => setIsSuperAdmin(false)}
              className={cn(
                'flex-1 flex items-center justify-center gap-2 py-3 px-4 rounded-xl text-sm font-semibold transition-all duration-300',
                !isSuperAdmin
                  ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-md shadow-blue-500/25'
                  : 'text-surface-500 hover:text-surface-700 hover:bg-surface-50',
              )}
            >
              <ShoppingBag className="h-4 w-4" />
              Mi Tienda
            </button>
            <button
              type="button"
              onClick={() => setIsSuperAdmin(true)}
              className={cn(
                'flex-1 flex items-center justify-center gap-2 py-3 px-4 rounded-xl text-sm font-semibold transition-all duration-300',
                isSuperAdmin
                  ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-md shadow-blue-500/25'
                  : 'text-surface-500 hover:text-surface-700 hover:bg-surface-50',
              )}
            >
              <ShieldCheck className="h-4 w-4" />
              Admin SaaS
            </button>
          </div>

          {/* Form header */}
          <div className="mb-7">
            <h2 className="text-2xl font-extrabold text-surface-900 mb-2 tracking-tight">
              {isSuperAdmin ? 'Panel de Administración' : 'Iniciar Sesión'}
            </h2>
            <p className="text-surface-500 text-sm leading-relaxed">
              {isSuperAdmin
                ? 'Acceso exclusivo para administradores de la plataforma ShopFlow'
                : 'Ingresa tus credenciales para acceder al panel de tu negocio'}
            </p>
          </div>

          {/* ── Tenant Login Form ── */}
          {!isSuperAdmin && (
            <form onSubmit={tenantForm.handleSubmit(onTenantLogin)} className="space-y-5">
              <Input
                label="Correo electrónico"
                type="email"
                placeholder="tu@email.com"
                error={tenantForm.formState.errors.email?.message}
                autoComplete="email"
                {...tenantForm.register('email')}
              />

              <div>
                <Input
                  label="Contraseña"
                  type={showPassword ? 'text' : 'password'}
                  placeholder="••••••••"
                  error={tenantForm.formState.errors.contrasena?.message}
                  autoComplete="current-password"
                  rightIcon={
                    <button
                      type="button"
                      onClick={() => setShowPassword(!showPassword)}
                      className="text-surface-400 hover:text-surface-600 transition-colors"
                      tabIndex={-1}
                    >
                      {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                    </button>
                  }
                  {...tenantForm.register('contrasena')}
                />
              </div>

              <div className="flex items-center justify-between">
                <label className="flex items-center gap-2.5 cursor-pointer group">
                  <input
                    type="checkbox"
                    className="h-4 w-4 rounded-md border-surface-300 text-blue-600 focus:ring-blue-500 transition-colors"
                    {...tenantForm.register('remember_me')}
                  />
                  <span className="text-sm text-surface-600 group-hover:text-surface-800 transition-colors">Recordarme</span>
                </label>
                <Link
                  to="/forgot-password"
                  className="text-sm font-medium text-blue-600 hover:text-blue-700 transition-colors hover:underline underline-offset-2"
                >
                  ¿Olvidaste tu contraseña?
                </Link>
              </div>

              <Button
                type="submit"
                className="w-full bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 active:from-blue-800 active:to-blue-700 shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30 transition-all duration-300"
                size="lg"
                isLoading={isLoading}
                rightIcon={<ArrowRight className="h-4 w-4" />}
              >
                Iniciar Sesión
              </Button>

              {/* Demo credentials hint */}
              <div className="rounded-xl bg-blue-50/80 border border-blue-100 p-3.5">
                <p className="text-xs font-semibold text-blue-800 mb-2 flex items-center gap-1.5">
                  <Sparkles className="h-3.5 w-3.5" />
                  Credenciales de demostración
                </p>
                <div className="space-y-2">
                  {[
                    { label: '👔 Admin', email: 'tienda@gmail.com', pass: 'tienda123' },
                    { label: '🛒 Vendedor', email: 'vendedor@gmail.com', pass: 'vendedor123' },
                    { label: '📦 Almacenero', email: 'almacen@gmail.com', pass: 'almacen123' },
                  ].map(cred => (
                    <button
                      key={cred.email}
                      type="button"
                      onClick={() => { tenantForm.setValue('email', cred.email); tenantForm.setValue('contrasena', cred.pass); }}
                      className="w-full flex items-center justify-between px-3 py-2 rounded-lg bg-white/70 border border-blue-100 hover:border-blue-300 hover:bg-white transition-all text-left group"
                    >
                      <span className="text-xs font-semibold text-blue-800">{cred.label}</span>
                      <span className="text-[10px] font-mono text-blue-600/70 group-hover:text-blue-700">{cred.email}</span>
                    </button>
                  ))}
                </div>
              </div>

              {/* Plan features */}
              <div className="flex items-center justify-center gap-5 pt-1 text-xs text-surface-400">
                <span className="flex items-center gap-1.5">
                  <CheckCircle2 className="h-3.5 w-3.5 text-blue-500" /> 14 días gratis
                </span>
                <span className="flex items-center gap-1.5">
                  <CheckCircle2 className="h-3.5 w-3.5 text-blue-500" /> Sin tarjeta
                </span>
                <span className="flex items-center gap-1.5">
                  <CheckCircle2 className="h-3.5 w-3.5 text-blue-500" /> Cancela cuando quieras
                </span>
              </div>

              <p className="text-center text-sm text-surface-500 pt-1">
                ¿No tienes cuenta?{' '}
                <Link
                  to="/register"
                  className="font-semibold text-blue-600 hover:text-blue-700 transition-colors hover:underline underline-offset-2"
                >
                  Regístrate gratis
                </Link>
              </p>
            </form>
          )}

          {/* ── SuperAdmin Login Form ── */}
          {isSuperAdmin && (
            <form onSubmit={saForm.handleSubmit(onSuperAdminLogin)} className="space-y-5">
              <div className="rounded-xl bg-gradient-to-r from-blue-50 to-sky-50 border border-blue-200/60 p-4 mb-1">
                <div className="flex items-start gap-3">
                  <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-blue-100">
                    <Shield className="h-5 w-5 text-blue-600" />
                  </div>
                  <div>
                    <p className="text-sm font-semibold text-blue-900">Acceso restringido</p>
                    <p className="text-xs text-blue-700/60 mt-0.5 leading-relaxed">
                      Panel exclusivo para administradores de ShopFlow.
                      Gestiona tenants, planes, facturación y métricas.
                    </p>
                  </div>
                </div>
              </div>

              <Input
                label="Correo del administrador"
                type="email"
                placeholder="admin@shopflow.com"
                error={saForm.formState.errors.correo?.message}
                autoComplete="email"
                {...saForm.register('correo')}
              />

              <div>
                <Input
                  label="Contraseña"
                  type={showPassword ? 'text' : 'password'}
                  placeholder="••••••••"
                  error={saForm.formState.errors.contrasena?.message}
                  autoComplete="current-password"
                  rightIcon={
                    <button
                      type="button"
                      onClick={() => setShowPassword(!showPassword)}
                      className="text-surface-400 hover:text-surface-600 transition-colors"
                      tabIndex={-1}
                    >
                      {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                    </button>
                  }
                  {...saForm.register('contrasena')}
                />
              </div>

              <Button
                type="submit"
                className="w-full bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 active:from-blue-800 active:to-blue-700 shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30 transition-all duration-300"
                size="lg"
                isLoading={isLoading}
                rightIcon={<ShieldCheck className="h-4 w-4" />}
              >
                Acceder como Administrador
              </Button>

              {/* Demo credentials hint */}
              <div className="rounded-xl bg-blue-50/80 border border-blue-100 p-3.5">
                <p className="text-xs font-semibold text-blue-800 mb-1.5 flex items-center gap-1.5">
                  <Sparkles className="h-3.5 w-3.5" />
                  Credenciales de demostración
                </p>
                <div className="grid grid-cols-2 gap-2 text-[11px] text-blue-700/80">
                  <div>
                    <span className="font-medium text-blue-800">Email:</span>
                    <p className="font-mono mt-0.5">adminsaas123@gmail.com</p>
                  </div>
                  <div>
                    <span className="font-medium text-blue-800">Contraseña:</span>
                    <p className="font-mono mt-0.5">adminsaas123</p>
                  </div>
                </div>
              </div>
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
