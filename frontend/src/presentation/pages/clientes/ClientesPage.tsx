import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Users,
  Plus,
  Edit,
  Trash2,
  Phone,
  Mail,
  Star,
  AlertTriangle,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { SearchInput, Pagination, Select } from '@/presentation/components/ui/index';
import { DataTable, type Column } from '@/presentation/components/ui/DataTable';
import { clienteRepository } from '@/infrastructure/repositories/operationsRepository';
import { formatDate, formatNumber, debounce } from '@/shared/helpers';
import type { Cliente, ClienteRequest } from '@/core/entities';

// ═══════════════════════════════════════════════════════════
// Customers Page
// ═══════════════════════════════════════════════════════════

const clienteSchema = z.object({
  tipo_documento: z.string().min(1, 'Requerido'),
  numero_documento: z.string().min(1, 'Requerido'),
  nombre: z.string().min(2, 'Mínimo 2 caracteres'),
  email: z.string().email('Email inválido').optional().or(z.literal('')),
  telefono: z.string().optional(),
  direccion: z.string().optional(),
});

export function ClientesPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [searchDebounced, setSearchDebounced] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editingCliente, setEditingCliente] = useState<Cliente | null>(null);
  const [showDelete, setShowDelete] = useState<Cliente | null>(null);

  const debouncedSearch = debounce((v: string) => {
    setSearchDebounced(v);
    setPage(1);
  }, 400);

  const { data, isLoading } = useQuery({
    queryKey: ['clientes', page, searchDebounced],
    queryFn: () => clienteRepository.listar({ page, per_page: 15, search: searchDebounced || undefined }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => clienteRepository.eliminar(id),
    onSuccess: () => {
      toast.success('Cliente eliminado');
      queryClient.invalidateQueries({ queryKey: ['clientes'] });
      setShowDelete(null);
    },
  });

  const columns: Column<Cliente>[] = [
    {
      key: 'nombre',
      header: 'Cliente',
      render: (c) => (
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-full gradient-primary text-white text-xs font-bold shrink-0">
            {c.nombre.charAt(0)}
          </div>
          <div>
            <p className="text-sm font-medium text-surface-900">{c.nombre}</p>
            <p className="text-xs text-surface-500">{c.tipo_documento}: {c.numero_documento}</p>
          </div>
        </div>
      ),
    },
    {
      key: 'email',
      header: 'Contacto',
      hideOnMobile: true,
      render: (c) => (
        <div className="space-y-0.5">
          {c.email && (
            <div className="flex items-center gap-1.5 text-xs text-surface-600">
              <Mail className="h-3 w-3" /> {c.email}
            </div>
          )}
          {c.telefono && (
            <div className="flex items-center gap-1.5 text-xs text-surface-600">
              <Phone className="h-3 w-3" /> {c.telefono}
            </div>
          )}
        </div>
      ),
    },
    {
      key: 'puntos',
      header: 'Puntos',
      hideOnMobile: true,
      render: (c) => (
        <div className="flex items-center gap-1.5">
          <Star className="h-3.5 w-3.5 text-warning-500" />
          <span className="text-sm font-medium">{formatNumber(c.puntos_acumulados)}</span>
        </div>
      ),
    },
    {
      key: 'fecha',
      header: 'Registrado',
      hideOnMobile: true,
      render: (c) => <span className="text-xs text-surface-500">{formatDate(c.created_at)}</span>,
    },
    {
      key: 'acciones',
      header: '',
      className: 'w-24',
      render: (c) => (
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="icon" onClick={() => { setEditingCliente(c); setShowForm(true); }}>
            <Edit className="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" onClick={() => setShowDelete(c)}>
            <Trash2 className="h-4 w-4 text-danger-500" />
          </Button>
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Clientes</h1>
          <p className="text-surface-500 mt-1 text-sm">
            <span className="inline-flex items-center gap-1 text-xs font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">{data?.total ?? 0}</span> clientes registrados
          </p>
        </div>
        <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => { setEditingCliente(null); setShowForm(true); }}>
          Nuevo Cliente
        </Button>
      </div>

      <Card padding="none">
        <div className="p-4 border-b border-surface-100">
          <SearchInput
            value={search}
            onChange={(v) => { setSearch(v); debouncedSearch(v); }}
            placeholder="Buscar por nombre, documento..."
            className="max-w-sm"
          />
        </div>
        <DataTable
          columns={columns}
          data={data?.items ?? []}
          isLoading={isLoading}
          keyExtractor={(c) => c.id}
          emptyMessage="No hay clientes registrados"
          emptyIcon={<Users className="h-8 w-8" />}
        />
        <Pagination page={page} totalPages={data?.total_pages ?? 1} total={data?.total} onPageChange={setPage} />
      </Card>

      {/* Form Modal */}
      <Modal
        isOpen={showForm}
        onClose={() => { setShowForm(false); setEditingCliente(null); }}
        title={editingCliente ? 'Editar Cliente' : 'Nuevo Cliente'}
        size="md"
      >
        <ClienteForm
          cliente={editingCliente}
          onSuccess={() => {
            setShowForm(false);
            setEditingCliente(null);
            queryClient.invalidateQueries({ queryKey: ['clientes'] });
          }}
          onCancel={() => { setShowForm(false); setEditingCliente(null); }}
        />
      </Modal>

      {/* Delete Confirm */}
      <Modal
        isOpen={!!showDelete}
        onClose={() => setShowDelete(null)}
        title="Eliminar Cliente"
        size="sm"
        footer={
          <>
            <Button variant="outline" onClick={() => setShowDelete(null)}>Cancelar</Button>
            <Button variant="danger" isLoading={deleteMutation.isPending} onClick={() => showDelete && deleteMutation.mutate(showDelete.id)}>Eliminar</Button>
          </>
        }
      >
        <div className="flex items-start gap-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-danger-50 shrink-0">
            <AlertTriangle className="h-5 w-5 text-danger-600" />
          </div>
          <p className="text-sm text-surface-700">
            ¿Eliminar a <strong>{showDelete?.nombre}</strong>? Esta acción no se puede deshacer.
          </p>
        </div>
      </Modal>
    </div>
  );
}

// ── Customer Form ──
function ClienteForm({
  cliente,
  onSuccess,
  onCancel,
}: {
  cliente: Cliente | null;
  onSuccess: () => void;
  onCancel: () => void;
}) {
  const isEdit = !!cliente;
  const { register, handleSubmit, formState: { errors } } = useForm<ClienteRequest>({
    resolver: zodResolver(clienteSchema),
    defaultValues: {
      tipo_documento: cliente?.tipo_documento ?? 'DNI',
      numero_documento: cliente?.numero_documento ?? '',
      nombre: cliente?.nombre ?? '',
      email: cliente?.email ?? '',
      telefono: cliente?.telefono ?? '',
      direccion: cliente?.direccion ?? '',
    },
  });

  const mutation = useMutation({
    mutationFn: (data: ClienteRequest) =>
      isEdit ? clienteRepository.actualizar(cliente.id, data) : clienteRepository.crear(data),
    onSuccess: () => { toast.success(isEdit ? 'Cliente actualizado' : 'Cliente creado'); onSuccess(); },
    onError: () => toast.error('Error al guardar'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <div className="grid grid-cols-2 gap-4">
        <Select
          label="Tipo Documento"
          options={[
            { value: 'DNI', label: 'DNI' },
            { value: 'RUC', label: 'RUC' },
            { value: 'CE', label: 'Carnet Extranjería' },
            { value: 'PASAPORTE', label: 'Pasaporte' },
          ]}
          error={errors.tipo_documento?.message}
          {...register('tipo_documento')}
        />
        <Input label="N° Documento" placeholder="12345678" error={errors.numero_documento?.message} {...register('numero_documento')} />
      </div>
      <Input label="Nombre completo" placeholder="Juan Pérez" error={errors.nombre?.message} {...register('nombre')} />
      <div className="grid grid-cols-2 gap-4">
        <Input label="Email" type="email" placeholder="juan@email.com" error={errors.email?.message} {...register('email')} />
        <Input label="Teléfono" placeholder="987654321" error={errors.telefono?.message} {...register('telefono')} />
      </div>
      <Input label="Dirección" placeholder="Av. Principal 123" error={errors.direccion?.message} {...register('direccion')} />
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>{isEdit ? 'Guardar' : 'Crear'}</Button>
      </div>
    </form>
  );
}
