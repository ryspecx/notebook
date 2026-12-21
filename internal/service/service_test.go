package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/service"
	"github.com/ryspecx/notebook/internal/store"
	"github.com/ryspecx/notebook/internal/store/sqlite"
)

// newServices 构建基于临时数据库的服务集合。
func newServices(t *testing.T) (*service.AuthService, *service.NoteService, *service.LibraryService) {
	t.Helper()
	st, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	t.Cleanup(func() {
		_ = st.Close()
	})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return service.NewAuthService(st, time.Hour, log),
		service.NewNoteService(st),
		service.NewLibraryService(st)
}

// registerUser 注册测试用户并返回用户 ID 与会话令牌。
func registerUser(t *testing.T, auth *service.AuthService, username string) (int64, string) {
	t.Helper()
	user, token, err := auth.Register(context.Background(), username, "secret123", "")
	if err != nil {
		t.Fatalf("注册用户失败: %v", err)
	}
	return user.ID, token
}

// TestAuthFlow 覆盖注册、登录、会话校验与登出。
func TestAuthFlow(t *testing.T) {
	ctx := context.Background()
	auth, _, _ := newServices(t)

	if _, _, err := auth.Register(ctx, "ab", "secret123", ""); err == nil {
		t.Fatal("用户名过短时应返回校验错误")
	}

	userID, token := registerUser(t, auth, "alice")
	if token == "" {
		t.Fatal("注册后应返回会话令牌")
	}

	if _, _, err := auth.Register(ctx, "alice", "secret123", ""); err == nil {
		t.Fatal("重复用户名应返回校验错误")
	} else {
		var validation *service.ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("重复用户名应返回 ValidationError，实际: %v", err)
		}
	}

	if _, _, err := auth.Login(ctx, "alice", "wrong-password"); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("密码错误应返回 ErrUnauthorized，实际: %v", err)
	}

	user, loginToken, err := auth.Login(ctx, "alice", "secret123")
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	if user.ID != userID {
		t.Fatalf("登录用户 ID 不一致: got %d want %d", user.ID, userID)
	}

	current, err := auth.UserByToken(ctx, loginToken)
	if err != nil || current.Username != "alice" {
		t.Fatalf("会话校验失败: user=%+v err=%v", current, err)
	}

	if err := auth.Logout(ctx, loginToken); err != nil {
		t.Fatalf("登出失败: %v", err)
	}
	if _, err := auth.UserByToken(ctx, loginToken); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("登出后会话应失效，实际: %v", err)
	}

	if _, err := auth.UserByToken(ctx, "invalid-token"); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("无效令牌应返回 ErrUnauthorized，实际: %v", err)
	}
}

// TestNoteLifecycle 覆盖笔记创建、筛选、更新与删除。
func TestNoteLifecycle(t *testing.T) {
	ctx := context.Background()
	auth, notes, library := newServices(t)
	userID, _ := registerUser(t, auth, "bob")

	category, err := library.CreateCategory(ctx, userID, "工作")
	if err != nil {
		t.Fatalf("创建分类失败: %v", err)
	}

	note, err := notes.Create(ctx, userID, service.NotePayload{
		Title:      "第一篇笔记",
		Content:    "# 你好\n这是 golang 笔记",
		Format:     "",
		CategoryID: &category.ID,
		Tags:       []string{"Golang", "学习", "golang"},
	})
	if err != nil {
		t.Fatalf("创建笔记失败: %v", err)
	}
	if note.Format != model.FormatMarkdown {
		t.Fatalf("默认格式应为 markdown，实际: %s", note.Format)
	}
	if len(note.Tags) != 2 {
		t.Fatalf("标签应去重为 2 个，实际: %d", len(note.Tags))
	}

	list, err := notes.List(ctx, userID, &category.ID, nil, "")
	if err != nil || len(list) != 1 {
		t.Fatalf("按分类筛选失败: len=%d err=%v", len(list), err)
	}

	list, err = notes.List(ctx, userID, nil, &note.Tags[0].ID, "")
	if err != nil || len(list) != 1 {
		t.Fatalf("按标签筛选失败: len=%d err=%v", len(list), err)
	}

	list, err = notes.List(ctx, userID, nil, nil, "GOLANG")
	if err != nil || len(list) != 1 {
		t.Fatalf("关键词搜索失败: len=%d err=%v", len(list), err)
	}

	updated, err := notes.Update(ctx, userID, note.ID, service.NotePayload{
		Title:   "改名后的笔记",
		Content: "纯文本内容",
		Format:  model.FormatText,
		Tags:    []string{"随笔"},
	})
	if err != nil {
		t.Fatalf("更新笔记失败: %v", err)
	}
	if updated.Title != "改名后的笔记" || updated.Format != model.FormatText {
		t.Fatalf("更新结果不符合预期: %+v", updated)
	}
	if len(updated.Tags) != 1 || updated.Tags[0].Name != "随笔" {
		t.Fatalf("更新后标签不符合预期: %+v", updated.Tags)
	}
	if updated.CategoryID != nil {
		t.Fatalf("未传分类时应清空分类，实际: %v", *updated.CategoryID)
	}

	categories, err := library.ListCategories(ctx, userID)
	if err != nil {
		t.Fatalf("查询分类失败: %v", err)
	}
	if len(categories) == 0 || categories[0].ID != 0 || categories[0].Name != "未分类" {
		t.Fatalf("分类列表应默认包含未分类项: %+v", categories)
	}
	if categories[0].NoteCount != 1 {
		t.Fatalf("未分类笔记统计应为 1，实际: %d", categories[0].NoteCount)
	}
	uncategorized := int64(0)
	list, err = notes.List(ctx, userID, &uncategorized, nil, "")
	if err != nil || len(list) != 1 || list[0].ID != note.ID {
		t.Fatalf("按未分类筛选失败: len=%d err=%v", len(list), err)
	}

	if err := notes.Delete(ctx, userID, note.ID); err != nil {
		t.Fatalf("删除笔记失败: %v", err)
	}
	if _, err := notes.Get(ctx, userID, note.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("删除后应返回 ErrNotFound，实际: %v", err)
	}
}

