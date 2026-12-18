import type { ReactNode } from 'react';
import { CenteredDialog } from './CenteredDialog';

interface ModalProps {
  title: string;
  onClose: () => void;
  children: ReactNode;
}

export function Modal({ title, onClose, children }: ModalProps) {
  return (
    <CenteredDialog title={title} onClose={onClose}>
      {children}
    </CenteredDialog>
  );
}
