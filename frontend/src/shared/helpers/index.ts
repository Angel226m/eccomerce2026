import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

/** Merge Tailwind classes intelligently */
export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}

/** Format number as currency */
export function formatCurrency(amount: number, currency = 'PEN'): string {
  return new Intl.NumberFormat('es-PE', {
    style: 'currency',
    currency,
    minimumFractionDigits: 2,
  }).format(amount);
}

/** Format date to localized string */
export function formatDate(date: string | Date, options?: Intl.DateTimeFormatOptions): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return d.toLocaleDateString('es-PE', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    ...options,
  });
}

/** Format date with time */
export function formatDateTime(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return d.toLocaleString('es-PE', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

/** Format relative time (e.g., "hace 5 min") */
export function formatRelativeTime(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  const now = new Date();
  const diffMs = now.getTime() - d.getTime();
  const diffMin = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMin / 60);
  const diffDays = Math.floor(diffHours / 24);

  if (diffMin < 1) return 'ahora';
  if (diffMin < 60) return `hace ${diffMin} min`;
  if (diffHours < 24) return `hace ${diffHours}h`;
  if (diffDays < 7) return `hace ${diffDays}d`;
  return formatDate(d);
}

/** Format number with thousands separator */
export function formatNumber(n: number): string {
  return new Intl.NumberFormat('es-PE').format(n);
}

/** Format percentage */
export function formatPercentage(value: number, decimals = 1): string {
  return `${value >= 0 ? '+' : ''}${value.toFixed(decimals)}%`;
}

/** Truncate text with ellipsis */
export function truncate(text: string, maxLength: number): string {
  if (text.length <= maxLength) return text;
  return text.slice(0, maxLength) + '…';
}

/** Debounce function */
export function debounce<T extends (...args: Parameters<T>) => void>(
  fn: T,
  delay: number,
): (...args: Parameters<T>) => void {
  let timeoutId: ReturnType<typeof setTimeout>;
  return (...args: Parameters<T>) => {
    clearTimeout(timeoutId);
    timeoutId = setTimeout(() => fn(...args), delay);
  };
}

/** Get initials from a name */
export function getInitials(name: string): string {
  return name
    .split(' ')
    .map((n) => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2);
}

/** Status color mapping */
export function getStatusColor(status: string): string {
  const colors: Record<string, string> = {
    COMPLETADA: 'bg-success-50 text-success-700',
    ENTREGADO: 'bg-success-50 text-success-700',
    RECIBIDA: 'bg-success-50 text-success-700',
    ABIERTA: 'bg-success-50 text-success-700',
    CONFIRMADO: 'bg-primary-50 text-primary-700',
    EN_PROCESO: 'bg-accent-50 text-accent-700',
    LISTO: 'bg-primary-50 text-primary-700',
    BORRADOR: 'bg-surface-100 text-surface-600',
    PENDIENTE: 'bg-warning-50 text-warning-600',
    ANULADA: 'bg-danger-50 text-danger-700',
    CANCELADO: 'bg-danger-50 text-danger-700',
    CANCELADA: 'bg-danger-50 text-danger-700',
    CERRADA: 'bg-surface-100 text-surface-600',
    ENVIADA: 'bg-primary-50 text-primary-700',
    RECIBIDA_PARCIAL: 'bg-warning-50 text-warning-600',
  };
  return colors[status] || 'bg-surface-100 text-surface-600';
}

/** Translate status to Spanish */
export function getStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    COMPLETADA: 'Completada',
    ENTREGADO: 'Entregado',
    CONFIRMADO: 'Confirmado',
    EN_PROCESO: 'En Proceso',
    LISTO: 'Listo',
    BORRADOR: 'Borrador',
    PENDIENTE: 'Pendiente',
    ANULADA: 'Anulada',
    CANCELADO: 'Cancelado',
    CANCELADA: 'Cancelada',
    ABIERTA: 'Abierta',
    CERRADA: 'Cerrada',
    ENVIADA: 'Enviada',
    RECIBIDA: 'Recibida',
    RECIBIDA_PARCIAL: 'Parcial',
  };
  return labels[status] || status;
}
