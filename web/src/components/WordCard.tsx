import type { CustomField, Word } from '../types';
import { btnGhost } from '../ui';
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
      className="group cursor-pointer rounded-2xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-indigo-300 hover:shadow-md focus:outline-none focus:ring-2 focus:ring-indigo-200"
    >
      <div className="flex items-start justify-between gap-4">
        <h3 className="break-words text-xl font-semibold tracking-tight text-slate-900 group-hover:text-indigo-700">
          {word.spelling}
        </h3>
        <button
          type="button"
          className={`${btnGhost} shrink-0 text-red-600 hover:bg-red-50 hover:text-red-700`}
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
          <li key={`${sense.pos}-${index}`} className="flex items-start gap-2 text-sm leading-6">
            <span className="mt-0.5 shrink-0 rounded bg-indigo-50 px-1.5 py-0.5 text-xs font-semibold text-indigo-700">
              {sense.pos}
            </span>
            <span className="break-words text-slate-700">{sense.definition}</span>
          </li>
        ))}
      </ul>

      {word.notes.length > 0 && (
        <div className="mt-3 border-l-2 border-amber-200 pl-3">
          <p className="text-xs font-medium text-slate-400">备注</p>
          <ul className="mt-1 space-y-1">
            {word.notes.map((note, index) => (
              <li key={index} className="break-words text-sm text-slate-600">
                {note}
              </li>
            ))}
          </ul>
        </div>
      )}

      {customEntries.length > 0 && (
        <dl className="mt-4 grid gap-2 border-t border-slate-100 pt-3 sm:grid-cols-2">
          {customEntries.map(({ field, value }) => (
            <div key={field.id} className="min-w-0">
              <dt className="text-xs text-slate-400">{field.name}</dt>
              <dd className="break-words text-sm text-slate-700">{value}</dd>
            </div>
          ))}
        </dl>
      )}
    </article>
  );
}
