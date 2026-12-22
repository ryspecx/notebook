package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/store"
)

const (
	// manifestFileName 导出清单文件名。
	manifestFileName = "manifest.yml"
	// maxExportFileNameRunes 导出文件名中标题部分的最大字符数。
	maxExportFileNameRunes = 60
)

// ExportResult 笔记导出结果。
type ExportResult struct {
	Dir   string `json:"dir"`
	Count int    `json:"count"`
}

// ImportResult 笔记导入结果。
type ImportResult struct {
	Imported     int  `json:"imported"`
	Skipped      int  `json:"skipped"`
	UsedManifest bool `json:"usedManifest"`
}

// manifest 导出清单结构，同时用于导入解析。
type manifest struct {
	Version    int            `yaml:"version"`
	ExportedAt time.Time      `yaml:"exportedAt"`
	Notes      []manifestNote `yaml:"notes"`
}

// manifestNote 单篇笔记的导出元信息。
type manifestNote struct {
	File      string    `yaml:"file"`
	Title     string    `yaml:"title"`
	Format    string    `yaml:"format"`
	Category  string    `yaml:"category,omitempty"`
	Tags      []string  `yaml:"tags,omitempty"`
	CreatedAt time.Time `yaml:"createdAt"`
	UpdatedAt time.Time `yaml:"updatedAt"`
}

// Export 将用户全部笔记导出到目录，并按格式写入 manifest.yml。
func (s *NoteService) Export(ctx context.Context, userID int64, dir string) (ExportResult, error) {
	notes, err := s.store.ListNotes(ctx, model.NoteFilter{UserID: userID})
	if err != nil {
		return ExportResult{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ExportResult{}, fmt.Errorf("创建导出目录失败: %w", err)
	}

	file := manifest{
		Version:    1,
		ExportedAt: time.Now().UTC(),
		Notes:      make([]manifestNote, 0, len(notes)),
	}
	for index, note := range notes {
		name := exportFileName(index+1, note.Title, note.Format)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(note.Content), 0o644); err != nil {
			return ExportResult{}, fmt.Errorf("写入笔记文件「%s」失败: %w", name, err)
		}
		tags := make([]string, 0, len(note.Tags))
		for _, tag := range note.Tags {
			tags = append(tags, tag.Name)
		}
		file.Notes = append(file.Notes, manifestNote{
			File:      name,
			Title:     note.Title,
			Format:    note.Format,
			Category:  note.Category,
			Tags:      tags,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		})
	}

	data, err := yaml.Marshal(file)
	if err != nil {
		return ExportResult{}, fmt.Errorf("生成导出清单失败: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifestFileName), data, 0o644); err != nil {
		return ExportResult{}, fmt.Errorf("写入导出清单失败: %w", err)
	}
	return ExportResult{Dir: dir, Count: len(notes)}, nil
}

// Import 从目录导入笔记：存在 manifest.yml 时按清单元信息导入，否则按文件导入为未分类笔记。
func (s *NoteService) Import(ctx context.Context, userID int64, dir string) (ImportResult, error) {
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return ImportResult{}, invalid("导入目录 %s 不存在", dir)
	}
	if err != nil {
		return ImportResult{}, fmt.Errorf("读取导入目录失败: %w", err)
	}
	if !info.IsDir() {
		return ImportResult{}, invalid("%s 不是目录", dir)
	}

	manifestPath := filepath.Join(dir, manifestFileName)
	if _, err := os.Stat(manifestPath); err == nil {
		return s.importWithManifest(ctx, userID, dir, manifestPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return ImportResult{}, fmt.Errorf("读取导入清单失败: %w", err)
	}
	return s.importPlainFiles(ctx, userID, dir)
}

// importWithManifest 按 manifest.yml 中的文件名、分类与标签导入笔记。
func (s *NoteService) importWithManifest(ctx context.Context, userID int64, dir, manifestPath string) (ImportResult, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return ImportResult{}, fmt.Errorf("读取导入清单失败: %w", err)
	}
	var file manifest
	if err := yaml.Unmarshal(data, &file); err != nil {
		return ImportResult{}, invalid("导入清单 %s 格式错误: %v", manifestFileName, err)
	}

	result := ImportResult{UsedManifest: true}
	for _, item := range file.Notes {
		path, ok := resolveImportPath(dir, item.File)
		if !ok {
			result.Skipped++
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			result.Skipped++
			continue
		}
		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = titleFromFileName(item.File)
		}
		categoryID, err := s.resolveCategory(ctx, userID, item.Category)
		if err != nil {
			return ImportResult{}, err
		}
		if _, err := s.Create(ctx, userID, NotePayload{
			Title:      title,
			Content:    string(content),
			Format:     normalizeFormat(item.Format, item.File),
			CategoryID: categoryID,
			Tags:       cleanTags(item.Tags),
		}); err != nil {
			result.Skipped++
			continue
		}
		result.Imported++
	}
	return result, nil
}

