import { Menu, Bell, LogOut, User, ChevronDown, Search, Settings, ChevronRight } from 'lucide-react';
import { useState, useRef, useEffect } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { cn } from '@/shared/helpers';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import { useUIStore } from '@/presentation/stores/useUIStore';
import { Button } from '@/presentation/components/ui/Button';

// ═══════════════════════════════════════════════════════════
// Header — Premium top bar with breadcrumbs, search, user
// ═══════════════════════════════════════════════════════════

const routeNames: Record<string, string> = {
  '/dashboard': 'Dashboard',
  '/productos': 'Productos',
  '/categorias': 'Categorías',
  '/ventas': 'Punto de Venta',
  '/historial-ventas': 'Historial de Ventas',
  '/pedidos': 'Pedidos',
  '/clientes': 'Clientes',
  '/inventario': 'Inventario',
  '/configuracion': 'Configuración',
  '/admin/dashboard': 'Panel General',
  '/admin/tenants': 'Tenants',
  '/admin/planes': 'Planes',
  '/admin/facturacion': 'Facturación',
};

export function Header() {
  const { usuario, isSuperAdmin, logout } = useAuthStore();
  const { toggleSidebar, sidebarCollapsed, isMobile } = useUIStore();
  const navigate = useNavigate();
  const location = useLocation();
  const [dropdownOpen, setDropdownOpen] = useState(false);
  const dropdownRef = useRef<HTMLDivElement>(null);

  const currentRoute = routeNames[location.pathname] || 'Página';

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(e.target as Node)) {
        setDropdownOpen(false);
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  const handleLogout = async () => {
    await logout();
    navigate('/login');
  };

  return (
    <header
      className={cn(
        'sticky top-0 z-30 h-16 bg-white/80 backdrop-blur-xl border-b border-surface-100/80',
        'flex items-center justify-between px-4 lg:px-6 gap-4',
        'transition-all duration-300',
      )}
    >
      {/* Left: Hamburger + Breadcrumb */}
      <div className="flex items-center gap-3">
        <Button
          variant="ghost"
          size="icon"
          onClick={toggleSidebar}
          className="lg:hidden"
        >
          <Menu className="h-5 w-5" />
        </Button>
        {!isMobile && sidebarCollapsed && (
          <Button variant="ghost" size="icon" onClick={toggleSidebar}>
            <Menu className="h-5 w-5" />
          </Button>
        )}

        {/* Breadcrumb */}
        <div className="hidden sm:flex items-center gap-1.5 text-sm">
          <span className="text-surface-400 font-medium">
            {isSuperAdmin ? 'Admin' : 'ShopFlow'}
          </span>
          <ChevronRight className="h-3.5 w-3.5 text-surface-300" />
          <span className="text-surface-700 font-semibold">{currentRoute}</span>
        </div>
      </div>

      {/* Center: Search hint (desktop only) */}
      <div className="hidden md:flex flex-1 max-w-md mx-auto">
        <div className="w-full flex items-center gap-2 px-3.5 py-2 rounded-xl bg-surface-50/80 border border-surface-200/60 text-surface-400 text-sm cursor-pointer hover:bg-surface-100/80 hover:border-surface-300/60 transition-all">
          <Search className="h-4 w-4" />
          <span>Buscar...</span>
          <kbd className="ml-auto hidden lg:inline-flex items-center gap-0.5 px-1.5 py-0.5 bg-white rounded-md border border-surface-200 text-[10px] font-medium text-surface-400">
            ⌘K
          </kbd>
        </div>
      </div>

      {/* Right: Actions */}
      <div className="flex items-center gap-1.5">
        {/* Notifications */}
        <Button variant="ghost" size="icon" className="relative">
          <Bell className="h-5 w-5 text-surface-500" />
          <span className="absolute top-1.5 right-1.5 h-2 w-2 rounded-full bg-danger-500 ring-2 ring-white animate-pulse-soft" />
        </Button>

        {/* Divider */}
        <div className="h-6 w-px bg-surface-200 mx-1 hidden sm:block" />

        {/* User dropdown */}
        <div ref={dropdownRef} className="relative">
          <button
            onClick={() => setDropdownOpen(!dropdownOpen)}
            className={cn(
              'flex items-center gap-2.5 px-2.5 py-1.5 rounded-xl',
              'hover:bg-surface-50 transition-all duration-200 cursor-pointer',
              dropdownOpen && 'bg-surface-50',
            )}
          >
            <div className={cn(
              'flex h-8 w-8 items-center justify-center rounded-xl text-white text-xs font-bold shadow-sm',
              isSuperAdmin ? 'bg-gradient-to-br from-blue-600 to-sky-500' : 'gradient-primary',
            )}>
              {usuario?.nombre.charAt(0).toUpperCase() || 'U'}
            </div>
            <div className="hidden sm:block text-left">
              <p className="text-sm font-semibold text-surface-900 leading-tight">
                {usuario?.nombre || 'Usuario'}
              </p>
              <p className="text-[10px] text-surface-400 font-medium">
                {isSuperAdmin ? 'Super Admin' : usuario?.rol}
              </p>
            </div>
            <ChevronDown className={cn(
              'h-4 w-4 text-surface-400 transition-transform duration-200 hidden sm:block',
              dropdownOpen && 'rotate-180',
            )} />
          </button>

          {/* Dropdown menu */}
          {dropdownOpen && (
            <div className="absolute right-0 mt-2 w-60 bg-white rounded-xl border border-surface-200/80 shadow-xl shadow-surface-900/5 py-1.5 animate-scale-in z-50">
              <div className="px-4 py-3 border-b border-surface-100">
                <p className="text-sm font-bold text-surface-900">{usuario?.nombre}</p>
                <p className="text-xs text-surface-400 mt-0.5">{usuario?.email}</p>
              </div>
              <div className="py-1">
                <button
                  onClick={() => {
                    navigate(isSuperAdmin ? '/admin/dashboard' : '/configuracion');
                    setDropdownOpen(false);
                  }}
                  className="w-full flex items-center gap-2.5 px-4 py-2.5 text-sm text-surface-700 hover:bg-surface-50 transition-colors"
                >
                  <User className="h-4 w-4 text-surface-400" />
                  Mi Perfil
                </button>
                {!isSuperAdmin && (
                  <button
                    onClick={() => {
                      navigate('/configuracion');
                      setDropdownOpen(false);
                    }}
                    className="w-full flex items-center gap-2.5 px-4 py-2.5 text-sm text-surface-700 hover:bg-surface-50 transition-colors"
                  >
                    <Settings className="h-4 w-4 text-surface-400" />
                    Configuración
                  </button>
                )}
              </div>
              <div className="border-t border-surface-100 mt-1 pt-1">
                <button
                  onClick={handleLogout}
                  className="w-full flex items-center gap-2.5 px-4 py-2.5 text-sm text-danger-600 hover:bg-danger-50 transition-colors"
                >
                  <LogOut className="h-4 w-4" />
                  Cerrar Sesión
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
