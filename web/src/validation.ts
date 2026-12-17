import { isSelectType, POS_VALUES } from './constants';
import type { CustomField, Sense, Word, WordFormState, WordInput } from './types';

export function normalizeKey(s: string): string {
  return s.trim().toLowerCase();
}

export function isValidNumber(s: string): boolean {
  if (!/^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/.test(s)) return false;
  const n = Number(s);
  return Number.isFinite(n);
}

export function isValidDate(s: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(s)) return false;
  const [y, m, d] = s.split('-').map(Number);
  const date = new Date(Date.UTC(y, m - 1, d));
  return (
    date.getUTCFullYear() === y &&
    date.getUTCMonth() === m - 1 &&
    date.getUTCDate() === d
  );
}

export function createEmptySense(): { pos: string; definition: string } {
  return { pos: '', definition: '' };
}

export function emptyWordForm(fields: CustomField[]): WordFormState {
  const customValues: Record<number, string | string[]> = {};
  for (const field of fields) {
    customValues[field.id] = field.type === 'multi_select' ? [] : '';
  }
  return {
    spelling: '',
    senses: [createEmptySense()],
    notes: [],
    customValues,
  };
}

export function wordToForm(word: Word, fields: CustomField[]): WordFormState {
  const customValues: Record<number, string | string[]> = {};
  for (const field of fields) {
    const value = word.customFieldValues.find((v) => v.fieldId === field.id);
    if (field.type === 'multi_select') {
      customValues[field.id] = (value?.optionIds ?? []).map(String);
    } else if (field.type === 'single_select') {
      customValues[field.id] =
        value?.optionIds && value.optionIds.length > 0 ? String(value.optionIds[0]) : '';
    } else {
      customValues[field.id] = value?.textValue ?? '';
    }
  }
  return {
    spelling: word.spelling,
    senses: word.senses.map((s) => ({ pos: s.pos, definition: s.definition })),
    notes: [...word.notes],
    customValues,
  };
}

export function buildWordInput(form: WordFormState, fields: CustomField[]): WordInput {
  const senses: Sense[] = form.senses.map((s) => ({
    pos: s.pos.trim(),
    definition: s.definition.trim(),
  }));
  const notes = form.notes.map((n) => n.trim()).filter((n) => n !== '');

  const customFieldValues: WordInput['customFieldValues'] = [];
  for (const field of fields) {
    const raw = form.customValues[field.id];
    if (isSelectType(field.type)) {
      const ids =
        field.type === 'multi_select'
          ? Array.isArray(raw)
            ? raw
            : []
          : typeof raw === 'string' && raw !== ''
            ? [raw]
            : [];
      const parsed = ids
        .map((v) => Number(v))
        .filter((n) => Number.isInteger(n) && n > 0);
      if (parsed.length > 0) {
        customFieldValues.push({ fieldId: field.id, optionIds: parsed });
      }
    } else {
      const text = typeof raw === 'string' ? raw.trim() : '';
      if (text !== '') {
        customFieldValues.push({ fieldId: field.id, textValue: text });
      }
    }
  }

  return {
    spelling: form.spelling.trim(),
    senses,
    notes,
    customFieldValues,
  };
}

export function validateWordForm(
  form: WordFormState,
  fields: CustomField[],
  options: { mergeMode?: boolean } = {},
): string | null {
  const spelling = form.spelling.trim();
  if (!spelling) return '拼写不能为空';
  if (form.senses.length === 0) return '至少需要一条释义';

  const seen = new Set<string>();
  for (const sense of form.senses) {
    const pos = sense.pos.trim();
    const definition = sense.definition.trim();
    if (!pos) return '请选择词性';
    if (!POS_VALUES.includes(pos)) return '词性无效';
    if (!definition) return '释义不能为空';
    const key = `${pos}\u0000${definition}`;
    if (seen.has(key)) return '同一单词下不能有重复的词性和释义组合，请合并或删除重复项';
    seen.add(key);
  }

  for (const field of fields) {
    const value = form.customValues[field.id];
    const missing = () => {
      if (field.required && !options.mergeMode) {
        return `自定义字段“${field.name}”为必填`;
      }
      return null;
    };

    if (field.type === 'single_select') {
      if (typeof value !== 'string' || value === '') {
        const err = missing();
        if (err) return err;
      }
      continue;
    }
    if (field.type === 'multi_select') {
      if (!Array.isArray(value) || value.length === 0) {
        const err = missing();
        if (err) return err;
      }
      continue;
    }

    const text = typeof value === 'string' ? value.trim() : '';
    if (text === '') {
      const err = missing();
      if (err) return err;
      continue;
    }
    if (field.type === 'number' && !isValidNumber(text)) {
      return `字段“${field.name}”必须是有效数字`;
    }
    if (field.type === 'date' && !isValidDate(text)) {
      return `字段“${field.name}”必须是有效日期（yyyy-MM-dd）`;
    }
  }

  return null;
}
