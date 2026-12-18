import { useCallback, useEffect, useState } from 'react';
import type { ChangeEvent } from 'react';
import { api, errorMessage } from '../api';
import type { Category, Note, NoteFormat, NotePayload, Tag } from '../types';
import { countChars, formatDateTime, formatRelative } from '../utils/format';
import { MarkdownPreview } from './MarkdownPreview';
import { TagInput } from './TagInput';
import {
  ArrowLeftIcon,
  CheckIcon,
  CloseIcon,
  ColumnsIcon,
  EyeIcon,
  FolderIcon,
  PencilIcon,
  TrashIcon,
} from './Icons';

/** 编辑器内部草稿。 */
interface Draft {
  title: string;
  content: string;
  format: NoteFormat;
  categoryId: number | null;
  tags: string[];
}

/** 编辑器属性。 */
interface NoteEditorProps {
  note: Note | null;
  categories: Category[];
  availableTags: Tag[];
  onSaved: (note: Note) => void;
  onRequestDelete: (note: Note) => void;
  onClose: (dirty: boolean) => void;
  onError: (message: string) => void;
}

/** 视图模式。 */
type ViewMode = 'edit' | 'split' | 'preview';

/** 将笔记转换为草稿。 */
function toDraft(note: Note | null): Draft {
  return {
    title: note?.title ?? '',
    content: note?.content ?? '',
    format: note?.format ?? 'markdown',
    categoryId: note?.categoryId ?? null,
    tags: note?.tags.map((tag) => tag.name) ?? [],
  };
}

