import { useState, type FormEvent } from 'react';
import { useAppStore } from '../store';
import type {
  CustomField,
  FieldType,
  UpdateFieldPayload,
} from '../types';
import {
  FIELD_TYPE_LABELS,
  FIELD_TYPE_OPTIONS,
  isSelectType,
} from '../constants';
import { btnGhost, btnPrimary, btnSecondary, inputClass, labelClass } from '../ui';
import { errorMessage } from '../utils';
import { ConfirmDialog } from './ConfirmDialog';
import { Drawer } from './Drawer';

interface FieldDrawerProps {
  fields: CustomField[];
  onClose: () => void;
}

interface OptionDraft {
  key: string;
  id?: number;
  label: string;
}

type FormMode = { kind: 'create' } | { kind: 'edit'; field: CustomField };

type ConfirmState =
  | { kind: 'deleteField'; field: CustomField }
  | { kind: 'removeOptions'; field: CustomField; removedLabels: string[]; payload: UpdateFieldPayload };

let optionKeySeq = 0;
function nextOptionKey(): string {
  optionKeySeq += 1;
  return `option-${optionKeySeq}`;
}

export function FieldDrawer({ fields, onClose }: FieldDrawerProps) {
  const createField = useAppStore((s) => s.createField);
  const updateField = useAppStore((s) => s.updateField);
  const deleteField = useAppStore((s) => s.deleteField);
  const reorderFields = useAppStore((s) => s.reorderFields);
  const notify = useAppStore((s) => s.notify);

  const [formMode, setFormMode] = useState<FormMode | null>(null);
  const [name, setName] = useState('');
  const [type, setType] = useState<FieldType>('text');
  const [required, setRequired] = useState(false);
  const [options, setOptions] = useState<OptionDraft[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [confirm, setConfirm] = useState<ConfirmState | null>(null);
  const [confirmError, setConfirmError] = useState<string | null>(null);

  const openCreate = () => {
    setFormMode({ kind: 'create' });
    setName('');
    setType('text');
    setRequired(false);
    setOptions([]);
    setFormError(null);
  };

  const openEdit = (field: CustomField) => {
    setFormMode({ kind: 'edit', field });
    setName(field.name);
    setType(field.type);
    setRequired(field.required);
    setOptions(field.options.map((o) => ({ key: nextOptionKey(), id: o.id, label: o.label })));
    setFormError(null);
  };

  const changeType = (next: FieldType) => {
    setType(next);
    if (isSelectType(next) && options.length === 0) {
      setOptions([{ key: nextOptionKey(), label: '' }]);
    }
  };

  const addOption = () => {
    setOptions((prev) => [...prev, { key: nextOptionKey(), label: '' }]);
  };

  const updateOption = (key: string, label: string) => {
    setOptions((prev) => prev.map((o) => (o.key === key ? { ...o, label } : o)));
  };

  const removeOption = (key: string) => {
    setOptions((prev) => prev.filter((o) => o.key !== key));
  };

  const moveOption = (index: number, delta: -1 | 1) => {
    const target = index + delta;
    if (target < 0 || target >= options.length) return;
    setOptions((prev) => {
      const next = [...prev];
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });
  };

  const performUpdate = async (
    field: CustomField,
    payload: UpdateFieldPayload,
    fromConfirm: boolean,
  ) => {
    setSubmitting(true);
    if (!fromConfirm) setFormError(null);
    try {
      await updateField(field.id, payload);
      setConfirm(null);
      setConfirmError(null);
      setFormMode(null);
    } catch (err) {
      const msg = errorMessage(err, '保存失败');
      if (fromConfirm) {
        setConfirmError(msg);
      } else {
        setFormError(msg);
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    if (!formMode) return;
    setFormError(null);

    if (formMode.kind === 'create') {
      setSubmitting(true);
      try {
        await createField({
          name,
          type,
          required,
          options: isSelectType(type) ? options.map((o) => ({ label: o.label })) : [],
        });
        setFormMode(null);
      } catch (err) {
        setFormError(errorMessage(err, '创建字段失败'));
      } finally {
        setSubmitting(false);
      }
      return;
    }

    const field = formMode.field;
    if (isSelectType(field.type)) {
      if (options.length === 0) {
        setFormError('单选或多选字段至少需要一个选项');
        return;
      }
    }
    const payload: UpdateFieldPayload = { name, required };
    if (isSelectType(field.type)) {
      payload.options = options.map((o) =>
        o.id !== undefined ? { id: o.id, label: o.label } : { label: o.label },
      );
      const keptIds = new Set(
        options.filter((o) => o.id !== undefined).map((o) => o.id as number),
      );
      const removed = field.options.filter((o) => !keptIds.has(o.id));
      if (removed.length > 0) {
        setConfirm({
          kind: 'removeOptions',
          field,
          removedLabels: removed.map((o) => o.label),
          payload,
        });
        setConfirmError(null);
        return;
      }
    }
    await performUpdate(field, payload, false);
  };

  const handleConfirm = async () => {
    if (!confirm) return;
    setConfirmError(null);
    if (confirm.kind === 'deleteField') {
      setSubmitting(true);
      try {
        await deleteField(confirm.field.id);
        if (
          formMode &&
          formMode.kind === 'edit' &&
          formMode.field.id === confirm.field.id
        ) {
          setFormMode(null);
        }
        setConfirm(null);
      } catch (err) {
        setConfirmError(errorMessage(err, '删除字段失败'));
      } finally {
        setSubmitting(false);
      }
      return;
    }
    await performUpdate(confirm.field, confirm.payload, true);
  };

  const cancelConfirm = () => {
    if (submitting) return;
    setConfirm(null);
    setConfirmError(null);
  };

  const moveField = async (index: number, delta: -1 | 1) => {
    const target = index + delta;
    if (target < 0 || target >= fields.length) return;
    const ids = fields.map((f) => f.id);
    [ids[index], ids[target]] = [ids[target], ids[index]];
    try {
      await reorderFields(ids);
    } catch (err) {
      notify(errorMessage(err, '调整字段顺序失败'), 'error');
    }
  };

  return (
    <Drawer title="字段管理" subtitle="为当前词库定义专属的自定义字段" onClose={onClose}>
      {formMode ? (
        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-5" noValidate>
          <div>
            <label htmlFor="field-name" className={labelClass}>
              字段名称
            </label>
            <input
              id="field-name"
              autoFocus
              className={`${inputClass} mt-1.5`}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="例如：例句、词频"
              maxLength={60}
            />
          </div>

          <div>
            <label htmlFor="field-type" className={labelClass}>
              字段类型
            </label>
            {formMode.kind === 'edit' ? (
              <div className="mt-1.5 rounded-lg bg-slate-100 px-3 py-2 text-sm text-slate-600">
                {FIELD_TYPE_LABELS[type]}（类型创建后不可修改）
              </div>
            ) : (
              <select
                id="field-type"
                className={`${inputClass} mt-1.5`}
                value={type}
                onChange={(e) => changeType(e.target.value as FieldType)}
              >
                {FIELD_TYPE_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            )}
          </div>

          <label className="flex cursor-pointer items-center gap-2 text-sm text-slate-700">
            <input
              type="checkbox"
              className="h-4 w-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500"
              checked={required}
              onChange={(e) => setRequired(e.target.checked)}
            />
            必填字段（新增或编辑单词时必须填写）
          </label>

          {isSelectType(type) && (
            <div>
              <div className="flex items-center justify-between">
                <span className={labelClass}>选项</span>
                <button
                  type="button"
                  className="text-sm font-medium text-indigo-600 transition hover:text-indigo-700"
                  onClick={addOption}
                >
                  + 添加选项
                </button>
              </div>
              <p className="mt-1 text-xs text-slate-400">
                至少保留一个选项；删除已有选项会清除单词中已选的值。
              </p>
              <div className="mt-2 space-y-2">
                {options.length === 0 && (
                  <p className="text-xs text-slate-400">尚未配置选项，请至少添加一个。</p>
                )}
                {options.map((option, index) => (
                  <div key={option.key} className="flex gap-2">
                    <input
                      aria-label={`选项 ${index + 1}`}
                      className={`${inputClass} flex-1`}
                      value={option.label}
                      onChange={(e) => updateOption(option.key, e.target.value)}
                      placeholder={`选项 ${index + 1}`}
                      maxLength={60}
                    />
                    <button
                      type="button"
                      aria-label={`上移选项 ${index + 1}`}
                      className={`${btnGhost} shrink-0 px-2`}
                      disabled={index === 0}
                      onClick={() => moveOption(index, -1)}
                    >
                      ↑
                    </button>
                    <button
                      type="button"
                      aria-label={`下移选项 ${index + 1}`}
                      className={`${btnGhost} shrink-0 px-2`}
                      disabled={index === options.length - 1}
                      onClick={() => moveOption(index, 1)}
                    >
                      ↓
                    </button>
                    <button
                      type="button"
                      className={`${btnGhost} shrink-0 text-red-600 hover:bg-red-50 hover:text-red-700`}
                      onClick={() => removeOption(option.key)}
                    >
                      删除
                    </button>
                  </div>
                ))}
              </div>
            </div>
          )}

          {formError && (
            <div className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{formError}</div>
          )}

          <div className="flex justify-end gap-3 border-t border-slate-200 pt-4">
            <button
              type="button"
              className={btnSecondary}
              onClick={() => setFormMode(null)}
              disabled={submitting}
            >
              取消
            </button>
            <button type="submit" className={btnPrimary} disabled={submitting}>
              {submitting ? '保存中…' : formMode.kind === 'edit' ? '保存修改' : '创建字段'}
            </button>
          </div>
        </form>
      ) : (
        <div>
          <div className="flex items-center justify-between gap-3">
            <p className="text-sm text-slate-500">自定义字段仅属于当前词库，不影响其他词库。</p>
            <button type="button" className={`${btnPrimary} shrink-0`} onClick={openCreate}>
              新增字段
            </button>
          </div>

          {fields.length === 0 ? (
            <div className="mt-6 rounded-xl border border-dashed border-slate-300 px-4 py-10 text-center">
              <p className="text-sm font-medium text-slate-700">尚未定义自定义字段</p>
              <p className="mx-auto mt-1 max-w-xs text-xs leading-5 text-slate-500">
                可以添加例句、词频、日期或单多选等字段，让每个词库记录自己需要的信息。
              </p>
            </div>
          ) : (
            <ul className="mt-4 space-y-3">
              {fields.map((field, index) => (
                <li key={field.id} className="rounded-xl border border-slate-200 bg-white p-4">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="break-words font-medium text-slate-900">{field.name}</span>
                        {field.required && (
                          <span className="rounded bg-rose-50 px-1.5 py-0.5 text-xs font-medium text-rose-700">
                            必填
                          </span>
                        )}
                        <span className="rounded bg-slate-100 px-1.5 py-0.5 text-xs text-slate-600">
                          {FIELD_TYPE_LABELS[field.type]}
                        </span>
                      </div>
                      {isSelectType(field.type) && (
                        <p className="mt-1.5 break-words text-xs text-slate-500">
                          选项：{field.options.map((o) => o.label).join('、')}
                        </p>
                      )}
                    </div>
                    <div className="flex shrink-0 flex-wrap items-center justify-end gap-1">
                      <button
                        type="button"
                        aria-label={`上移字段 ${field.name}`}
                        className={`${btnGhost} px-2`}
                        disabled={index === 0}
                        onClick={() => void moveField(index, -1)}
                      >
                        ↑
                      </button>
                      <button
                        type="button"
                        aria-label={`下移字段 ${field.name}`}
                        className={`${btnGhost} px-2`}
                        disabled={index === fields.length - 1}
                        onClick={() => void moveField(index, 1)}
                      >
                        ↓
                      </button>
                      <button type="button" className={btnGhost} onClick={() => openEdit(field)}>
                        编辑
                      </button>
                      <button
                        type="button"
                        className={`${btnGhost} text-red-600 hover:bg-red-50 hover:text-red-700`}
                        onClick={() => {
                          setConfirm({ kind: 'deleteField', field });
                          setConfirmError(null);
                        }}
                      >
                        删除
                      </button>
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}

      {confirm && (
        <ConfirmDialog
          title={confirm.kind === 'deleteField' ? '删除字段' : '删除选项'}
          message={
            confirm.kind === 'deleteField'
              ? `确定要删除字段“${confirm.field.name}”吗？\n该字段在所有单词上的值都会被清除，此操作不可恢复。`
              : `以下选项将被删除，已选这些选项的单词值也会被清除：\n${confirm.removedLabels.join('、')}\n确定继续保存吗？`
          }
          confirmText={confirm.kind === 'deleteField' ? '删除字段' : '确认保存'}
          loading={submitting}
          error={confirmError}
          onConfirm={() => void handleConfirm()}
          onCancel={cancelConfirm}
        />
      )}
    </Drawer>
  );
}
