// Package model 定义笔记应用的核心数据结构。
package model

import "time"

// 笔记内容格式。
const (
	FormatMarkdown = "markdown"
	FormatText     = "text"
)

// User 用户基本信息，不包含密码等敏感字段。
type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	CreatedAt   time.Time `json:"createdAt"`
}

// UserWithSecret 用户信息及其密码哈希，仅用于认证过程。
type UserWithSecret struct {
	User
	PasswordHash string
}

// Session 登录会话。
type Session struct {
	Token     string    `json:"-"`
	UserID    int64     `json:"userId"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Category 笔记分类。
type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	NoteCount int       `json:"noteCount"`
	CreatedAt time.Time `json:"createdAt"`
}

// Tag 笔记标签。
type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	NoteCount int       `json:"noteCount"`
	CreatedAt time.Time `json:"createdAt"`
}

// Note 笔记。
type Note struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Format     string    `json:"format"`
	CategoryID *int64    `json:"categoryId"`
	Category   string    `json:"category"`
	Tags       []Tag     `json:"tags"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// NoteFilter 笔记列表查询条件。
type NoteFilter struct {
	UserID     int64
	CategoryID *int64
	TagID      *int64
	Query      string
}
