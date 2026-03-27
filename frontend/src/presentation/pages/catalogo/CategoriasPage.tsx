import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  FolderTree,
  Tag,
  Plus,
  Edit,
  Trash2,
  AlertTriangle,
} from 'lucide-react';
import toast from 'react-hot-toast';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Button } from '@/presentation/components/ui/Button';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { categoriaRepository, marcaRepository } from '@/infrastructure/repositories/catalogoRepository';
import type { Categoria, Marca } from '@/core/entities/catalogo';

// ═══════════════════════════════════════════════════════════
// Schemas
// ═══════════════════════════════════════════════════════════
const categoriaSchema = z.object({
  nombre: z.string().min(2, 'Mínimo 2 caracteres'),
  descripcion: z.string().optional(),
});
const marcaSchema = z.object({
  nombre: z.string().min(2, 'Mínimo 2 caracteres'),
  descripcion: z.string().optional(),
  logo_url: z.string().url().optional().or(z.literal('')),
});

type CatForm = z.infer<typeof categoriaSchema>;
type MrcForm = z.infer<typeof marcaSchema>;

// ═══════════════════════════════════════════════════════════
// Main Page — tabs for Categorías & Marcas
// ═══════════════════════════════════════════════════════════
export function CategoriasPage() {
  const [tab, setTab] = useState<'categorias' | 'marcas'>('categorias');

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Catálogo</h1>
        <p className="text-surface-500 mt-1 text-sm">Categorías y marcas de productos</p>
      </div>

      {/* Tabs */}
      <div className="flex gap-1 p-1 rounded-xl bg-surface-100 w-fit">
        <button
          onClick={() => setTab('categorias')}
          className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition ${
            tab === 'categorias' ? 'bg-white text-surface-900 shadow-sm' : 'text-surface-500 hover:text-surface-700'
          }`}
        >
          <FolderTree className="h-4 w-4" /> Categorías
        </button>
        <button
          onClick={() => setTab('marcas')}
          className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition ${
            tab === 'marcas' ? 'bg-white text-surface-900 shadow-sm' : 'text-surface-500 hover:text-surface-700'
          }`}
        >
          <Tag className="h-4 w-4" /> Marcas
        </button>
      </div>

      {tab === 'categorias' ? <CategoriasTab /> : <MarcasTab />}
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Categorías Tab
// ═══════════════════════════════════════════════════════════
function CategoriasTab() {
  const queryClient = useQueryClient();
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<Categoria | null>(null);
  const [deleting, setDeleting] = useState<Categoria | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['categorias'],
    queryFn: () => categoriaRepository.listar({ page: 1, per_page: 200 }),
  });

  const deleteMut = useMutation({
    mutationFn: (id: number) => categoriaRepository.eliminar(id),
    onSuccess: () => {
      toast.success('Categoría eliminada');
      queryClient.invalidateQueries({ queryKey: ['categorias'] });
      setDeleting(null);
    },
  });

  const categorias: Categoria[] = data?.items ?? [];

  return (
    <>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        {/* Add Card */}
        <button
          onClick={() => { setEditing(null); setShowForm(true); }}
          className="flex flex-col items-center justify-center gap-3 p-6 rounded-2xl border-2 border-dashed border-surface-200 hover:border-primary-300 hover:bg-primary-50/50 transition-all text-surface-400 hover:text-primary-600 min-h-[160px]"
        >
          <Plus className="h-8 w-8" />
          <span className="text-sm font-medium">Nueva Categoría</span>
        </button>

        {isLoading
          ? Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="animate-pulse rounded-2xl bg-surface-100 h-[160px]" />
            ))
          : categorias.map((cat) => (
              <div
                key={cat.id}
                className="group relative flex flex-col rounded-2xl bg-white border border-surface-100 hover:shadow-lg hover:shadow-primary-100/40 transition-all p-5"
              >
                {/* Icon */}
                <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-primary-50 text-primary-600 mb-3">
                  <FolderTree className="h-6 w-6" />
                </div>

                <h3 className="text-base font-semibold text-surface-900">{cat.nombre}</h3>
                {cat.descripcion && (
                  <p className="text-xs text-surface-500 mt-1 line-clamp-2">{cat.descripcion}</p>
                )}

                {/* Actions */}
                <div className="absolute top-3 right-3 flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => { setEditing(cat); setShowForm(true); }}
                  >
                    <Edit className="h-3.5 w-3.5" />
                  </Button>
                  <Button variant="ghost" size="icon" onClick={() => setDeleting(cat)}>
                    <Trash2 className="h-3.5 w-3.5 text-danger-500" />
                  </Button>
                </div>
              </div>
            ))}
      </div>

      {/* Form */}
      <Modal isOpen={showForm} onClose={() => { setShowForm(false); setEditing(null); }} title={editing ? 'Editar Categoría' : 'Nueva Categoría'} size="sm">
        <CategoriaForm
          categoria={editing}
          onSuccess={() => { setShowForm(false); setEditing(null); queryClient.invalidateQueries({ queryKey: ['categorias'] }); }}
          onCancel={() => { setShowForm(false); setEditing(null); }}
        />
      </Modal>

      {/* Delete */}
      <Modal
        isOpen={!!deleting}
        onClose={() => setDeleting(null)}
        title="Eliminar Categoría"
        size="sm"
        footer={<>
          <Button variant="outline" onClick={() => setDeleting(null)}>Cancelar</Button>
          <Button variant="danger" isLoading={deleteMut.isPending} onClick={() => deleting && deleteMut.mutate(deleting.id)}>Eliminar</Button>
        </>}
      >
        <div className="flex items-start gap-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-danger-50 shrink-0">
            <AlertTriangle className="h-5 w-5 text-danger-600" />
          </div>
          <p className="text-sm text-surface-700">¿Eliminar <strong>{deleting?.nombre}</strong>? Los productos de esta categoría quedarán sin categoría.</p>
        </div>
      </Modal>
    </>
  );
}

