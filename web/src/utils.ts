import type { CustomField, Word } from './types';

export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

export function formatDateTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(
    d.getHours(),
  )}:${pad2(d.getMinutes())}`;
}

export function getPageItems(current: number, totalPages: number): (number | '...')[] {
  if (totalPages <= 7) {
    return Array.from({ length: totalPages }, (_, i) => i + 1);
  }
  const items: (number | '...')[] = [1];
  const start = Math.max(2, current - 1);
  const end = Math.min(totalPages - 1, current + 1);
  if (start > 2) items.push('...');
  for (let p = start; p <= end; p++) items.push(p);
  if (end < totalPages - 1) items.push('...');
  items.push(totalPages);
  return items;
}

export function getFieldDisplayValue(word: Word, field: CustomField): string {
  const value = word.customFieldValues.find((v) => v.fieldId === field.id);
  if (!value) return '';
  if (field.type === 'single_select' || field.type === 'multi_select') {
    const labels = (value.optionIds ?? [])
      .map((id) => field.options.find((o) => o.id === id)?.label)
      .filter((label): label is string => Boolean(label));
    return labels.join('、');
  }
  return value.textValue ?? '';
}
