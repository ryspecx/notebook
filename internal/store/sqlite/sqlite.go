// Package sqlite 基于 SQLite 实现 store.Store 接口。
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 纯 Go SQLite 驱动

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/store"
)

// Store 基于 SQLite 的数据存储实现。
type Store struct {
	db *sql.DB
}

// schema 数据库初始化语句，所有表结构均在此定义。
const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT    NOT NULL UNIQUE,
	display_name  TEXT    NOT NULL DEFAULT '',
	password_hash TEXT    NOT NULL,
	created_at    INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT    PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS categories (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name       TEXT    NOT NULL,
	created_at INTEGER NOT NULL,
	UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS tags (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name       TEXT    NOT NULL,
	created_at INTEGER NOT NULL,
	UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS notes (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
	title       TEXT    NOT NULL,
	content     TEXT    NOT NULL DEFAULT '',
	format      TEXT    NOT NULL DEFAULT 'markdown',
	created_at  INTEGER NOT NULL,
	updated_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notes_user_updated ON notes(user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);

CREATE TABLE IF NOT EXISTS note_tags (
	note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
	tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
	PRIMARY KEY (note_id, tag_id)
);
`

// Open 打开或创建数据库并完成建表。
func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
	}

	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(4)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化数据库结构失败: %w", err)
	}
	return &Store{db: db}, nil
}

// Close 关闭数据库连接。
func (s *Store) Close() error {
	return s.db.Close()
}

// CreateUser 创建用户，用户名重复时返回 store.ErrConflict。
func (s *Store) CreateUser(ctx context.Context, username, displayName, passwordHash string) (model.User, error) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users(username, display_name, password_hash, created_at) VALUES(?, ?, ?, ?)`,
		username, displayName, passwordHash, now.UnixMilli())
	if err != nil {
		return model.User{}, wrapWriteError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, err
	}
	return model.User{ID: id, Username: username, DisplayName: displayName, CreatedAt: now}, nil
}

// GetUserByUsername 按用户名查询用户。
func (s *Store) GetUserByUsername(ctx context.Context, username string) (model.UserWithSecret, error) {
	var (
		user model.UserWithSecret
		ms   int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, display_name, password_hash, created_at FROM users WHERE username = ?`,
		username).Scan(&user.ID, &user.Username, &user.DisplayName, &user.PasswordHash, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return model.UserWithSecret{}, store.ErrNotFound
	}
	if err != nil {
		return model.UserWithSecret{}, err
	}
	user.CreatedAt = fromMillis(ms)
	return user, nil
}

// GetUserByID 按主键查询用户。
func (s *Store) GetUserByID(ctx context.Context, id int64) (model.User, error) {
	var (
		user model.User
		ms   int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, display_name, created_at FROM users WHERE id = ?`, id).
		Scan(&user.ID, &user.Username, &user.DisplayName, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, store.ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	user.CreatedAt = fromMillis(ms)
	return user, nil
}

// ListUsers 查询全部用户，按用户名排序。
func (s *Store) ListUsers(ctx context.Context) ([]model.User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, username, display_name, created_at FROM users ORDER BY username COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var (
			u  model.User
			ms int64
		)
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &ms); err != nil {
			return nil, err
		}
		u.CreatedAt = fromMillis(ms)
		users = append(users, u)
	}
	return users, rows.Err()
}

// CreateSession 保存登录会话。
func (s *Store) CreateSession(ctx context.Context, session model.Session) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions(token, user_id, expires_at) VALUES(?, ?, ?)`,
		session.Token, session.UserID, session.ExpiresAt.UnixMilli())
	return err
}

// GetSession 查询登录会话。
func (s *Store) GetSession(ctx context.Context, token string) (model.Session, error) {
	var (
		session model.Session
		ms      int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT token, user_id, expires_at FROM sessions WHERE token = ?`, token).
		Scan(&session.Token, &session.UserID, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Session{}, store.ErrNotFound
	}
	if err != nil {
		return model.Session{}, err
	}
	session.ExpiresAt = fromMillis(ms)
	return session, nil
}

// DeleteSession 删除登录会话。
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token)
	return err
}

// DeleteExpiredSessions 清理过期会话。
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, now.UnixMilli())
	return err
}

