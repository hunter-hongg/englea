import type { CustomField, Word } from '../types';
import { btnGhostDanger } from '../ui';
import { getFieldDisplayValue } from '../utils';

interface WordCardProps {
  word: Word;
  fields: CustomField[];
  onEdit: (word: Word) => void;
  onDelete: (word: Word) => void;
}

export function WordCard({ word, fields, onEdit, onDelete }: WordCardProps) {
  const customEntries = fields
    .map((field) => ({ field, value: getFieldDisplayValue(word, field) }))
    .filter((entry) => entry.value !== '');
  const initial = word.spelling.trim().charAt(0).toUpperCase() || 'A';

  return (
    <article
      role="button"
      tabIndex={0}
      onClick={() => onEdit(word)}
      onKeyDown={(event) => {
        if (event.target !== event.currentTarget) return;
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault();
          onEdit(word);
        }
      }}
      className="group cursor-pointer border-b border-line px-4 py-5 transition-colors last:border-b-0 hover:bg-surface-2/60 focus-visible:-outline-offset-2 focus-visible:bg-surface-2/60 sm:px-6"
    >
      <div className="flex items-start gap-4">
        <span
          aria-hidden="true"
          className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-brand-soft font-serif text-xl font-semibold leading-none text-brand-soft-fg"
        >
          {initial}
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex items-start justify-between gap-3">
            <h3 className="break-words font-serif text-2xl font-semibold leading-tight text-ink transition-colors group-hover:text-brand-text">
              {word.spelling}
            </h3>
            <button
              type="button"
              className={`${btnGhostDanger} -mr-2 shrink-0`}
              onClick={(event) => {
                event.stopPropagation();
                onDelete(word);
              }}
            >
              删除
            </button>
          </div>

          <ul className="mt-3 space-y-1.5">
            {word.senses.map((sense, index) => (
              <li key={`${sense.pos}-${index}`} className="flex items-baseline gap-3">
                <span className="w-10 shrink-0 font-serif text-[13px] italic text-brand-text">
                  {sense.pos}
                </span>
                <span className="min-w-0 break-words text-[15px] leading-7 text-ink-soft">
                  {sense.definition}
                </span>
              </li>
            ))}
          </ul>

          {word.notes.length > 0 && (
            <div className="mt-3 border-l-2 border-note-line pl-3">
              <p className="text-xs font-medium text-muted">备注</p>
              <ul className="mt-1 space-y-1">
                {word.notes.map((note, index) => (
                  <li key={index} className="break-words text-sm leading-6 text-ink-soft">
                    {note}
                  </li>
                ))}
              </ul>
            </div>
          )}

          {customEntries.length > 0 && (
            <dl className="mt-4 grid gap-x-6 gap-y-2.5 border-t border-line pt-3 sm:grid-cols-2">
              {customEntries.map(({ field, value }) => (
                <div key={field.id} className="min-w-0">
                  <dt className="text-xs text-muted">{field.name}</dt>
                  <dd className="break-words text-sm leading-6 text-ink-soft">{value}</dd>
                </div>
              ))}
            </dl>
          )}
        </div>
      </div>
    </article>
  );
}
