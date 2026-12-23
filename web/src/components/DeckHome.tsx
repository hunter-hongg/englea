import { useEffect, useState, type FormEvent } from 'react';
import { clothVar } from '../cloth';
import { useConfirmAction } from '../hooks/useConfirmAction';
import { useAppStore } from '../store';
import type { Deck } from '../types';
import { errorMessage, formatDateTime } from '../utils';
import { btnGhost, btnGhostDanger, btnPrimary, btnSecondary, inputClass, labelClass } from '../ui';
import { ConfirmDialog } from './ConfirmDialog';
import { ErrorBanner } from './ErrorBanner';
import { PlusIcon } from './Icons';
import { Modal } from './Modal';
import { ThemeToggle } from './ThemeToggle';

type FormMode = { kind: 'create' } | { kind: 'rename'; deck: Deck };

export function DeckHome() {
  const decks = useAppStore((s) => s.decks);
  const decksLoading = useAppStore((s) => s.decksLoading);
  const decksError = useAppStore((s) => s.decksError);
  const loadDecks = useAppStore((s) => s.loadDecks);
  const createDeck = useAppStore((s) => s.createDeck);
  const renameDeck = useAppStore((s) => s.renameDeck);
  const deleteDeck = useAppStore((s) => s.deleteDeck);
  const openDeck = useAppStore((s) => s.openDeck);

  const [formMode, setFormMode] = useState<FormMode | null>(null);
  const [name, setName] = useState('');
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const deckDelete = useConfirmAction<Deck>();

  useEffect(() => {
    void loadDecks();
  }, [loadDecks]);

  const openForm = (mode: FormMode) => {
    setFormMode(mode);
    setName(mode.kind === 'create' ? '' : mode.deck.name);
    setFormError(null);
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    if (!formMode) return;
    setSubmitting(true);
    setFormError(null);
    try {
      if (formMode.kind === 'create') {
        await createDeck(name);
      } else {
        await renameDeck(formMode.deck.id, name);
      }
      setFormMode(null);
    } catch (err) {
      setFormError(errorMessage(err, '保存失败'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:py-14">
      <header className="flex flex-col gap-6 border-b border-line pb-7 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex items-start gap-4">
          <span
            aria-hidden="true"
            className="hidden h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-brand-soft font-serif text-2xl font-semibold leading-none text-brand-soft-fg sm:flex"
          >
            E
          </span>
          <div>
            <h1 className="font-serif text-4xl font-semibold tracking-tight text-ink sm:text-5xl">
              Englea
            </h1>
            <p className="mt-1.5 text-sm leading-6 text-muted">
              英语词库。每个词库互相隔离，按自己的方式记录单词。
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <button
            type="button"
            className={btnPrimary}
            onClick={() => openForm({ kind: 'create' })}
          >
            <PlusIcon />
            新建词库
          </button>
        </div>
      </header>

      {decksError && (
        <ErrorBanner
          className="mt-6"
          message={decksError}
          onRetry={() => void loadDecks()}
        />
      )}

      {decksLoading && decks.length === 0 ? (
        <p className="mt-16 text-center text-sm text-muted">正在加载词库…</p>
      ) : decks.length === 0 ? (
        <section className="mt-8 rounded-xl border border-dashed border-line-strong bg-surface px-6 py-16 text-center">
          <span aria-hidden="true" className="font-serif text-5xl text-line-strong">
            Aa
          </span>
          <h2 className="mt-4 font-serif text-2xl font-semibold text-ink">还没有词库</h2>
          <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-muted">
            创建第一个词库，开始记录你的英语单词。每个词库都有独立的单词和自定义字段。
          </p>
          <button
            type="button"
            className={`${btnPrimary} mt-6`}
            onClick={() => openForm({ kind: 'create' })}
          >
            新建词库
          </button>
        </section>
      ) : (
        <section className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {decks.map((deck) => (
            <article
              key={deck.id}
              className="group flex flex-col overflow-hidden rounded-xl border border-line bg-surface transition-colors hover:border-line-strong"
            >
              <span
                aria-hidden="true"
                className="block h-1.5 w-full"
                style={{ backgroundColor: clothVar(deck.id) }}
              />
              <div className="flex flex-1 flex-col p-5">
                <button
                  type="button"
                  className="min-w-0 flex-1 cursor-pointer text-left"
                  onClick={() => void openDeck(deck.id)}
                >
                  <h2 className="truncate font-serif text-2xl font-semibold text-ink transition-colors group-hover:text-brand-text">
                    {deck.name}
                  </h2>
                  <p className="mt-4 font-serif text-3xl text-ink">
                    {deck.wordCount}
                    <span className="ml-1.5 font-sans text-xs font-medium text-muted">个单词</span>
                  </p>
                  <p className="mt-1 text-xs text-muted">创建于 {formatDateTime(deck.createdAt)}</p>
                </button>
                <div className="mt-5 flex items-center justify-between gap-2 border-t border-line pt-3">
                  <button
                    type="button"
                    className={`${btnGhost} -ml-2 text-brand-text hover:bg-brand-soft hover:text-brand-hover-text`}
                    onClick={() => void openDeck(deck.id)}
                  >
                    进入词库
                  </button>
                  <div className="flex items-center gap-1">
                    <button
                      type="button"
                      className={btnGhost}
                      onClick={() => openForm({ kind: 'rename', deck })}
                    >
                      重命名
                    </button>
                    <button
                      type="button"
                      className={btnGhostDanger}
                      onClick={() => deckDelete.request(deck)}
                    >
                      删除
                    </button>
                  </div>
                </div>
              </div>
            </article>
          ))}
        </section>
      )}

      {formMode && (
        <Modal
          title={formMode.kind === 'create' ? '新建词库' : '重命名词库'}
          onClose={() => {
            if (!submitting) setFormMode(null);
          }}
        >
          <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
            <div>
              <label htmlFor="deck-name" className={labelClass}>
                词库名称
              </label>
              <input
                id="deck-name"
                autoFocus
                className={`${inputClass} mt-1.5`}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如：四级词汇、雅思阅读"
                maxLength={80}
              />
            </div>
            {formError && (
              <div className="rounded-lg border border-danger-border bg-danger-bg px-3 py-2 text-sm text-danger-text">
                {formError}
              </div>
            )}
            <div className="flex justify-end gap-3 pt-1">
              <button
                type="button"
                className={btnSecondary}
                onClick={() => setFormMode(null)}
                disabled={submitting}
              >
                取消
              </button>
              <button type="submit" className={btnPrimary} disabled={submitting}>
                {submitting ? '保存中…' : formMode.kind === 'create' ? '创建' : '保存'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {deckDelete.target && (
        <ConfirmDialog
          title="删除词库"
          message={`确定要删除词库“${deckDelete.target.name}”吗？\n将同时删除其中的 ${deckDelete.target.wordCount} 个单词，此操作不可恢复。`}
          confirmText="删除词库"
          loading={deckDelete.loading}
          error={deckDelete.error}
          onConfirm={() =>
            void deckDelete.confirm(async (deck) => {
              await deleteDeck(deck.id);
            }, '删除失败')
          }
          onCancel={deckDelete.cancel}
        />
      )}
    </div>
  );
}
