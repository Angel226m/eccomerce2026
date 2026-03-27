import { lazy, Suspense } from 'react';
import { BrowserRouter, Routes, Route, Navigate, Outlet } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from 'react-hot-toast';
import { MainLayout } from '@/presentation/layouts/MainLayout';
import { useAuthStore } from '@/presentation/stores/useAuthStore';
import { Loader2 } from 'lucide-react';

// ═══════════════════════════════════════════════════════════
// Lazy-loaded Pages (code splitting)
// ═══════════════════════════════════════════════════════════
const LoginPage = lazy(() =>
  import('@/presentation/pages/auth/LoginPage').then((m) => ({ default: m.LoginPage }))
);
const RegisterPage = lazy(() =>
  import('@/presentation/pages/auth/RegisterPage').then((m) => ({ default: m.RegisterPage }))
);
const ForgotPasswordPage = lazy(() =>
  import('@/presentation/pages/auth/ForgotPasswordPage').then((m) => ({
    default: m.ForgotPasswordPage,
  }))
);
const DashboardPage = lazy(() =>
  import('@/presentation/pages/dashboard/DashboardPage').then((m) => ({ default: m.DashboardPage }))
);
const ProductosPage = lazy(() =>
  import('@/presentation/pages/productos/ProductosPage').then((m) => ({ default: m.ProductosPage }))
);
const VentasPage = lazy(() =>
  import('@/presentation/pages/ventas/VentasPage').then((m) => ({ default: m.VentasPage }))
);
const HistorialVentasPage = lazy(() =>
  import('@/presentation/pages/ventas/HistorialVentasPage').then((m) => ({
    default: m.HistorialVentasPage,
  }))
);
const ClientesPage = lazy(() =>
  import('@/presentation/pages/clientes/ClientesPage').then((m) => ({ default: m.ClientesPage }))
);
const PedidosPage = lazy(() =>
  import('@/presentation/pages/pedidos/PedidosPage').then((m) => ({ default: m.PedidosPage }))
);
const InventarioPage = lazy(() =>
  import('@/presentation/pages/inventario/InventarioPage').then((m) => ({
    default: m.InventarioPage,
  }))
);
const CategoriasPage = lazy(() =>
  import('@/presentation/pages/catalogo/CategoriasPage').then((m) => ({
    default: m.CategoriasPage,
  }))
);
const ConfiguracionPage = lazy(() =>
  import('@/presentation/pages/configuracion/ConfiguracionPage').then((m) => ({
    default: m.ConfiguracionPage,
  }))
);

// SuperAdmin Pages
const AdminDashboardPage = lazy(() =>
  import('@/presentation/pages/admin/AdminDashboardPage').then((m) => ({
    default: m.AdminDashboardPage,
  }))
);
const AdminTenantsPage = lazy(() =>
  import('@/presentation/pages/admin/AdminTenantsPage').then((m) => ({
    default: m.AdminTenantsPage,
  }))
);
const AdminPlanesPage = lazy(() =>
  import('@/presentation/pages/admin/AdminPlanesPage').then((m) => ({
    default: m.AdminPlanesPage,
  }))
);
const AdminFacturacionPage = lazy(() =>
  import('@/presentation/pages/admin/AdminFacturacionPage').then((m) => ({
    default: m.AdminFacturacionPage,
  }))
);

// Landing Page
const LandingPage = lazy(() =>
  import('@/presentation/pages/landing/LandingPage').then((m) => ({
    default: m.LandingPage,
  }))
);

// New Feature Pages
const PersonalPage = lazy(() =>
  import('@/presentation/pages/personal/PersonalPage').then((m) => ({
    default: m.PersonalPage,
  }))
);
const IngresoMercaderiaPage = lazy(() =>
  import('@/presentation/pages/inventario/IngresoMercaderiaPage').then((m) => ({
    default: m.IngresoMercaderiaPage,
  }))
);
const VendedorDashboard = lazy(() =>
  import('@/presentation/pages/vendedor/VendedorDashboard').then((m) => ({
    default: m.VendedorDashboard,
  }))
);
const TiendaOnlinePage = lazy(() =>
  import('@/presentation/pages/tienda/TiendaOnlinePage').then((m) => ({
    default: m.TiendaOnlinePage,
  }))
);

