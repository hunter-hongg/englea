import { useEffect, useState, type FormEvent } from 'react';
import { useAppStore } from '../store';
import type { CustomField, Word, WordFormState } from '../types';
import { POS_OPTIONS } from '../constants';
import { btnGhost, btnPrimary, btnSecondary, inputClass, labelClass } from '../ui';
import { errorMessage } from '../utils';
import {
  buildWordInput,
  createEmptySense,
  emptyCustomValue,
  emptyWordForm,
  normalizeKey,
  validateWordFormDetailed,
  wordToForm,
} from '../validation';
import { CustomFieldInput } from './CustomFieldInput';
import { Drawer } from './Drawer';

interface WordDrawerProps {
  fields: CustomField[];
  word: Word | null;
  onClose: () => void;
}

export function WordDrawer({ fields, word, onClose }: WordDrawerProps) {
  const createWord = useAppStore((s) => s.createWord);
  const updateWord = useAppStore((s) => s.updateWord);
  const checkDuplicate = useAppStore((s) => s.checkDuplicate);
  const resetDuplicateHint = useAppStore((s) => s.resetDuplicateHint);
  const duplicateHint = useAppStore((s) => s.duplicateHint);

  const isCreate = word === null;
  const [form, setForm] = useState<WordFormState>(() =>
    word ? wordToForm(word, fields) : emptyWordForm(fields),
  );
  const [error, setError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!isCreate) return;
    const trimmed = form.spelling.trim();
    if (!trimmed) {
      resetDuplicateHint();
      return;
    }
    const timer = setTimeout(() => {
      void checkDuplicate(trimmed);
    }, 250);
    return () => clearTimeout(timer);
  }, [form.spelling, isCreate, checkDuplicate, resetDuplicateHint]);

  useEffect(() => {
    return () => resetDuplicateHint();
  }, [resetDuplicateHint]);

  const duplicateKey = normalizeKey(form.spelling);
  const mergeMode =
    isCreate &&
    duplicateHint !== null &&
    duplicateHint.exists &&
    duplicateHint.spellingKey === duplicateKey;

  const clearFieldErrors = (...keys: string[]) => {
    setFieldErrors((prev) => {
      let changed = false;
      const next = { ...prev };
      for (const key of keys) {
        if (key in next) {
          delete next[key];
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  };

  const updateSense = (index: number, patch: Partial<{ pos: string; definition: string }>) => {
    setForm((prev) => ({
      ...prev,
      senses: prev.senses.map((sense, i) => (i === index ? { ...sense, ...patch } : sense)),
    }));
    clearFieldErrors(`sense-${index}-pos`, `sense-${index}-definition`);
  };

  const addSense = () => {
    setForm((prev) => ({ ...prev, senses: [...prev.senses, createEmptySense()] }));
    clearFieldErrors('senses');
  };

  const removeSense = (index: number) => {
    setForm((prev) => ({
      ...prev,
      senses: prev.senses.length <= 1 ? prev.senses : prev.senses.filter((_, i) => i !== index),
    }));
    setFieldErrors({});
  };

  const updateNote = (index: number, value: string) => {
    setForm((prev) => ({
      ...prev,
      notes: prev.notes.map((note, i) => (i === index ? value : note)),
    }));
  };

  const addNote = () => {
    setForm((prev) => ({ ...prev, notes: [...prev.notes, ''] }));
  };

  const removeNote = (index: number) => {
    setForm((prev) => ({ ...prev, notes: prev.notes.filter((_, i) => i !== index) }));
  };

  const updateCustomValue = (fieldId: number, value: string | string[]) => {
    setForm((prev) => ({
      ...prev,
      customValues: { ...prev.customValues, [fieldId]: value },
    }));
    clearFieldErrors(`custom-${fieldId}`);
  };

  const handleClose = () => {
    if (!submitting) onClose();
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    let effectiveMergeMode = mergeMode;
    if (isCreate) {
      const trimmed = form.spelling.trim();
      if (!trimmed) {
        effectiveMergeMode = false;
      } else {
        setSubmitting(true);
        const exists = await checkDuplicate(trimmed);
        setSubmitting(false);
        // If the lookup failed, let the server decide; it is authoritative for
        // whether this submission creates a new word or merges into an existing one.
        effectiveMergeMode = exists === null ? true : exists;
      }
    }

    const validation = validateWordFormDetailed(form, fields, {
      mergeMode: effectiveMergeMode,
    });
    setFieldErrors(validation.fieldErrors);
    setError(validation.formError);
    if (validation.firstError) return;

    setSubmitting(true);
    try {
      const input = buildWordInput(form, fields);
      if (word) {
        await updateWord(word.id, input);
        onClose();
      } else {
        const result = await createWord(input);
        if (result.merged) {
          setForm(emptyWordForm(fields));
          setFieldErrors({});
          setError(null);
          resetDuplicateHint();
        } else {
          onClose();
        }
      }
    } catch (err) {
      setError(errorMessage(err, '保存失败'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Drawer
      title={word ? '编辑单词' : '新增单词'}
      subtitle={word ? '修改拼写、释义、备注和自定义字段' : '填写单词的核心属性与自定义字段'}
      onClose={handleClose}
    >
      <form onSubmit={(e) => void handleSubmit(e)} className="flex min-h-full flex-col gap-6" noValidate>
        <div>
          <label htmlFor="word-spelling" className={labelClass}>
            拼写 <span className="text-red-500">*</span>
          </label>
          <input
            id="word-spelling"
            autoFocus
            className={`${inputClass} mt-1.5 text-base`}
            value={form.spelling}
            onChange={(e) => {
              setForm((prev) => ({ ...prev, spelling: e.target.value }));
              clearFieldErrors('spelling');
            }}
            placeholder="例如：serendipity"
            maxLength={120}
            aria-invalid={Boolean(fieldErrors.spelling)}
            aria-describedby={fieldErrors.spelling ? 'word-spelling-error' : undefined}
          />
          {fieldErrors.spelling && (
            <p id="word-spelling-error" className="mt-1 text-xs text-red-600">
              {fieldErrors.spelling}
            </p>
          )}
          {mergeMode && (
            <div className="mt-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm leading-6 text-amber-800">
              该词库已有相同拼写的单词，保存将合并到已有单词：追加本次释义与备注，不覆盖已有内容。
            </div>
          )}
        </div>

        <section>
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-800">
              释义与词性 <span className="text-red-500">*</span>
            </h3>
          </div>
          {fieldErrors.senses && (
            <p className="mt-1.5 text-xs text-red-600">{fieldErrors.senses}</p>
          )}
          <div className="mt-2 space-y-2">
            {form.senses.map((sense, index) => {
              const posError = fieldErrors[`sense-${index}-pos`];
              const definitionError = fieldErrors[`sense-${index}-definition`];
              return (
                <div key={index} className="flex flex-col gap-2 sm:flex-row sm:items-start">
                  <div className="sm:w-36 sm:shrink-0">
                    <select
                      aria-label={`第 ${index + 1} 条释义的词性`}
                      aria-invalid={Boolean(posError)}
                      aria-describedby={posError ? `sense-${index}-pos-error` : undefined}
                      className={inputClass}
                      value={sense.pos}
                      onChange={(e) => updateSense(index, { pos: e.target.value })}
                    >
                      <option value="">选择词性</option>
                      {POS_OPTIONS.map((option) => (
                        <option key={option.value} value={option.value}>
                          {option.label}
                        </option>
                      ))}
                    </select>
                    {posError && (
                      <p id={`sense-${index}-pos-error`} className="mt-1 text-xs text-red-600">
                        {posError}
                      </p>
                    )}
                  </div>
                  <div className="flex-1">
                    <input
                      aria-label={`第 ${index + 1} 条释义的释义内容`}
                      aria-invalid={Boolean(definitionError)}
                      aria-describedby={
                        definitionError ? `sense-${index}-definition-error` : undefined
                      }
                      className={inputClass}
                      value={sense.definition}
                      onChange={(e) => updateSense(index, { definition: e.target.value })}
                      placeholder="释义"
                      maxLength={300}
                    />
                    {definitionError && (
                      <p
                        id={`sense-${index}-definition-error`}
                        className="mt-1 text-xs text-red-600"
                      >
                        {definitionError}
                      </p>
                    )}
                  </div>
                  <button
                    type="button"
                    className={`${btnGhost} shrink-0 text-red-600 hover:bg-red-50 hover:text-red-700`}
                    onClick={() => removeSense(index)}
                    disabled={form.senses.length <= 1}
                    aria-label="删除这条释义"
                  >
                    删除
                  </button>
                </div>
              );
            })}
          </div>
          <button
            type="button"
            className="mt-2 text-sm font-medium text-indigo-600 transition hover:text-indigo-700"
            onClick={addSense}
          >
            + 添加释义
          </button>
        </section>

        <section>
          <h3 className="text-sm font-semibold text-slate-800">备注</h3>
          <div className="mt-2 space-y-2">
            {form.notes.length === 0 && (
              <p className="text-xs text-slate-400">暂无备注，可点击下方按钮添加。</p>
            )}
            {form.notes.map((note, index) => (
              <div key={index} className="flex gap-2">
                <input
                  aria-label={`第 ${index + 1} 条备注`}
                  className={`${inputClass} flex-1`}
                  value={note}
                  onChange={(e) => updateNote(index, e.target.value)}
                  placeholder="用法提醒、常见搭配等"
                  maxLength={500}
                />
                <button
                  type="button"
                  className={`${btnGhost} shrink-0 text-red-600 hover:bg-red-50 hover:text-red-700`}
                  onClick={() => removeNote(index)}
                  aria-label="删除这条备注"
                >
                  删除
                </button>
              </div>
            ))}
          </div>
          <button
            type="button"
            className="mt-2 text-sm font-medium text-indigo-600 transition hover:text-indigo-700"
            onClick={addNote}
          >
            + 添加备注
          </button>
        </section>

        {fields.length > 0 && (
          <section>
            <h3 className="text-sm font-semibold text-slate-800">自定义字段</h3>
            <div className="mt-2 space-y-4">
              {fields.map((field) => (
                <CustomFieldInput
                  key={field.id}
                  field={field}
                  value={form.customValues[field.id] ?? emptyCustomValue(field.type)}
                  onChange={(value) => updateCustomValue(field.id, value)}
                  error={fieldErrors[`custom-${field.id}`]}
                />
              ))}
            </div>
          </section>
        )}

        <div className="mt-auto space-y-3 border-t border-slate-200 pt-4">
          {error && (
            <div className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</div>
          )}
          <div className="flex justify-end gap-3">
            <button type="button" className={btnSecondary} onClick={handleClose} disabled={submitting}>
              取消
            </button>
            <button type="submit" className={btnPrimary} disabled={submitting}>
              {submitting ? '保存中…' : word ? '保存修改' : '保存单词'}
            </button>
          </div>
        </div>
      </form>
    </Drawer>
  );
}
