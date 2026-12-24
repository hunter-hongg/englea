import { create } from 'zustand';
import { api } from './api';
import { PAGE_SIZE } from './constants';
import type {
  CreateFieldPayload,
  CreateWordResult,
  CustomField,
  Deck,
  ImportResult,
  SortKey,
  UpdateFieldPayload,
  Word,
  WordInput,
} from './types';
import { normalizeKey } from './validation';
import { errorMessage } from './utils';

export interface Toast {
  id: number;
  message: string;
  kind: 'success' | 'error' | 'info';
}

export interface DuplicateHint {
  spellingKey: string;
  exists: boolean;
}

interface AppState {
  decks: Deck[];
  decksLoading: boolean;
  decksError: string | null;

  currentDeckId: number | null;
  fields: CustomField[];
  fieldsError: string | null;

  words: Word[];
  total: number;
  page: number;
  pageSize: number;
  query: string;
  sort: SortKey;
  wordsLoading: boolean;
  wordsError: string | null;

  duplicateHint: DuplicateHint | null;

  toast: Toast | null;

  notify: (message: string, kind?: Toast['kind']) => void;
  clearToast: (id: number) => void;

  loadDecks: () => Promise<void>;
  createDeck: (name: string) => Promise<void>;
  renameDeck: (id: number, name: string) => Promise<void>;
  deleteDeck: (id: number) => Promise<void>;

  openDeck: (deckId: number) => Promise<void>;
  backHome: () => void;

  loadFields: () => Promise<void>;
  createField: (input: CreateFieldPayload) => Promise<CustomField>;
  updateField: (id: number, payload: UpdateFieldPayload) => Promise<CustomField>;
  reorderFields: (fieldIds: number[]) => Promise<void>;
  deleteField: (id: number) => Promise<void>;

  loadWords: () => Promise<void>;
  searchWords: (query: string) => Promise<void>;
  changeSort: (sort: SortKey) => Promise<void>;
  goToPage: (page: number) => Promise<void>;

  createWord: (input: WordInput) => Promise<CreateWordResult>;
  updateWord: (id: number, input: WordInput) => Promise<Word>;
  deleteWord: (id: number) => Promise<void>;

  importDeck: (format: 'json' | 'csv', content: string) => Promise<ImportResult>;

  checkDuplicate: (spelling: string) => Promise<boolean | null>;
  resetDuplicateHint: () => void;
}

let wordsSeq = 0;
let duplicateSeq = 0;
let toastSeq = 0;

const emptyDeckData = {
  fields: [] as CustomField[],
  fieldsError: null as string | null,
  words: [] as Word[],
  total: 0,
  page: 1,
  query: '',
  sort: 'recent' as SortKey,
  wordsError: null as string | null,
  wordsLoading: false,
  duplicateHint: null as DuplicateHint | null,
};

