import { NavLink, useLocation } from 'react-router-dom';
import {
  LayoutDashboard,
  Package,
  ShoppingCart,
  Users,
  ClipboardList,
  Warehouse,
  Settings,
  Tags,
  BarChart3,
  ChevronLeft,
  Zap,
  X,
  Building2,
  FileText,
  Crown,
  PieChart,
  UserCog,
  PackagePlus,
  Gauge,
} from 'lucide-react';
import { cn } from '@/shared/helpers';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import { useUIStore } from '@/presentation/stores/useUIStore';
import type { UserRole } from '@/core/entities/auth';

// ═══════════════════════════════════════════════════════════
// Sidebar — Responsive navigation with role-based menu
// ═══════════════════════════════════════════════════════════

interface NavItem {
  path: string;
  label: string;
  icon: React.ReactNode;
  roles: UserRole[];
  section?: string;
}

const tenantNavigation: NavItem[] = [
  {
    path: '/dashboard',
    label: 'Dashboard',
    icon: <LayoutDashboard className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN'],
    section: 'General',
  },
  {
    path: '/mi-panel',
    label: 'Mi Panel',
    icon: <Gauge className="h-5 w-5" />,
    roles: ['VENDEDOR', 'ALMACENERO'],
    section: 'General',
  },
  {
    path: '/ventas',
    label: 'Punto de Venta',
    icon: <ShoppingCart className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'VENDEDOR'],
    section: 'Ventas',
  },
  {
    path: '/historial-ventas',
    label: 'Historial Ventas',
    icon: <BarChart3 className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'VENDEDOR'],
    section: 'Ventas',
  },
  {
    path: '/pedidos',
    label: 'Pedidos',
    icon: <ClipboardList className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'VENDEDOR'],
    section: 'Ventas',
  },
  {
    path: '/productos',
    label: 'Productos',
    icon: <Package className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'ALMACENERO'],
    section: 'Catálogo',
  },
  {
    path: '/categorias',
    label: 'Categorías',
    icon: <Tags className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'ALMACENERO'],
    section: 'Catálogo',
  },
  {
    path: '/clientes',
    label: 'Clientes',
    icon: <Users className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'VENDEDOR'],
    section: 'Operaciones',
  },
  {
    path: '/inventario',
    label: 'Inventario',
    icon: <Warehouse className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'ALMACENERO'],
    section: 'Operaciones',
  },
  {
    path: '/ingreso-mercaderia',
    label: 'Ingreso Mercadería',
    icon: <PackagePlus className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN', 'ALMACENERO'],
    section: 'Operaciones',
  },
  {
    path: '/personal',
    label: 'Personal',
    icon: <UserCog className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN'],
    section: 'Gestión',
  },
  {
    path: '/configuracion',
    label: 'Configuración',
    icon: <Settings className="h-5 w-5" />,
    roles: ['OWNER', 'ADMIN'],
    section: 'Sistema',
  },
];

const superAdminNavigation: NavItem[] = [
  {
    path: '/admin/dashboard',
    label: 'Panel General',
    icon: <PieChart className="h-5 w-5" />,
    roles: ['SUPERADMIN'],
    section: 'Plataforma',
  },
  {
    path: '/admin/tenants',
    label: 'Tenants',
    icon: <Building2 className="h-5 w-5" />,
    roles: ['SUPERADMIN'],
    section: 'Plataforma',
  },
  {
    path: '/admin/planes',
    label: 'Planes',
    icon: <Crown className="h-5 w-5" />,
    roles: ['SUPERADMIN'],
    section: 'Suscripciones',
  },
  {
    path: '/admin/facturacion',
    label: 'Facturación',
    icon: <FileText className="h-5 w-5" />,
    roles: ['SUPERADMIN'],
    section: 'Suscripciones',
  },
];

