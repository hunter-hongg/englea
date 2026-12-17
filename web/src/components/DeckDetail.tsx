import { useEffect, useState } from 'react';
import { useAppStore } from '../store';
import type { SortKey, Word } from '../types';
import { SORT_OPTIONS } from '../constants';
import { errorMessage, getPageItems } from '../utils';
import { btnGhost, btnPrimary, btnSecondary, inputClass } from '../ui';
import { ConfirmDialog } from './ConfirmDialog';
import { FieldDrawer } from './FieldDrawer';
import { WordCard } from './WordCard';
import { WordDrawer } from './WordDrawer';

export function DeckDetail() {
  const currentDeckId = useAppStore((s) => s.currentDeckId);
  const decks = useAppStore((s) => s.decks);
  const fields = useAppStore((s) => s.fields);
  const fieldsError = useAppStore((s) => s.fieldsError);
  const words = useAppStore((s) => s.words);
  const total = useAppStore((s) => s.total);
  const page = useAppStore((s) => s.page);
  const pageSize = useAppStore((s) => s.pageSize);
  const query = useAppStore((s) => s.query);
  const sort = useAppStore((s) => s.sort);
  const wordsLoading = useAppStore((s) => s.wordsLoading);
  const wordsError = useAppStore((s) => s.wordsError);

  const backHome = useAppStore((s) => s.backHome);
  const setQuery = useAppStore((s) => s.setQuery);
  const setSort = useAppStore((s) => s.setSort);
  const setPage = useAppStore((s) => s.setPage);
  const loadFields = useAppStore((s) => s.loadFields);
  const loadWords = useAppStore((s) => s.loadWords);
  const deleteWord = useAppStore((s) => s.deleteWord);

  const currentDeck = decks.find((deck) => deck.id === currentDeckId);

  const [searchText, setSearchText] = useState(query);
  const [wordDrawer, setWordDrawer] = useState<{ word: Word | null } | null>(null);
  const [fieldDrawerOpen, setFieldDrawerOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<Word | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    const timer = setTimeout(() => {
      if (searchText !== query) {
        void setQuery(searchText);
      }
    }, 300);
    return () => clearTimeout(timer);
  }, [searchText, query, setQuery]);

  const clearSearch = () => {
    setSearchText('');
    void setQuery('');
  };

  const openCreateWord = () => {
    setFieldDrawerOpen(false);
    setWordDrawer({ word: null });
  };

  const openEditWord = (word: Word) => {
    setFieldDrawerOpen(false);
    setWordDrawer({ word });
  };

  const openFieldDrawer = () => {
    setWordDrawer(null);
    setFieldDrawerOpen(true);
  };

  const handleDeleteWord = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    setDeleteError(null);
    try {
      await deleteWord(deleteTarget.id);
      setDeleteTarget(null);
    } catch (err) {
      setDeleteError(errorMessage(err, '删除单词失败'));
    } finally {
      setDeleting(false);
    }
  };

  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const pageItems = getPageItems(page, totalPages);
  const hasSearch = query.trim() !== '';

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:py-10">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <button type="button" className={btnGhost} onClick={backHome}>
          ← 返回词库
        </button>
        <div className="flex items-center gap-2">
          <button type="button" className={btnSecondary} onClick={openFieldDrawer}>
            字段管理
          </button>
          <button type="button" className={btnPrimary} onClick={openCreateWord}>
            <svg viewBox="0 0 20 20" fill="none" className="h-4 w-4" aria-hidden="true">
              <path d="M10 4v12M4 10h12" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
            </svg>
            新增单词
          </button>
        </div>
      </div>

      <header className="mt-4">
        <h1 className="break-words text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
          {currentDeck?.name ?? '词库'}
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          {currentDeck ? `${currentDeck.wordCount} 个单词` : '正在加载…'}
        </p>
      </header>

      {fieldsError && (
        <div className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
          <span>字段加载失败：{fieldsError}</span>
          <button type="button" className={btnSecondary} onClick={() => void loadFields()}>
            重试
          </button>
        </div>
      )}

      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center">
        <div className="relative flex-1">
          <input
            aria-label="搜索单词"
            className={`${inputClass} pr-10`}
            placeholder="搜索拼写、释义、备注或字段值"
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
          />
          {searchText && (
            <button
              type="button"
              aria-label="清空搜索"
              className="absolute right-2 top-1/2 -translate-y-1/2 rounded p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600"
              onClick={clearSearch}
            >
              ×
            </button>
          )}
        </div>
        <select
          aria-label="排序方式"
          className={`${inputClass} sm:w-40`}
          value={sort}
          onChange={(e) => void setSort(e.target.value as SortKey)}
        >
          {SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      {wordsError && (
        <div className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
          <span>单词加载失败：{wordsError}</span>
          <button type="button" className={btnSecondary} onClick={() => void loadWords()}>
            重试
          </button>
        </div>
      )}

      {wordsLoading && words.length === 0 ? (
        <p className="mt-12 text-center text-sm text-slate-500">正在加载单词…</p>
      ) : words.length === 0 ? (
        hasSearch ? (
          <section className="mt-10 rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-14 text-center">
            <h2 className="text-lg font-semibold text-slate-900">没有匹配的单词</h2>
            <p className="mt-2 text-sm text-slate-500">当前词库中找不到与“{query.trim()}”匹配的内容。</p>
            <button type="button" className={`${btnSecondary} mt-5`} onClick={clearSearch}>
              清空搜索
            </button>
          </section>
        ) : (
          <section className="mt-10 rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-14 text-center">
            <h2 className="text-lg font-semibold text-slate-900">这个词库还没有单词</h2>
            <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-slate-500">
              添加第一个单词，记录拼写、词性、释义和备注。
            </p>
            <button type="button" className={`${btnPrimary} mt-6`} onClick={openCreateWord}>
              新增单词
            </button>
          </section>
        )
      ) : (
        <>
          {wordsLoading && (
            <p className="mt-3 text-right text-xs text-slate-400">正在更新列表…</p>
          )}
          <section className={`mt-4 space-y-4 ${wordsLoading ? 'opacity-60' : ''}`}>
            {words.map((word) => (
              <WordCard
                key={word.id}
                word={word}
                fields={fields}
                onEdit={openEditWord}
                onDelete={(target) => {
                  setDeleteTarget(target);
                  setDeleteError(null);
                }}
              />
            ))}
          </section>

          <div className="mt-6 flex flex-col items-center justify-between gap-3 border-t border-slate-200 pt-4 text-sm text-slate-600 sm:flex-row">
            <span>
              共 {total} 个单词 · 第 {page} / {totalPages} 页
            </span>
            {totalPages > 1 && (
              <nav className="flex flex-wrap items-center gap-1" aria-label="分页">
                <button
                  type="button"
                  className={`${btnSecondary} px-3 py-1.5`}
                  disabled={page <= 1 || wordsLoading}
                  onClick={() => void setPage(page - 1)}
                >
                  上一页
                </button>
                {pageItems.map((item, index) =>
                  item === '...' ? (
                    <span key={`ellipsis-${index}`} className="px-2 text-slate-400">
                      …
                    </span>
                  ) : (
                    <button
                      key={item}
                      type="button"
                      aria-current={item === page ? 'page' : undefined}
                      className={
                        item === page
                          ? 'inline-flex h-8 min-w-8 items-center justify-center rounded-lg bg-indigo-600 px-2 text-sm font-medium text-white'
                          : 'inline-flex h-8 min-w-8 items-center justify-center rounded-lg border border-slate-200 bg-white px-2 text-sm text-slate-600 transition hover:bg-slate-50 disabled:opacity-50'
                      }
                      disabled={wordsLoading}
                      onClick={() => {
                        if (item !== page) void setPage(item);
                      }}
                    >
                      {item}
                    </button>
                  ),
                )}
                <button
                  type="button"
                  className={`${btnSecondary} px-3 py-1.5`}
                  disabled={page >= totalPages || wordsLoading}
                  onClick={() => void setPage(page + 1)}
                >
                  下一页
                </button>
              </nav>
            )}
          </div>
        </>
      )}

      {wordDrawer && (
        <WordDrawer
          key={wordDrawer.word?.id ?? 'new'}
          fields={fields}
          word={wordDrawer.word}
          onClose={() => setWordDrawer(null)}
        />
      )}

      {fieldDrawerOpen && (
        <FieldDrawer fields={fields} onClose={() => setFieldDrawerOpen(false)} />
      )}

      {deleteTarget && (
        <ConfirmDialog
          title="删除单词"
          message={`确定要删除单词“${deleteTarget.spelling}”吗？\n删除后不可恢复。`}
          confirmText="删除单词"
          loading={deleting}
          error={deleteError}
          onConfirm={() => void handleDeleteWord()}
          onCancel={() => {
            if (!deleting) setDeleteTarget(null);
          }}
        />
      )}
    </div>
  );
}
