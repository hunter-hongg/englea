import { CloseIcon } from './Icons';

interface CloseButtonProps {
  onClick: () => void;
}

export function CloseButton({ onClick }: CloseButtonProps) {
  return (
    <button
      type="button"
      aria-label="关闭"
      className="cursor-pointer rounded-lg p-2 text-muted transition-colors hover:bg-surface-2 hover:text-ink"
      onClick={onClick}
    >
      <CloseIcon className="h-5 w-5" />
    </button>
  );
}
