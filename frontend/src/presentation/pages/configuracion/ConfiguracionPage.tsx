import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Store,
  CreditCard,
  Plus,
  Edit,
  Trash2,
  AlertTriangle,
  Building2,
  Palette,
  Globe,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Card, CardHeader } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { Select } from '@/presentation/components/ui/index';
import { metodoPagoRepository, sedeRepository } from '@/infrastructure/repositories/operationsRepository';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import type { MetodoPago, Sede } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Configuration Page — Tabs
// ═══════════════════════════════════════════════════════════

const TABS = [
  { key: 'tienda', label: 'Tienda', icon: Store },
  { key: 'metodos_pago', label: 'Métodos de Pago', icon: CreditCard },
  { key: 'sedes', label: 'Sedes', icon: Building2 },
] as const;

type TabKey = (typeof TABS)[number]['key'];

export function ConfiguracionPage() {
  const [tab, setTab] = useState<TabKey>('tienda');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Configuración</h1>
        <p className="text-surface-500 mt-1 text-sm">Administra tu tienda y preferencias</p>
      </div>

      {/* Tabs */}
      <div className="flex gap-1 p-1 rounded-xl bg-surface-100 overflow-x-auto">
        {TABS.map(({ key, label, icon: Icon }) => (
          <button
            key={key}
            onClick={() => setTab(key)}
            className={`flex items-center gap-2 px-4 py-2.5 rounded-lg text-sm font-medium transition whitespace-nowrap ${
              tab === key ? 'bg-white text-surface-900 shadow-sm' : 'text-surface-500 hover:text-surface-700'
            }`}
          >
            <Icon className="h-4 w-4" /> {label}
          </button>
        ))}
      </div>

      {tab === 'tienda' && <TiendaTab />}
      {tab === 'metodos_pago' && <MetodosPagoTab />}
      {tab === 'sedes' && <SedesTab />}
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Store Info Tab
// ═══════════════════════════════════════════════════════════
function TiendaTab() {
  const { tenant } = useAuthStore();

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      {/* Store Details */}
      <Card>
        <CardHeader title="Información de la Tienda" icon={<Store className="h-5 w-5 text-primary-500" />} />
        <div className="space-y-4 mt-4">
          <div className="grid grid-cols-2 gap-4">
            <InfoField label="Nombre" value={tenant?.nombre ?? '—'} />
            <InfoField label="Slug" value={tenant?.slug ?? '—'} />
          </div>
          <InfoField label="Logo" value={tenant?.logo_url ?? 'Sin logo'} />
        </div>
      </Card>

      {/* Branding */}
      <Card>
        <CardHeader title="Marca & Apariencia" icon={<Palette className="h-5 w-5 text-accent-500" />} />
        <div className="space-y-4 mt-4">
          <div className="flex items-center gap-4 p-4 rounded-xl bg-surface-50">
            <div className="h-16 w-16 rounded-xl gradient-primary flex items-center justify-center text-white text-xl font-bold">
              {tenant?.nombre?.charAt(0) ?? 'S'}
            </div>
            <div>
              <p className="font-semibold text-surface-900">{tenant?.nombre ?? 'ShopFlow'}</p>
              <p className="text-xs text-surface-500">Logo de la tienda</p>
            </div>
          </div>
          <div className="grid grid-cols-3 gap-3">
            <div className="flex items-center gap-2 p-3 rounded-lg bg-primary-50 text-primary-700 text-xs font-medium">
              <div className="h-4 w-4 rounded-full bg-primary-500" /> Primario
            </div>
            <div className="flex items-center gap-2 p-3 rounded-lg bg-accent-50 text-accent-700 text-xs font-medium">
              <div className="h-4 w-4 rounded-full bg-accent-500" /> Acento
            </div>
            <div className="flex items-center gap-2 p-3 rounded-lg bg-surface-50 text-surface-700 text-xs font-medium">
              <div className="h-4 w-4 rounded-full bg-surface-500" /> Surface
            </div>
          </div>
        </div>
      </Card>

      {/* Environment */}
      <Card className="lg:col-span-2">
        <CardHeader title="Información del Sistema" icon={<Globe className="h-5 w-5 text-blue-500" />} />
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 mt-4">
          <InfoField label="Frontend" value="React 19 + Tailwind 4.2" />
          <InfoField label="Backend" value="Go (Gin)" />
          <InfoField label="Base de Datos" value="PostgreSQL" />
          <InfoField label="Cache" value="Redis" />
        </div>
      </Card>
    </div>
  );
}

