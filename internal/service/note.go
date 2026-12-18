package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/store"
)

const (
	// maxTitleRunes 笔记标题最大字符数。
	maxTitleRunes = 200
	// maxContentBytes 笔记正文最大字节数。
	maxContentBytes = 512 * 1024
	// maxNoteTags 单篇笔记最多绑定的标签数。
	maxNoteTags = 20
	// defaultNoteTitle 未填写标题时使用的默认标题。
	defaultNoteTitle = "无标题笔记"
)

// NotePayload 笔记创建与更新的请求数据。
type NotePayload struct {
	Title      string
	Content    string
	Format     string
	CategoryID *int64
	Tags       []string
}

// NoteService 负责笔记的读写。
type NoteService struct {
	store store.Store
}

// NewNoteService 创建笔记服务。
func NewNoteService(st store.Store) *NoteService {
	return &NoteService{store: st}
}

// List 按筛选条件查询笔记。
func (s *NoteService) List(ctx context.Context, userID int64, categoryID, tagID *int64, query string) ([]model.Note, error) {
	return s.store.ListNotes(ctx, model.NoteFilter{
		UserID:     userID,
		CategoryID: categoryID,
		TagID:      tagID,
		Query:      strings.TrimSpace(query),
	})
}

// Get 查询单条笔记。
func (s *NoteService) Get(ctx context.Context, userID, id int64) (model.Note, error) {
	return s.store.GetNote(ctx, userID, id)
}

// Create 创建笔记，标签不存在时自动创建。
func (s *NoteService) Create(ctx context.Context, userID int64, payload NotePayload) (model.Note, error) {
	input, err := s.buildInput(ctx, userID, payload)
	if err != nil {
		return model.Note{}, err
	}
	return s.store.CreateNote(ctx, input)
}

// Update 更新笔记及其标签。
func (s *NoteService) Update(ctx context.Context, userID, id int64, payload NotePayload) (model.Note, error) {
	input, err := s.buildInput(ctx, userID, payload)
	if err != nil {
		return model.Note{}, err
	}
	input.ID = id
	return s.store.UpdateNote(ctx, input)
}

// Delete 删除笔记。
func (s *NoteService) Delete(ctx context.Context, userID, id int64) error {
	return s.store.DeleteNote(ctx, userID, id)
}

// buildInput 校验请求数据并解析标签。
func (s *NoteService) buildInput(ctx context.Context, userID int64, payload NotePayload) (store.NoteInput, error) {
	title := strings.TrimSpace(payload.Title)
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return store.NoteInput{}, invalid("标题不能超过 %d 个字符", maxTitleRunes)
	}
	if title == "" {
		title = defaultNoteTitle
	}
	if len(payload.Content) > maxContentBytes {
		return store.NoteInput{}, invalid("正文不能超过 512KB")
	}

	format := payload.Format
	if format == "" {
		format = model.FormatMarkdown
	}
	if format != model.FormatMarkdown && format != model.FormatText {
		return store.NoteInput{}, invalid("不支持的笔记格式: %s", payload.Format)
	}

	if payload.CategoryID != nil {
		if _, err := s.store.GetCategory(ctx, userID, *payload.CategoryID); errors.Is(err, store.ErrNotFound) {
			return store.NoteInput{}, invalid("所选分类不存在")
		} else if err != nil {
			return store.NoteInput{}, err
		}
	}

	tagIDs, err := s.resolveTags(ctx, userID, payload.Tags)
	if err != nil {
		return store.NoteInput{}, err
	}

	return store.NoteInput{
		UserID:     userID,
		Title:      title,
		Content:    payload.Content,
		Format:     format,
		CategoryID: payload.CategoryID,
		TagIDs:     tagIDs,
	}, nil
}

// resolveTags 将标签名称解析为标签 ID，必要时创建新标签。
func (s *NoteService) resolveTags(ctx context.Context, userID int64, names []string) ([]int64, error) {
	seen := make(map[string]struct{}, len(names))
	tagIDs := make([]int64, 0, len(names))

	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if utf8.RuneCountInString(name) > maxNameRunes {
			return nil, invalid("标签「%s」超过 %d 个字符", name, maxNameRunes)
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if len(tagIDs) >= maxNoteTags {
			return nil, invalid("单篇笔记最多绑定 %d 个标签", maxNoteTags)
		}

		tag, err := s.store.GetTagByName(ctx, userID, name)
		if errors.Is(err, store.ErrNotFound) {
			tag, err = s.store.CreateTag(ctx, userID, name)
			if errors.Is(err, store.ErrConflict) {
				// 并发创建时回退为再次查询。
				tag, err = s.store.GetTagByName(ctx, userID, name)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("处理标签「%s」失败: %w", name, err)
		}
		tagIDs = append(tagIDs, tag.ID)
	}
	return tagIDs, nil
}