export const useAppStore = create<AppState>((set, get) => ({
  decks: [],
  decksLoading: false,
  decksError: null,
  currentDeckId: null,
  pageSize: PAGE_SIZE,
  toast: null,
  ...emptyDeckData,

  notify: (message, kind = 'success') => {
    toastSeq += 1;
    set({ toast: { id: toastSeq, message, kind } });
  },

  clearToast: (id) => {
    if (get().toast?.id === id) set({ toast: null });
  },

  loadDecks: async () => {
    set({ decksLoading: true, decksError: null });
    try {
      const decks = await api.listDecks();
      set({ decks });
    } catch (err) {
      set({ decksError: errorMessage(err, '加载词库失败') });
    } finally {
      set({ decksLoading: false });
    }
  },

  createDeck: async (name) => {
    const deck = await api.createDeck(name);
    await get().loadDecks();
    get().notify(`已创建词库“${deck.name}”`);
  },

  renameDeck: async (id, name) => {
    const deck = await api.renameDeck(id, name);
    await get().loadDecks();
    get().notify(`已重命名词库为“${deck.name}”`);
  },

  deleteDeck: async (id) => {
    await api.deleteDeck(id);
    if (get().currentDeckId === id) {
      get().backHome();
    }
    await get().loadDecks();
    get().notify('词库已删除');
  },

  openDeck: async (deckId) => {
    wordsSeq += 1;
    duplicateSeq += 1;
    set({ currentDeckId: deckId, ...emptyDeckData });
    await Promise.all([get().loadFields(), get().loadWords()]);
  },

  backHome: () => {
    wordsSeq += 1;
    duplicateSeq += 1;
    set({ currentDeckId: null, ...emptyDeckData });
  },

  loadFields: async () => {
    const deckId = get().currentDeckId;
    if (!deckId) return;
    set({ fieldsError: null });
    try {
      const fields = await api.listFields(deckId);
      if (get().currentDeckId === deckId) set({ fields });
    } catch (err) {
      if (get().currentDeckId === deckId) {
        set({ fieldsError: errorMessage(err, '加载字段失败') });
      }
    }
  },

  createField: async (input) => {
    const deckId = get().currentDeckId;
    if (!deckId) throw new Error('未选择词库');
    const field = await api.createField(deckId, input);
    await Promise.all([get().loadFields(), get().loadWords()]);
    get().notify(`已新增字段“${field.name}”`);
    return field;
  },

  updateField: async (id, payload) => {
    const field = await api.updateField(id, payload);
    await Promise.all([get().loadFields(), get().loadWords()]);
    get().notify('字段已更新');
    return field;
  },

  reorderFields: async (fieldIds) => {
    const deckId = get().currentDeckId;
    if (!deckId) return;
    const fields = await api.reorderFields(deckId, fieldIds);
    set({ fields });
  },

  deleteField: async (id) => {
    await api.deleteField(id);
    await Promise.all([get().loadFields(), get().loadWords()]);
    get().notify('字段已删除');
  },

  loadWords: async () => {
    const { currentDeckId, query, sort, page } = get();
    if (!currentDeckId) return;
    const seq = ++wordsSeq;
    set({ wordsLoading: true, wordsError: null });
    try {
      const result = await api.listWords(currentDeckId, { q: query.trim(), sort, page });
      if (seq !== wordsSeq || get().currentDeckId !== currentDeckId) return;
      set({
        words: result.items,
        total: result.total,
        page: result.page,
        pageSize: result.pageSize,
      });
    } catch (err) {
      if (seq === wordsSeq && get().currentDeckId === currentDeckId) {
        set({ wordsError: errorMessage(err, '加载单词失败') });
      }
    } finally {
      if (seq === wordsSeq) set({ wordsLoading: false });
    }
  },

  searchWords: async (query) => {
    set({ query, page: 1 });
    await get().loadWords();
  },

  changeSort: async (sort) => {
    set({ sort, page: 1 });
    await get().loadWords();
  },

  goToPage: async (page) => {
    if (page < 1) return;
    set({ page });
    await get().loadWords();
  },

  createWord: async (input) => {
    const deckId = get().currentDeckId;
    if (!deckId) throw new Error('未选择词库');
    const result = await api.createWord(deckId, input);
    await Promise.all([get().loadWords(), get().loadDecks()]);
    get().notify(result.merged ? '已合并到已有单词' : '单词已保存');
    return result;
  },

  updateWord: async (id, input) => {
    const word = await api.updateWord(id, input);
    await Promise.all([get().loadWords(), get().loadDecks()]);
    get().notify('单词已保存');
    return word;
  },

  deleteWord: async (id) => {
    await api.deleteWord(id);
    await get().loadWords();
    const state = get();
    if (state.page > 1 && state.words.length === 0 && state.total > 0) {
      await get().goToPage(Math.max(1, Math.ceil(state.total / state.pageSize)));
    } else if (state.page !== 1 && state.total === 0) {
      await get().goToPage(1);
    }
    await get().loadDecks();
    get().notify('单词已删除');
  },

  importDeck: async (format, content) => {
    const deckId = get().currentDeckId;
    if (!deckId) throw new Error('未选择词库');
    const result = await api.importDeck(deckId, format, content);
    await Promise.all([get().loadDecks(), get().loadFields(), get().loadWords()]);
    get().notify(`导入完成：新建 ${result.created}，合并 ${result.merged}`);
    return result;
  },

  checkDuplicate: async (spelling) => {
    const deckId = get().currentDeckId;
    const key = normalizeKey(spelling);
    if (!deckId || key === '') {
      set({ duplicateHint: null });
      return false;
    }
    const seq = ++duplicateSeq;
    try {
      const result = await api.wordExists(deckId, spelling.trim());
      if (seq === duplicateSeq && get().currentDeckId === deckId) {
        set({ duplicateHint: { spellingKey: key, exists: result.exists } });
        return result.exists;
      }
      return null;
    } catch {
      if (seq === duplicateSeq) {
        set({ duplicateHint: null });
      }
      return null;
    }
  },

  resetDuplicateHint: () => {
    duplicateSeq += 1;
    set({ duplicateHint: null });
  },
}));
