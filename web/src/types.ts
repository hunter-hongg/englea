export type Pos =
  | 'n.'
  | 'v.'
  | 'adj.'
  | 'adv.'
  | 'pron.'
  | 'prep.'
  | 'conj.'
  | 'num.'
  | 'art.'
  | 'interj.'
  | 'aux.'
  | 'phr.';

export type FieldType =
  | 'text'
  | 'textarea'
  | 'number'
  | 'date'
  | 'single_select'
  | 'multi_select';

export type SortKey = 'recent' | 'spelling_asc' | 'spelling_desc';

export interface Deck {
  id: number;
  name: string;
  wordCount: number;
  createdAt: string;
}

export interface FieldOption {
  id: number;
  label: string;
}

export interface CustomField {
  id: number;
  deckId: number;
  name: string;
  type: FieldType;
  required: boolean;
  position: number;
  options: FieldOption[];
}

export interface Sense {
  pos: string;
  definition: string;
}

export interface FieldValue {
  fieldId: number;
  textValue?: string;
  optionIds?: number[];
}

export interface Word {
  id: number;
  deckId: number;
  spelling: string;
  senses: Sense[];
  notes: string[];
  customFieldValues: FieldValue[];
  createdAt: string;
  updatedAt: string;
}

export interface ImportResult {
  created: number;
  merged: number;
}

export interface DeckExportValue {
  name: string;
  text?: string;
  optionLabels?: string[];
}

export interface DeckExportField {
  name: string;
  type: string;
  required: boolean;
  options?: string[];
}

export interface DeckExportWord {
  spelling: string;
  senses: Sense[];
  notes: string[];
  customFieldValues: DeckExportValue[];
}

export interface DeckExport {
  name: string;
  fields: DeckExportField[];
  words: DeckExportWord[];
}

export interface WordPage {
  items: Word[];
  total: number;
  page: number;
  pageSize: number;
}

export interface FieldValueInput {
  fieldId: number;
  textValue?: string;
  optionIds?: number[];
}

export interface WordInput {
  spelling: string;
  senses: Sense[];
  notes: string[];
  customFieldValues: FieldValueInput[];
}

export interface CreateWordResult {
  word: Word;
  merged: boolean;
}

export interface FieldOptionPayload {
  id?: number;
  label: string;
}

export interface CreateFieldPayload {
  name: string;
  type: FieldType;
  required: boolean;
  options?: FieldOptionPayload[];
}

export interface UpdateFieldPayload {
  name?: string;
  type?: FieldType;
  required?: boolean;
  options?: FieldOptionPayload[];
}

export interface WordFormState {
  spelling: string;
  senses: { pos: string; definition: string }[];
  notes: string[];
  customValues: Record<number, string | string[]>;
}
