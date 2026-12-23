import { btnSecondary } from '../ui';

interface ErrorBannerProps {
  message: string;
  onRetry?: () => void;
  className?: string;
}

export function ErrorBanner({ message, onRetry, className = 'mt-5' }: ErrorBannerProps) {
  return (
    <div
      className={`${className} flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger-border bg-danger-bg px-4 py-3 text-sm text-danger-text`}
    >
      <span>{message}</span>
      {onRetry && (
        <button type="button" className={btnSecondary} onClick={onRetry}>
          重试
        </button>
      )}
    </div>
  );
}
