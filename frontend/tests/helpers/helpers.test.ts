import { describe, it, expect } from 'vitest';
import {
  cn,
  formatCurrency,
  formatDate,
  formatNumber,
  formatPercentage,
  truncate,
  getInitials,
  getStatusColor,
  getStatusLabel,
} from '@/shared/helpers';

describe('cn (classnames merge)', () => {
  it('merges classes', () => {
    expect(cn('px-4', 'py-2')).toBe('px-4 py-2');
  });

  it('handles conditional classes', () => {
    const result = cn('base', false && 'hidden', 'visible');
    expect(result).toContain('base');
    expect(result).toContain('visible');
    expect(result).not.toContain('hidden');
  });

  it('deduplicates tailwind classes', () => {
    const result = cn('px-4', 'px-8');
    expect(result).toBe('px-8');
  });
});

describe('formatCurrency', () => {
  it('formats numbers as PEN currency', () => {
    const result = formatCurrency(1234.56);
    // Should contain the amount
    expect(result).toMatch(/1[,.]?234/);
  });

  it('handles zero', () => {
    const result = formatCurrency(0);
    expect(result).toMatch(/0/);
  });
});

describe('formatDate', () => {
  it('formats ISO date strings', () => {
    const result = formatDate('2024-01-15T10:30:00Z');
    expect(result).toBeTruthy();
    expect(typeof result).toBe('string');
  });
});

describe('formatNumber', () => {
  it('formats with locale separators', () => {
    const result = formatNumber(1234567);
    expect(result).toBeTruthy();
  });
});

describe('formatPercentage', () => {
  it('formats as percentage', () => {
    const result = formatPercentage(75.5);
    expect(result).toContain('75');
    expect(result).toContain('%');
  });
});

describe('truncate', () => {
  it('truncates long strings', () => {
    const result = truncate('Hello World this is a very long text', 10);
    expect(result.length).toBeLessThanOrEqual(11); // 10 + '…'
    expect(result).toContain('…');
  });

  it('does not truncate short strings', () => {
    expect(truncate('Hi', 10)).toBe('Hi');
  });
});

describe('getInitials', () => {
  it('returns first letters of words', () => {
    expect(getInitials('John Doe')).toBe('JD');
  });

  it('handles single name', () => {
    expect(getInitials('Admin')).toBe('A');
  });

  it('limits to 2 characters', () => {
    expect(getInitials('First Middle Last').length).toBeLessThanOrEqual(2);
  });
});

describe('getStatusColor', () => {
  it('returns correct color for known statuses', () => {
    expect(getStatusColor('COMPLETADA')).toContain('success');
    expect(getStatusColor('PENDIENTE')).toContain('warning');
    expect(getStatusColor('CANCELADO')).toContain('danger');
  });

  it('returns default for unknown status', () => {
    expect(getStatusColor('unknown_status')).toContain('surface');
  });
});

describe('getStatusLabel', () => {
  it('returns human-readable labels', () => {
    expect(getStatusLabel('EN_PROCESO')).toBe('En Proceso');
    expect(getStatusLabel('PENDIENTE')).toBe('Pendiente');
  });

  it('returns input for unknown statuses', () => {
    const result = getStatusLabel('custom');
    expect(result).toBe('custom');
  });
});