// ListCategories 查询用户的分类及笔记数量。
// 返回值首位固定为 ID=0 的「未分类」，用于统计和筛选未归类笔记。
func (s *Store) ListCategories(ctx context.Context, userID int64) ([]model.Category, error) {
	var uncategorized model.Category
	uncategorized.ID = 0
	uncategorized.Name = "未分类"
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notes WHERE user_id = ? AND category_id IS NULL`, userID,
	).Scan(&uncategorized.NoteCount); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.created_at, COUNT(n.id)
		FROM categories c
		LEFT JOIN notes n ON n.category_id = c.id
		WHERE c.user_id = ?
		GROUP BY c.id
		ORDER BY c.name COLLATE NOCASE`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0, 4)
	categories = append(categories, uncategorized)
	for rows.Next() {
		var (
			c  model.Category
			ms int64
		)
		if err := rows.Scan(&c.ID, &c.Name, &ms, &c.NoteCount); err != nil {
			return nil, err
		}
		c.CreatedAt = fromMillis(ms)
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// CreateCategory 创建分类。
func (s *Store) CreateCategory(ctx context.Context, userID int64, name string) (model.Category, error) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO categories(user_id, name, created_at) VALUES(?, ?, ?)`,
		userID, name, now.UnixMilli())
	if err != nil {
		return model.Category{}, wrapWriteError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Category{}, err
	}
	return model.Category{ID: id, Name: name, CreatedAt: now}, nil
}

// DeleteCategory 删除分类，分类下的笔记保留但分类置空。
func (s *Store) DeleteCategory(ctx context.Context, userID, id int64) error {
	return s.deleteOwned(ctx, "categories", userID, id)
}

// GetCategory 查询用户拥有的分类。
func (s *Store) GetCategory(ctx context.Context, userID, id int64) (model.Category, error) {
	var (
		c  model.Category
		ms int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, created_at FROM categories WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&c.ID, &c.Name, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Category{}, store.ErrNotFound
	}
	if err != nil {
		return model.Category{}, err
	}
	c.CreatedAt = fromMillis(ms)
	return c, nil
}

// ListTags 查询用户的标签及使用数量。
func (s *Store) ListTags(ctx context.Context, userID int64) ([]model.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.created_at, COUNT(nt.note_id)
		FROM tags t
		LEFT JOIN note_tags nt ON nt.tag_id = t.id
		WHERE t.user_id = ?
		GROUP BY t.id
		ORDER BY t.name COLLATE NOCASE`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		var (
			t  model.Tag
			ms int64
		)
		if err := rows.Scan(&t.ID, &t.Name, &ms, &t.NoteCount); err != nil {
			return nil, err
		}
		t.CreatedAt = fromMillis(ms)
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// CreateTag 创建标签。
func (s *Store) CreateTag(ctx context.Context, userID int64, name string) (model.Tag, error) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO tags(user_id, name, created_at) VALUES(?, ?, ?)`,
		userID, name, now.UnixMilli())
	if err != nil {
		return model.Tag{}, wrapWriteError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Tag{}, err
	}
	return model.Tag{ID: id, Name: name, CreatedAt: now}, nil
}

// GetTagByName 按名称查询用户标签。
func (s *Store) GetTagByName(ctx context.Context, userID int64, name string) (model.Tag, error) {
	var (
		t  model.Tag
		ms int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, created_at FROM tags WHERE user_id = ? AND name = ?`, userID, name).
		Scan(&t.ID, &t.Name, &ms)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Tag{}, store.ErrNotFound
	}
	if err != nil {
		return model.Tag{}, err
	}
	t.CreatedAt = fromMillis(ms)
	return t, nil
}

// DeleteTag 删除标签及笔记与标签的关联。
func (s *Store) DeleteTag(ctx context.Context, userID, id int64) error {
	return s.deleteOwned(ctx, "tags", userID, id)
}

// ListNotes 按条件查询笔记列表。
func (s *Store) ListNotes(ctx context.Context, filter model.NoteFilter) ([]model.Note, error) {
	query := `
		SELECT n.id, n.title, n.content, n.format, n.category_id, COALESCE(c.name, ''), n.created_at, n.updated_at
		FROM notes n
		LEFT JOIN categories c ON c.id = n.category_id
		WHERE n.user_id = ?`
	args := []any{filter.UserID}

	if filter.CategoryID != nil {
		// 分类 ID 0 表示「未分类」，仅出现在默认分类统计中。
		if *filter.CategoryID == 0 {
			query += ` AND n.category_id IS NULL`
		} else {
			query += ` AND n.category_id = ?`
			args = append(args, *filter.CategoryID)
		}
	}
	if filter.TagID != nil {
		query += ` AND EXISTS (SELECT 1 FROM note_tags nt WHERE nt.note_id = n.id AND nt.tag_id = ?)`
		args = append(args, *filter.TagID)
	}
	if filter.Query != "" {
		query += ` AND (instr(lower(n.title), lower(?)) > 0 OR instr(lower(n.content), lower(?)) > 0)`
		args = append(args, filter.Query, filter.Query)
	}
	query += ` ORDER BY n.updated_at DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]model.Note, 0)
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range notes {
		tags, err := s.noteTags(ctx, notes[i].ID)
		if err != nil {
			return nil, err
		}
		notes[i].Tags = tags
	}
	return notes, nil
}

// GetNote 查询单条笔记。
func (s *Store) GetNote(ctx context.Context, userID, id int64) (model.Note, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT n.id, n.title, n.content, n.format, n.category_id, COALESCE(c.name, ''), n.created_at, n.updated_at
		FROM notes n
		LEFT JOIN categories c ON c.id = n.category_id
		WHERE n.id = ? AND n.user_id = ?`, id, userID)
	note, err := scanNote(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Note{}, store.ErrNotFound
	}
	if err != nil {
		return model.Note{}, err
	}
	tags, err := s.noteTags(ctx, note.ID)
	if err != nil {
		return model.Note{}, err
	}
	note.Tags = tags
	return note, nil
}

