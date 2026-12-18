import type { ReactNode } from 'react';
import { CloseButton } from './CloseButton';

interface CenteredDialogProps {
  title: string;
  onClose?: () => void;
  maxWidthClass?: string;
  children: ReactNode;
}

export function CenteredDialog({
  title,
  onClose,
  maxWidthClass = 'max-w-md',
  children,
}: CenteredDialogProps) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className={`w-full ${maxWidthClass} rounded-2xl bg-white p-6 shadow-xl`}
      >
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-semibold text-slate-900">{title}</h3>
          {onClose && <CloseButton onClick={onClose} />}
        </div>
        <div className={onClose ? 'mt-4' : 'mt-3'}>{children}</div>
      </div>
    </div>
  );
}