// ── Cat Form ──
function CategoriaForm({ categoria, onSuccess, onCancel }: { categoria: Categoria | null; onSuccess: () => void; onCancel: () => void }) {
  const isEdit = !!categoria;
  const { register, handleSubmit, formState: { errors } } = useForm<CatForm>({
    resolver: zodResolver(categoriaSchema),
    defaultValues: { nombre: categoria?.nombre ?? '', descripcion: categoria?.descripcion ?? '' },
  });
  const mutation = useMutation({
    mutationFn: (d: CatForm) => isEdit ? categoriaRepository.actualizar(categoria.id, d as any) : categoriaRepository.crear(d as any),
    onSuccess: () => { toast.success(isEdit ? 'Actualizada' : 'Creada'); onSuccess(); },
    onError: () => toast.error('Error'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <Input label="Nombre" error={errors.nombre?.message} {...register('nombre')} />
      <Input label="Descripción" error={errors.descripcion?.message} {...register('descripcion')} />
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>{isEdit ? 'Guardar' : 'Crear'}</Button>
      </div>
    </form>
  );
}

// ═══════════════════════════════════════════════════════════
// Marcas Tab
// ═══════════════════════════════════════════════════════════
function MarcasTab() {
  const queryClient = useQueryClient();
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<Marca | null>(null);
  const [deleting, setDeleting] = useState<Marca | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['marcas'],
    queryFn: () => marcaRepository.listar({ page: 1, per_page: 200 }),
  });

  const deleteMut = useMutation({
    mutationFn: (id: number) => marcaRepository.eliminar(id),
    onSuccess: () => {
      toast.success('Marca eliminada');
      queryClient.invalidateQueries({ queryKey: ['marcas'] });
      setDeleting(null);
    },
  });

  const marcas: Marca[] = data?.items ?? [];

  return (
    <>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        <button
          onClick={() => { setEditing(null); setShowForm(true); }}
          className="flex flex-col items-center justify-center gap-3 p-6 rounded-2xl border-2 border-dashed border-surface-200 hover:border-accent-300 hover:bg-accent-50/50 transition-all text-surface-400 hover:text-accent-600 min-h-[140px]"
        >
          <Plus className="h-8 w-8" />
          <span className="text-sm font-medium">Nueva Marca</span>
        </button>

        {isLoading
          ? Array.from({ length: 4 }).map((_, i) => (
              <div key={i} className="animate-pulse rounded-2xl bg-surface-100 h-[140px]" />
            ))
          : marcas.map((marca) => (
              <div
                key={marca.id}
                className="group relative flex flex-col rounded-2xl bg-white border border-surface-100 hover:shadow-lg hover:shadow-accent-100/40 transition-all p-5"
              >
                <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-accent-50 text-accent-600 mb-3">
                  {marca.logo_url ? (
                    <img src={marca.logo_url} alt={marca.nombre} className="h-8 w-8 object-contain rounded" />
                  ) : (
                    <Tag className="h-6 w-6" />
                  )}
                </div>
                <h3 className="text-base font-semibold text-surface-900">{marca.nombre}</h3>
                {marca.descripcion && <p className="text-xs text-surface-500 mt-1 line-clamp-2">{marca.descripcion}</p>}

                <div className="absolute top-3 right-3 flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                  <Button variant="ghost" size="icon" onClick={() => { setEditing(marca); setShowForm(true); }}>
                    <Edit className="h-3.5 w-3.5" />
                  </Button>
                  <Button variant="ghost" size="icon" onClick={() => setDeleting(marca)}>
                    <Trash2 className="h-3.5 w-3.5 text-danger-500" />
                  </Button>
                </div>
              </div>
            ))}
      </div>

      <Modal isOpen={showForm} onClose={() => { setShowForm(false); setEditing(null); }} title={editing ? 'Editar Marca' : 'Nueva Marca'} size="sm">
        <MarcaForm
          marca={editing}
          onSuccess={() => { setShowForm(false); setEditing(null); queryClient.invalidateQueries({ queryKey: ['marcas'] }); }}
          onCancel={() => { setShowForm(false); setEditing(null); }}
        />
      </Modal>

      <Modal
        isOpen={!!deleting}
        onClose={() => setDeleting(null)}
        title="Eliminar Marca"
        size="sm"
        footer={<>
          <Button variant="outline" onClick={() => setDeleting(null)}>Cancelar</Button>
          <Button variant="danger" isLoading={deleteMut.isPending} onClick={() => deleting && deleteMut.mutate(deleting.id)}>Eliminar</Button>
        </>}
      >
        <div className="flex items-start gap-4">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-danger-50 shrink-0">
            <AlertTriangle className="h-5 w-5 text-danger-600" />
          </div>
          <p className="text-sm text-surface-700">¿Eliminar la marca <strong>{deleting?.nombre}</strong>?</p>
        </div>
      </Modal>
    </>
  );
}

