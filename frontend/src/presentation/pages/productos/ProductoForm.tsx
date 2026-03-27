import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useMutation } from '@tanstack/react-query';
import toast from 'react-hot-toast';
import { Input } from '@/presentation/components/ui/Input';
import { Button } from '@/presentation/components/ui/Button';
import { Select } from '@/presentation/components/ui/index';
import { productoRepository } from '@/infrastructure/repositories/catalogoRepository';
import type { Producto, Categoria, Marca } from '@/core/entities/catalogo';

// ═══════════════════════════════════════════════════════════
// ProductoForm — Create/Edit product form
// ═══════════════════════════════════════════════════════════

const productoSchema = z.object({
  nombre: z.string().min(2, 'Mínimo 2 caracteres'),
  sku: z.string().min(1, 'SKU requerido'),
  descripcion: z.string().optional(),
  codigo_barras: z.string().optional(),
  categoria_id: z.coerce.number().optional(),
  marca_id: z.coerce.number().optional(),
  precio_compra: z.coerce.number().min(0, 'Debe ser mayor o igual a 0'),
  precio_venta: z.coerce.number().min(0.01, 'Debe ser mayor a 0'),
  stock_minimo: z.coerce.number().min(0).optional(),
  es_servicio: z.boolean().optional(),
});

type ProductoFormData = z.infer<typeof productoSchema>;

interface ProductoFormProps {
  producto?: Producto | null;
  categorias: Categoria[];
  marcas: Marca[];
  onSuccess: () => void;
  onCancel: () => void;
}

export function ProductoForm({ producto, categorias, marcas, onSuccess, onCancel }: ProductoFormProps) {
  const isEdit = !!producto;

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ProductoFormData>({
    resolver: zodResolver(productoSchema),
    defaultValues: {
      nombre: producto?.nombre ?? '',
      sku: producto?.sku ?? '',
      descripcion: producto?.descripcion ?? '',
      codigo_barras: producto?.codigo_barras ?? '',
      categoria_id: producto?.categoria_id ?? undefined,
      marca_id: producto?.marca_id ?? undefined,
      precio_compra: producto?.precio_compra ?? 0,
      precio_venta: producto?.precio_venta ?? 0,
      stock_minimo: producto?.stock_minimo ?? 5,
      es_servicio: producto?.es_servicio ?? false,
    },
  });

  const mutation = useMutation({
    mutationFn: (data: ProductoFormData) => {
      if (isEdit) {
        return productoRepository.actualizar(producto.id, data);
      }
      return productoRepository.crear(data);
    },
    onSuccess: () => {
      toast.success(isEdit ? 'Producto actualizado' : 'Producto creado');
      onSuccess();
    },
    onError: () => {
      toast.error('Error al guardar el producto');
    },
  });

  return (
    <form onSubmit={handleSubmit((data) => mutation.mutate(data))} className="space-y-5">
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <Input
          label="Nombre"
          placeholder="Ej: Camiseta Classic"
          error={errors.nombre?.message}
          {...register('nombre')}
        />
        <Input
          label="SKU"
          placeholder="Ej: CAM-001"
          error={errors.sku?.message}
          {...register('sku')}
        />
      </div>

      <Input
        label="Descripción"
        placeholder="Descripción del producto (opcional)"
        error={errors.descripcion?.message}
        {...register('descripcion')}
      />

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <Select
          label="Categoría"
          options={categorias.map((c) => ({ value: c.id, label: c.nombre }))}
          placeholder="Seleccionar categoría"
          {...register('categoria_id')}
        />
        <Select
          label="Marca"
          options={marcas.map((m) => ({ value: m.id, label: m.nombre }))}
          placeholder="Seleccionar marca"
          {...register('marca_id')}
        />
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Input
          label="Precio Compra"
          type="number"
          step="0.01"
          placeholder="0.00"
          error={errors.precio_compra?.message}
          {...register('precio_compra')}
        />
        <Input
          label="Precio Venta"
          type="number"
          step="0.01"
          placeholder="0.00"
          error={errors.precio_venta?.message}
          {...register('precio_venta')}
        />
        <Input
          label="Stock Mínimo"
          type="number"
          placeholder="5"
          error={errors.stock_minimo?.message}
          {...register('stock_minimo')}
        />
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <Input
          label="Código de Barras"
          placeholder="(Opcional)"
          error={errors.codigo_barras?.message}
          {...register('codigo_barras')}
        />
        <div className="flex items-end">
          <label className="flex items-center gap-2 cursor-pointer pb-2">
            <input
              type="checkbox"
              className="h-4 w-4 rounded border-surface-300 text-primary-600 focus:ring-primary-500"
              {...register('es_servicio')}
            />
            <span className="text-sm text-surface-700">Es un servicio (sin stock)</span>
          </label>
        </div>
      </div>

      <div className="flex items-center justify-end gap-3 pt-2">
        <Button variant="outline" type="button" onClick={onCancel}>
          Cancelar
        </Button>
        <Button type="submit" isLoading={mutation.isPending}>
          {isEdit ? 'Guardar Cambios' : 'Crear Producto'}
        </Button>
      </div>
    </form>
  );
}
