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
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[color:var(--scrim)] p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className={`w-full ${maxWidthClass} dialog-shadow rounded-2xl border border-line bg-surface p-6`}
      >
        <div className="flex items-center justify-between gap-4">
          <h3 className="font-serif text-xl font-semibold text-ink">{title}</h3>
          {onClose && <CloseButton onClick={onClose} />}
        </div>
        <div className={onClose ? 'mt-4' : 'mt-3'}>{children}</div>
      </div>
    </div>
  );
}
