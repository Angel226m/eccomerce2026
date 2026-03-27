import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Eye,
  EyeOff,
  ArrowRight,
  Zap,
  CheckCircle2,
  Building2,
  User,
  Mail,
  Lock,
  Phone,
  Star,
  Rocket,
  Shield,
  Headphones,
  BarChart3,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Button } from '@/presentation/components/ui/Button';
import { Input } from '@/presentation/components/ui/Input';
import { authRepository } from '@/infrastructure/repositories/authRepository';
import { useAuthStore } from '@/presentation/stores/useAuthStore';

// ═══════════════════════════════════════════════════════════
// Register Page — Premium tenant subscription/signup flow
// ═══════════════════════════════════════════════════════════

const registerSchema = z
  .object({
    nombre_negocio: z.string().min(2, 'El nombre del negocio es requerido'),
    nombre: z.string().min(2, 'El nombre es requerido'),
    apellidos: z.string().min(2, 'Los apellidos son requeridos'),
    email: z.string().email('Email inválido'),
    telefono: z.string().optional(),
    contrasena: z.string().min(8, 'Mínimo 8 caracteres'),
    confirmar_contrasena: z.string(),
  })
  .refine((data) => data.contrasena === data.confirmar_contrasena, {
    message: 'Las contraseñas no coinciden',
    path: ['confirmar_contrasena'],
  });

type RegisterForm = z.infer<typeof registerSchema>;

const benefits = [
  { icon: BarChart3, text: 'Punto de venta completo con impresión de tickets' },
  { icon: Building2, text: 'Control de inventario multi-almacén' },
  { icon: User, text: 'Gestión de clientes y fidelización' },
  { icon: BarChart3, text: 'Reportes y analíticas en tiempo real' },
  { icon: Headphones, text: 'Soporte técnico 24/7 incluido' },
  { icon: Shield, text: 'Encriptación y seguridad empresarial' },
];

