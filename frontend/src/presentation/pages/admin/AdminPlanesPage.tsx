import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Crown,
  Plus,
  Edit3,
  Trash2,
  Check,
  X,
  Star,
  Users,
  Package,
  Building2,
  HardDrive,
} from 'lucide-react';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { EmptyState } from '@/presentation/components/ui/index';
import { superadminRepository } from '@/infrastructure/repositories/superadminRepository';
import { formatCurrency } from '@/shared/helpers';
import type { Plan, NuevoPlanRequest, ActualizarPlanRequest } from '@/core/entities/superadmin';

// ═══════════════════════════════════════════════════════════
// Admin Planes Page — Subscription plan management
// ═══════════════════════════════════════════════════════════

export function AdminPlanesPage() {
  const queryClient = useQueryClient();
  const [showAll, setShowAll] = useState(false);
  const [showModal, setShowModal] = useState(false);
  const [editingPlan, setEditingPlan] = useState<Plan | null>(null);

  const { data: planes, isLoading } = useQuery({
    queryKey: ['admin', 'planes', showAll],
    queryFn: () => superadminRepository.planes.list({ solo_activos: !showAll }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => superadminRepository.planes.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['admin', 'planes'] }),
  });

  const openEdit = (plan: Plan) => {
    setEditingPlan(plan);
    setShowModal(true);
  };

  const openCreate = () => {
    setEditingPlan(null);
    setShowModal(true);
  };

  if (isLoading) {
    return (
      <div className="space-y-6 animate-pulse">
        <div className="h-8 w-48 bg-surface-200 rounded-lg" />
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="h-80 bg-surface-100 rounded-2xl" />
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Planes de Suscripción</h1>
          <p className="text-sm text-surface-500 mt-1">
            Configura los planes disponibles para tus tenants
          </p>
        </div>
        <div className="flex gap-3">
          <Button
            variant="outline"
            onClick={() => setShowAll(!showAll)}
          >
            {showAll ? 'Solo activos' : 'Ver todos'}
          </Button>
          <Button onClick={openCreate} className="shadow-sm shadow-primary-500/20">
            <Plus className="h-4 w-4 mr-2" />
            Nuevo Plan
          </Button>
        </div>
      </div>

      {/* Plans Grid */}
      {!planes || planes.length === 0 ? (
        <Card>
          <EmptyState
            icon={<Crown className="h-8 w-8" />}
            title="Sin planes"
            description="Crea tu primer plan de suscripción"
            action={
              <Button onClick={openCreate}>
                <Plus className="h-4 w-4 mr-2" />
                Crear Plan
              </Button>
            }
          />
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {planes.map((plan) => (
            <PlanCard
              key={plan.id}
              plan={plan}
              onEdit={() => openEdit(plan)}
              onDelete={() => {
                if (confirm(`¿Desactivar el plan "${plan.nombre}"?`)) {
                  deleteMutation.mutate(plan.id);
                }
              }}
            />
          ))}
        </div>
      )}

      {/* Create/Edit Modal */}
      <PlanFormModal
        isOpen={showModal}
        onClose={() => { setShowModal(false); setEditingPlan(null); }}
        plan={editingPlan}
      />
    </div>
  );
}

