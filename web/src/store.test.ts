import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useAppStore } from './store';
import type { Word, WordInput, WordPage } from './types';

const initialActions = useAppStore.getState();

function jsonResponse(data: unknown, status = 200): Response {
  return new Response(data === undefined ? null : JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function resetStore() {
  useAppStore.setState({
    ...initialActions,
    decks: [],
    decksLoading: false,
    decksError: null,
    currentDeckId: null,
    fields: [],
    fieldsError: null,
    words: [],
    total: 0,
    page: 1,
    pageSize: 50,
    query: '',
    sort: 'recent',
    wordsLoading: false,
    wordsError: null,
    duplicateHint: null,
    toast: null,
  });
}

function makeWord(overrides: Partial<Word> = {}): Word {
  return {
    id: 1,
    deckId: 1,
    spelling: 'run',
    senses: [{ pos: 'v.', definition: '跑' }],
    notes: [],
    customFieldValues: [],
    createdAt: '2026-12-17T00:00:00.000000Z',
    updatedAt: '2026-12-17T00:00:00.000000Z',
    ...overrides,
  };
}

function makePage(items: Word[], total: number, page: number): WordPage {
  return { items, total, page, pageSize: 50 };
}

function parseRequest(input: RequestInfo | URL, init?: RequestInit) {
  const url = new URL(String(input), 'http://localhost');
  return { url, method: init?.method ?? 'GET' };
}

beforeEach(() => {
  resetStore();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('word list query actions', () => {
  it('resets to page 1 when changing sort or query and sends the current filters', async () => {
    useAppStore.setState({
      currentDeckId: 1,
      page: 3,
      query: '',
      sort: 'recent',
      total: 120,
      words: [makeWord()],
    });

    const calls: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const { url } = parseRequest(input);
        calls.push(url.search);
        const page = Number(url.searchParams.get('page') ?? '1');
        return jsonResponse(makePage([makeWord()], 0, page));
      }),
    );

    await useAppStore.getState().changeSort('spelling_asc');
    expect(useAppStore.getState().sort).toBe('spelling_asc');
    expect(useAppStore.getState().page).toBe(1);
    let params = new URLSearchParams(calls[calls.length - 1]);
    expect(params.get('sort')).toBe('spelling_asc');
    expect(params.get('page')).toBe('1');

    useAppStore.setState({ page: 4 });
    await useAppStore.getState().searchWords('  run ');
    expect(useAppStore.getState().query).toBe('  run ');
    expect(useAppStore.getState().page).toBe(1);
    params = new URLSearchParams(calls[calls.length - 1]);
    expect(params.get('q')).toBe('run');
    expect(params.get('sort')).toBe('spelling_asc');
    expect(params.get('page')).toBe('1');
  });

  it('ignores stale list responses from earlier requests', async () => {
    useAppStore.setState({ currentDeckId: 1 });
    const resolvers: Array<(res: Response) => void> = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(
        () =>
          new Promise<Response>((resolve) => {
            resolvers.push(resolve);
          }),
      ),
    );

    const first = useAppStore.getState().searchWords('run');
    const second = useAppStore.getState().searchWords('walk');

    resolvers[1](jsonResponse(makePage([makeWord({ id: 2, spelling: 'walk' })], 1, 1)));
    await second;
    expect(useAppStore.getState().words.map((w) => w.spelling)).toEqual(['walk']);

    resolvers[0](jsonResponse(makePage([makeWord({ id: 1, spelling: 'run' })], 1, 1)));
    await first;
    expect(useAppStore.getState().words.map((w) => w.spelling)).toEqual(['walk']);
    expect(useAppStore.getState().wordsLoading).toBe(false);
  });
});

