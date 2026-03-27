import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Building2,
  Plus,
  MoreHorizontal,
  Eye,
  Ban,
  Globe,
} from 'lucide-react';
import { Card } from '@/presentation/components/ui/Card';
import { Button } from '@/presentation/components/ui/Button';
import { Badge } from '@/presentation/components/ui/Badge';
import { Modal } from '@/presentation/components/ui/Modal';
import { Input } from '@/presentation/components/ui/Input';
import { SearchInput, Pagination, EmptyState, Select } from '@/presentation/components/ui/index';
import { superadminRepository } from '@/infrastructure/repositories/superadminRepository';
import { formatDate } from '@/shared/helpers';
import type { Tenant, NuevoTenantRequest, TenantEstado } from '@/core/entities/superadmin';
import type { Plan } from '@/core/entities/superadmin';

// ═══════════════════════════════════════════════════════════
// Admin Tenants Page — CRUD for platform tenants
// ═══════════════════════════════════════════════════════════

const estadoConfig: Record<TenantEstado, { label: string; variant: 'success' | 'warning' | 'danger' | 'primary' }> = {
  activo: { label: 'Activo', variant: 'success' },
  trial: { label: 'Trial', variant: 'primary' },
  suspendido: { label: 'Suspendido', variant: 'warning' },
  cancelado: { label: 'Cancelado', variant: 'danger' },
};

