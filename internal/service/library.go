package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/store"
)

// maxNameRunes 分类与标签名称的最大字符数。
const maxNameRunes = 32

// LibraryService 负责分类与标签管理。
type LibraryService struct {
	store store.Store
}

// NewLibraryService 创建分类标签服务。
func NewLibraryService(st store.Store) *LibraryService {
	return &LibraryService{store: st}
}

// ListCategories 查询用户的分类列表。
func (s *LibraryService) ListCategories(ctx context.Context, userID int64) ([]model.Category, error) {
	return s.store.ListCategories(ctx, userID)
}

// CreateCategory 创建分类。
func (s *LibraryService) CreateCategory(ctx context.Context, userID int64, name string) (model.Category, error) {
	name, err := normalizeName(name, "分类")
	if err != nil {
		return model.Category{}, err
	}
	category, err := s.store.CreateCategory(ctx, userID, name)
	if errors.Is(err, store.ErrConflict) {
		return model.Category{}, invalid("分类「%s」已存在", name)
	}
	return category, err
}

// DeleteCategory 删除分类，分类下的笔记会保留。
func (s *LibraryService) DeleteCategory(ctx context.Context, userID, id int64) error {
	return s.store.DeleteCategory(ctx, userID, id)
}

// ListTags 查询用户的标签列表。
func (s *LibraryService) ListTags(ctx context.Context, userID int64) ([]model.Tag, error) {
	return s.store.ListTags(ctx, userID)
}

// CreateTag 创建标签。
func (s *LibraryService) CreateTag(ctx context.Context, userID int64, name string) (model.Tag, error) {
	name, err := normalizeName(name, "标签")
	if err != nil {
		return model.Tag{}, err
	}
	tag, err := s.store.CreateTag(ctx, userID, name)
	if errors.Is(err, store.ErrConflict) {
		return model.Tag{}, invalid("标签「%s」已存在", name)
	}
	return tag, err
}

// DeleteTag 删除标签及其与笔记的关联。
func (s *LibraryService) DeleteTag(ctx context.Context, userID, id int64) error {
	return s.store.DeleteTag(ctx, userID, id)
}

// normalizeName 校验并规范化分类/标签名称。
func normalizeName(name, kind string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalid("%s名称不能为空", kind)
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		return "", invalid("%s名称不能超过 %d 个字符", kind, maxNameRunes)
	}
	return name, nil
}
