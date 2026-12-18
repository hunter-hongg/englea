import { FIELD_TYPE_META, POS_VALUES } from './constants';
import type {
  CustomField,
  FieldType,
  FieldValue,
  FieldValueInput,
  Sense,
  Word,
  WordFormState,
  WordInput,
} from './types';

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

export function senseKey(pos: string, definition: string): string {
  return `${pos}\u0000${definition}`;
}

export function createEmptySense(): { pos: string; definition: string } {
  return { pos: '', definition: '' };
}

export function emptyCustomValue(type: FieldType): string | string[] {
  return FIELD_TYPE_META[type].multi ? [] : '';
}

export function customValueFromWord(field: CustomField, value?: FieldValue): string | string[] {
  if (FIELD_TYPE_META[field.type].multi) {
    return (value?.optionIds ?? []).map(String);
  }
  if (field.type === 'single_select') {
    return value?.optionIds && value.optionIds.length > 0 ? String(value.optionIds[0]) : '';
  }
  return value?.textValue ?? '';
}

export function customValueToInput(
  field: CustomField,
  raw: string | string[],
): FieldValueInput | null {
  const meta = FIELD_TYPE_META[field.type];
  if (meta.select) {
    const source = meta.multi
      ? Array.isArray(raw)
        ? raw
        : []
      : typeof raw === 'string' && raw !== ''
        ? [raw]
        : [];
    const optionIds = source.map(Number).filter((n) => Number.isInteger(n) && n > 0);
    return optionIds.length > 0 ? { fieldId: field.id, optionIds } : null;
  }
  const text = typeof raw === 'string' ? raw.trim() : '';
  return text !== '' ? { fieldId: field.id, textValue: text } : null;
}

type TextValueValidator = (value: string, fieldName: string) => string | null;

const TEXT_VALUE_VALIDATORS: Partial<Record<FieldType, TextValueValidator>> = {
  number: (value, name) => (isValidNumber(value) ? null : `字段“${name}”必须是有效数字`),
  date: (value, name) =>
    isValidDate(value) ? null : `字段“${name}”必须是有效日期（yyyy-MM-dd）`,
};

export function emptyWordForm(fields: CustomField[]): WordFormState {
  const customValues: Record<number, string | string[]> = {};
  for (const field of fields) {
    customValues[field.id] = emptyCustomValue(field.type);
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
    customValues[field.id] = customValueFromWord(field, value);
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

  const customFieldValues: FieldValueInput[] = [];
  for (const field of fields) {
    const raw = form.customValues[field.id] ?? emptyCustomValue(field.type);
    const input = customValueToInput(field, raw);
    if (input) customFieldValues.push(input);
  }

  return {
    spelling: form.spelling.trim(),
    senses,
    notes,
    customFieldValues,
  };
}

export interface WordFormValidationResult {
  formError: string | null;
  fieldErrors: Record<string, string>;
  firstError: string | null;
}

export function validateWordFormDetailed(
  form: WordFormState,
  fields: CustomField[],
  options: { mergeMode?: boolean } = {},
): WordFormValidationResult {
  const fieldErrors: Record<string, string> = {};
  let firstError: string | null = null;

  const add = (key: string, message: string) => {
    if (!(key in fieldErrors)) fieldErrors[key] = message;
    if (firstError === null) firstError = message;
  };

  const spelling = form.spelling.trim();
  if (!spelling) add('spelling', '拼写不能为空');

  if (form.senses.length === 0) {
    add('senses', '至少需要一条释义');
  } else {
    const seen = new Set<string>();
    form.senses.forEach((sense, index) => {
      const pos = sense.pos.trim();
      const definition = sense.definition.trim();
      if (!pos) {
        add(`sense-${index}-pos`, '请选择词性');
      } else if (!POS_VALUES.includes(pos)) {
        add(`sense-${index}-pos`, '词性无效');
      }
      if (!definition) {
        add(`sense-${index}-definition`, '释义不能为空');
      } else if (POS_VALUES.includes(pos)) {
        const key = senseKey(pos, definition);
        if (seen.has(key)) {
          add(
            `sense-${index}-definition`,
            '同一单词下不能有重复的词性和释义组合，请合并或删除重复项',
          );
        }
        seen.add(key);
      }
    });
  }

  for (const field of fields) {
    const raw = form.customValues[field.id];
    const meta = FIELD_TYPE_META[field.type];
    const errorKey = `custom-${field.id}`;
    const addMissing = () => {
      if (field.required && !options.mergeMode) {
        add(errorKey, `自定义字段“${field.name}”为必填`);
      }
    };

    if (meta.select) {
      const isEmpty = meta.multi
        ? !Array.isArray(raw) || raw.length === 0
        : typeof raw !== 'string' || raw === '';
      if (isEmpty) addMissing();
      continue;
    }

    const text = typeof raw === 'string' ? raw.trim() : '';
    if (text === '') {
      addMissing();
      continue;
    }
    const validator = TEXT_VALUE_VALIDATORS[field.type];
    const error = validator ? validator(text, field.name) : null;
    if (error) add(errorKey, error);
  }

  return { formError: null, fieldErrors, firstError };
}

export function validateWordForm(
  form: WordFormState,
  fields: CustomField[],
  options: { mergeMode?: boolean } = {},
): string | null {
  return validateWordFormDetailed(form, fields, options).firstError;
}
