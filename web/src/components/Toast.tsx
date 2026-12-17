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
      ? 'bg-red-600'
      : toast.kind === 'info'
        ? 'bg-indigo-600'
        : 'bg-slate-900';
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-6 z-[60] flex justify-center px-4">
      <div
        role="status"
        className={`pointer-events-auto max-w-md rounded-lg px-4 py-3 text-sm text-white shadow-lg ${color}`}
      >
        {toast.message}
      </div>
    </div>
  );
}
