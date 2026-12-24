import { afterEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError, exportDeckUrl } from './api';

function stubFetch(impl: (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>) {
  const mock = vi.fn(impl);
  vi.stubGlobal('fetch', mock);
  return mock;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('api client', () => {
  it('parses successful JSON responses and sends JSON bodies', async () => {
    const fetchMock = stubFetch(async () =>
      new Response(JSON.stringify({ id: 1, name: '四级', wordCount: 0, createdAt: 'now' }), {
        status: 201,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    const deck = await api.createDeck('四级');
    expect(deck.name).toBe('四级');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/decks');
    expect(init?.method).toBe('POST');
    expect(init?.headers).toMatchObject({ 'Content-Type': 'application/json' });
    expect(init?.body).toBe(JSON.stringify({ name: '四级' }));
  });

  it('handles 204 responses without a body', async () => {
    stubFetch(async () => new Response(null, { status: 204 }));
    await expect(api.deleteDeck(3)).resolves.toBeUndefined();
  });

  it('throws ApiError with the Chinese server message', async () => {
    stubFetch(
      async () =>
        new Response(JSON.stringify({ error: '词库名称已存在' }), {
          status: 409,
          headers: { 'Content-Type': 'application/json' },
        }),
    );
    await expect(api.createDeck('重复')).rejects.toMatchObject({
      name: 'ApiError',
      status: 409,
      message: '词库名称已存在',
    });
  });

  it('reports connection failures as ApiError', async () => {
    stubFetch(async () => {
      throw new TypeError('Failed to fetch');
    });
    let caught: unknown;
    try {
      await api.listDecks();
    } catch (err) {
      caught = err;
    }
    expect(caught).toBeInstanceOf(ApiError);
    expect((caught as ApiError).status).toBe(0);
    expect((caught as ApiError).message).toContain('无法连接服务器');
  });

  it('encodes search, sort, page and spelling into query strings', async () => {
    const fetchMock = stubFetch(async () =>
      new Response(JSON.stringify({ items: [], total: 0, page: 1, pageSize: 50 }), {
        status: 200,
      }),
    );
    await api.listWords(7, { q: '跑 步', sort: 'spelling_asc', page: 2 });
    await api.wordExists(7, ' a+b ');

    const firstUrl = String(fetchMock.mock.calls[0][0]);
    expect(firstUrl.startsWith('/api/decks/7/words?')).toBe(true);
    const params = new URL(firstUrl, 'http://localhost').searchParams;
    expect(params.get('q')).toBe('跑 步');
    expect(params.get('sort')).toBe('spelling_asc');
    expect(params.get('page')).toBe('2');

    const secondUrl = String(fetchMock.mock.calls[1][0]);
    expect(secondUrl).toBe('/api/decks/7/words/exists?spelling=%20a%2Bb%20');
  });

  it('posts import payloads and builds export URLs', async () => {
    const fetchMock = stubFetch(async () =>
      new Response(JSON.stringify({ created: 2, merged: 1 }), { status: 200 }),
    );
    const result = await api.importDeck(7, 'csv', '拼写,词性,释义');

    expect(result).toEqual({ created: 2, merged: 1 });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/decks/7/import');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual({ format: 'csv', content: '拼写,词性,释义' });
    expect(exportDeckUrl(7, 'json')).toBe('/api/decks/7/export?format=json');
  });
});