// ═══════════════════════════════════════════════════════════
// Query Client
// ═══════════════════════════════════════════════════════════
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 2,
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

// ═══════════════════════════════════════════════════════════
// Loading Fallback
// ═══════════════════════════════════════════════════════════
function PageLoader() {
  return (
    <div className="flex h-[60vh] items-center justify-center">
      <div className="flex flex-col items-center gap-3">
        <Loader2 className="h-8 w-8 animate-spin text-blue-500" />
        <p className="text-sm text-surface-500 animate-pulse">Cargando...</p>
      </div>
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Route Guards
// ═══════════════════════════════════════════════════════════
function ProtectedRoute() {
  const { isAuthenticated, isLoading } = useAuthStore();

  if (isLoading) return <PageLoader />;
  if (!isAuthenticated) return <Navigate to="/login" replace />;
  return <Outlet />;
}

function SuperAdminRoute() {
  const { isAuthenticated, isSuperAdmin, isLoading } = useAuthStore();

  if (isLoading) return <PageLoader />;
  if (!isAuthenticated) return <Navigate to="/login" replace />;
  if (!isSuperAdmin) return <Navigate to="/dashboard" replace />;
  return <Outlet />;
}

function GuestRoute() {
  const { isAuthenticated, isLoading } = useAuthStore();

  if (isLoading) return <PageLoader />;
  if (isAuthenticated) return <Navigate to="/dashboard" replace />;
  return <Outlet />;
}

// ═══════════════════════════════════════════════════════════
// App
// ═══════════════════════════════════════════════════════════
export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Suspense fallback={<PageLoader />}>
          <Routes>
            {/* Public — Landing */}
            <Route path="/" element={<LandingPage />} />

            {/* Public — Customer Storefront */}
            <Route path="/tienda" element={<TiendaOnlinePage />} />

            {/* Public / Guest */}
            <Route element={<GuestRoute />}>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />
              <Route path="/forgot-password" element={<ForgotPasswordPage />} />
            </Route>

            {/* Protected — Tenant */}
            <Route element={<ProtectedRoute />}>
              <Route element={<MainLayout />}>
                <Route path="dashboard" element={<DashboardPage />} />

                {/* Catálogo */}
                <Route path="productos" element={<ProductosPage />} />
                <Route path="categorias" element={<CategoriasPage />} />

                {/* Ventas */}
                <Route path="ventas" element={<VentasPage />} />
                <Route path="historial-ventas" element={<HistorialVentasPage />} />

                {/* Operaciones */}
                <Route path="pedidos" element={<PedidosPage />} />
                <Route path="clientes" element={<ClientesPage />} />
                <Route path="inventario" element={<InventarioPage />} />
                <Route path="personal" element={<PersonalPage />} />
                <Route path="ingreso-mercaderia" element={<IngresoMercaderiaPage />} />

                {/* Vendedor */}
                <Route path="mi-panel" element={<VendedorDashboard />} />

                {/* Configuración */}
                <Route path="configuracion" element={<ConfiguracionPage />} />
              </Route>
            </Route>

            {/* Protected — SuperAdmin */}
            <Route element={<SuperAdminRoute />}>
              <Route element={<MainLayout />}>
                <Route path="admin/dashboard" element={<AdminDashboardPage />} />
                <Route path="admin/tenants" element={<AdminTenantsPage />} />
                <Route path="admin/planes" element={<AdminPlanesPage />} />
                <Route path="admin/facturacion" element={<AdminFacturacionPage />} />
              </Route>
            </Route>

            {/* Catch-all */}
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Suspense>
      </BrowserRouter>

      {/* Global Toast */}
      <Toaster
        position="top-right"
        toastOptions={{
          duration: 4000,
          style: {
            background: '#1e293b',
            color: '#fff',
            borderRadius: '12px',
            padding: '12px 16px',
            fontSize: '14px',
          },
          success: {
            iconTheme: { primary: '#22c55e', secondary: '#fff' },
          },
          error: {
            iconTheme: { primary: '#ef4444', secondary: '#fff' },
          },
        }}
      />
    </QueryClientProvider>
  );
}
