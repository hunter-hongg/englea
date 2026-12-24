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
  WordPage,
} from './types';

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {};
  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json';
  }
  if (options.headers) {
    Object.assign(headers, options.headers as Record<string, string>);
  }

  let response: Response;
  try {
    response = await fetch(path, { ...options, headers });
  } catch {
    throw new ApiError('无法连接服务器，请确认后端已启动', 0);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const text = await response.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!response.ok) {
    let message = '请求失败';
    if (data && typeof data === 'object' && 'error' in data) {
      const err = (data as { error?: unknown }).error;
      if (typeof err === 'string' && err) message = err;
    }
    throw new ApiError(message, response.status);
  }

  return data as T;
}

export const api = {
  listDecks: (): Promise<Deck[]> => request<Deck[]>('/api/decks'),

  createDeck: (name: string): Promise<Deck> =>
    request<Deck>('/api/decks', { method: 'POST', body: JSON.stringify({ name }) }),

  renameDeck: (id: number, name: string): Promise<Deck> =>
    request<Deck>(`/api/decks/${id}`, { method: 'PATCH', body: JSON.stringify({ name }) }),

  deleteDeck: (id: number): Promise<void> =>
    request<void>(`/api/decks/${id}`, { method: 'DELETE' }),

  listFields: (deckId: number): Promise<CustomField[]> =>
    request<CustomField[]>(`/api/decks/${deckId}/custom-fields`),

  createField: (deckId: number, input: CreateFieldPayload): Promise<CustomField> =>
    request<CustomField>(`/api/decks/${deckId}/custom-fields`, {
      method: 'POST',
      body: JSON.stringify(input),
    }),

  updateField: (id: number, payload: UpdateFieldPayload): Promise<CustomField> =>
    request<CustomField>(`/api/custom-fields/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  reorderFields: (deckId: number, fieldIds: number[]): Promise<CustomField[]> =>
    request<CustomField[]>(`/api/decks/${deckId}/custom-fields/order`, {
      method: 'PUT',
      body: JSON.stringify({ fieldIds }),
    }),

  deleteField: (id: number): Promise<void> =>
    request<void>(`/api/custom-fields/${id}`, { method: 'DELETE' }),

  listWords: (
    deckId: number,
    params: { q?: string; sort?: SortKey; page?: number },
  ): Promise<WordPage> => {
    const qs = new URLSearchParams();
    if (params.q) qs.set('q', params.q);
    if (params.sort) qs.set('sort', params.sort);
    if (params.page) qs.set('page', String(params.page));
    const suffix = qs.toString();
    return request<WordPage>(`/api/decks/${deckId}/words${suffix ? `?${suffix}` : ''}`);
  },

  wordExists: (deckId: number, spelling: string): Promise<{ exists: boolean }> =>
    request<{ exists: boolean }>(
      `/api/decks/${deckId}/words/exists?spelling=${encodeURIComponent(spelling)}`,
    ),

  createWord: (deckId: number, input: WordInput): Promise<CreateWordResult> =>
    request<CreateWordResult>(`/api/decks/${deckId}/words`, {
      method: 'POST',
      body: JSON.stringify(input),
    }),

  updateWord: (id: number, input: WordInput): Promise<Word> =>
    request<Word>(`/api/words/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),

  deleteWord: (id: number): Promise<void> =>
    request<void>(`/api/words/${id}`, { method: 'DELETE' }),

  importDeck: (deckId: number, format: 'json' | 'csv', content: string): Promise<ImportResult> =>
    request<ImportResult>(`/api/decks/${deckId}/import`, {
      method: 'POST',
      body: JSON.stringify({ format, content }),
    }),
};

// Downloads are plain browser navigations, so the server's attachment header
// names the file.
export function exportDeckUrl(deckId: number, format: 'json' | 'csv'): string {
  return `/api/decks/${deckId}/export?format=${format}`;
}
