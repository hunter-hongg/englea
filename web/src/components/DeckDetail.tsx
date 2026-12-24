import { useEffect, useState } from 'react';
import { clothVar } from '../cloth';
import { useConfirmAction } from '../hooks/useConfirmAction';
import { useAppStore } from '../store';
import type { SortKey, Word } from '../types';
import { SORT_OPTIONS } from '../constants';
import { getPageItems } from '../utils';
import { btnGhost, btnIcon, btnPrimary, btnSecondary, inputClass } from '../ui';
import { ConfirmDialog } from './ConfirmDialog';
import { ErrorBanner } from './ErrorBanner';
import { FieldDrawer } from './FieldDrawer';
import { ImportExportDialog } from './ImportExportDialog';
import { ArrowLeftIcon, CloseIcon, PlusIcon, SearchIcon } from './Icons';
import { ThemeToggle } from './ThemeToggle';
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
  const searchWords = useAppStore((s) => s.searchWords);
  const changeSort = useAppStore((s) => s.changeSort);
  const goToPage = useAppStore((s) => s.goToPage);
  const loadFields = useAppStore((s) => s.loadFields);
  const loadWords = useAppStore((s) => s.loadWords);
  const deleteWord = useAppStore((s) => s.deleteWord);

  const currentDeck = decks.find((deck) => deck.id === currentDeckId);

  const [searchText, setSearchText] = useState(query);
  const [wordDrawer, setWordDrawer] = useState<{ word: Word | null } | null>(null);
  const [fieldDrawerOpen, setFieldDrawerOpen] = useState(false);
  const [importExportOpen, setImportExportOpen] = useState(false);
  const wordDelete = useConfirmAction<Word>();

  useEffect(() => {
    const timer = setTimeout(() => {
      if (searchText !== query) {
        void searchWords(searchText);
      }
    }, 300);
    return () => clearTimeout(timer);
  }, [searchText, query, searchWords]);

  const clearSearch = () => {
    setSearchText('');
    void searchWords('');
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

  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const pageItems = getPageItems(page, totalPages);
  const hasSearch = query.trim() !== '';

  return (
    <div className="mx-auto max-w-5xl px-4 py-6 sm:px-6 lg:py-10">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <button type="button" className={`${btnGhost} -ml-2`} onClick={backHome}>
          <ArrowLeftIcon />
          返回词库
        </button>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <button type="button" className={btnSecondary} onClick={openFieldDrawer}>
            字段管理
          </button>
          <button
            type="button"
            className={btnSecondary}
            onClick={() => {
              setWordDrawer(null);
              setFieldDrawerOpen(false);
              setImportExportOpen(true);
            }}
          >
            导入导出
          </button>
          <button type="button" className={btnPrimary} onClick={openCreateWord}>
            <PlusIcon />
            新增单词
          </button>
        </div>
      </div>

      <header className="mt-7">
        <span
          aria-hidden="true"
          className="block h-1 w-10 rounded-full"
          style={{ backgroundColor: clothVar(currentDeck?.id ?? 1) }}
        />
        <h1 className="mt-3 break-words font-serif text-3xl font-semibold tracking-tight text-ink sm:text-4xl">
          {currentDeck?.name ?? '词库'}
        </h1>
        <p className="mt-2 text-sm text-muted">
          {currentDeck ? `${currentDeck.wordCount} 个单词` : '正在加载…'}
        </p>
      </header>

      {fieldsError && (
        <ErrorBanner
          message={`字段加载失败：${fieldsError}`}
          onRetry={() => void loadFields()}
        />
      )}

      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center">
        <div className="relative flex-1">
          <SearchIcon className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
          <input
            aria-label="搜索单词"
            className={`${inputClass} pl-9 pr-10`}
            placeholder="搜索拼写、释义、备注或字段值"
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
          />
          {searchText && (
            <button
              type="button"
              aria-label="清空搜索"
              className={`${btnIcon} absolute right-1 top-1/2 h-7 w-7 -translate-y-1/2`}
              onClick={clearSearch}
            >
              <CloseIcon className="h-4 w-4" />
            </button>
          )}
        </div>
        <select
          aria-label="排序方式"
          className={`${inputClass} sm:w-44`}
          value={sort}
          onChange={(e) => void changeSort(e.target.value as SortKey)}
        >
          {SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      {wordsError && (
        <ErrorBanner
          message={`单词加载失败：${wordsError}`}
          onRetry={() => void loadWords()}
        />
      )}

      {wordsLoading && words.length === 0 ? (
        <p className="mt-16 text-center text-sm text-muted">正在加载单词…</p>
      ) : words.length === 0 ? (
        hasSearch ? (
          <section className="mt-8 rounded-xl border border-dashed border-line-strong bg-surface px-6 py-16 text-center">
            <div
              aria-hidden="true"
              className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-brand-soft text-brand-soft-fg"
            >
              <SearchIcon className="h-5 w-5" />
            </div>
            <h2 className="mt-4 font-serif text-2xl font-semibold text-ink">没有匹配的单词</h2>
            <p className="mt-2 text-sm text-muted">
              当前词库中找不到与“{query.trim()}”匹配的内容。
            </p>
            <button type="button" className={`${btnSecondary} mt-6`} onClick={clearSearch}>
              清空搜索
            </button>
          </section>
        ) : (
          <section className="mt-8 rounded-xl border border-dashed border-line-strong bg-surface px-6 py-16 text-center">
            <span aria-hidden="true" className="font-serif text-5xl text-line-strong">
              Aa
            </span>
            <h2 className="mt-4 font-serif text-2xl font-semibold text-ink">
              这个词库还没有单词
            </h2>
            <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-muted">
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
            <p className="mt-4 text-right text-xs text-muted">正在更新列表…</p>
          )}
          <section
            className={`mt-5 overflow-hidden rounded-xl border border-line bg-surface transition-opacity ${wordsLoading ? 'opacity-60' : ''}`}
          >
            {words.map((word) => (
              <WordCard
                key={word.id}
                word={word}
                fields={fields}
                onEdit={openEditWord}
                onDelete={wordDelete.request}
              />
            ))}
          </section>

          <div className="mt-6 flex flex-col items-center justify-between gap-3 border-t border-line pt-4 text-sm text-muted sm:flex-row">
            <span>
              共 {total} 个单词，第 {page} / {totalPages} 页
            </span>
            {totalPages > 1 && (
              <nav className="flex flex-wrap items-center gap-1" aria-label="分页">
                <button
                  type="button"
                  className={`${btnSecondary} px-3 py-1.5`}
                  disabled={page <= 1 || wordsLoading}
                  onClick={() => void goToPage(page - 1)}
                >
                  上一页
                </button>
                {pageItems.map((item, index) =>
                  item === '...' ? (
                    <span key={`ellipsis-${index}`} className="px-2 text-muted">
                      …
                    </span>
                  ) : (
                    <button
                      key={item}
                      type="button"
                      aria-current={item === page ? 'page' : undefined}
                      className={
                        item === page
                          ? 'inline-flex h-8 min-w-8 cursor-pointer items-center justify-center rounded-lg bg-brand px-2 text-sm font-medium text-brand-fg'
                          : 'inline-flex h-8 min-w-8 cursor-pointer items-center justify-center rounded-lg border border-line bg-surface px-2 text-sm text-ink-soft transition-colors hover:bg-surface-2 disabled:opacity-50'
                      }
                      disabled={wordsLoading}
                      onClick={() => {
                        if (item !== page) void goToPage(item);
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
                  onClick={() => void goToPage(page + 1)}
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

      {importExportOpen && currentDeck && (
        <ImportExportDialog
          deckId={currentDeck.id}
          deckName={currentDeck.name}
          onClose={() => setImportExportOpen(false)}
        />
      )}

      {wordDelete.target && (
        <ConfirmDialog
          title="删除单词"
          message={`确定要删除单词“${wordDelete.target.spelling}”吗？\n删除后不可恢复。`}
          confirmText="删除单词"
          loading={wordDelete.loading}
          error={wordDelete.error}
          onConfirm={() =>
            void wordDelete.confirm(async (word) => {
              await deleteWord(word.id);
            }, '删除单词失败')
          }
          onCancel={wordDelete.cancel}
        />
      )}
    </div>
  );
}
