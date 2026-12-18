import type { ReactNode } from 'react';
import { FIELD_TYPE_META } from '../constants';
import type { CustomField } from '../types';
import { inputClass, labelClass } from '../ui';

interface CustomFieldInputProps {
  field: CustomField;
  value: string | string[];
  onChange: (value: string | string[]) => void;
  error?: string | null;
}

export function CustomFieldInput({ field, value, onChange, error }: CustomFieldInputProps) {
  const meta = FIELD_TYPE_META[field.type];
  const strValue = typeof value === 'string' ? value : '';
  const arrValue = Array.isArray(value) ? value : [];
  const inputId = `field-${field.id}`;
  const errorId = `${inputId}-error`;
  const describedBy = error ? errorId : undefined;

  const labelContent = (
    <>
      {field.name}
      {field.required && <span className="ml-0.5 text-red-500">*</span>}
    </>
  );

  let control: ReactNode;
  switch (field.type) {
    case 'text':
      control = (
        <input
          id={inputId}
          className={inputClass}
          value={strValue}
          onChange={(e) => onChange(e.target.value)}
          maxLength={300}
          aria-invalid={Boolean(error)}
          aria-describedby={describedBy}
        />
      );
      break;
    case 'textarea':
      control = (
        <textarea
          id={inputId}
          rows={2}
          className={inputClass}
          value={strValue}
          onChange={(e) => onChange(e.target.value)}
          maxLength={1000}
          aria-invalid={Boolean(error)}
          aria-describedby={describedBy}
        />
      );
      break;
    case 'number':
      control = (
        <input
          id={inputId}
          type="number"
          step="any"
          className={inputClass}
          value={strValue}
          onChange={(e) => onChange(e.target.value)}
          placeholder="请输入数字"
          aria-invalid={Boolean(error)}
          aria-describedby={describedBy}
        />
      );
      break;
    case 'date':
      control = (
        <input
          id={inputId}
          type="date"
          className={inputClass}
          value={strValue}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={Boolean(error)}
          aria-describedby={describedBy}
        />
      );
      break;
    case 'single_select':
      control = (
        <select
          id={inputId}
          className={inputClass}
          value={strValue}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={Boolean(error)}
          aria-describedby={describedBy}
        >
          <option value="">请选择</option>
          {field.options.map((option) => (
            <option key={option.id} value={String(option.id)}>
              {option.label}
            </option>
          ))}
        </select>
      );
      break;
    case 'multi_select':
      control = (
        <div
          id={inputId}
          role="group"
          aria-label={field.name}
          aria-describedby={describedBy}
          className="flex flex-wrap gap-x-4 gap-y-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5"
        >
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
                  onChange={() =>
                    onChange(
                      arrValue.includes(id)
                        ? arrValue.filter((selected) => selected !== id)
                        : [...arrValue, id],
                    )
                  }
                />
                {option.label}
              </label>
            );
          })}
        </div>
      );
      break;
  }

  return (
    <div>
      {meta.multi ? (
        <div className={labelClass}>{labelContent}</div>
      ) : (
        <label htmlFor={inputId} className={labelClass}>
          {labelContent}
        </label>
      )}
      <div className="mt-1.5">{control}</div>
      {error && (
        <p id={errorId} className="mt-1 text-xs text-red-600">
          {error}
        </p>
      )}
    </div>
  );
}
