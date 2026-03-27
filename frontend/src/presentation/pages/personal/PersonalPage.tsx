import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Users,
  Plus,
  Edit,
  Trash2,
  MoreVertical,
  Shield,
  ShoppingCart,
  Warehouse,
  Mail,
  Phone,
  MapPin,
  Clock,
  UserCheck,
  UserX,
  BadgeCheck,
  Eye,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { SearchInput, Select, Pagination } from '@/presentation/components/ui/index';
import { personalRepository } from '@/infrastructure/repositories/operationsRepository';
import { cn, formatDate, formatRelativeTime, formatCurrency, debounce, getInitials } from '@/shared/helpers';
import type { Empleado } from '@/core/entities/personal';
import type { UserRole } from '@/core/entities/auth';

// ═══════════════════════════════════════════════════════════
// Personal Page — Staff management for admins
// ═══════════════════════════════════════════════════════════

const empleadoSchema = z.object({
  nombre: z.string().min(2, 'Mínimo 2 caracteres'),
  apellidos: z.string().min(2, 'Mínimo 2 caracteres'),
  email: z.string().email('Email inválido'),
  telefono: z.string().optional(),
  dni: z.string().min(8, 'DNI debe tener 8 dígitos').max(8),
  rol: z.string().min(1, 'Selecciona un rol'),
  sede_id: z.coerce.number().optional(),
  salario: z.coerce.number().min(0).optional(),
  turno: z.string().min(1, 'Selecciona un turno'),
  contrasena: z.string().min(6, 'Mínimo 6 caracteres').optional().or(z.literal('')),
});

type EmpleadoForm = z.infer<typeof empleadoSchema>;

