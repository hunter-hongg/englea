import { useEffect, type ReactNode } from 'react';
import { CloseButton } from './CloseButton';

interface DrawerProps {
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
}

export function Drawer({ title, subtitle, onClose, children }: DrawerProps) {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [onClose]);

  return (
    <div className="fixed inset-0 z-40 flex justify-end">
      <div
        className="absolute inset-0 bg-[color:var(--scrim)]"
        onClick={onClose}
        aria-hidden="true"
      />
      <aside
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className="drawer-shadow relative flex h-full w-full flex-col border-l border-line bg-surface sm:w-[580px] sm:max-w-[94vw]"
      >
        <header className="flex items-start justify-between gap-4 border-b border-line px-5 py-5 sm:px-6">
          <div>
            <h2 className="font-serif text-xl font-semibold text-ink">{title}</h2>
            {subtitle && <p className="mt-1 text-sm text-muted">{subtitle}</p>}
          </div>
          <CloseButton onClick={onClose} />
        </header>
        <div className="flex-1 overflow-y-auto px-5 py-6 sm:px-6">{children}</div>
      </aside>
    </div>
  );
}
