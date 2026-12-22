import { useCallback, useEffect, useState } from 'react';
import { api, errorMessage } from '../api';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { CheckIcon, CloseIcon, PlusIcon } from '../components/Icons';
import { NoteEditor } from '../components/NoteEditor';
import { NoteList } from '../components/NoteList';
import { Sidebar } from '../components/Sidebar';
import { useAuth } from '../context/authContext';
import type { Category, Meta, Note, Tag } from '../types';

/** 当前编辑状态。 */
type Selection = { kind: 'empty' } | { kind: 'note'; note: Note } | { kind: 'new' };

/** 确认对话框状态。 */
interface ConfirmState {
  title: string;
  description?: string;
  confirmText: string;
  action: () => Promise<void>;
}

/** 提示消息状态。 */
interface ToastState {
  key: number;
  message: string;
  tone: 'success' | 'error';
}

/** 主工作区：侧边栏、笔记列表与编辑器。 */
export function WorkspacePage() {
  const { user, logout } = useAuth();

  const [meta, setMeta] = useState<Meta | null>(null);
  const [categories, setCategories] = useState<Category[]>([]);
  const [tags, setTags] = useState<Tag[]>([]);
  const [notes, setNotes] = useState<Note[]>([]);
  const [notesLoading, setNotesLoading] = useState(true);
  const [selection, setSelection] = useState<Selection>({ kind: 'empty' });
  const [filterCategory, setFilterCategory] = useState<number | null>(null);
  const [filterTag, setFilterTag] = useState<number | null>(null);
  const [search, setSearch] = useState('');
  const [notesVersion, setNotesVersion] = useState(0);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [confirm, setConfirm] = useState<ConfirmState | null>(null);
  const [toast, setToast] = useState<ToastState | null>(null);

  const notify = useCallback((message: string, tone: 'success' | 'error' = 'success') => {
    setToast({ key: Date.now(), message, tone });
  }, []);

  const notifyError = useCallback((message: string) => notify(message, 'error'), [notify]);

  useEffect(() => {
    if (!toast) {
      return;
    }
    const timer = window.setTimeout(() => setToast(null), 3200);
    return () => window.clearTimeout(timer);
  }, [toast]);

  const reloadLibrary = useCallback(async () => {
    try {
      const [categoryList, tagList] = await Promise.all([api.categories(), api.tags()]);
      setCategories(categoryList);
      setTags(tagList);
    } catch (err) {
      notifyError(errorMessage(err));
    }
  }, [notifyError]);

  useEffect(() => {
    let active = true;
    Promise.all([api.meta(), api.categories(), api.tags()])
      .then(([metaData, categoryList, tagList]) => {
        if (!active) {
          return;
        }
        setMeta(metaData);
        setCategories(categoryList);
        setTags(tagList);
      })
      .catch((err) => {
        if (active) {
          notifyError(errorMessage(err));
        }
      });
    return () => {
      active = false;
    };
  }, [notifyError]);

  useEffect(() => {
    let active = true;
    const keyword = search.trim();
    const timer = window.setTimeout(
      () => {
        setNotesLoading(true);
        api
          .notes({ categoryId: filterCategory, tagId: filterTag, q: keyword })
          .then((list) => {
            if (!active) {
              return;
            }
            setNotes(list);
            setSelection((prev) => {
              if (prev.kind !== 'note') {
                return prev;
              }
              const fresh = list.find((item) => item.id === prev.note.id);
              return fresh ? { kind: 'note', note: fresh } : prev;
            });
          })
          .catch((err) => {
            if (active) {
              notifyError(errorMessage(err));
            }
          })
          .finally(() => {
            if (active) {
              setNotesLoading(false);
            }
          });
      },
      keyword ? 260 : 0,
    );
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [filterCategory, filterTag, search, notesVersion, notifyError]);

  const refreshNotes = useCallback(() => {
    setNotesVersion((value) => value + 1);
  }, []);

  const handleCreateCategory = useCallback(
    async (name: string) => {
      const category = await api.createCategory(name);
      setCategories((prev) =>
        [...prev, category].sort((a, b) => a.name.localeCompare(b.name, 'zh-CN')),
      );
      notify('分类已创建');
    },
    [notify],
  );

  const handleCreateTag = useCallback(
    async (name: string) => {
      const tag = await api.createTag(name);
      setTags((prev) => [...prev, tag].sort((a, b) => a.name.localeCompare(b.name, 'zh-CN')));
      notify('标签已创建');
    },
    [notify],
  );

  const requestDeleteCategory = (category: Category) => {
    setConfirm({
      title: `删除分类「${category.name}」？`,
      description: '分类下的笔记会保留，只是不再属于该分类。',
      confirmText: '删除分类',
      action: async () => {
        await api.deleteCategory(category.id);
        if (filterCategory === category.id) {
          setFilterCategory(null);
        }
        setSelection((prev) =>
          prev.kind === 'note' && prev.note.categoryId === category.id
            ? { kind: 'note', note: { ...prev.note, categoryId: null, category: '' } }
            : prev,
        );
        await reloadLibrary();
        refreshNotes();
        setConfirm(null);
        notify('分类已删除');
      },
    });
  };

  const requestDeleteTag = (tag: Tag) => {
    setConfirm({
      title: `删除标签「${tag.name}」？`,
      description: '删除后，笔记上的该标签也会一并移除。',
      confirmText: '删除标签',
      action: async () => {
        await api.deleteTag(tag.id);
        if (filterTag === tag.id) {
          setFilterTag(null);
        }
        setSelection((prev) =>
          prev.kind === 'note'
            ? {
                kind: 'note',
                note: { ...prev.note, tags: prev.note.tags.filter((item) => item.id !== tag.id) },
              }
            : prev,
        );
        await reloadLibrary();
        refreshNotes();
        setConfirm(null);
        notify('标签已删除');
      },
    });
  };

  const handleSaved = useCallback(
    (saved: Note) => {
      setSelection({ kind: 'note', note: saved });
      refreshNotes();
      void reloadLibrary();
      notify('笔记已保存');
    },
    [notify, refreshNotes, reloadLibrary],
  );

  const handleExport = useCallback(async () => {
    try {
      const result = await api.exportNotes();
      notify(`已导出 ${result.count} 篇笔记到 ${result.dir}`);
    } catch (err) {
      notifyError(errorMessage(err));
    }
  }, [notify, notifyError]);

  const handleImport = useCallback(async () => {
    try {
      const result = await api.importNotes();
      await reloadLibrary();
      refreshNotes();
      const skipped = result.skipped > 0 ? `，跳过 ${result.skipped} 项` : '';
      notify(`已导入 ${result.imported} 篇笔记${skipped}`);
    } catch (err) {
      notifyError(errorMessage(err));
    }
  }, [notify, notifyError, reloadLibrary, refreshNotes]);

  const requestCloseEditor = (dirty: boolean) => {
    if (!dirty) {
      setSelection({ kind: 'empty' });
      return;
    }
    setConfirm({
      title: '放弃未保存的修改？',
      description: '关闭编辑区后，本次尚未保存的内容将不会保留。',
      confirmText: '放弃并关闭',
      action: async () => {
        setSelection({ kind: 'empty' });
        setConfirm(null);
      },
    });
  };

  const requestDeleteNote = (note: Note) => {
    setConfirm({
      title: '删除这篇笔记？',
      description: `「${note.title}」将被永久删除，此操作不可撤销。`,
      confirmText: '删除笔记',
      action: async () => {
        await api.deleteNote(note.id);
        setSelection({ kind: 'empty' });
        await reloadLibrary();
        refreshNotes();
        setConfirm(null);
        notify('笔记已删除');
      },
    });
  };

  const selectCategory = (id: number | null) => {
    setFilterCategory(id);
    setFilterTag(null);
    setSidebarOpen(false);
  };

  const selectTag = (id: number | null) => {
    setFilterTag(id);
    setFilterCategory(null);
    setSidebarOpen(false);
  };

  const clearFilters = () => {
    setFilterCategory(null);
    setFilterTag(null);
    setSearch('');
  };

  if (!user) {
    return null;
  }

  const listTitle =
    filterCategory !== null
      ? filterCategory === 0
        ? '未分类'
        : categories.find((item) => item.id === filterCategory)?.name ?? '笔记'
      : filterTag
        ? `# ${tags.find((item) => item.id === filterTag)?.name ?? ''}`
        : '全部笔记';

  return (
    <div
      className={`workspace ${selection.kind !== 'empty' ? 'workspace--editing' : ''} ${
        sidebarOpen ? 'workspace--sidebar-open' : ''
      }`}
    >
      <Sidebar
        user={user}
        meta={meta}
        categories={categories}
        tags={tags}
        activeCategoryId={filterCategory}
        activeTagId={filterTag}
        onSelectCategory={selectCategory}
        onSelectTag={selectTag}
        onCreateCategory={handleCreateCategory}
        onCreateTag={handleCreateTag}
        onDeleteCategory={requestDeleteCategory}
        onDeleteTag={requestDeleteTag}
        onExport={handleExport}
        onImport={handleImport}
        onLogout={() => void logout()}
        onClose={() => setSidebarOpen(false)}
      />

      <button
        type="button"
        className="workspace__backdrop"
        onClick={() => setSidebarOpen(false)}
        aria-label="关闭侧边栏"
      />

      <NoteList
        notes={notes}
        activeId={selection.kind === 'note' ? selection.note.id : null}
        loading={notesLoading}
        title={listTitle}
        search={search}
        filterActive={filterCategory !== null || filterTag !== null}
        onSearchChange={setSearch}
        onCreate={() => {
          setSelection({ kind: 'new' });
          setSidebarOpen(false);
        }}
        onSelect={(note) => setSelection({ kind: 'note', note })}
        onOpenSidebar={() => setSidebarOpen(true)}
        onClearFilter={clearFilters}
      />

      <main className="workspace__main">
        {selection.kind === 'empty' ? (
          <EmptyState onCreate={() => setSelection({ kind: 'new' })} />
        ) : (
          <NoteEditor
            key={selection.kind === 'note' ? `note-${selection.note.id}` : 'new-note'}
            note={selection.kind === 'note' ? selection.note : null}
            categories={categories}
            availableTags={tags}
            onSaved={handleSaved}
            onRequestDelete={requestDeleteNote}
            onClose={requestCloseEditor}
            onError={notifyError}
          />
        )}
      </main>

      {confirm && (
        <ConfirmDialog
          title={confirm.title}
          description={confirm.description}
          confirmText={confirm.confirmText}
          onCancel={() => setConfirm(null)}
          onConfirm={confirm.action}
          onError={notifyError}
        />
      )}

      {toast && (
        <div
          key={toast.key}
          className={`toast ${toast.tone === 'error' ? 'toast--error' : ''}`}
          role="status"
        >
          {toast.tone === 'success' ? <CheckIcon size={13} /> : <CloseIcon size={13} />}
          <span>{toast.message}</span>
        </div>
      )}
    </div>
  );
}

/** 未选中笔记时的引导视图。 */
function EmptyState({ onCreate }: { onCreate: () => void }) {
  return (
    <div className="empty-state">
      <span className="empty-state__mark" aria-hidden="true">
        “
      </span>
      <p className="empty-state__kicker">A QUIET PLACE TO THINK</p>
      <h2 className="empty-state__title">
        选择一篇笔记
        <br />
        或开始新的记录
      </h2>
      <p className="empty-state__text">写下此刻的想法，哪怕只有一行。文字会记得。</p>
      <button type="button" className="btn btn--primary" onClick={onCreate}>
        <PlusIcon size={14} />
        新建笔记
      </button>
      <p className="empty-state__hint">
        快捷键 <kbd>Ctrl</kbd> / <kbd>⌘</kbd> + <kbd>S</kbd> 保存
      </p>
    </div>
  );
}