export function AdminTenantsPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [filterEstado, setFilterEstado] = useState('');
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [selectedTenant, setSelectedTenant] = useState<Tenant | null>(null);
  const [menuOpen, setMenuOpen] = useState<string | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'tenants', page, search, filterEstado],
    queryFn: () =>
      superadminRepository.tenants.list({
        page,
        per_page: 10,
        search,
        estado: filterEstado || undefined,
      }),
  });

  const { data: planes } = useQuery({
    queryKey: ['admin', 'planes-for-select'],
    queryFn: () => superadminRepository.planes.list({ solo_activos: true }),
  });

  const suspendMutation = useMutation({
    mutationFn: (id: string) => superadminRepository.tenants.suspend(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'tenants'] });
    },
  });

  const tenants = data?.items ?? [];
  const totalPages = data?.total_pages ?? 1;
  const total = data?.total ?? 0;

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-surface-900">Tenants</h1>
          <p className="text-sm text-surface-500 mt-1">
            Gestión de tiendas en la plataforma <span className="inline-flex items-center gap-1 ml-1 text-xs font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">{total} registrados</span>
          </p>
        </div>
        <Button onClick={() => setShowCreateModal(true)} className="shadow-sm shadow-primary-500/20">
          <Plus className="h-4 w-4 mr-2" />
          Nuevo Tenant
        </Button>
      </div>

      {/* Filters */}
      <Card padding="sm">
        <div className="flex flex-col sm:flex-row gap-3">
          <SearchInput
            value={search}
            onChange={(v) => { setSearch(v); setPage(1); }}
            placeholder="Buscar por nombre, slug, correo..."
            className="flex-1"
          />
          <Select
            value={filterEstado}
            onChange={(e) => { setFilterEstado(e.target.value); setPage(1); }}
            options={[
              { value: 'activo', label: 'Activos' },
              { value: 'trial', label: 'En Trial' },
              { value: 'suspendido', label: 'Suspendidos' },
              { value: 'cancelado', label: 'Cancelados' },
            ]}
            placeholder="Todos los estados"
            className="w-44"
          />
        </div>
      </Card>

      {/* Table */}
      <Card padding="none">
        {isLoading ? (
          <div className="p-6 space-y-3">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-14 bg-surface-100 rounded-xl animate-pulse" />
            ))}
          </div>
        ) : tenants.length === 0 ? (
          <EmptyState
            icon={<Building2 className="h-8 w-8" />}
            title="Sin tenants"
            description="No se encontraron tenants con los filtros actuales"
          />
        ) : (
          <>
            {/* Desktop table */}
            <div className="hidden md:block overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-surface-100">
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Tenant
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Contacto
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Estado
                    </th>
                    <th className="text-left text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Registro
                    </th>
                    <th className="text-right text-xs font-semibold text-surface-500 uppercase tracking-wider px-6 py-3">
                      Acciones
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-surface-100">
                  {tenants.map((tenant) => {
                    const config = estadoConfig[tenant.estado];
                    return (
                      <tr key={tenant.id} className="hover:bg-surface-50 transition-colors">
                        <td className="px-6 py-4">
                          <div className="flex items-center gap-3">
                            <div className="h-10 w-10 rounded-xl bg-gradient-to-br from-primary-500 to-accent-500 text-white flex items-center justify-center font-bold text-sm shadow-sm">
                              {tenant.nombre.charAt(0).toUpperCase()}
                            </div>
                            <div>
                              <p className="text-sm font-semibold text-surface-900">{tenant.nombre}</p>
                              <p className="text-xs text-surface-500 flex items-center gap-1">
                                <Globe className="h-3 w-3" />
                                {tenant.slug}
                              </p>
                            </div>
                          </div>
                        </td>
                        <td className="px-6 py-4">
                          <p className="text-sm text-surface-700">{tenant.correo_contacto}</p>
                          {tenant.telefono && (
                            <p className="text-xs text-surface-500">{tenant.telefono}</p>
                          )}
                        </td>
                        <td className="px-6 py-4">
                          <Badge variant={config.variant}>{config.label}</Badge>
                        </td>
                        <td className="px-6 py-4">
                          <p className="text-sm text-surface-600">{formatDate(tenant.created_at)}</p>
                        </td>
                        <td className="px-6 py-4 text-right">
                          <div className="relative inline-block">
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => setMenuOpen(menuOpen === tenant.id ? null : tenant.id)}
                            >
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                            {menuOpen === tenant.id && (
                              <div
                                className="absolute right-0 top-full mt-1 w-44 bg-white rounded-xl border border-surface-200 shadow-lg py-1 z-20"
                                onMouseLeave={() => setMenuOpen(null)}
                              >
                                <button
                                  onClick={() => { setSelectedTenant(tenant); setMenuOpen(null); }}
                                  className="w-full flex items-center gap-2 px-3 py-2 text-sm text-surface-700 hover:bg-surface-50"
                                >
                                  <Eye className="h-4 w-4" /> Ver detalles
                                </button>
                                {tenant.estado === 'activo' && (
                                  <button
                                    onClick={() => { suspendMutation.mutate(tenant.id); setMenuOpen(null); }}
                                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-600 hover:bg-red-50"
                                  >
                                    <Ban className="h-4 w-4" /> Suspender
                                  </button>
                                )}
                              </div>
                            )}
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>

            {/* Mobile cards */}
            <div className="md:hidden p-4 space-y-3">
              {tenants.map((tenant) => {
                const config = estadoConfig[tenant.estado];
                return (
                  <div
                    key={tenant.id}
                    onClick={() => setSelectedTenant(tenant)}
                    className="p-4 rounded-xl border border-surface-100 hover:bg-surface-50 cursor-pointer transition-colors"
                  >
                    <div className="flex items-center justify-between mb-2">
                      <div className="flex items-center gap-2.5">
                        <div className="h-9 w-9 rounded-lg bg-gradient-to-br from-primary-500 to-accent-500 text-white flex items-center justify-center font-bold text-sm shadow-sm">
                          {tenant.nombre.charAt(0).toUpperCase()}
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-surface-900">{tenant.nombre}</p>
                          <p className="text-xs text-surface-500">{tenant.slug}</p>
                        </div>
                      </div>
                      <Badge variant={config.variant}>{config.label}</Badge>
                    </div>
                    <p className="text-xs text-surface-500">{tenant.correo_contacto}</p>
                  </div>
                );
              })}
            </div>

            <Pagination
              page={page}
              totalPages={totalPages}
              onPageChange={setPage}
              total={total}
            />
          </>
        )}
      </Card>

      {/* Detail Modal */}
      {selectedTenant && (
        <Modal
          isOpen={!!selectedTenant}
          onClose={() => setSelectedTenant(null)}
          title="Detalle del Tenant"
          size="md"
        >
          <div className="space-y-4">
            <div className="flex items-center gap-4">
              <div className="h-14 w-14 rounded-2xl bg-gradient-to-br from-primary-500 to-accent-500 text-white flex items-center justify-center font-bold text-xl shadow-md">
                {selectedTenant.nombre.charAt(0).toUpperCase()}
              </div>
              <div>
                <h3 className="font-semibold text-surface-900 text-lg">{selectedTenant.nombre}</h3>
                <p className="text-sm text-surface-500">{selectedTenant.slug}</p>
              </div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <InfoField label="Correo" value={selectedTenant.correo_contacto} />
              <InfoField label="Teléfono" value={selectedTenant.telefono ?? '—'} />
              <InfoField label="RUC" value={selectedTenant.ruc ?? '—'} />
              <InfoField label="Estado" value={estadoConfig[selectedTenant.estado].label} />
              <InfoField label="Dirección" value={selectedTenant.direccion ?? '—'} />
              <InfoField label="Registro" value={formatDate(selectedTenant.created_at)} />
            </div>
          </div>
        </Modal>
      )}

      {/* Create Modal */}
      <CreateTenantModal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        planes={planes ?? []}
      />
    </div>
  );
}