// importPlainFiles 将目录下的 *.md 与 *.txt 导入为未分类笔记。
func (s *NoteService) importPlainFiles(ctx context.Context, userID int64, dir string) (ImportResult, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ImportResult{}, fmt.Errorf("读取导入目录失败: %w", err)
	}

	result := ImportResult{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".md" && ext != ".txt" {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			result.Skipped++
			continue
		}
		if _, err := s.Create(ctx, userID, NotePayload{
			Title:   titleFromFileName(entry.Name()),
			Content: string(content),
			Format:  normalizeFormat("", entry.Name()),
		}); err != nil {
			result.Skipped++
			continue
		}
		result.Imported++
	}
	return result, nil
}

// resolveCategory 按名称查找分类，不存在时创建；名称无效时返回未分类。
func (s *NoteService) resolveCategory(ctx context.Context, userID int64, name string) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return nil, nil
	}
	if id, err := s.findCategoryID(ctx, userID, name); err != nil || id != nil {
		return id, err
	}

	created, err := s.store.CreateCategory(ctx, userID, name)
	if errors.Is(err, store.ErrConflict) {
		return s.findCategoryID(ctx, userID, name)
	}
	if err != nil {
		return nil, err
	}
	id := created.ID
	return &id, nil
}

// findCategoryID 在用户已有分类中按名称查找。
func (s *NoteService) findCategoryID(ctx context.Context, userID int64, name string) (*int64, error) {
	categories, err := s.store.ListCategories(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, category := range categories {
		if category.ID != 0 && category.Name == name {
			id := category.ID
			return &id, nil
		}
	}
	return nil, nil
}

// exportFileName 生成导出文件名：序号 + 标题 + 与格式对应的扩展名。
func exportFileName(index int, title, format string) string {
	base := sanitizeFileName(title)
	if base == "" {
		base = "笔记"
	}
	ext := ".md"
	if format == model.FormatText {
		ext = ".txt"
	}
	return fmt.Sprintf("%03d-%s%s", index, base, ext)
}

// sanitizeFileName 移除文件名中的非法字符并限制长度。
func sanitizeFileName(title string) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range title {
		switch {
		case r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r):
			if !lastDash {
				builder.WriteRune('-')
				lastDash = true
			}
		case unicode.IsSpace(r):
			if !lastDash {
				builder.WriteRune('-')
				lastDash = true
			}
		default:
			builder.WriteRune(r)
			lastDash = false
		}
	}

	name := strings.Trim(builder.String(), "-.")
	if runes := []rune(name); len(runes) > maxExportFileNameRunes {
		name = strings.Trim(string(runes[:maxExportFileNameRunes]), "-.")
	}
	return name
}

// resolveImportPath 解析清单中的文件路径，拒绝越出导入目录的路径。
func resolveImportPath(dir, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	cleaned := filepath.Clean(name)
	if filepath.IsAbs(cleaned) || cleaned == ".." ||
		strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", false
	}

	full := filepath.Join(dir, cleaned)
	relative, err := filepath.Rel(dir, full)
	if err != nil || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return full, true
}

// titleFromFileName 由文件名推导笔记标题。
func titleFromFileName(name string) string {
	base := filepath.Base(name)
	return strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
}

// normalizeFormat 规范化笔记格式，缺失时按扩展名推断。
func normalizeFormat(format, fileName string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case model.FormatMarkdown:
		return model.FormatMarkdown
	case model.FormatText:
		return model.FormatText
	}
	if strings.EqualFold(filepath.Ext(fileName), ".txt") {
		return model.FormatText
	}
	return model.FormatMarkdown
}

// cleanTags 过滤无效标签并去重。
func cleanTags(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	tags := make([]string, 0, len(names))
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		tags = append(tags, name)
		if len(tags) >= maxNoteTags {
			break
		}
	}
	return tags
}
