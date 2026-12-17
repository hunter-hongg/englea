import { useEffect, useState, type FormEvent } from 'react';
import { useAppStore } from '../store';
import type { CustomField, Word, WordFormState } from '../types';
import { POS_OPTIONS } from '../constants';
import { btnGhost, btnPrimary, btnSecondary, inputClass, labelClass } from '../ui';
import {
  buildWordInput,
  createEmptySense,
  emptyWordForm,
  normalizeKey,
  validateWordForm,
  wordToForm,
} from '../validation';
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
  const duplicateExists = useAppStore((s) => s.duplicateExists);
  const duplicateSpellingKey = useAppStore((s) => s.duplicateSpellingKey);

  const isCreate = word === null;
  const [form, setForm] = useState<WordFormState>(() =>
    word ? wordToForm(word, fields) : emptyWordForm(fields),
  );
  const [error, setError] = useState<string | null>(null);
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
    duplicateKey !== '' &&
    duplicateExists &&
    duplicateSpellingKey === duplicateKey;

  const updateSense = (index: number, patch: Partial<{ pos: string; definition: string }>) => {
    setForm((prev) => ({
      ...prev,
      senses: prev.senses.map((sense, i) => (i === index ? { ...sense, ...patch } : sense)),
    }));
  };

  const addSense = () => {
    setForm((prev) => ({ ...prev, senses: [...prev.senses, createEmptySense()] }));
  };

  const removeSense = (index: number) => {
    setForm((prev) => ({
      ...prev,
      senses: prev.senses.length <= 1 ? prev.senses : prev.senses.filter((_, i) => i !== index),
    }));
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

  const setCustomValue = (fieldId: number, value: string | string[]) => {
    setForm((prev) => ({
      ...prev,
      customValues: { ...prev.customValues, [fieldId]: value },
    }));
  };

  const toggleMultiOption = (fieldId: number, optionId: string) => {
    setForm((prev) => {
      const current = prev.customValues[fieldId];
      const selected = Array.isArray(current) ? current : [];
      const next = selected.includes(optionId)
        ? selected.filter((id) => id !== optionId)
        : [...selected, optionId];
      return {
        ...prev,
        customValues: { ...prev.customValues, [fieldId]: next },
      };
    });
  };

  const handleClose = () => {
    if (!submitting) onClose();
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    const validationError = validateWordForm(form, fields, { mergeMode });
    if (validationError) {
      setError(validationError);
      return;
    }
    setError(null);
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
          setError(null);
          resetDuplicateHint();
        } else {
          onClose();
        }
      }
    } catch (err) {
      setError(err instanceof Error && err.message ? err.message : '保存失败');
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
            onChange={(e) => setForm((prev) => ({ ...prev, spelling: e.target.value }))}
            placeholder="例如：serendipity"
            maxLength={120}
          />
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
          <div className="mt-2 space-y-2">
            {form.senses.map((sense, index) => (
              <div key={index} className="flex flex-col gap-2 sm:flex-row">
                <select
                  aria-label={`第 ${index + 1} 条释义的词性`}
                  className={`${inputClass} sm:w-36 sm:shrink-0`}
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
                <input
                  aria-label={`第 ${index + 1} 条释义的释义内容`}
                  className={`${inputClass} flex-1`}
                  value={sense.definition}
                  onChange={(e) => updateSense(index, { definition: e.target.value })}
                  placeholder="释义"
                  maxLength={300}
                />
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
            ))}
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
              {fields.map((field) => {
                const value = form.customValues[field.id];
                const strValue = typeof value === 'string' ? value : '';
                const arrValue = Array.isArray(value) ? value : [];
                const inputId = `field-${field.id}`;
                return (
                  <div key={field.id}>
                    {field.type !== 'multi_select' && (
                      <label htmlFor={inputId} className={labelClass}>
                        {field.name}
                        {field.required && <span className="ml-0.5 text-red-500">*</span>}
                      </label>
                    )}
                    {field.type === 'multi_select' && (
                      <div className={labelClass}>
                        {field.name}
                        {field.required && <span className="ml-0.5 text-red-500">*</span>}
                      </div>
                    )}

                    <div className="mt-1.5">
                      {field.type === 'text' && (
                        <input
                          id={inputId}
                          className={inputClass}
                          value={strValue}
                          onChange={(e) => setCustomValue(field.id, e.target.value)}
                          maxLength={300}
                        />
                      )}
                      {field.type === 'textarea' && (
                        <textarea
                          id={inputId}
                          rows={2}
                          className={inputClass}
                          value={strValue}
                          onChange={(e) => setCustomValue(field.id, e.target.value)}
                          maxLength={1000}
                        />
                      )}
                      {field.type === 'number' && (
                        <input
                          id={inputId}
                          type="number"
                          step="any"
                          className={inputClass}
                          value={strValue}
                          onChange={(e) => setCustomValue(field.id, e.target.value)}
                          placeholder="请输入数字"
                        />
                      )}
                      {field.type === 'date' && (
                        <input
                          id={inputId}
                          type="date"
                          className={inputClass}
                          value={strValue}
                          onChange={(e) => setCustomValue(field.id, e.target.value)}
                        />
                      )}
                      {field.type === 'single_select' && (
                        <select
                          id={inputId}
                          className={inputClass}
                          value={strValue}
                          onChange={(e) => setCustomValue(field.id, e.target.value)}
                        >
                          <option value="">请选择</option>
                          {field.options.map((option) => (
                            <option key={option.id} value={String(option.id)}>
                              {option.label}
                            </option>
                          ))}
                        </select>
                      )}
                      {field.type === 'multi_select' && (
                        <div className="flex flex-wrap gap-x-4 gap-y-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5">
                          {field.options.map((option) => {
                            const id = String(option.id);
                            return (
                              <label
                                key={option.id}
                                className="flex cursor-pointer items-center gap-1.5 text-sm text-slate-700"
                              >
                                <input
                                  type="checkbox"
                                  className="h-4 w-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500"
                                  checked={arrValue.includes(id)}
                                  onChange={() => toggleMultiOption(field.id, id)}
                                />
                                {option.label}
                              </label>
                            );
                          })}
                        </div>
                      )}
                    </div>
                  </div>
                );
              })}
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
