// Package store 定义笔记应用的数据持久化接口。
package store

import (
	"context"
	"errors"
	"time"

	"github.com/ryspecx/notebook/internal/model"
)

// 存储层通用错误，便于服务层与接口层统一处理。
var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 违反唯一约束，例如用户名或分类名重复。
	ErrConflict = errors.New("记录已存在")
)

// NoteInput 创建或更新笔记所需的数据。
type NoteInput struct {
	UserID     int64
	ID         int64
	Title      string
	Content    string
	Format     string
	CategoryID *int64
	TagIDs     []int64
}

// Store 数据存储接口，便于替换具体实现与编写测试。
type Store interface {
	// CreateUser 创建用户。
	CreateUser(ctx context.Context, username, displayName, passwordHash string) (model.User, error)
	// GetUserByUsername 按用户名查询用户（含密码哈希）。
	GetUserByUsername(ctx context.Context, username string) (model.UserWithSecret, error)
	// GetUserByID 按主键查询用户。
	GetUserByID(ctx context.Context, id int64) (model.User, error)
	// ListUsers 查询全部用户，用于登录页的账号快捷选择。
	ListUsers(ctx context.Context) ([]model.User, error)

	// CreateSession 保存登录会话。
	CreateSession(ctx context.Context, session model.Session) error
	// GetSession 查询登录会话。
	GetSession(ctx context.Context, token string) (model.Session, error)
	// DeleteSession 删除登录会话。
	DeleteSession(ctx context.Context, token string) error
	// DeleteExpiredSessions 清理过期会话。
	DeleteExpiredSessions(ctx context.Context, now time.Time) error

	// ListCategories 查询用户的分类及其笔记数量。
	ListCategories(ctx context.Context, userID int64) ([]model.Category, error)
	// CreateCategory 创建分类。
	CreateCategory(ctx context.Context, userID int64, name string) (model.Category, error)
	// DeleteCategory 删除分类，所属笔记的分类被置空。
	DeleteCategory(ctx context.Context, userID, id int64) error
	// GetCategory 查询用户拥有的分类。
	GetCategory(ctx context.Context, userID, id int64) (model.Category, error)

	// ListTags 查询用户的标签及其使用数量。
	ListTags(ctx context.Context, userID int64) ([]model.Tag, error)
	// CreateTag 创建标签。
	CreateTag(ctx context.Context, userID int64, name string) (model.Tag, error)
	// GetTagByName 按名称查询用户标签。
	GetTagByName(ctx context.Context, userID int64, name string) (model.Tag, error)
	// DeleteTag 删除标签。
	DeleteTag(ctx context.Context, userID, id int64) error

	// ListNotes 按条件查询笔记。
	ListNotes(ctx context.Context, filter model.NoteFilter) ([]model.Note, error)
	// GetNote 查询单条笔记。
	GetNote(ctx context.Context, userID, id int64) (model.Note, error)
	// CreateNote 创建笔记并绑定标签。
	CreateNote(ctx context.Context, input NoteInput) (model.Note, error)
	// UpdateNote 更新笔记及其标签。
	UpdateNote(ctx context.Context, input NoteInput) (model.Note, error)
	// DeleteNote 删除笔记。
	DeleteNote(ctx context.Context, userID, id int64) error

	// Close 关闭存储资源。
	Close() error
}
