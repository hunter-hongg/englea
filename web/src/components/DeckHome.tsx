import { useEffect, useState, type FormEvent } from 'react';
import { useAppStore } from '../store';
import type { Deck } from '../types';
import { errorMessage, formatDateTime } from '../utils';
import { btnGhost, btnPrimary, btnSecondary, inputClass, labelClass } from '../ui';
import { ConfirmDialog } from './ConfirmDialog';
import { Modal } from './Modal';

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

  const [deleteTarget, setDeleteTarget] = useState<Deck | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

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

  const handleDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    setDeleteError(null);
    try {
      await deleteDeck(deleteTarget.id);
      setDeleteTarget(null);
    } catch (err) {
      setDeleteError(errorMessage(err, '删除失败'));
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:py-12">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight text-slate-900">Englea 英语词库</h1>
          <p className="mt-2 text-sm text-slate-500">
            每个词库互相隔离，按自己的方式记录单词。
          </p>
        </div>
        <button type="button" className={btnPrimary} onClick={() => openForm({ kind: 'create' })}>
          <svg viewBox="0 0 20 20" fill="none" className="h-4 w-4" aria-hidden="true">
            <path d="M10 4v12M4 10h12" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
          </svg>
          新建词库
        </button>
      </header>

      {decksError && (
        <div className="mt-6 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
          <span>{decksError}</span>
          <button type="button" className={btnSecondary} onClick={() => void loadDecks()}>
            重试
          </button>
        </div>
      )}

      {decksLoading && decks.length === 0 ? (
        <p className="mt-12 text-center text-sm text-slate-500">正在加载词库…</p>
      ) : decks.length === 0 ? (
        <section className="mt-10 rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-14 text-center">
          <h2 className="text-lg font-semibold text-slate-900">还没有词库</h2>
          <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-slate-500">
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
              className="flex flex-col rounded-2xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-indigo-300 hover:shadow-md"
            >
              <button
                type="button"
                className="group min-w-0 flex-1 text-left"
                onClick={() => void openDeck(deck.id)}
              >
                <h2 className="truncate text-lg font-semibold text-slate-900 group-hover:text-indigo-700">
                  {deck.name}
                </h2>
                <p className="mt-2 text-sm text-slate-500">{deck.wordCount} 个单词</p>
                <p className="mt-1 text-xs text-slate-400">创建于 {formatDateTime(deck.createdAt)}</p>
              </button>
              <div className="mt-4 flex items-center justify-between gap-2 border-t border-slate-100 pt-3">
                <button
                  type="button"
                  className={btnGhost}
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
                    className={`${btnGhost} text-red-600 hover:bg-red-50 hover:text-red-700`}
                    onClick={() => {
                      setDeleteTarget(deck);
                      setDeleteError(null);
                    }}
                  >
                    删除
                  </button>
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
              <div className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{formError}</div>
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

      {deleteTarget && (
        <ConfirmDialog
          title="删除词库"
          message={`确定要删除词库“${deleteTarget.name}”吗？\n将同时删除其中的 ${deleteTarget.wordCount} 个单词，此操作不可恢复。`}
          confirmText="删除词库"
          loading={deleting}
          error={deleteError}
          onConfirm={() => void handleDelete()}
          onCancel={() => {
            if (!deleting) setDeleteTarget(null);
          }}
        />
      )}
    </div>
  );
}