export function RegisterPage() {
  const navigate = useNavigate();
  const [showPassword, setShowPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const { login } = useAuthStore();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterForm>({
    resolver: zodResolver(registerSchema),
  });

  const onSubmit = async (data: RegisterForm) => {
    setIsLoading(true);
    try {
      await authRepository.register({
        nombre_negocio: data.nombre_negocio,
        nombre: data.nombre,
        apellidos: data.apellidos,
        email: data.email,
        contrasena: data.contrasena,
        telefono: data.telefono,
      });
      // Auto-login after registration
      await login({ email: data.email, contrasena: data.contrasena });
      toast.success('¡Cuenta creada exitosamente! Bienvenido a ShopFlow.');
      navigate('/dashboard');
    } catch {
      toast.error('Error al crear la cuenta. Intenta de nuevo.');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex bg-white">
      {/* ═══ Left Panel — Benefits ═══ */}
      <div className="hidden lg:flex lg:w-[45%] xl:w-1/2 relative overflow-hidden bg-gradient-to-br from-blue-600 via-blue-700 to-sky-600">
        <div className="absolute inset-0">
          <div className="absolute top-20 -left-20 w-96 h-96 bg-white/5 rounded-full blur-3xl animate-pulse-soft" />
          <div className="absolute bottom-20 right-10 w-[500px] h-[500px] bg-sky-400/10 rounded-full blur-3xl animate-pulse-soft" style={{ animationDelay: '1s' }} />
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
            <span className="text-2xl font-bold tracking-tight">ShopFlow</span>
          </div>

          {/* Content */}
          <div className="flex-1 flex flex-col justify-center -mt-4">
            <div className="inline-flex items-center gap-2 mb-6 px-3 py-1.5 bg-white/10 backdrop-blur-sm rounded-full w-fit text-sm font-medium border border-white/10">
              <Star className="h-4 w-4 text-yellow-300" />
              14 días de prueba gratis
            </div>

            <h1 className="text-4xl xl:text-[3.25rem] font-extrabold leading-[1.1] mb-5 tracking-tight">
              Empieza a gestionar
              <br />
              <span className="bg-gradient-to-r from-blue-200 to-sky-200 bg-clip-text text-transparent">
                tu negocio hoy
              </span>
            </h1>
            <p className="text-base text-blue-100/70 max-w-md leading-relaxed mb-10">
              Crea tu cuenta y obtén acceso completo a todas las funciones de ShopFlow
              durante 14 días sin compromiso.
            </p>

            {/* Benefits list */}
            <div className="space-y-3">
              {benefits.map((benefit) => (
                <div key={benefit.text} className="flex items-center gap-3 group">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-white/10 group-hover:bg-white/15 transition-colors">
                    <CheckCircle2 className="h-4 w-4 text-blue-300" />
                  </div>
                  <span className="text-sm text-blue-100/90">{benefit.text}</span>
                </div>
              ))}
            </div>
          </div>

          {/* Trust signals */}
          <div className="flex gap-8 pt-6 border-t border-white/10">
            <div className="flex items-center gap-2.5">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white/10">
                <Shield className="h-4 w-4 text-blue-200" />
              </div>
              <div>
                <p className="text-lg font-bold">SSL</p>
                <p className="text-[11px] text-blue-200/50">Encriptado</p>
              </div>
            </div>
            <div className="flex items-center gap-2.5">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white/10">
                <Rocket className="h-4 w-4 text-blue-200" />
              </div>
              <div>
                <p className="text-lg font-bold">99.9%</p>
                <p className="text-[11px] text-blue-200/50">Uptime</p>
              </div>
            </div>
            <div className="flex items-center gap-2.5">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white/10">
                <Shield className="h-4 w-4 text-blue-200" />
              </div>
              <div>
                <p className="text-lg font-bold">GDPR</p>
                <p className="text-[11px] text-blue-200/50">Cumplimiento</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* ═══ Right Panel — Register Form ═══ */}
      <div className="w-full lg:w-[55%] xl:w-1/2 flex items-center justify-center p-6 sm:p-8 bg-surface-50/50">
        <div className="w-full max-w-lg animate-fade-in">
          {/* Mobile logo */}
          <div className="flex items-center gap-3 mb-6 lg:hidden">
            <div className="flex h-11 w-11 items-center justify-center rounded-xl gradient-primary shadow-lg">
              <Zap className="h-5 w-5 text-white" />
            </div>
            <div>
              <span className="text-xl font-bold text-surface-900">ShopFlow</span>
              <span className="text-xs text-primary-600 ml-1.5 font-medium">SaaS</span>
            </div>
          </div>

          {/* Header */}
          <div className="mb-6">
            <h2 className="text-2xl font-extrabold text-surface-900 mb-2 tracking-tight">Crea tu cuenta</h2>
            <p className="text-surface-500 text-sm leading-relaxed">
              Configura tu negocio en ShopFlow en menos de 2 minutos
            </p>
          </div>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            {/* Business name */}
            <Input
              label="Nombre de tu negocio"
              placeholder="Mi Tienda S.A.C."
              error={errors.nombre_negocio?.message}
              leftIcon={<Building2 className="h-4 w-4" />}
              {...register('nombre_negocio')}
            />

            {/* Name row */}
            <div className="grid grid-cols-2 gap-3">
              <Input
                label="Nombre"
                placeholder="Juan"
                error={errors.nombre?.message}
                leftIcon={<User className="h-4 w-4" />}
                {...register('nombre')}
              />
              <Input
                label="Apellidos"
                placeholder="Pérez García"
                error={errors.apellidos?.message}
                {...register('apellidos')}
              />
            </div>

            {/* Email */}
            <Input
              label="Correo electrónico"
              type="email"
              placeholder="tu@email.com"
              error={errors.email?.message}
              leftIcon={<Mail className="h-4 w-4" />}
              autoComplete="email"
              {...register('email')}
            />

            {/* Phone */}
            <Input
              label="Teléfono (opcional)"
              type="tel"
              placeholder="+51 999 999 999"
              error={errors.telefono?.message}
              leftIcon={<Phone className="h-4 w-4" />}
              {...register('telefono')}
            />

            {/* Password row */}
            <div className="grid grid-cols-2 gap-3">
              <Input
                label="Contraseña"
                type={showPassword ? 'text' : 'password'}
                placeholder="••••••••"
                error={errors.contrasena?.message}
                leftIcon={<Lock className="h-4 w-4" />}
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
                {...register('contrasena')}
              />
              <Input
                label="Confirmar contraseña"
                type={showPassword ? 'text' : 'password'}
                placeholder="••••••••"
                error={errors.confirmar_contrasena?.message}
                leftIcon={<Lock className="h-4 w-4" />}
                {...register('confirmar_contrasena')}
              />
            </div>

            {/* Terms */}
            <p className="text-xs text-surface-400 leading-relaxed">
              Al registrarte, aceptas los{' '}
              <a href="#" className="text-blue-600 hover:underline underline-offset-2">Términos de Servicio</a> y la{' '}
              <a href="#" className="text-blue-600 hover:underline underline-offset-2">Política de Privacidad</a> de ShopFlow.
            </p>

            {/* Submit */}
            <Button
              type="submit"
              className="w-full bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 active:from-blue-800 active:to-blue-700 shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30 transition-all duration-300"
              size="lg"
              isLoading={isLoading}
              rightIcon={<ArrowRight className="h-4 w-4" />}
            >
              Crear cuenta gratis
            </Button>

            <div className="flex items-center justify-center gap-5 text-xs text-surface-400">
              <span className="flex items-center gap-1.5">
                <CheckCircle2 className="h-3.5 w-3.5 text-blue-500" /> 14 días gratis
              </span>
              <span className="flex items-center gap-1.5">
                <CheckCircle2 className="h-3.5 w-3.5 text-blue-500" /> Sin tarjeta
              </span>
            </div>

            <p className="text-center text-sm text-surface-500">
              ¿Ya tienes cuenta?{' '}
              <Link to="/login" className="font-semibold text-blue-600 hover:text-blue-700 transition-colors hover:underline underline-offset-2">
                Iniciar sesión
              </Link>
            </p>
          </form>
        </div>
      </div>
    </div>
  );
}