// ── Plan Card ──
function PlanCard({
  plan,
  onEdit,
  onDelete,
}: {
  plan: Plan;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const features = [
    { label: 'Punto de Venta', enabled: plan.tiene_punto_venta },
    { label: 'Inventario', enabled: plan.tiene_inventario },
    { label: 'Fact. Electrónica', enabled: plan.tiene_facturacion_electronica },
    { label: 'Reportes Avanzados', enabled: plan.tiene_reportes_avanzados },
    { label: 'Multi-sede', enabled: plan.tiene_multi_sede },
    { label: 'API Access', enabled: plan.tiene_api_acceso },
    { label: 'Soporte Prioritario', enabled: plan.tiene_soporte_prioritario },
    { label: 'Personalización', enabled: plan.tiene_personalizacion },
  ];

  return (
    <div
      className={`relative bg-white rounded-2xl border-2 p-6 transition-all duration-300 hover:shadow-lg ${
        plan.es_popular
          ? 'border-blue-500 shadow-blue-100 shadow-md'
          : !plan.activo
          ? 'border-surface-200 opacity-60'
          : 'border-surface-200 hover:border-surface-300'
      }`}
    >
      {/* Popular badge */}
      {plan.es_popular && (
        <div className="absolute -top-3 left-1/2 -translate-x-1/2">
          <span className="gradient-primary text-white text-xs font-semibold px-4 py-1 rounded-full flex items-center gap-1 shadow-md shadow-primary-500/25">
            <Star className="h-3 w-3" /> Popular
          </span>
        </div>
      )}

      {/* Inactive badge */}
      {!plan.activo && (
        <div className="absolute top-3 right-3">
          <Badge variant="warning">Inactivo</Badge>
        </div>
      )}

      {/* Plan name & price */}
      <div className="text-center mb-5">
        <div className="inline-flex h-12 w-12 items-center justify-center rounded-2xl bg-gradient-to-br from-primary-500 to-accent-500 text-white mb-3 shadow-sm">
          <Crown className="h-6 w-6" />
        </div>
        <h3 className="text-lg font-bold text-surface-900">{plan.nombre}</h3>
        {plan.descripcion && (
          <p className="text-xs text-surface-500 mt-1 line-clamp-2">{plan.descripcion}</p>
        )}
        <div className="mt-3">
          <span className="text-3xl font-bold text-surface-900">
            {formatCurrency(plan.precio_mensual)}
          </span>
          <span className="text-sm text-surface-500">/mes</span>
        </div>
        {plan.precio_anual && (
          <p className="text-xs text-emerald-600 mt-1">
            {formatCurrency(plan.precio_anual)}/año (ahorra {Math.round((1 - plan.precio_anual / (plan.precio_mensual * 12)) * 100)}%)
          </p>
        )}
      </div>

      {/* Limits */}
      <div className="grid grid-cols-2 gap-2 mb-4">
        <LimitItem icon={<Users className="h-3.5 w-3.5" />} label="Usuarios" value={plan.max_usuarios ?? '∞'} />
        <LimitItem icon={<Package className="h-3.5 w-3.5" />} label="Productos" value={plan.max_productos ?? '∞'} />
        <LimitItem icon={<Building2 className="h-3.5 w-3.5" />} label="Sedes" value={plan.max_sedes} />
        <LimitItem icon={<HardDrive className="h-3.5 w-3.5" />} label="Storage" value={`${plan.max_storage_mb}MB`} />
      </div>

      {/* Features */}
      <div className="space-y-1.5 mb-5">
        {features.map((f) => (
          <div key={f.label} className="flex items-center gap-2 text-xs">
            {f.enabled ? (
              <Check className="h-3.5 w-3.5 text-emerald-500 shrink-0" />
            ) : (
              <X className="h-3.5 w-3.5 text-surface-300 shrink-0" />
            )}
            <span className={f.enabled ? 'text-surface-700' : 'text-surface-400'}>{f.label}</span>
          </div>
        ))}
      </div>

      {/* Actions */}
      <div className="flex gap-2">
        <Button variant="outline" size="sm" className="flex-1" onClick={onEdit}>
          <Edit3 className="h-3.5 w-3.5 mr-1" />
          Editar
        </Button>
        <Button variant="ghost" size="sm" onClick={onDelete}>
          <Trash2 className="h-3.5 w-3.5 text-red-500" />
        </Button>
      </div>
    </div>
  );
}

function LimitItem({ icon, label, value }: { icon: React.ReactNode; label: string; value: string | number }) {
  return (
    <div className="flex items-center gap-1.5 text-xs text-surface-600 bg-surface-50 rounded-lg px-2 py-1.5">
      <span className="text-surface-400">{icon}</span>
      <span>{label}:</span>
      <span className="font-semibold">{value}</span>
    </div>
  );
}

// ── Plan Form Modal ──
function PlanFormModal({
  isOpen,
  onClose,
  plan,
}: {
  isOpen: boolean;
  onClose: () => void;
  plan: Plan | null;
}) {
  const queryClient = useQueryClient();
  const isEditing = !!plan;

  const [form, setForm] = useState<NuevoPlanRequest>({
    nombre: plan?.nombre ?? '',
    descripcion: plan?.descripcion ?? '',
    precio_mensual: plan?.precio_mensual ?? 0,
    precio_anual: plan?.precio_anual ?? undefined,
    max_usuarios: plan?.max_usuarios ?? undefined,
    max_productos: plan?.max_productos ?? undefined,
    max_sedes: plan?.max_sedes ?? 1,
  });

  const createMutation = useMutation({
    mutationFn: () => superadminRepository.planes.create(form),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'planes'] });
      onClose();
    },
  });

  const updateMutation = useMutation({
    mutationFn: () => {
      const data: ActualizarPlanRequest = {
        nombre: form.nombre,
        descripcion: form.descripcion,
        precio_mensual: form.precio_mensual,
        precio_anual: form.precio_anual,
      };
      return superadminRepository.planes.update(plan!.id, data);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'planes'] });
      onClose();
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    isEditing ? updateMutation.mutate() : createMutation.mutate();
  };

  const isPending = createMutation.isPending || updateMutation.isPending;

  // Reset form when plan changes
  useState(() => {
    setForm({
      nombre: plan?.nombre ?? '',
      descripcion: plan?.descripcion ?? '',
      precio_mensual: plan?.precio_mensual ?? 0,
      precio_anual: plan?.precio_anual ?? undefined,
      max_usuarios: plan?.max_usuarios ?? undefined,
      max_productos: plan?.max_productos ?? undefined,
      max_sedes: plan?.max_sedes ?? 1,
    });
  });

  return (
    <Modal isOpen={isOpen} onClose={onClose} title={isEditing ? 'Editar Plan' : 'Nuevo Plan'} size="md">
      <form onSubmit={handleSubmit} className="space-y-4">
        <Input
          label="Nombre"
          value={form.nombre}
          onChange={(e) => setForm((p) => ({ ...p, nombre: e.target.value }))}
          placeholder="Plan Pro"
          required
        />
        <Input
          label="Descripción"
          value={form.descripcion ?? ''}
          onChange={(e) => setForm((p) => ({ ...p, descripcion: e.target.value }))}
          placeholder="Para negocios en crecimiento"
        />
        <div className="grid grid-cols-2 gap-4">
          <Input
            label="Precio mensual (S/)"
            type="number"
            step="0.01"
            min="0"
            value={form.precio_mensual}
            onChange={(e) => setForm((p) => ({ ...p, precio_mensual: Number(e.target.value) }))}
            required
          />
          <Input
            label="Precio anual (S/)"
            type="number"
            step="0.01"
            min="0"
            value={form.precio_anual ?? ''}
            onChange={(e) => setForm((p) => ({ ...p, precio_anual: e.target.value ? Number(e.target.value) : undefined }))}
            placeholder="Opcional"
          />
        </div>
        <div className="grid grid-cols-3 gap-4">
          <Input
            label="Máx. usuarios"
            type="number"
            min="1"
            value={form.max_usuarios ?? ''}
            onChange={(e) => setForm((p) => ({ ...p, max_usuarios: e.target.value ? Number(e.target.value) : undefined }))}
            placeholder="∞"
          />
          <Input
            label="Máx. productos"
            type="number"
            min="1"
            value={form.max_productos ?? ''}
            onChange={(e) => setForm((p) => ({ ...p, max_productos: e.target.value ? Number(e.target.value) : undefined }))}
            placeholder="∞"
          />
          <Input
            label="Máx. sedes"
            type="number"
            min="1"
            value={form.max_sedes ?? 1}
            onChange={(e) => setForm((p) => ({ ...p, max_sedes: Number(e.target.value) }))}
          />
        </div>
        <div className="flex justify-end gap-3 pt-2">
          <Button variant="outline" type="button" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" isLoading={isPending}>
            {isEditing ? 'Guardar Cambios' : 'Crear Plan'}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