describe('deleteWord page clamping', () => {
  it('moves back to the last valid page when the current page becomes empty', async () => {
    useAppStore.setState({
      currentDeckId: 1,
      page: 2,
      pageSize: 50,
      total: 51,
      words: [makeWord({ id: 51, spelling: 'last' })],
      query: '',
      sort: 'spelling_asc',
    });

    const requestedPages: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const { url, method } = parseRequest(input, init);
        if (url.pathname === '/api/words/51' && method === 'DELETE') {
          return new Response(null, { status: 204 });
        }
        if (url.pathname === '/api/decks/1/words') {
          const page = url.searchParams.get('page') ?? '1';
          requestedPages.push(page);
          if (page === '2') {
            return jsonResponse(makePage([], 50, 2));
          }
          return jsonResponse(makePage([makeWord({ id: 50 })], 50, 1));
        }
        if (url.pathname === '/api/decks') {
          return jsonResponse([
            { id: 1, name: 'Core', wordCount: 50, createdAt: '2026-12-17T00:00:00.000000Z' },
          ]);
        }
        throw new Error(`unexpected request ${method} ${url.pathname}`);
      }),
    );

    await useAppStore.getState().deleteWord(51);
    const state = useAppStore.getState();
    expect(requestedPages).toEqual(['2', '1']);
    expect(state.page).toBe(1);
    expect(state.total).toBe(50);
    expect(state.words.map((w) => w.id)).toEqual([50]);
    expect(state.toast?.message).toBe('单词已删除');
  });

  it('returns to page 1 when the last filtered word is deleted', async () => {
    useAppStore.setState({
      currentDeckId: 1,
      page: 2,
      total: 1,
      query: 'rare',
      words: [makeWord({ id: 9 })],
    });
    const requestedPages: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const { url, method } = parseRequest(input, init);
        if (method === 'DELETE') return new Response(null, { status: 204 });
        if (url.pathname === '/api/decks/1/words') {
          const page = url.searchParams.get('page') ?? '1';
          requestedPages.push(page);
          if (page === '2') return jsonResponse(makePage([], 0, 2));
          return jsonResponse(makePage([], 0, 1));
        }
        if (url.pathname === '/api/decks') return jsonResponse([]);
        throw new Error(`unexpected request ${method} ${url.pathname}`);
      }),
    );

    await useAppStore.getState().deleteWord(9);
    expect(requestedPages).toEqual(['2', '1']);
    expect(useAppStore.getState().page).toBe(1);
  });
});

describe('createWord merge feedback', () => {
  it('notifies distinctly for merged and newly created words', async () => {
    useAppStore.setState({ currentDeckId: 1 });
    let merged = true;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const { url, method } = parseRequest(input, init);
        if (url.pathname === '/api/decks/1/words' && method === 'POST') {
          return jsonResponse({ word: makeWord(), merged }, merged ? 200 : 201);
        }
        if (url.pathname === '/api/decks/1/words' && method === 'GET') {
          return jsonResponse(makePage([makeWord()], 1, 1));
        }
        if (url.pathname === '/api/decks') {
          return jsonResponse([
            { id: 1, name: 'Core', wordCount: 1, createdAt: '2026-12-17T00:00:00.000000Z' },
          ]);
        }
        throw new Error(`unexpected request ${method} ${url.pathname}`);
      }),
    );

    const input: WordInput = {
      spelling: 'run',
      senses: [{ pos: 'v.', definition: '跑' }],
      notes: [],
      customFieldValues: [],
    };
    const first = await useAppStore.getState().createWord(input);
    expect(first.merged).toBe(true);
    expect(useAppStore.getState().toast?.message).toBe('已合并到已有单词');

    merged = false;
    const second = await useAppStore.getState().createWord(input);
    expect(second.merged).toBe(false);
    expect(useAppStore.getState().toast?.message).toBe('单词已保存');
    expect(useAppStore.getState().words).toHaveLength(1);
  });
});

