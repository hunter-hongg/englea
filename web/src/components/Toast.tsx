import { useEffect } from 'react';
import { useAppStore } from '../store';

export function ToastViewport() {
  const toast = useAppStore((s) => s.toast);
  const clearToast = useAppStore((s) => s.clearToast);

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => clearToast(toast.id), 2600);
    return () => clearTimeout(timer);
  }, [toast, clearToast]);

  if (!toast) return null;
  const color =
    toast.kind === 'error'
      ? 'bg-danger-solid text-danger-fg'
      : toast.kind === 'info'
        ? 'bg-brand text-brand-fg'
        : 'bg-toast-bg text-toast-fg';
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-6 z-[60] flex justify-center px-4">
      <div
        role="status"
        className={`pointer-events-auto max-w-md rounded-lg px-4 py-3 text-sm shadow-lg ${color}`}
      >
        {toast.message}
      </div>
    </div>
  );
}
