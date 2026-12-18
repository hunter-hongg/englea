import { describe, expect, it } from 'vitest';
import type { CustomField, Word, WordFormState } from './types';
import {
  buildWordInput,
  createEmptySense,
  emptyWordForm,
  isValidDate,
  isValidNumber,
  senseKey,
  validateWordForm,
  validateWordFormDetailed,
  wordToForm,
} from './validation';

const fields: CustomField[] = [
  { id: 1, deckId: 1, name: '例句', type: 'text', required: false, position: 0, options: [] },
  { id: 2, deckId: 1, name: '词频', type: 'number', required: false, position: 1, options: [] },
  { id: 3, deckId: 1, name: '首次见到', type: 'date', required: true, position: 2, options: [] },
  {
    id: 4,
    deckId: 1,
    name: '语气',
    type: 'single_select',
    required: false,
    position: 3,
    options: [
      { id: 11, label: '正式' },
      { id: 12, label: '随意' },
    ],
  },
  {
    id: 5,
    deckId: 1,
    name: '场景',
    type: 'multi_select',
    required: true,
    position: 4,
    options: [
      { id: 21, label: '学术' },
      { id: 22, label: '口语' },
    ],
  },
];

function validForm(): WordFormState {
  const form = emptyWordForm(fields);
  form.spelling = '  run  ';
  form.senses = [{ pos: 'v.', definition: ' 跑 ' }];
  form.notes = [' note 1 ', '   ', 'note 2'];
  form.customValues[1] = ' run fast ';
  form.customValues[2] = ' -3.5 ';
  form.customValues[3] = '2026-12-17';
  form.customValues[4] = '11';
  form.customValues[5] = ['22', '21'];
  return form;
}

describe('validation helpers', () => {
  it('validates numbers and dates', () => {
    expect(isValidNumber('-3.5')).toBe(true);
    expect(isValidNumber('12')).toBe(true);
    expect(isValidNumber('1e3')).toBe(true);
    expect(isValidNumber('abc')).toBe(false);
    expect(isValidNumber('NaN')).toBe(false);
    expect(isValidNumber('Infinity')).toBe(false);
    expect(isValidNumber('')).toBe(false);
    expect(isValidNumber('0x10')).toBe(false);
    expect(isValidNumber('1_000')).toBe(false);
    expect(isValidNumber('0x1p2')).toBe(false);
    expect(senseKey('v.', '跑')).not.toBe(senseKey('n.', '跑'));

    expect(isValidDate('2026-12-17')).toBe(true);
    expect(isValidDate('2024-02-29')).toBe(true);
    expect(isValidDate('2026-02-29')).toBe(false);
    expect(isValidDate('2026-2-3')).toBe(false);
  });

  it('initializes empty forms from fields', () => {
    const form = emptyWordForm(fields);
    expect(form.spelling).toBe('');
    expect(form.senses).toEqual([createEmptySense()]);
    expect(form.notes).toEqual([]);
    expect(form.customValues[4]).toBe('');
    expect(form.customValues[5]).toEqual([]);
  });

  it('converts a word to form state and back to input', () => {
    const word: Word = {
      id: 1,
      deckId: 1,
      spelling: 'run',
      senses: [
        { pos: 'v.', definition: '跑' },
        { pos: 'n.', definition: '跑步' },
      ],
      notes: ['note 1'],
      customFieldValues: [
        { fieldId: 1, textValue: 'run fast' },
        { fieldId: 4, optionIds: [12] },
        { fieldId: 5, optionIds: [21, 22] },
      ],
      createdAt: '2026-12-17T00:00:00.000000Z',
      updatedAt: '2026-12-17T00:00:00.000000Z',
    };
    const form = wordToForm(word, fields);
    expect(form.spelling).toBe('run');
    expect(form.senses).toEqual(word.senses);
    expect(form.notes).toEqual(['note 1']);
    expect(form.customValues[1]).toBe('run fast');
    expect(form.customValues[4]).toBe('12');
    expect(form.customValues[5]).toEqual(['21', '22']);

    const input = buildWordInput(form, fields);
    expect(input).toEqual({
      spelling: 'run',
      senses: word.senses,
      notes: ['note 1'],
      customFieldValues: [
        { fieldId: 1, textValue: 'run fast' },
        { fieldId: 4, optionIds: [12] },
        { fieldId: 5, optionIds: [21, 22] },
      ],
    });
  });

  it('builds normalized input and drops blank optional values', () => {
    const form = validForm();
    const input = buildWordInput(form, fields);
    expect(input.spelling).toBe('run');
    expect(input.senses).toEqual([{ pos: 'v.', definition: '跑' }]);
    expect(input.notes).toEqual(['note 1', 'note 2']);
    expect(input.customFieldValues).toEqual([
      { fieldId: 1, textValue: 'run fast' },
      { fieldId: 2, textValue: '-3.5' },
      { fieldId: 3, textValue: '2026-12-17' },
      { fieldId: 4, optionIds: [11] },
      { fieldId: 5, optionIds: [22, 21] },
    ]);
  });
});