// TestNoteOwnership 验证用户之间的数据隔离。
func TestNoteOwnership(t *testing.T) {
	ctx := context.Background()
	auth, notes, _ := newServices(t)
	aliceID, _ := registerUser(t, auth, "alice")
	bobID, _ := registerUser(t, auth, "bob")

	note, err := notes.Create(ctx, aliceID, service.NotePayload{Title: "私密", Content: "只属于 alice"})
	if err != nil {
		t.Fatalf("创建笔记失败: %v", err)
	}

	if _, err := notes.Get(ctx, bobID, note.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("其他用户不应读取到笔记，实际: %v", err)
	}
	if err := notes.Delete(ctx, bobID, note.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("其他用户不应删除笔记，实际: %v", err)
	}
}

// TestLibraryRules 验证分类与标签的名称校验、去重与删除行为。
func TestLibraryRules(t *testing.T) {
	ctx := context.Background()
	auth, notes, library := newServices(t)
	userID, _ := registerUser(t, auth, "carol")

	if _, err := library.CreateCategory(ctx, userID, "   "); err == nil {
		t.Fatal("空分类名应返回校验错误")
	}

	category, err := library.CreateCategory(ctx, userID, "阅读")
	if err != nil {
		t.Fatalf("创建分类失败: %v", err)
	}
	if _, err := library.CreateCategory(ctx, userID, "阅读"); err == nil {
		t.Fatal("重复分类名应返回校验错误")
	}

	note, err := notes.Create(ctx, userID, service.NotePayload{
		Title:      "书单",
		CategoryID: &category.ID,
		Tags:       []string{"书摘"},
	})
	if err != nil {
		t.Fatalf("创建笔记失败: %v", err)
	}

	if err := library.DeleteCategory(ctx, userID, category.ID); err != nil {
		t.Fatalf("删除分类失败: %v", err)
	}
	fresh, err := notes.Get(ctx, userID, note.ID)
	if err != nil {
		t.Fatalf("删除分类后笔记应保留: %v", err)
	}
	if fresh.CategoryID != nil {
		t.Fatalf("删除分类后笔记分类应为空，实际: %v", *fresh.CategoryID)
	}

	tags, err := library.ListTags(ctx, userID)
	if err != nil || len(tags) != 1 {
		t.Fatalf("标签数量不符合预期: len=%d err=%v", len(tags), err)
	}
	if err := library.DeleteTag(ctx, userID, tags[0].ID); err != nil {
		t.Fatalf("删除标签失败: %v", err)
	}
	fresh, err = notes.Get(ctx, userID, note.ID)
	if err != nil {
		t.Fatalf("删除标签后笔记应保留: %v", err)
	}
	if len(fresh.Tags) != 0 {
		t.Fatalf("删除标签后笔记不应再关联标签: %+v", fresh.Tags)
	}
}
