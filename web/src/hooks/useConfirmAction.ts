import { useState } from 'react';
import { errorMessage } from '../utils';

export interface ConfirmAction<T> {
  target: T | null;
  loading: boolean;
  error: string | null;
  request: (target: T) => void;
  cancel: () => void;
  confirm: (action: (target: T) => Promise<void>, fallback?: string) => Promise<void>;
}

export function useConfirmAction<T>(): ConfirmAction<T> {
  const [target, setTarget] = useState<T | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const request = (next: T) => {
    setTarget(next);
    setError(null);
  };

  const cancel = () => {
    if (loading) return;
    setTarget(null);
    setError(null);
  };

  const confirm = async (action: (target: T) => Promise<void>, fallback = '操作失败') => {
    if (target === null) return;
    setLoading(true);
    setError(null);
    try {
      await action(target);
      setTarget(null);
    } catch (err) {
      setError(errorMessage(err, fallback));
    } finally {
      setLoading(false);
    }
  };

  return { target, loading, error, request, cancel, confirm };
}