/** 笔记编辑器，支持 Markdown 编辑与预览。 */
export function NoteEditor({
  note,
  categories,
  availableTags,
  onSaved,
  onRequestDelete,
  onClose,
  onError,
}: NoteEditorProps) {
  const [draft, setDraft] = useState<Draft>(() => toDraft(note));
  const [baseline, setBaseline] = useState(() => JSON.stringify(toDraft(note)));
  const [view, setView] = useState<ViewMode>('split');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [savedAt, setSavedAt] = useState<string | null>(note?.updatedAt ?? null);

  const dirty = JSON.stringify(draft) !== baseline;
  const effectiveView: ViewMode = draft.format === 'text' ? 'edit' : view;
  const categoryName = categories.find((item) => item.id === draft.categoryId)?.name ?? '未分类';

  const patch = (changes: Partial<Draft>) => {
    setDraft((current) => ({ ...current, ...changes }));
  };

  const save = useCallback(async () => {
    if (saving) {
      return;
    }
    setSaving(true);
    setError('');
    try {
      const payload: NotePayload = {
        title: draft.title,
        content: draft.content,
        format: draft.format,
        categoryId: draft.categoryId,
        tags: draft.tags,
      };
      const saved = note
        ? await api.updateNote(note.id, payload)
        : await api.createNote(payload);
      const next: Draft = {
        title: saved.title,
        content: saved.content,
        format: saved.format,
        categoryId: saved.categoryId,
        tags: saved.tags.map((tag) => tag.name),
      };
      setDraft(next);
      setBaseline(JSON.stringify(next));
      setSavedAt(saved.updatedAt);
      onSaved(saved);
    } catch (err) {
      const message = errorMessage(err);
      setError(message);
      onError(message);
    } finally {
      setSaving(false);
    }
  }, [draft, note, onError, onSaved, saving]);

  useEffect(() => {
    const handleShortcut = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
        event.preventDefault();
        void save();
      }
    };
    window.addEventListener('keydown', handleShortcut);
    return () => window.removeEventListener('keydown', handleShortcut);
  }, [save]);

  const changeFormat = (format: NoteFormat) => {
    patch({ format });
    if (format === 'text' && view !== 'edit') {
      setView('edit');
    }
  };

  return (
    <div className="editor">
      <div className="editor__topbar">
        <button
          type="button"
          className="editor__back"
          onClick={() => onClose(dirty)}
          aria-label="返回列表"
        >
          <ArrowLeftIcon size={16} />
        </button>
        <div className="editor__crumb">
          <FolderIcon size={11} />
          <strong>{categoryName}</strong>
          <span className="editor__crumb-sep">/</span>
          <span>{note ? '编辑笔记' : '新建笔记'}</span>
        </div>
        <div className="editor__actions">
          <div className="segmented" role="group" aria-label="内容格式">
            <button
              type="button"
              className={draft.format === 'markdown' ? 'is-active' : ''}
              onClick={() => changeFormat('markdown')}
            >
              <PencilIcon size={11} />
              Markdown
            </button>
            <button
              type="button"
              className={draft.format === 'text' ? 'is-active' : ''}
              onClick={() => changeFormat('text')}
            >
              纯文本
            </button>
          </div>

          {draft.format === 'markdown' && (
            <div className="segmented" role="group" aria-label="视图模式">
              <button
                type="button"
                className={view === 'edit' ? 'is-active' : ''}
                onClick={() => setView('edit')}
                title="仅编辑"
              >
                <PencilIcon size={11} />
              </button>
              <button
                type="button"
                className={view === 'split' ? 'is-active' : ''}
                onClick={() => setView('split')}
                title="分栏"
              >
                <ColumnsIcon size={11} />
              </button>
              <button
                type="button"
                className={view === 'preview' ? 'is-active' : ''}
                onClick={() => setView('preview')}
                title="仅预览"
              >
                <EyeIcon size={11} />
              </button>
            </div>
          )}

          {note && (
            <button
              type="button"
              className="btn btn--icon btn--danger-ghost"
              onClick={() => onRequestDelete(note)}
              title="删除笔记"
              aria-label="删除笔记"
            >
              <TrashIcon size={15} />
            </button>
          )}

          <button
            type="button"
            className="btn btn--primary"
            onClick={() => void save()}
            disabled={saving}
          >
            <CheckIcon size={13} />
            {saving ? '保存中…' : '保存'}
          </button>

          <button
            type="button"
            className="btn btn--icon btn--ghost editor__close"
            onClick={() => onClose(dirty)}
            title="关闭笔记"
            aria-label="关闭笔记"
          >
            <CloseIcon size={15} />
          </button>
        </div>
      </div>

      <div className="editor__scroll">
        <div className="editor__title-block">
          <div className="editor__title-head">
            <span className="editor__title-label">标题</span>
            <span className="editor__title-hint">留空将自动保存为「无标题笔记」</span>
          </div>
          <input
            className="editor__title-input"
            value={draft.title}
            onChange={(event) => patch({ title: event.target.value })}
            placeholder="在这里输入笔记标题…"
            maxLength={200}
            aria-label="笔记标题"
          />
        </div>

        <div className="editor__meta">
          <label className="editor__meta-field">
            <span>分类</span>
            <select
              className="select"
              value={draft.categoryId ?? ''}
              onChange={(event: ChangeEvent<HTMLSelectElement>) =>
                patch({ categoryId: event.target.value ? Number(event.target.value) : null })
              }
            >
              <option value="">未分类</option>
              {categories
                .filter((category) => category.id !== 0)
                .map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name}
                  </option>
                ))}
            </select>
          </label>
          <div className="editor__meta-field editor__meta-field--tags">
            <span>标签</span>
            <TagInput
              value={draft.tags}
              suggestions={availableTags}
              onChange={(tags) => patch({ tags })}
            />
          </div>
          <span className="editor__meta-time">
            {savedAt ? `更新于 ${formatDateTime(savedAt)}` : '尚未保存'}
          </span>
        </div>

        {error && <p className="editor__error">{error}</p>}

        <div
          className={`editor__body ${effectiveView === 'split' ? 'editor__body--split' : ''} ${
            effectiveView === 'preview' ? 'editor__body--preview' : ''
          }`}
        >
          {effectiveView !== 'preview' && (
            <div className="editor__pane">
              <textarea
                className="editor__textarea"
                value={draft.content}
                onChange={(event) => patch({ content: event.target.value })}
                placeholder={
                  draft.format === 'markdown'
                    ? '开始记录…  支持 # 标题、**加粗**、- 列表、`代码` 等 Markdown 语法'
                    : '开始记录…'
                }
                spellCheck={false}
                aria-label="笔记正文"
              />
            </div>
          )}
          {draft.format === 'markdown' && effectiveView !== 'edit' && (
            <div className="editor__pane editor__preview">
              <MarkdownPreview content={draft.content} />
            </div>
          )}
        </div>
      </div>

      <footer className="editor__status">
        <span className={`status-dot ${dirty ? 'is-dirty' : ''}`} />
        <span>{saving ? '保存中…' : dirty ? '有未保存的修改' : savedAt ? `已保存 · ${formatRelative(savedAt)}` : '已保存'}</span>
        <span className="editor__status-divider" />
        <span>{countChars(draft.content)} 字</span>
        <span className="editor__status-divider" />
        <span>{draft.format === 'markdown' ? 'Markdown' : '纯文本'}</span>
        <span className="editor__status-right">Ctrl / ⌘ + S 保存</span>
      </footer>
    </div>
  );
}
