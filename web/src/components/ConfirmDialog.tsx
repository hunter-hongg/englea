import type { ReactNode } from 'react';
import { btnDanger, btnPrimary, btnSecondary } from '../ui';
import { CenteredDialog } from './CenteredDialog';

interface ConfirmDialogProps {
  title: string;
  message: ReactNode;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
  loading?: boolean;
  error?: string | null;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({
  title,
  message,
  confirmText = '确认',
  cancelText = '取消',
  danger = true,
  loading = false,
  error = null,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  return (
    <CenteredDialog title={title} maxWidthClass="max-w-sm">
      <div className="whitespace-pre-line text-sm leading-6 text-slate-600">{message}</div>
      {error && (
        <div className="mt-3 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</div>
      )}
      <div className="mt-6 flex justify-end gap-3">
        <button type="button" className={btnSecondary} onClick={onCancel} disabled={loading}>
          {cancelText}
        </button>
        <button
          type="button"
          className={danger ? btnDanger : btnPrimary}
          onClick={onConfirm}
          disabled={loading}
        >
          {loading ? '处理中…' : confirmText}
        </button>
      </div>
    </CenteredDialog>
  );
}