// ── Info Field ──
function InfoField({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs font-medium text-surface-500 mb-0.5">{label}</p>
      <p className="text-sm text-surface-900">{value}</p>
    </div>
  );
}

// ── Create Tenant Modal ──
function CreateTenantModal({
  isOpen,
  onClose,
  planes,
}: {
  isOpen: boolean;
  onClose: () => void;
  planes: Plan[];
}) {
  const queryClient = useQueryClient();
  const [form, setForm] = useState<NuevoTenantRequest>({
    nombre: '',
    slug: '',
    correo_contacto: '',
    plan_id: planes[0]?.id ?? 1,
  });

  const createMutation = useMutation({
    mutationFn: () => superadminRepository.tenants.create(form),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'tenants'] });
      onClose();
      setForm({ nombre: '', slug: '', correo_contacto: '', plan_id: planes[0]?.id ?? 1 });
    },
  });

  const handleNombreChange = (nombre: string) => {
    const slug = nombre
      .toLowerCase()
      .replace(/[^a-z0-9\s-]/g, '')
      .replace(/\s+/g, '-')
      .slice(0, 50);
    setForm((prev) => ({ ...prev, nombre, slug }));
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Nuevo Tenant" size="md">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          createMutation.mutate();
        }}
        className="space-y-4"
      >
        <Input
          label="Nombre del negocio"
          value={form.nombre}
          onChange={(e) => handleNombreChange(e.target.value)}
          placeholder="Mi Tienda Online"
          required
        />
        <Input
          label="Slug (URL)"
          value={form.slug}
          onChange={(e) => setForm((p) => ({ ...p, slug: e.target.value }))}
          placeholder="mi-tienda-online"
          required
        />
        <Input
          label="Correo de contacto"
          type="email"
          value={form.correo_contacto}
          onChange={(e) => setForm((p) => ({ ...p, correo_contacto: e.target.value }))}
          placeholder="admin@mitienda.com"
          required
        />
        <div className="grid grid-cols-2 gap-4">
          <Input
            label="RUC (opcional)"
            value={form.ruc ?? ''}
            onChange={(e) => setForm((p) => ({ ...p, ruc: e.target.value }))}
            placeholder="20123456789"
          />
          <Input
            label="Teléfono (opcional)"
            value={form.telefono ?? ''}
            onChange={(e) => setForm((p) => ({ ...p, telefono: e.target.value }))}
            placeholder="+51 999 888 777"
          />
        </div>
        <Select
          label="Plan"
          value={form.plan_id}
          onChange={(e) => setForm((p) => ({ ...p, plan_id: Number(e.target.value) }))}
          options={planes.map((p) => ({ value: p.id, label: `${p.nombre} — S/${p.precio_mensual}/mes` }))}
          placeholder="Seleccionar plan"
        />
        <div className="flex justify-end gap-3 pt-2">
          <Button variant="outline" type="button" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" isLoading={createMutation.isPending}>
            Crear Tenant
          </Button>
        </div>
      </form>
    </Modal>
  );
}