// ── Marca Form ──
function MarcaForm({ marca, onSuccess, onCancel }: { marca: Marca | null; onSuccess: () => void; onCancel: () => void }) {
  const isEdit = !!marca;
  const { register, handleSubmit, formState: { errors } } = useForm<MrcForm>({
    resolver: zodResolver(marcaSchema),
    defaultValues: { nombre: marca?.nombre ?? '', descripcion: marca?.descripcion ?? '', logo_url: marca?.logo_url ?? '' },
  });
  const mutation = useMutation({
    mutationFn: (d: MrcForm) => isEdit ? marcaRepository.actualizar(marca.id, d as any) : marcaRepository.crear(d as any),
    onSuccess: () => { toast.success(isEdit ? 'Actualizada' : 'Creada'); onSuccess(); },
    onError: () => toast.error('Error'),
  });

  return (
    <form onSubmit={handleSubmit((d) => mutation.mutate(d))} className="space-y-4">
      <Input label="Nombre" error={errors.nombre?.message} {...register('nombre')} />
      <Input label="Descripción" error={errors.descripcion?.message} {...register('descripcion')} />
      <Input label="URL Logo" placeholder="https://..." error={errors.logo_url?.message} {...register('logo_url')} />
      <div className="flex justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>Cancelar</Button>
        <Button type="submit" isLoading={mutation.isPending}>{isEdit ? 'Guardar' : 'Crear'}</Button>
      </div>
    </form>
  );
}
