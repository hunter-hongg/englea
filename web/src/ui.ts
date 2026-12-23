const baseBtn =
  'inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg px-4 py-2 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50';

export const btnPrimary = `${baseBtn} bg-brand text-brand-fg hover:bg-brand-hover`;

export const btnSecondary = `${baseBtn} border border-line-strong bg-surface text-ink-soft hover:bg-surface-2 hover:text-ink`;

export const btnDanger = `${baseBtn} bg-danger-solid text-danger-fg hover:bg-danger-solid-hover`;

export const btnGhost =
  'inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium text-muted transition-colors hover:bg-surface-2 hover:text-ink disabled:cursor-not-allowed disabled:opacity-40';

export const btnGhostDanger =
  'inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium text-danger-text transition-colors hover:bg-danger-bg disabled:cursor-not-allowed disabled:opacity-40';

export const btnIcon =
  'inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-2 hover:text-ink disabled:cursor-not-allowed disabled:opacity-35';

export const linkClass =
  'cursor-pointer font-medium text-brand-text transition-colors hover:text-brand-hover-text';

export const inputClass =
  'w-full rounded-lg border border-line-strong bg-surface px-3 py-2 text-sm text-ink transition-colors placeholder:text-muted focus:border-brand disabled:opacity-50';

export const labelClass = 'block text-sm font-medium text-ink-soft';

export const surfacePanel = 'rounded-xl border border-line bg-surface';

export const fieldNoteClass = 'text-xs leading-5 text-muted';