describe('validateWordForm', () => {
  it('accepts a valid form', () => {
    expect(validateWordForm(validForm(), fields)).toBeNull();
  });

  it('requires spelling and at least one sense', () => {
    const form = validForm();
    form.spelling = '   ';
    expect(validateWordForm(form, fields)).toBe('拼写不能为空');

    const form2 = validForm();
    form2.senses = [];
    expect(validateWordForm(form2, fields)).toBe('至少需要一条释义');
  });

  it('validates each sense pair and rejects duplicate pairs', () => {
    const missingPos = validForm();
    missingPos.senses = [{ pos: '', definition: '跑' }];
    expect(validateWordForm(missingPos, fields)).toBe('请选择词性');

    const invalidPos = validForm();
    invalidPos.senses = [{ pos: 'verb', definition: '跑' }];
    expect(validateWordForm(invalidPos, fields)).toBe('词性无效');

    const missingDef = validForm();
    missingDef.senses = [{ pos: 'v.', definition: '  ' }];
    expect(validateWordForm(missingDef, fields)).toBe('释义不能为空');

    const duplicate = validForm();
    duplicate.senses = [
      { pos: 'v.', definition: '跑' },
      { pos: 'v.', definition: ' 跑 ' },
    ];
    expect(validateWordForm(duplicate, fields)).toBe(
      '同一单词下不能有重复的词性和释义组合，请合并或删除重复项',
    );

    const samePosDifferentDef = validForm();
    samePosDifferentDef.senses = [
      { pos: 'v.', definition: '跑' },
      { pos: 'v.', definition: '经营' },
    ];
    expect(validateWordForm(samePosDifferentDef, fields)).toBeNull();
  });

  it('validates custom field types and required fields', () => {
    const badNumber = validForm();
    badNumber.customValues[2] = 'abc';
    expect(validateWordForm(badNumber, fields)).toBe('字段“词频”必须是有效数字');

    const badDate = validForm();
    badDate.customValues[3] = '2026-02-30';
    expect(validateWordForm(badDate, fields)).toBe('字段“首次见到”必须是有效日期（yyyy-MM-dd）');

    const missingRequiredDate = validForm();
    missingRequiredDate.customValues[3] = '';
    expect(validateWordForm(missingRequiredDate, fields)).toBe('自定义字段“首次见到”为必填');

    const missingRequiredMulti = validForm();
    missingRequiredMulti.customValues[5] = [];
    expect(validateWordForm(missingRequiredMulti, fields)).toBe('自定义字段“场景”为必填');
  });

  it('attributes validation errors to individual fields', () => {
    const form = validForm();
    form.spelling = '  ';
    form.senses = [
      { pos: '', definition: '跑' },
      { pos: 'v.', definition: '跑' },
      { pos: 'v.', definition: '跑' },
    ];
    form.customValues[2] = 'abc';
    form.customValues[3] = '';
    const result = validateWordFormDetailed(form, fields);
    expect(result.fieldErrors.spelling).toBe('拼写不能为空');
    expect(result.fieldErrors['sense-0-pos']).toBe('请选择词性');
    expect(result.fieldErrors['sense-2-definition']).toContain('合并或删除重复项');
    expect(result.fieldErrors['custom-2']).toBe('字段“词频”必须是有效数字');
    expect(result.fieldErrors['custom-3']).toBe('自定义字段“首次见到”为必填');
    expect(result.firstError).toBe('拼写不能为空');
    expect(result.formError).toBeNull();
  });

  it('skips required checks in merge mode but still validates formats', () => {
    const form = validForm();
    form.customValues[3] = '';
    form.customValues[5] = [];
    expect(validateWordForm(form, fields)).toContain('必填');
    expect(validateWordForm(form, fields, { mergeMode: true })).toBeNull();

    form.customValues[2] = 'not-a-number';
    expect(validateWordForm(form, fields, { mergeMode: true })).toBe(
      '字段“词频”必须是有效数字',
    );
  });
});