// CreateNote 创建笔记并绑定标签。
func (s *Store) CreateNote(ctx context.Context, input store.NoteInput) (model.Note, error) {
	now := time.Now().UTC()
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO notes(user_id, category_id, title, content, format, created_at, updated_at)
			VALUES(?, ?, ?, ?, ?, ?, ?)`,
			input.UserID, input.CategoryID, input.Title, input.Content, input.Format,
			now.UnixMilli(), now.UnixMilli())
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		input.ID = id
		return s.replaceNoteTags(ctx, tx, input)
	})
	if err != nil {
		return model.Note{}, err
	}
	return s.GetNote(ctx, input.UserID, input.ID)
}

// UpdateNote 更新笔记及其标签。
func (s *Store) UpdateNote(ctx context.Context, input store.NoteInput) (model.Note, error) {
	now := time.Now().UTC()
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE notes SET category_id = ?, title = ?, content = ?, format = ?, updated_at = ?
			WHERE id = ? AND user_id = ?`,
			input.CategoryID, input.Title, input.Content, input.Format,
			now.UnixMilli(), input.ID, input.UserID)
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return store.ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM note_tags WHERE note_id = ?`, input.ID); err != nil {
			return err
		}
		return s.replaceNoteTags(ctx, tx, input)
	})
	if err != nil {
		return model.Note{}, err
	}
	return s.GetNote(ctx, input.UserID, input.ID)
}

// DeleteNote 删除笔记及其标签关联。
func (s *Store) DeleteNote(ctx context.Context, userID, id int64) error {
	return s.deleteOwned(ctx, "notes", userID, id)
}

// deleteOwned 删除属于指定用户的记录，未命中时返回 store.ErrNotFound。
func (s *Store) deleteOwned(ctx context.Context, table string, userID, id int64) error {
	res, err := s.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE id = ? AND user_id = ?`, table), id, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return store.ErrNotFound
	}
	return nil
}

// noteTags 查询笔记绑定的标签。
func (s *Store) noteTags(ctx context.Context, noteID int64) ([]model.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.created_at
		FROM tags t
		JOIN note_tags nt ON nt.tag_id = t.id
		WHERE nt.note_id = ?
		ORDER BY t.name COLLATE NOCASE`, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		var (
			t  model.Tag
			ms int64
		)
		if err := rows.Scan(&t.ID, &t.Name, &ms); err != nil {
			return nil, err
		}
		t.CreatedAt = fromMillis(ms)
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// replaceNoteTags 写入笔记与标签的关联。
func (s *Store) replaceNoteTags(ctx context.Context, tx *sql.Tx, input store.NoteInput) error {
	for _, tagID := range input.TagIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO note_tags(note_id, tag_id) VALUES(?, ?)`, input.ID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// withTx 在事务中执行 fn，出错时自动回滚。
func (s *Store) withTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// rowScanner 兼容 *sql.Row 与 *sql.Rows 的扫描接口。
type rowScanner interface {
	Scan(dest ...any) error
}

// scanNote 从查询结果读取笔记基础字段。
func scanNote(row rowScanner) (model.Note, error) {
	var (
		note       model.Note
		categoryID sql.NullInt64
		createdAt  int64
		updatedAt  int64
	)
	if err := row.Scan(&note.ID, &note.Title, &note.Content, &note.Format,
		&categoryID, &note.Category, &createdAt, &updatedAt); err != nil {
		return model.Note{}, err
	}
	if categoryID.Valid {
		id := categoryID.Int64
		note.CategoryID = &id
	}
	note.CreatedAt = fromMillis(createdAt)
	note.UpdatedAt = fromMillis(updatedAt)
	return note, nil
}

// wrapWriteError 将唯一约束冲突转换为 store.ErrConflict。
func wrapWriteError(err error) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return store.ErrConflict
	}
	return err
}

// fromMillis 将毫秒时间戳转换为 UTC 时间。
func fromMillis(ms int64) time.Time {
	return time.UnixMilli(ms).UTC()
}
