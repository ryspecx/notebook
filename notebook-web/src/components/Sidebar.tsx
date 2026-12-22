import { useEffect, useRef, useState } from 'react';
import type { SubmitEvent } from 'react';
import { errorMessage } from '../api';
import type { Category, Meta, Tag, User } from '../types';
import { initialOf } from '../utils/format';
import {
  BookIcon,
  CloseIcon,
  ExportIcon,
  ExternalLinkIcon,
  FolderIcon,
  ImportIcon,
  LogOutIcon,
  NoteIcon,
  PlusIcon,
  TagIcon,
  TrashIcon,
} from './Icons';

/** 侧边栏属性。 */
interface SidebarProps {
  user: User;
  meta: Meta | null;
  categories: Category[];
  tags: Tag[];
  activeCategoryId: number | null;
  activeTagId: number | null;
  onSelectCategory: (id: number | null) => void;
  onSelectTag: (id: number | null) => void;
  onCreateCategory: (name: string) => Promise<void>;
  onCreateTag: (name: string) => Promise<void>;
  onDeleteCategory: (category: Category) => void;
  onDeleteTag: (tag: Tag) => void;
  onExport: () => Promise<void>;
  onImport: () => Promise<void>;
  onLogout: () => void;
  onClose: () => void;
}

/** 新建分类或标签的模式。 */
type AddKind = 'category' | 'tag' | null;

