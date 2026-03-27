import { useEffect } from 'react';
import { Outlet } from 'react-router-dom';
import { cn } from '@/shared/helpers';
import { Sidebar } from './Sidebar';
import { Header } from './Header';
import { useUIStore } from '@/presentation/stores/useUIStore';

// ═══════════════════════════════════════════════════════════
// MainLayout — Responsive layout with sidebar
// ═══════════════════════════════════════════════════════════

export function MainLayout() {
  const { sidebarCollapsed, isMobile, setIsMobile, setSidebarOpen } = useUIStore();

  useEffect(() => {
    const checkMobile = () => {
      const mobile = window.innerWidth < 1024;
      setIsMobile(mobile);
      if (mobile) setSidebarOpen(false);
    };

    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, [setIsMobile, setSidebarOpen]);

  return (
    <div className="min-h-screen bg-surface-50">
      <Sidebar />
      <div
        className={cn(
          'transition-all duration-300',
          !isMobile && (sidebarCollapsed ? 'lg:pl-[72px]' : 'lg:pl-64'),
        )}
      >
        <Header />
        <main className="p-4 lg:p-6 max-w-[1600px] mx-auto">
          <div className="page-enter">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
