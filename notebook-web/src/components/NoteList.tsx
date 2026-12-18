import type { Note } from '../types';
import { excerpt, formatRelative } from '../utils/format';
import { MenuIcon, NoteIcon, PlusIcon, SearchIcon, CloseIcon } from './Icons';

/** 笔记列表属性。 */
interface NoteListProps {
  notes: Note[];
  activeId: number | null;
  loading: boolean;
  title: string;
  search: string;
  filterActive: boolean;
  onSearchChange: (value: string) => void;
  onCreate: () => void;
  onSelect: (note: Note) => void;
  onOpenSidebar: () => void;
  onClearFilter: () => void;
}

/** 中间栏：笔记列表与搜索。 */
export function NoteList({
  notes,
  activeId,
  loading,
  title,
  search,
  filterActive,
  onSearchChange,
  onCreate,
  onSelect,
  onOpenSidebar,
  onClearFilter,
}: NoteListProps) {
  return (
    <section className="note-list">
      <header className="note-list__head">
        <div className="note-list__title-row">
          <button
            type="button"
            className="note-list__menu"
            onClick={onOpenSidebar}
            aria-label="打开侧边栏"
          >
            <MenuIcon size={17} />
          </button>
          <h2 className="note-list__title">{title}</h2>
          <span className="note-list__count">{notes.length} 篇</span>
          <button type="button" className="btn btn--primary note-list__new" onClick={onCreate}>
            <PlusIcon size={14} />
            <span>新建</span>
          </button>
        </div>
        <div className="search">
          <SearchIcon size={14} />
          <input
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder="搜索标题或正文…"
            aria-label="搜索笔记"
          />
          {search && (
            <button
              type="button"
              className="search__clear"
              onClick={() => onSearchChange('')}
              aria-label="清空搜索"
            >
              <CloseIcon size={12} />
            </button>
          )}
        </div>
      </header>

      <div className="note-list__scroll">
        {loading ? (
          <div className="note-skeleton-group" aria-hidden="true">
            {[0, 1, 2].map((item) => (
              <div key={item} className="note-skeleton">
                <span className="note-skeleton__line note-skeleton__line--title" />
                <span className="note-skeleton__line" />
                <span className="note-skeleton__line note-skeleton__line--short" />
              </div>
            ))}
          </div>
        ) : notes.length === 0 ? (
          <div className="note-list__empty">
            <span className="note-list__empty-glyph">
              <NoteIcon size={26} />
            </span>
            <p className="note-list__empty-title">
              {search || filterActive ? '没有找到匹配的笔记' : '这里还空着'}
            </p>
            <p className="note-list__empty-text">
              {search || filterActive
                ? '换个关键词，或清除当前的筛选条件。'
                : '写下的第一行，往往是故事的开始。'}
            </p>
            {search || filterActive ? (
              <button type="button" className="btn btn--ghost" onClick={onClearFilter}>
                清除筛选
              </button>
            ) : (
              <button type="button" className="btn btn--ghost" onClick={onCreate}>
                新建一篇笔记
              </button>
            )}
          </div>
        ) : (
          <div className="note-list__items">
            {notes.map((note) => (
              <button
                key={note.id}
                type="button"
                className={`note-card ${activeId === note.id ? 'is-active' : ''}`}
                onClick={() => onSelect(note)}
              >
                <span className="note-card__title">{note.title}</span>
                <span className="note-card__excerpt">{excerpt(note.content)}</span>
                <span className="note-card__meta">
                  {note.category && (
                    <span className="note-card__category">{note.category}</span>
                  )}
                  <span>{formatRelative(note.updatedAt)}</span>
                  {note.tags.length > 0 && (
                    <span className="note-card__tags">
                      {note.tags.slice(0, 3).map((tag) => (
                        <span key={tag.id} className="note-card__tag">
                          #{tag.name}
                        </span>
                      ))}
                    </span>
                  )}
                </span>
              </button>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}