/** 左侧导航栏：分类、标签与用户信息。 */
export function Sidebar({
  user,
  meta,
  categories,
  tags,
  activeCategoryId,
  activeTagId,
  onSelectCategory,
  onSelectTag,
  onCreateCategory,
  onCreateTag,
  onDeleteCategory,
  onDeleteTag,
  onExport,
  onImport,
  onLogout,
  onClose,
}: SidebarProps) {
  const [addKind, setAddKind] = useState<AddKind>(null);
  const [name, setName] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [transferring, setTransferring] = useState<'export' | 'import' | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (addKind) {
      inputRef.current?.focus();
    }
  }, [addKind]);

  const startAdd = (kind: Exclude<AddKind, null>) => {
    setAddKind(kind);
    setName('');
    setError('');
  };

  const cancelAdd = () => {
    setAddKind(null);
    setName('');
    setError('');
  };

  const submitAdd = async (event: SubmitEvent) => {
    event.preventDefault();
    const value = name.trim();
    if (!value || !addKind) {
      return;
    }
    setBusy(true);
    setError('');
    try {
      if (addKind === 'category') {
        await onCreateCategory(value);
      } else {
        await onCreateTag(value);
      }
      cancelAdd();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const renderAddForm = (kind: Exclude<AddKind, null>) => {
    if (addKind !== kind) {
      return null;
    }
    return (
      <form className="sidebar__add-form" onSubmit={submitAdd}>
        <input
          ref={inputRef}
          value={name}
          onChange={(event) => setName(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Escape') {
              cancelAdd();
            }
          }}
          placeholder={kind === 'category' ? '分类名称' : '标签名称'}
          maxLength={32}
          disabled={busy}
        />
        <button type="submit" className="sidebar__add-submit" disabled={busy || !name.trim()}>
          {busy ? '…' : '添加'}
        </button>
        {error && <p className="sidebar__add-error">{error}</p>}
      </form>
    );
  };

  const runTransfer = async (kind: 'export' | 'import') => {
    setTransferring(kind);
    try {
      await (kind === 'export' ? onExport() : onImport());
    } finally {
      setTransferring(null);
    }
  };

  const uncategorizedCount = categories.find((item) => item.id === 0)?.noteCount ?? 0;
  const visibleCategories = categories.filter((item) => item.id !== 0);

  return (
    <aside className="sidebar">
      <div className="sidebar__brand-row">
        <div className="sidebar__brand">
          <span className="brand-mark">N</span>
          <div>
            <p className="brand-name">Notebook</p>
            <p className="brand-sub">PERSONAL NOTES</p>
          </div>
        </div>
        <button type="button" className="sidebar__close" onClick={onClose} aria-label="关闭侧边栏">
          <CloseIcon size={16} />
        </button>
      </div>

      <nav className="sidebar__nav">
        <div className="sidebar__section">
          <div className="sidebar__section-head">
            <span>分类</span>
            <button
              type="button"
              className="sidebar__add"
              onClick={() => startAdd('category')}
              aria-label="新建分类"
              title="新建分类"
            >
              <PlusIcon size={13} />
            </button>
          </div>
          <button
            type="button"
            className={`sidebar__item ${activeCategoryId === null && activeTagId === null ? 'is-active' : ''}`}
            onClick={() => onSelectCategory(null)}
          >
            <NoteIcon size={15} />
            <span>全部笔记</span>
          </button>
          <div
            className={`sidebar__item-row ${activeCategoryId === 0 ? 'is-active' : ''}`}
          >
            <button
              type="button"
              className="sidebar__item"
              onClick={() => onSelectCategory(0)}
            >
              <FolderIcon size={15} />
              <span className="sidebar__label">未分类</span>
              <span className="sidebar__count">{uncategorizedCount}</span>
            </button>
            {/* 占位元素，与分类行的删除按钮等宽，保证各分类的数量列垂直对齐 */}
            <span className="sidebar__remove-placeholder" aria-hidden="true" />
          </div>
          {visibleCategories.map((category) => (
            <div
              key={category.id}
              className={`sidebar__item-row ${activeCategoryId === category.id ? 'is-active' : ''}`}
            >
              <button
                type="button"
                className="sidebar__item"
                onClick={() => onSelectCategory(category.id)}
              >
                <FolderIcon size={15} />
                <span className="sidebar__label">{category.name}</span>
                <span className="sidebar__count">{category.noteCount}</span>
              </button>
              <button
                type="button"
                className="sidebar__remove"
                title="删除分类"
                aria-label={`删除分类 ${category.name}`}
                onClick={() => onDeleteCategory(category)}
              >
                <TrashIcon size={12} />
              </button>
            </div>
          ))}
          {renderAddForm('category')}
        </div>

        <div className="sidebar__section">
          <div className="sidebar__section-head">
            <span>标签</span>
            <button
              type="button"
              className="sidebar__add"
              onClick={() => startAdd('tag')}
              aria-label="新建标签"
              title="新建标签"
            >
              <PlusIcon size={13} />
            </button>
          </div>
          {tags.length === 0 ? (
            <p className="sidebar__hint">还没有标签，笔记里也能直接创建。</p>
          ) : (
            <div className="tag-cloud">
              {tags.map((tag) => (
                <span
                  key={tag.id}
                  className={`tag-pill ${activeTagId === tag.id ? 'is-active' : ''}`}
                >
                  <button
                    type="button"
                    className="tag-pill__name"
                    onClick={() => onSelectTag(tag.id)}
                  >
                    <TagIcon size={11} />
                    {tag.name}
                    <span className="tag-pill__count">{tag.noteCount}</span>
                  </button>
                  <button
                    type="button"
                    className="tag-pill__remove"
                    title="删除标签"
                    aria-label={`删除标签 ${tag.name}`}
                    onClick={() => onDeleteTag(tag)}
                  >
                    <CloseIcon size={10} />
                  </button>
                </span>
              ))}
            </div>
          )}
          {renderAddForm('tag')}
        </div>
      </nav>

      <div className="sidebar__footer">
        <div className="sidebar__user">
          <span className="avatar">{initialOf(user.displayName || user.username)}</span>
          <div className="sidebar__user-info">
            <p className="sidebar__user-name">{user.displayName || user.username}</p>
            <p className="sidebar__user-handle">@{user.username}</p>
          </div>
          <button
            type="button"
            className="sidebar__logout"
            onClick={onLogout}
            title="退出登录"
            aria-label="退出登录"
          >
            <LogOutIcon size={15} />
          </button>
        </div>

        <div className="sidebar__transfer">
          <button
            type="button"
            className="sidebar__transfer-btn"
            onClick={() => void runTransfer('export')}
            disabled={transferring !== null}
            title="将全部笔记导出到 export 目录"
          >
            <ExportIcon size={13} />
            {transferring === 'export' ? '导出中…' : '导出'}
          </button>
          <button
            type="button"
            className="sidebar__transfer-btn"
            onClick={() => void runTransfer('import')}
            disabled={transferring !== null}
            title="从 import 目录导入笔记"
          >
            <ImportIcon size={13} />
            {transferring === 'import' ? '导入中…' : '导入'}
          </button>
        </div>

        <div className="sidebar__meta">
          <p className="sidebar__meta-row">
            <span className="sidebar__version">{meta?.version ?? 'v0.0.1'}</span>
            <span>{meta?.author ?? 'Robin.Young'}</span>
          </p>
          <a
            className="sidebar__repo"
            href={meta?.repository ?? 'https://github.com/ryspecx/notebook'}
            target="_blank"
            rel="noreferrer"
          >
            <BookIcon size={12} />
            <span>ryspecx/notebook</span>
            <ExternalLinkIcon size={11} />
          </a>
          <a
            className="sidebar__repo"
            href="https://github.com/ryspecx/spm"
            target="_blank"
            rel="noreferrer"
          >
            <BookIcon size={12} />
            <span>ryspecx/spm</span>
            <ExternalLinkIcon size={11} />
          </a>
        </div>
      </div>
    </aside>
  );
}