export function Sidebar() {
  const location = useLocation();
  const { usuario, tenant, isSuperAdmin } = useAuthStore();
  const { sidebarOpen, sidebarCollapsed, isMobile, setSidebarOpen, setSidebarCollapsed } = useUIStore();

  const navigation = isSuperAdmin ? superAdminNavigation : tenantNavigation;

  const filteredNav = navigation.filter(
    (item) => usuario && item.roles.includes(usuario.rol),
  );

  // Group by section
  const sections: { label: string; items: NavItem[] }[] = [];
  filteredNav.forEach((item) => {
    const sectionLabel = item.section || 'General';
    let section = sections.find((s) => s.label === sectionLabel);
    if (!section) {
      section = { label: sectionLabel, items: [] };
      sections.push(section);
    }
    section.items.push(item);
  });

  const isActive = (path: string) => location.pathname === path || location.pathname.startsWith(path + '/');

  return (
    <>
      {/* Mobile overlay */}
      {isMobile && sidebarOpen && (
        <div
          className="fixed inset-0 bg-surface-950/40 backdrop-blur-sm z-40 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed top-0 left-0 z-50 h-full bg-white border-r border-surface-200 flex flex-col',
          'transition-all duration-300 ease-in-out',
          isMobile && (sidebarOpen ? 'translate-x-0' : '-translate-x-full'),
          !isMobile && (sidebarCollapsed ? 'w-[72px]' : 'w-64'),
          isMobile && 'w-72',
        )}
      >
        {/* Logo header */}
        <div className="flex items-center justify-between h-16 px-4 border-b border-surface-100/80 shrink-0">
          <div className="flex items-center gap-3 overflow-hidden">
            <div className={cn(
              'flex h-9 w-9 items-center justify-center rounded-xl shrink-0 shadow-sm',
              isSuperAdmin ? 'bg-gradient-to-br from-blue-600 to-sky-500' : 'gradient-primary',
            )}>
              {isSuperAdmin ? (
                <Zap className="h-5 w-5 text-white" />
              ) : (
                <ShoppingCart className="h-5 w-5 text-white" />
              )}
            </div>
            {(!sidebarCollapsed || isMobile) && (
              <div className="min-w-0">
                <h1 className="text-base font-extrabold text-surface-900 truncate tracking-tight">
                  {isSuperAdmin ? 'ShopFlow' : 'ShopFlow'}
                </h1>
                <p className="text-[10px] font-semibold text-primary-500 -mt-0.5 truncate">
                  {isSuperAdmin ? 'Admin Panel' : (tenant?.nombre || 'Mi Tienda')}
                </p>
              </div>
            )}
          </div>
          {isMobile ? (
            <button onClick={() => setSidebarOpen(false)} className="text-surface-400 hover:text-surface-600">
              <X className="h-5 w-5" />
            </button>
          ) : (
            <button
              onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
              className="text-surface-400 hover:text-surface-600 transition-colors hidden lg:block"
            >
              <ChevronLeft className={cn('h-5 w-5 transition-transform', sidebarCollapsed && 'rotate-180')} />
            </button>
          )}
        </div>

        {/* Navigation with sections */}
        <nav className="flex-1 overflow-y-auto py-3 px-3">
          {sections.map((section, sectionIdx) => (
            <div key={section.label} className={cn(sectionIdx > 0 && 'mt-5')}>
              {/* Section label */}
              {(!sidebarCollapsed || isMobile) && (
                <p className="px-3 mb-2 text-[10px] font-bold uppercase tracking-widest text-surface-300">
                  {section.label}
                </p>
              )}
              {sidebarCollapsed && !isMobile && sectionIdx > 0 && (
                <div className="mx-3 mb-2 border-t border-surface-100" />
              )}
              <div className="space-y-1">
                {section.items.map((item) => (
                  <NavLink
                    key={item.path}
                    to={item.path}
                    onClick={() => isMobile && setSidebarOpen(false)}
                    className={cn(
                      'flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium',
                      'transition-all duration-200 group relative',
                      isActive(item.path)
                        ? 'bg-primary-50 text-primary-700 shadow-sm shadow-primary-500/5'
                        : 'text-surface-600 hover:bg-surface-50 hover:text-surface-900',
                      sidebarCollapsed && !isMobile && 'justify-center px-0',
                    )}
                    title={sidebarCollapsed ? item.label : undefined}
                  >
                    {isActive(item.path) && (
                      <span className="absolute left-0 top-1/2 -translate-y-1/2 w-[3px] h-5 bg-primary-500 rounded-r-full" />
                    )}
                    <span
                      className={cn(
                        'shrink-0 transition-colors',
                        isActive(item.path) ? 'text-primary-600' : 'text-surface-400 group-hover:text-surface-600',
                      )}
                    >
                      {item.icon}
                    </span>
                    {(!sidebarCollapsed || isMobile) && (
                      <span className="truncate">{item.label}</span>
                    )}
                  </NavLink>
                ))}
              </div>
            </div>
          ))}
        </nav>

        {/* User info */}
        {(!sidebarCollapsed || isMobile) && usuario && (
          <div className="p-3 border-t border-surface-100/80">
            <div className="flex items-center gap-3 px-3 py-2.5 rounded-xl bg-surface-50/80">
              <div className={cn(
                'flex h-8 w-8 items-center justify-center rounded-xl text-xs font-bold shrink-0 shadow-sm',
                isSuperAdmin ? 'bg-gradient-to-br from-blue-500 to-sky-500 text-white' : 'bg-gradient-to-br from-primary-500 to-primary-600 text-white',
              )}>
                {usuario.nombre.charAt(0).toUpperCase()}
              </div>
              <div className="min-w-0">
                <p className="text-sm font-semibold text-surface-900 truncate">{usuario.nombre}</p>
                <p className="text-[10px] text-surface-400 font-medium">
                  {isSuperAdmin ? 'Super Admin' : usuario.rol}
                </p>
              </div>
            </div>
          </div>
        )}
      </aside>
    </>
  );
}