function InfoField({ label, value }: { label: string; value: string | boolean }) {
  return (
    <div>
      <p className="text-xs text-surface-500 mb-1">{label}</p>
      <p className="text-sm font-medium text-surface-900">{String(value)}</p>
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Payment Methods Tab
// ═══════════════════════════════════════════════════════════
const metodoSchema = z.object({
  nombre: z.string().min(2),
  tipo: z.string().min(1),
  activo: z.boolean().optional(),
});

function MetodosPagoTab() {
  const queryClient = useQueryClient();
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<MetodoPago | null>(null);
  const [deleting, setDeleting] = useState<MetodoPago | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['metodos-pago'],
    queryFn: () => metodoPagoRepository.listar(),
  });

  const deleteMut = useMutation({
    mutationFn: (id: number) => metodoPagoRepository.eliminar(id),
    onSuccess: () => { toast.success('Eliminado'); queryClient.invalidateQueries({ queryKey: ['metodos-pago'] }); setDeleting(null); },
  });

  const metodos: MetodoPago[] = data ?? [];

  return (
    <Card>
      <div className="flex items-center justify-between mb-6">
        <CardHeader title="Métodos de Pago" subtitle={`${metodos.length} configurados`} icon={<CreditCard className="h-5 w-5 text-primary-500" />} />
        <Button size="sm" leftIcon={<Plus className="h-4 w-4" />} onClick={() => { setEditing(null); setShowForm(true); }}>
          Agregar
        </Button>
      </div>

      <div className="space-y-3">
        {isLoading ? (
          Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="animate-pulse h-16 rounded-xl bg-surface-100" />
          ))
        ) : metodos.length === 0 ? (
          <div className="text-center py-8 text-surface-400">
            <CreditCard className="h-8 w-8 mx-auto mb-2" />
            <p className="text-sm">No hay métodos configurados</p>
          </div>
        ) : (
          metodos.map((m) => (
            <div key={m.id} className="flex items-center justify-between p-4 rounded-xl border border-surface-100 hover:border-surface-200 transition">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-50 text-primary-600">
                  <CreditCard className="h-5 w-5" />
                </div>
                <div>
                  <p className="text-sm font-medium text-surface-900">{m.nombre}</p>
                  <p className="text-xs text-surface-500">{m.tipo}</p>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <Badge variant={m.activo ? 'success' : 'danger'}>{m.activo ? 'Activo' : 'Inactivo'}</Badge>
                <Button variant="ghost" size="icon" onClick={() => { setEditing(m); setShowForm(true); }}>
                  <Edit className="h-3.5 w-3.5" />
                </Button>
                <Button variant="ghost" size="icon" onClick={() => setDeleting(m)}>
                  <Trash2 className="h-3.5 w-3.5 text-danger-500" />
                </Button>
              </div>
            </div>
          ))
        )}
      </div>

      {/* Form */}
      <Modal isOpen={showForm} onClose={() => { setShowForm(false); setEditing(null); }} title={editing ? 'Editar Método' : 'Nuevo Método'} size="sm">
        <MetodoForm
          metodo={editing}
          onSuccess={() => { setShowForm(false); setEditing(null); queryClient.invalidateQueries({ queryKey: ['metodos-pago'] }); }}
          onCancel={() => { setShowForm(false); setEditing(null); }}
        />
      </Modal>

      {/* Delete */}
      <Modal isOpen={!!deleting} onClose={() => setDeleting(null)} title="Eliminar Método" size="sm" footer={<>
        <Button variant="outline" onClick={() => setDeleting(null)}>Cancelar</Button>
        <Button variant="danger" isLoading={deleteMut.isPending} onClick={() => deleting && deleteMut.mutate(deleting.id)}>Eliminar</Button>
      </>}>
        <div className="flex items-start gap-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-danger-50 shrink-0"><AlertTriangle className="h-5 w-5 text-danger-600" /></div>
          <p className="text-sm text-surface-700">¿Eliminar <strong>{deleting?.nombre}</strong>?</p>
        </div>
      </Modal>
    </Card>
  );
}

