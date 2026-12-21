import { useState } from 'react';
import type { MouseEvent } from 'react';
import { errorMessage } from '../api';

/** 确认对话框属性。 */
interface ConfirmDialogProps {
  title: string;
  description?: string;
  confirmText?: string;
  onCancel: () => void;
  onConfirm: () => Promise<void>;
  onError: (message: string) => void;
}

/** 通用二次确认对话框。 */
export function ConfirmDialog({
  title,
  description,
  confirmText = '删除',
  onCancel,
  onConfirm,
  onError,
}: ConfirmDialogProps) {
  const [busy, setBusy] = useState(false);

  const handleConfirm = async () => {
    setBusy(true);
    try {
      await onConfirm();
    } catch (err) {
      onError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const stopPropagation = (event: MouseEvent) => event.stopPropagation();

  return (
    <div className="dialog-backdrop" onClick={busy ? undefined : onCancel}>
      <div className="dialog" role="dialog" aria-modal="true" onClick={stopPropagation}>
        <h3>{title}</h3>
        {description && <p>{description}</p>}
        <div className="dialog__actions">
          <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
            取消
          </button>
          <button type="button" className="btn btn--danger" onClick={handleConfirm} disabled={busy}>
            {busy ? '处理中…' : confirmText}
          </button>
        </div>
      </div>
    </div>
  );
}
