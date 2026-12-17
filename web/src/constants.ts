import type { FieldType, Pos, SortKey } from './types';

export const POS_OPTIONS: { value: Pos; label: string }[] = [
  { value: 'n.', label: 'n. 名词' },
  { value: 'v.', label: 'v. 动词' },
  { value: 'adj.', label: 'adj. 形容词' },
  { value: 'adv.', label: 'adv. 副词' },
  { value: 'pron.', label: 'pron. 代词' },
  { value: 'prep.', label: 'prep. 介词' },
  { value: 'conj.', label: 'conj. 连词' },
  { value: 'num.', label: 'num. 数词' },
  { value: 'art.', label: 'art. 冠词' },
  { value: 'interj.', label: 'interj. 感叹词' },
  { value: 'aux.', label: 'aux. 助动词' },
  { value: 'phr.', label: 'phr. 短语' },
];

export const POS_VALUES: string[] = POS_OPTIONS.map((o) => o.value);

export const FIELD_TYPE_OPTIONS: { value: FieldType; label: string }[] = [
  { value: 'text', label: '单行文本' },
  { value: 'textarea', label: '多行文本' },
  { value: 'number', label: '数字' },
  { value: 'date', label: '日期' },
  { value: 'single_select', label: '单选' },
  { value: 'multi_select', label: '多选' },
];

export const FIELD_TYPE_LABELS: Record<FieldType, string> = {
  text: '单行文本',
  textarea: '多行文本',
  number: '数字',
  date: '日期',
  single_select: '单选',
  multi_select: '多选',
};

export const SELECT_TYPES: FieldType[] = ['single_select', 'multi_select'];

export function isSelectType(type: FieldType): boolean {
  return type === 'single_select' || type === 'multi_select';
}

export const SORT_OPTIONS: { value: SortKey; label: string }[] = [
  { value: 'recent', label: '最近添加' },
  { value: 'spelling_asc', label: '拼写 A→Z' },
  { value: 'spelling_desc', label: '拼写 Z→A' },
];

export const PAGE_SIZE = 50;

export const RESERVED_FIELD_NAMES = ['拼写', '释义', '词性', '备注'];