function MetodoForm({ metodo, onSuccess, onCancel }: { metodo: MetodoPago | null; onSuccess: () => void; onCancel: () => void }) {
  const isEdit = !!metodo;
  const { register, handleSubmit, formState: { errors } } = useForm({
    resolver: zodResolver(metodoSchema),
    defaultValues: { nombre: metodo?.nombre ?? '', tipo: metodo?.tipo ?? 'efectivo', activo: metodo?.activo ?? true },
  });
  const mutation = useMutation({
    mutationFn: (d: any) => isEdit ? metodoPagoRepository.actualizar(metodo.id, d) : metodoPagoRepository.crear(d),
    onSuccess: () => { toast.success(isEdit ? 'Actualizado' : 'Creado'); onSuccess(); },
    onError: () => toast.error('Error'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <Input label="Nombre" error={errors.nombre?.message} {...register('nombre')} />
      <Select
        label="Tipo"
        options={[
          { value: 'efectivo', label: 'Efectivo' },
          { value: 'tarjeta', label: 'Tarjeta' },
          { value: 'transferencia', label: 'Transferencia' },
          { value: 'yape', label: 'Yape' },
          { value: 'plin', label: 'Plin' },
        ]}
        {...register('tipo')}
      />
      <label className="flex items-center gap-2 cursor-pointer">
        <input type="checkbox" className="rounded border-surface-300 text-primary-600 focus:ring-primary-500" {...register('activo')} />
        <span className="text-sm text-surface-700">Activo</span>
      </label>
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>{isEdit ? 'Guardar' : 'Crear'}</Button>
      </div>
    </form>
  );
}

// ═══════════════════════════════════════════════════════════
// Sedes Tab
// ═══════════════════════════════════════════════════════════
const sedeSchema = z.object({
  nombre: z.string().min(2),
  direccion: z.string().optional(),
  telefono: z.string().optional(),
  activo: z.boolean().optional(),
});

function SedesTab() {
  const queryClient = useQueryClient();
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<Sede | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['sedes'],
    queryFn: () => sedeRepository.listar(),
  });

  const sedes: Sede[] = data ?? [];

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <button
        onClick={() => { setEditing(null); setShowForm(true); }}
        className="flex flex-col items-center justify-center gap-3 p-6 rounded-2xl border-2 border-dashed border-surface-200 hover:border-primary-300 hover:bg-primary-50/50 transition-all text-surface-400 hover:text-primary-600 min-h-[180px]"
      >
        <Plus className="h-8 w-8" />
        <span className="text-sm font-medium">Nueva Sede</span>
      </button>

      {isLoading
        ? Array.from({ length: 2 }).map((_, i) => <div key={i} className="animate-pulse rounded-2xl bg-surface-100 h-[180px]" />)
        : sedes.map((sede) => (
            <div key={sede.id} className="group relative rounded-2xl bg-white border border-surface-100 hover:shadow-lg transition-all p-5">
              <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-primary-50 text-primary-600 mb-3">
                <Building2 className="h-6 w-6" />
              </div>
              <h3 className="text-base font-semibold text-surface-900">{sede.nombre}</h3>
              {sede.direccion && <p className="text-xs text-surface-500 mt-1">{sede.direccion}</p>}
              {sede.telefono && <p className="text-xs text-surface-500 mt-1">{sede.telefono}</p>}
              <div className="mt-3">
                <Badge variant={sede.activo ? 'success' : 'danger'}>{sede.activo ? 'Activa' : 'Inactiva'}</Badge>
              </div>
              <div className="absolute top-3 right-3 opacity-0 group-hover:opacity-100 transition-opacity">
                <Button variant="ghost" size="icon" onClick={() => { setEditing(sede); setShowForm(true); }}>
                  <Edit className="h-3.5 w-3.5" />
                </Button>
              </div>
            </div>
          ))}

      <Modal isOpen={showForm} onClose={() => { setShowForm(false); setEditing(null); }} title={editing ? 'Editar Sede' : 'Nueva Sede'} size="sm">
        <SedeForm
          sede={editing}
          onSuccess={() => { setShowForm(false); setEditing(null); queryClient.invalidateQueries({ queryKey: ['sedes'] }); }}
          onCancel={() => { setShowForm(false); setEditing(null); }}
        />
      </Modal>
    </div>
  );
}

function SedeForm({ sede, onSuccess, onCancel }: { sede: Sede | null; onSuccess: () => void; onCancel: () => void }) {
  const isEdit = !!sede;
  const { register, handleSubmit, formState: { errors } } = useForm({
    resolver: zodResolver(sedeSchema),
    defaultValues: { nombre: sede?.nombre ?? '', direccion: sede?.direccion ?? '', telefono: sede?.telefono ?? '', activo: sede?.activo ?? true },
  });
  const mutation = useMutation({
    mutationFn: (d: any) => isEdit ? sedeRepository.actualizar(sede.id, d) : sedeRepository.crear(d),
    onSuccess: () => { toast.success(isEdit ? 'Actualizada' : 'Creada'); onSuccess(); },
    onError: () => toast.error('Error'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <Input label="Nombre" error={errors.nombre?.message} {...register('nombre')} />
      <Input label="Dirección" error={errors.direccion?.message} {...register('direccion')} />
      <Input label="Teléfono" error={errors.telefono?.message} {...register('telefono')} />
      <label className="flex items-center gap-2 cursor-pointer">
        <input type="checkbox" className="rounded border-surface-300 text-primary-600 focus:ring-primary-500" {...register('activo')} />
        <span className="text-sm text-surface-700">Activo</span>
      </label>
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>{isEdit ? 'Guardar' : 'Crear'}</Button>
      </div>
    </form>
  );
}
