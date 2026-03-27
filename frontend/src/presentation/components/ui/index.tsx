import { Search, X } from 'lucide-react';
import { cn } from '@/shared/helpers';
import { Button } from './Button';

// ═══════════════════════════════════════════════════════════
// SearchInput — Debounced search with clear button
// ═══════════════════════════════════════════════════════════

interface SearchInputProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  className?: string;
}

export function SearchInput({
  value,
  onChange,
  placeholder = 'Buscar...',
  className,
}: SearchInputProps) {
  return (
    <div className={cn('relative', className)}>
      <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-surface-400" />
      <input
        type="text"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className={cn(
          'w-full h-10 rounded-xl border border-surface-300 bg-white pl-10 pr-9 text-sm',
          'placeholder:text-surface-400',
          'transition-all duration-200',
          'focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500',
          'hover:border-surface-400',
        )}
      />
      {value && (
        <Button
          variant="ghost"
          size="icon"
          className="absolute right-1 top-1/2 -translate-y-1/2 h-7 w-7"
          onClick={() => onChange('')}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      )}
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Pagination — Page controls
// ═══════════════════════════════════════════════════════════

interface PaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  total?: number;
}

export function Pagination({ page, totalPages, onPageChange, total }: PaginationProps) {
  if (totalPages <= 1) return null;

  return (
    <div className="flex items-center justify-between px-4 py-3 border-t border-surface-100">
      <p className="text-xs text-surface-500">
        {total !== undefined && `${total} resultados · `}
        Página {page} de {totalPages}
      </p>
      <div className="flex items-center gap-1.5">
        <Button
          variant="outline"
          size="sm"
          onClick={() => onPageChange(page - 1)}
          disabled={page <= 1}
        >
          Anterior
        </Button>
        {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
          let pageNum: number;
          if (totalPages <= 5) {
            pageNum = i + 1;
          } else if (page <= 3) {
            pageNum = i + 1;
          } else if (page >= totalPages - 2) {
            pageNum = totalPages - 4 + i;
          } else {
            pageNum = page - 2 + i;
          }
          return (
            <Button
              key={pageNum}
              variant={pageNum === page ? 'primary' : 'ghost'}
              size="sm"
              className="min-w-[32px]"
              onClick={() => onPageChange(pageNum)}
            >
              {pageNum}
            </Button>
          );
        })}
        <Button
          variant="outline"
          size="sm"
          onClick={() => onPageChange(page + 1)}
          disabled={page >= totalPages}
        >
          Siguiente
        </Button>
      </div>
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// EmptyState — Placeholder for empty lists
// ═══════════════════════════════════════════════════════════

interface EmptyStateProps {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: React.ReactNode;
}

export function EmptyState({ icon, title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center py-16 px-6 text-center animate-fade-in">
      {icon && (
        <div className="mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-surface-100 text-surface-400">
          {icon}
        </div>
      )}
      <h3 className="text-base font-semibold text-surface-900 mb-1">{title}</h3>
      {description && (
        <p className="text-sm text-surface-500 max-w-sm mb-4">{description}</p>
      )}
      {action}
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// StatCard — Metric display card
// ═══════════════════════════════════════════════════════════

interface StatCardProps {
  title: string;
  value: string;
  change?: string;
  changeType?: 'positive' | 'negative' | 'neutral';
  icon: React.ReactNode;
  iconColor?: string;
}

export function StatCard({
  title,
  value,
  change,
  changeType = 'neutral',
  icon,
  iconColor = 'bg-primary-50 text-primary-600',
}: StatCardProps) {
  return (
    <div className="bg-white rounded-2xl border border-surface-200 shadow-card p-5 hover:shadow-card-hover transition-all duration-300 group">
      <div className="flex items-start justify-between">
        <div className="space-y-1.5">
          <p className="text-xs text-surface-400 font-semibold uppercase tracking-wider">{title}</p>
          <p className="text-2xl font-extrabold text-surface-900 tracking-tight">{value}</p>
          {change && (
            <p
              className={cn(
                'text-xs font-medium flex items-center gap-1',
                changeType === 'positive' && 'text-success-600',
                changeType === 'negative' && 'text-danger-600',
                changeType === 'neutral' && 'text-surface-500',
              )}
            >
              {changeType === 'positive' && <span className="inline-block h-0 w-0 border-l-[3px] border-r-[3px] border-b-[5px] border-transparent border-b-success-500" />}
              {changeType === 'negative' && <span className="inline-block h-0 w-0 border-l-[3px] border-r-[3px] border-t-[5px] border-transparent border-t-danger-500" />}
              {change}
            </p>
          )}
        </div>
        <div className={cn('flex h-11 w-11 items-center justify-center rounded-xl transition-transform duration-300 group-hover:scale-110', iconColor)}>
          {icon}
        </div>
      </div>
    </div>
  );
}

// ═══════════════════════════════════════════════════════════
// Select
// ═══════════════════════════════════════════════════════════

interface SelectProps extends React.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  error?: string;
  options: { value: string | number; label: string }[];
  placeholder?: string;
}

export function Select({ label, error, options, placeholder, className, id, ...props }: SelectProps) {
  const selectId = id || label?.toLowerCase().replace(/\s+/g, '-');
  return (
    <div className="space-y-1.5">
      {label && (
        <label htmlFor={selectId} className="block text-sm font-medium text-surface-700">
          {label}
        </label>
      )}
      <select
        id={selectId}
        className={cn(
          'w-full h-10 rounded-xl border bg-white px-3 text-sm text-surface-900',
          'transition-all duration-200 appearance-none cursor-pointer',
          'focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500',
          error
            ? 'border-danger-500'
            : 'border-surface-300 hover:border-surface-400',
          className,
        )}
        {...props}
      >
        {placeholder && (
          <option value="">{placeholder}</option>
        )}
        {options.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
      </select>
      {error && <p className="text-xs text-danger-600">{error}</p>}
    </div>
  );
}
