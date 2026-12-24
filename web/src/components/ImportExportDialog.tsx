import { useState } from 'react';
import { exportDeckUrl } from '../api';
import { useAppStore } from '../store';
import { btnPrimary, btnSecondary, fieldNoteClass, inputClass, labelClass } from '../ui';
import { errorMessage } from '../utils';
import { CenteredDialog } from './CenteredDialog';

interface ImportExportDialogProps {
  deckId: number;
  deckName: string;
  onClose: () => void;
}

type Format = 'json' | 'csv';

export function ImportExportDialog({ deckId, deckName, onClose }: ImportExportDialogProps) {
  const importDeck = useAppStore((s) => s.importDeck);
  const [format, setFormat] = useState<Format>('json');
  const [content, setContent] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleFile = async (file: File | undefined) => {
    if (!file) return;
    setFormat(file.name.endsWith('.csv') ? 'csv' : 'json');
    setContent(await file.text());
  };

  const handleImport = async () => {
    if (!content.trim()) {
      setError('请先选择文件或粘贴内容');
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await importDeck(format, content);
      onClose();
    } catch (err) {
      setError(errorMessage(err, '导入失败'));
    } finally {
      setBusy(false);
    }
  };

  return (
    <CenteredDialog title="导入导出" onClose={onClose} maxWidthClass="max-w-lg">
      <section>
        <h4 className={labelClass}>导出“{deckName}”</h4>
        <p className={`mt-1 ${fieldNoteClass}`}>JSON 为完整备份，CSV 便于在表格中查看编辑。</p>
        <div className="mt-2 flex gap-2">
          <a className={btnSecondary} href={exportDeckUrl(deckId, 'json')} download>
            导出 JSON
          </a>
          <a className={btnSecondary} href={exportDeckUrl(deckId, 'csv')} download>
            导出 CSV
          </a>
        </div>
      </section>

      <section className="mt-6 border-t border-line pt-5">
        <h4 className={labelClass}>导入到当前词库</h4>
        <p className={`mt-1 ${fieldNoteClass}`}>
          重复拼写会合并：追加释义与备注，自定义字段只在为空时填充。
        </p>
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <input
            aria-label="选择导入文件"
            type="file"
            accept=".json,.csv,application/json,text/csv"
            className="text-sm text-ink-soft"
            onChange={(e) => void handleFile(e.target.files?.[0])}
          />
          <select
            aria-label="导入格式"
            className={`${inputClass} w-auto`}
            value={format}
            onChange={(e) => setFormat(e.target.value as Format)}
          >
            <option value="json">JSON</option>
            <option value="csv">CSV</option>
          </select>
        </div>
        <textarea
          aria-label="导入内容"
          className={`${inputClass} mt-3 h-40 font-mono text-xs`}
          placeholder="或在此粘贴 JSON / CSV 内容"
          value={content}
          onChange={(e) => setContent(e.target.value)}
        />
        {error && <p className="mt-2 text-sm text-danger-text">{error}</p>}
        <div className="mt-4 flex justify-end gap-2">
          <button type="button" className={btnSecondary} onClick={onClose} disabled={busy}>
            取消
          </button>
          <button type="button" className={btnPrimary} onClick={() => void handleImport()} disabled={busy}>
            {busy ? '导入中…' : '开始导入'}
          </button>
        </div>
      </section>
    </CenteredDialog>
  );
}