const ROLES: { value: UserRole; label: string; icon: React.ReactNode; color: string }[] = [
  { value: 'ADMIN', label: 'Administrador', icon: <Shield className="h-4 w-4" />, color: 'bg-blue-50 text-blue-700 border-blue-200' },
  { value: 'VENDEDOR', label: 'Vendedor', icon: <ShoppingCart className="h-4 w-4" />, color: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
  { value: 'ALMACENERO', label: 'Almacenero', icon: <Warehouse className="h-4 w-4" />, color: 'bg-amber-50 text-amber-700 border-amber-200' },
];

const TURNOS = [
  { value: 'MAÑANA', label: '🌅 Mañana (6am - 2pm)' },
  { value: 'TARDE', label: '☀️ Tarde (2pm - 10pm)' },
  { value: 'NOCHE', label: '🌙 Noche (10pm - 6am)' },
  { value: 'COMPLETO', label: '📋 Completo' },
];

const getRolInfo = (rol: string) => ROLES.find(r => r.value === rol) || ROLES[1];

export function PersonalPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editingEmpleado, setEditingEmpleado] = useState<Empleado | null>(null);
  const [viewEmpleado, setViewEmpleado] = useState<Empleado | null>(null);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState<Empleado | null>(null);
  const [filterRol, setFilterRol] = useState('');
  const [openMenu, setOpenMenu] = useState<number | null>(null);

  const debouncedSearch = debounce((v: string) => { setSearchDebounced(v); setPage(1); }, 400);

  const form = useForm<EmpleadoForm>({
    resolver: zodResolver(empleadoSchema),
    defaultValues: { nombre: '', apellidos: '', email: '', telefono: '', dni: '', rol: 'VENDEDOR', turno: 'MAÑANA', salario: 0, contrasena: '' },
  });

  const { data, isLoading } = useQuery({
    queryKey: ['personal', page, searchDebounced, filterRol],
    queryFn: () => personalRepository.listar({ page, per_page: 10, search: searchDebounced || undefined }),
  });

  const crearMutation = useMutation({
    mutationFn: (data: EmpleadoForm) => personalRepository.crear(data as any),
    onSuccess: () => {
      toast.success(editingEmpleado ? 'Empleado actualizado' : 'Empleado creado');
      queryClient.invalidateQueries({ queryKey: ['personal'] });
      setShowForm(false);
      setEditingEmpleado(null);
      form.reset();
    },
    onError: () => toast.error('Error al guardar'),
  });

  const eliminarMutation = useMutation({
    mutationFn: (id: number) => personalRepository.eliminar(id),
    onSuccess: () => {
      toast.success('Empleado desactivado');
      queryClient.invalidateQueries({ queryKey: ['personal'] });
      setShowDeleteConfirm(null);
    },
  });

  const toggleActivoMutation = useMutation({
    mutationFn: ({ id, activo }: { id: number; activo: boolean }) => personalRepository.toggleActivo(id, activo),
    onSuccess: () => {
      toast.success('Estado actualizado');
      queryClient.invalidateQueries({ queryKey: ['personal'] });
    },
  });

  const empleados = data?.items ?? [];
  const totalPages = data?.total_pages ?? 1;
  const total = data?.total ?? 0;

  const handleEdit = (emp: Empleado) => {
    setEditingEmpleado(emp);
    form.reset({
      nombre: emp.nombre,
      apellidos: emp.apellidos,
      email: emp.email,
      telefono: emp.telefono || '',
      dni: emp.dni,
      rol: emp.rol,
      sede_id: emp.sede_id ?? undefined,
      salario: emp.salario ?? 0,
      turno: emp.turno,
      contrasena: '',
    });
    setShowForm(true);
    setOpenMenu(null);
  };

  const handleCreate = () => {
    setEditingEmpleado(null);
    form.reset({ nombre: '', apellidos: '', email: '', telefono: '', dni: '', rol: 'VENDEDOR', turno: 'MAÑANA', salario: 0, contrasena: '' });
    setShowForm(true);
  };

  const onSubmit = (data: EmpleadoForm) => crearMutation.mutate(data);

  const filteredEmpleados = filterRol
    ? empleados.filter(e => e.rol === filterRol)
    : empleados;

  // Stats
  const totalActivos = empleados.filter(e => e.activo).length;
  const totalVendedores = empleados.filter(e => e.rol === 'VENDEDOR').length;
  const totalAlmaceneros = empleados.filter(e => e.rol === 'ALMACENERO').length;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Personal</h1>
          <p className="text-surface-500 mt-1 text-sm">
            Gestiona empleados, roles y permisos de acceso
          </p>
        </div>
        <Button leftIcon={<Plus className="h-4 w-4" />} onClick={handleCreate}>
          Nuevo Empleado
        </Button>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {[
          { label: 'Total Personal', value: total, icon: Users, color: 'text-blue-600', bg: 'bg-blue-50' },
          { label: 'Activos', value: totalActivos, icon: UserCheck, color: 'text-emerald-600', bg: 'bg-emerald-50' },
          { label: 'Vendedores', value: totalVendedores, icon: ShoppingCart, color: 'text-violet-600', bg: 'bg-violet-50' },
          { label: 'Almaceneros', value: totalAlmaceneros, icon: Warehouse, color: 'text-amber-600', bg: 'bg-amber-50' },
        ].map((stat) => (
          <Card key={stat.label} className="p-4">
            <div className="flex items-center gap-3">
              <div className={cn('flex h-10 w-10 items-center justify-center rounded-xl', stat.bg, stat.color)}>
                <stat.icon className="h-5 w-5" />
              </div>
              <div>
                <p className="text-2xl font-extrabold text-surface-900">{stat.value}</p>
                <p className="text-xs text-surface-500">{stat.label}</p>
              </div>
            </div>
          </Card>
        ))}
      </div>

      {/* Filters */}
      <Card className="p-4">
        <div className="flex flex-col sm:flex-row gap-3">
          <div className="flex-1">
            <SearchInput
              value={search}
              onChange={(v) => { setSearch(v); debouncedSearch(v); }}
              placeholder="Buscar por nombre, email, DNI..."
            />
          </div>
          <Select
            value={filterRol}
            onChange={setFilterRol}
            options={[
              { value: '', label: 'Todos los roles' },
              { value: 'ADMIN', label: 'Administrador' },
              { value: 'VENDEDOR', label: 'Vendedor' },
              { value: 'ALMACENERO', label: 'Almacenero' },
            ]}
          />
        </div>
      </Card>

      {/* Employee Grid */}
      {isLoading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="h-[200px] bg-white rounded-2xl border border-surface-200 animate-pulse-soft" />
          ))}
        </div>
      ) : filteredEmpleados.length === 0 ? (
        <Card className="p-12 text-center">
          <Users className="h-12 w-12 text-surface-300 mx-auto mb-3" />
          <p className="text-surface-500 font-medium">No se encontraron empleados</p>
          <p className="text-sm text-surface-400 mt-1">Crea un nuevo empleado para empezar</p>
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {filteredEmpleados.map((emp) => {
            const rolInfo = getRolInfo(emp.rol);
            return (
              <Card key={emp.id} className="p-5 hover:shadow-lg transition-all duration-300 group relative">
                {/* Menu */}
                <div className="absolute top-3 right-3">
                  <button
                    onClick={() => setOpenMenu(openMenu === emp.id ? null : emp.id)}
                    className="p-1.5 rounded-lg hover:bg-surface-100 text-surface-400 hover:text-surface-600 transition-colors"
                  >
                    <MoreVertical className="h-4 w-4" />
                  </button>
                  {openMenu === emp.id && (
                    <div className="absolute right-0 top-8 bg-white border border-surface-200 rounded-xl shadow-xl z-10 py-1 min-w-[160px] animate-scale-in">
                      <button onClick={() => { setViewEmpleado(emp); setOpenMenu(null); }} className="w-full text-left px-3 py-2 text-sm hover:bg-surface-50 flex items-center gap-2">
                        <Eye className="h-3.5 w-3.5 text-surface-400" /> Ver detalle
                      </button>
                      <button onClick={() => handleEdit(emp)} className="w-full text-left px-3 py-2 text-sm hover:bg-surface-50 flex items-center gap-2">
                        <Edit className="h-3.5 w-3.5 text-surface-400" /> Editar
                      </button>
                      <button
                        onClick={() => { toggleActivoMutation.mutate({ id: emp.id, activo: !emp.activo }); setOpenMenu(null); }}
                        className="w-full text-left px-3 py-2 text-sm hover:bg-surface-50 flex items-center gap-2"
                      >
                        {emp.activo ? <UserX className="h-3.5 w-3.5 text-danger-500" /> : <UserCheck className="h-3.5 w-3.5 text-success-500" />}
                        {emp.activo ? 'Desactivar' : 'Activar'}
                      </button>
                      <hr className="my-1 border-surface-100" />
                      <button
                        onClick={() => { setShowDeleteConfirm(emp); setOpenMenu(null); }}
                        className="w-full text-left px-3 py-2 text-sm text-danger-600 hover:bg-danger-50 flex items-center gap-2"
                      >
                        <Trash2 className="h-3.5 w-3.5" /> Eliminar
                      </button>
                    </div>
                  )}
                </div>

                {/* Employee card content */}
                <div className="flex items-start gap-4">
                  <div className={cn(
                    'flex h-12 w-12 items-center justify-center rounded-2xl text-base font-bold shrink-0 shadow-sm',
                    emp.activo ? 'bg-gradient-to-br from-primary-500 to-primary-600 text-white' : 'bg-surface-200 text-surface-500',
                  )}>
                    {getInitials(emp.nombre + ' ' + emp.apellidos)}
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <h3 className="font-bold text-surface-900 truncate">{emp.nombre} {emp.apellidos}</h3>
                      {emp.activo ? (
                        <span className="flex h-2 w-2 rounded-full bg-emerald-500 shrink-0" title="Activo" />
                      ) : (
                        <span className="flex h-2 w-2 rounded-full bg-surface-300 shrink-0" title="Inactivo" />
                      )}
                    </div>
                    <div className={cn('inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border mt-1', rolInfo.color)}>
                      {rolInfo.icon}
                      {rolInfo.label}
                    </div>
                  </div>
                </div>

                {/* Details */}
                <div className="mt-4 space-y-2 text-sm">
                  <div className="flex items-center gap-2 text-surface-500">
                    <Mail className="h-3.5 w-3.5 shrink-0" />
                    <span className="truncate">{emp.email}</span>
                  </div>
                  {emp.telefono && (
                    <div className="flex items-center gap-2 text-surface-500">
                      <Phone className="h-3.5 w-3.5 shrink-0" />
                      <span>{emp.telefono}</span>
                    </div>
                  )}
                  <div className="flex items-center gap-2 text-surface-500">
                    <MapPin className="h-3.5 w-3.5 shrink-0" />
                    <span>{emp.sede_nombre || 'Sin sede'}</span>
                  </div>
                  <div className="flex items-center gap-2 text-surface-500">
                    <Clock className="h-3.5 w-3.5 shrink-0" />
                    <span>Turno: {emp.turno}</span>
                  </div>
                </div>

                {/* Footer */}
                <div className="mt-4 pt-3 border-t border-surface-100 flex items-center justify-between text-xs text-surface-400">
                  <span>Desde {formatDate(emp.fecha_ingreso)}</span>
                  {emp.ultimo_acceso && (
                    <span className="flex items-center gap-1">
                      <BadgeCheck className="h-3 w-3" />
                      {formatRelativeTime(emp.ultimo_acceso)}
                    </span>
                  )}
                </div>
              </Card>
            );
          })}
        </div>
      )}

      {/* Pagination */}
      {totalPages > 1 && (
        <Pagination currentPage={page} totalPages={totalPages} onPageChange={setPage} />
      )}

      {/* Create/Edit Modal */}
      <Modal
        isOpen={showForm}
        onClose={() => { setShowForm(false); setEditingEmpleado(null); form.reset(); }}
        title={editingEmpleado ? 'Editar Empleado' : 'Nuevo Empleado'}
        size="lg"
      >
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Input label="Nombre" {...form.register('nombre')} error={form.formState.errors.nombre?.message} />
            <Input label="Apellidos" {...form.register('apellidos')} error={form.formState.errors.apellidos?.message} />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Input label="Email" type="email" {...form.register('email')} error={form.formState.errors.email?.message} />
            <Input label="DNI" {...form.register('dni')} error={form.formState.errors.dni?.message} />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Input label="Teléfono" {...form.register('telefono')} />
            <Input label="Salario (S/)" type="number" step="0.01" {...form.register('salario')} />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-semibold text-surface-700 mb-1.5">Rol</label>
              <select
                {...form.register('rol')}
                className="w-full rounded-xl border border-surface-300 bg-white px-3 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
              >
                {ROLES.map(r => <option key={r.value} value={r.value}>{r.label}</option>)}
              </select>
            </div>
            <div>
              <label className="block text-sm font-semibold text-surface-700 mb-1.5">Turno</label>
              <select
                {...form.register('turno')}
                className="w-full rounded-xl border border-surface-300 bg-white px-3 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
              >
                {TURNOS.map(t => <option key={t.value} value={t.value}>{t.label}</option>)}
              </select>
            </div>
          </div>
          {!editingEmpleado && (
            <Input label="Contraseña" type="password" {...form.register('contrasena')} error={form.formState.errors.contrasena?.message} placeholder="Mínimo 6 caracteres" />
          )}
          <div className="flex justify-end gap-3 pt-2">
            <Button type="button" variant="ghost" onClick={() => { setShowForm(false); form.reset(); }}>
              Cancelar
            </Button>
            <Button type="submit" loading={crearMutation.isPending}>
              {editingEmpleado ? 'Guardar Cambios' : 'Crear Empleado'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* View Detail Modal */}
      <Modal
        isOpen={!!viewEmpleado}
        onClose={() => setViewEmpleado(null)}
        title="Detalle del Empleado"
      >
        {viewEmpleado && (
          <div className="space-y-6">
            <div className="flex items-center gap-4">
              <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-primary-500 to-primary-600 text-white text-xl font-bold shadow-lg">
                {getInitials(viewEmpleado.nombre + ' ' + viewEmpleado.apellidos)}
              </div>
              <div>
                <h3 className="text-lg font-bold text-surface-900">{viewEmpleado.nombre} {viewEmpleado.apellidos}</h3>
                <div className={cn('inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold border mt-1', getRolInfo(viewEmpleado.rol).color)}>
                  {getRolInfo(viewEmpleado.rol).icon}
                  {getRolInfo(viewEmpleado.rol).label}
                </div>
              </div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              {[
                { label: 'Email', value: viewEmpleado.email },
                { label: 'DNI', value: viewEmpleado.dni },
                { label: 'Teléfono', value: viewEmpleado.telefono || 'N/A' },
                { label: 'Sede', value: viewEmpleado.sede_nombre || 'Sin sede' },
                { label: 'Turno', value: viewEmpleado.turno },
                { label: 'Salario', value: viewEmpleado.salario ? formatCurrency(viewEmpleado.salario) : 'N/A' },
                { label: 'Fecha de Ingreso', value: formatDate(viewEmpleado.fecha_ingreso) },
                { label: 'Estado', value: viewEmpleado.activo ? '✅ Activo' : '❌ Inactivo' },
              ].map(item => (
                <div key={item.label}>
                  <p className="text-xs font-semibold text-surface-400 uppercase tracking-wider">{item.label}</p>
                  <p className="text-sm font-medium text-surface-900 mt-0.5">{item.value}</p>
                </div>
              ))}
            </div>
          </div>
        )}
      </Modal>

      {/* Delete Confirmation */}
      <Modal
        isOpen={!!showDeleteConfirm}
        onClose={() => setShowDeleteConfirm(null)}
        title="Eliminar Empleado"
      >
        {showDeleteConfirm && (
          <div className="space-y-4">
            <p className="text-sm text-surface-600">
              ¿Estás seguro de eliminar a <strong>{showDeleteConfirm.nombre} {showDeleteConfirm.apellidos}</strong>? Esta acción no se puede deshacer.
            </p>
            <div className="flex justify-end gap-3">
              <Button variant="ghost" onClick={() => setShowDeleteConfirm(null)}>Cancelar</Button>
              <Button variant="danger" loading={eliminarMutation.isPending} onClick={() => eliminarMutation.mutate(showDeleteConfirm.id)}>
                Eliminar
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