describe('duplicate spelling check', () => {
  it('tracks duplicate hint by normalized spelling and clears on empty input', async () => {
    useAppStore.setState({ currentDeckId: 1 });
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const { url } = parseRequest(input);
      expect(url.pathname).toBe('/api/decks/1/words/exists');
      return jsonResponse({ exists: url.searchParams.get('spelling')?.trim().toLowerCase() === 'run' });
    });
    vi.stubGlobal('fetch', fetchMock);

    const found = await useAppStore.getState().checkDuplicate('  RUN  ');
    expect(found).toBe(true);
    expect(useAppStore.getState().duplicateHint).toEqual({ spellingKey: 'run', exists: true });

    const cleared = await useAppStore.getState().checkDuplicate('   ');
    expect(cleared).toBe(false);
    expect(useAppStore.getState().duplicateHint).toBeNull();

    await useAppStore.getState().checkDuplicate('walk');
    expect(useAppStore.getState().duplicateHint).toEqual({ spellingKey: 'walk', exists: false });
  });

  it('ignores stale check responses', async () => {
    useAppStore.setState({ currentDeckId: 1 });
    const resolvers: Array<(res: Response) => void> = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(
        () =>
          new Promise<Response>((resolve) => {
            resolvers.push(resolve);
          }),
      ),
    );

    const first = useAppStore.getState().checkDuplicate('run');
    const second = useAppStore.getState().checkDuplicate('walk');

    resolvers[1](jsonResponse({ exists: false }));
    await second;
    resolvers[0](jsonResponse({ exists: true }));
    await first;

    expect(useAppStore.getState().duplicateHint).toEqual({ spellingKey: 'walk', exists: false });
  });

  it('reports lookup failures as unknown and resets the hint', async () => {
    useAppStore.setState({
      currentDeckId: 1,
      duplicateHint: { spellingKey: 'run', exists: true },
    });
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('offline');
      }),
    );
    const result = await useAppStore.getState().checkDuplicate('run');
    expect(result).toBeNull();
    expect(useAppStore.getState().duplicateHint).toBeNull();
  });
});

describe('importDeck', () => {
  it('reports the counts and reloads deck data', async () => {
    useAppStore.setState({ currentDeckId: 1, words: [], total: 0, fields: [] });
    const requested: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const { url, method } = parseRequest(input, init);
        requested.push(`${method} ${url.pathname}`);
        if (url.pathname === '/api/decks/1/import') {
          expect(JSON.parse(String(init?.body))).toEqual({ format: 'csv', content: 'x' });
          return jsonResponse({ created: 2, merged: 1 });
        }
        if (url.pathname === '/api/decks/1/words') {
          return jsonResponse(makePage([makeWord({ id: 2, spelling: 'new' })], 2, 1));
        }
        if (url.pathname === '/api/decks/1/custom-fields') {
          return jsonResponse([{ id: 3, deckId: 1, name: '等级', type: 'text', required: false, position: 0, options: [] }]);
        }
        if (url.pathname === '/api/decks') {
          return jsonResponse([
            { id: 1, name: 'Core', wordCount: 2, createdAt: '2026-12-17T00:00:00.000000Z' },
          ]);
        }
        throw new Error(`unexpected request ${method} ${url.pathname}`);
      }),
    );

    const result = await useAppStore.getState().importDeck('csv', 'x');
    const state = useAppStore.getState();
    expect(result).toEqual({ created: 2, merged: 1 });
    expect(requested).toContain('GET /api/decks/1/custom-fields');
    expect(state.words.map((w) => w.id)).toEqual([2]);
    expect(state.toast?.message).toBe('导入完成：新建 2，合并 1');
  });

  it('keeps state untouched when the import fails', async () => {
    useAppStore.setState({ currentDeckId: 1, words: [makeWord({ id: 9 })], total: 1 });
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => jsonResponse({ error: '第 3 行：释义不能为空' }, 400)),
    );

    await expect(useAppStore.getState().importDeck('csv', 'x')).rejects.toThrow('第 3 行');
    const state = useAppStore.getState();
    expect(state.words.map((w) => w.id)).toEqual([9]);
    expect(state.toast).toBeNull();
  });
});
