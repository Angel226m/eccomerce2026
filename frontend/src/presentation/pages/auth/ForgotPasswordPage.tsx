import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { ArrowLeft, Mail, Zap, CheckCircle2, Send } from 'lucide-react';
import toast from 'react-hot-toast';
import { Button } from '@/presentation/components/ui/Button';
import { Input } from '@/presentation/components/ui/Input';
import { authRepository } from '@/infrastructure/repositories/authRepository';

// ═══════════════════════════════════════════════════════════
// Forgot Password Page — Email-based password recovery
// ═══════════════════════════════════════════════════════════

const forgotSchema = z.object({
  email: z.string().email('Email inválido'),
});

type ForgotForm = z.infer<typeof forgotSchema>;

export function ForgotPasswordPage() {
  const [isLoading, setIsLoading] = useState(false);
  const [emailSent, setEmailSent] = useState(false);
  const [sentEmail, setSentEmail] = useState('');

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ForgotForm>({
    resolver: zodResolver(forgotSchema),
  });

  const onSubmit = async (data: ForgotForm) => {
    setIsLoading(true);
    try {
      await authRepository.forgotPassword({ email: data.email });
      setSentEmail(data.email);
      setEmailSent(true);
      toast.success('Correo de recuperación enviado');
    } catch {
      toast.error('Error al enviar el correo. Verifica tu email.');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-surface-50 to-blue-50/30 p-6">
      <div className="w-full max-w-md animate-fade-in">
        {/* Logo */}
        <div className="flex items-center justify-center gap-3 mb-8">
          <div className="flex h-12 w-12 items-center justify-center rounded-2xl gradient-primary shadow-lg shadow-blue-500/20">
            <Zap className="h-6 w-6 text-white" />
          </div>
        </div>

        {!emailSent ? (
          /* ── Request Form ── */
          <div className="bg-white rounded-2xl shadow-sm border border-surface-200/60 p-8">
            <div className="text-center mb-6">
              <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-50 to-sky-50 border border-blue-100/60 mb-4">
                <Mail className="h-7 w-7 text-blue-600" />
              </div>
              <h2 className="text-xl font-extrabold text-surface-900 mb-2 tracking-tight">
                ¿Olvidaste tu contraseña?
              </h2>
              <p className="text-sm text-surface-500 leading-relaxed max-w-sm mx-auto">
                No te preocupes, ingresa tu correo electrónico y te enviaremos
                un enlace para restablecer tu contraseña.
              </p>
            </div>

            <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
              <Input
                label="Correo electrónico"
                type="email"
                placeholder="tu@email.com"
                error={errors.email?.message}
                leftIcon={<Mail className="h-4 w-4" />}
                autoComplete="email"
                {...register('email')}
              />

              <Button
                type="submit"
                className="w-full bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30 transition-all duration-300"
                size="lg"
                isLoading={isLoading}
                rightIcon={<Send className="h-4 w-4" />}
              >
                Enviar enlace de recuperación
              </Button>
            </form>

            <div className="mt-6 text-center">
              <Link
                to="/login"
                className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-blue-600 transition-colors"
              >
                <ArrowLeft className="h-4 w-4" />
                Volver al inicio de sesión
              </Link>
            </div>
          </div>
        ) : (
          /* ── Success State ── */
          <div className="bg-white rounded-2xl shadow-sm border border-surface-200/60 p-8 text-center">
            <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-green-50 to-emerald-50 border border-green-100/60 mb-4">
              <CheckCircle2 className="h-7 w-7 text-green-600" />
            </div>
            <h2 className="text-xl font-extrabold text-surface-900 mb-2 tracking-tight">
              ¡Correo enviado!
            </h2>
            <p className="text-sm text-surface-500 leading-relaxed mb-2">
              Hemos enviado un enlace de recuperación a:
            </p>
            <p className="text-sm font-bold text-blue-600 mb-6 bg-blue-50 inline-block px-3 py-1 rounded-lg">{sentEmail}</p>
            <p className="text-xs text-surface-400 leading-relaxed mb-6">
              Revisa tu bandeja de entrada y carpeta de spam. El enlace expira en 30 minutos.
            </p>

            <div className="space-y-3">
              <Button
                variant="outline"
                className="w-full"
                onClick={() => {
                  setEmailSent(false);
                  setSentEmail('');
                }}
              >
                Enviar otro correo
              </Button>

              <Link
                to="/login"
                className="inline-flex items-center justify-center gap-1.5 w-full text-sm font-medium text-surface-500 hover:text-blue-600 transition-colors py-2"
              >
                <ArrowLeft className="h-4 w-4" />
                Volver al inicio de sesión
              </Link>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
