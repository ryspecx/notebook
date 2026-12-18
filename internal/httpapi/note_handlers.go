package httpapi

import (
	"net/http"
	"strconv"

	"github.com/ryspecx/notebook/internal/service"
)

// noteRequest 笔记创建与更新的请求体。
type noteRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Format     string   `json:"format"`
	CategoryID *int64   `json:"categoryId"`
	Tags       []string `json:"tags"`
}

// toPayload 转换为服务层请求数据。
func (r noteRequest) toPayload() service.NotePayload {
	return service.NotePayload{
		Title:      r.Title,
		Content:    r.Content,
		Format:     r.Format,
		CategoryID: r.CategoryID,
		Tags:       r.Tags,
	}
}

// handleListNotes 查询笔记列表，支持分类、标签与关键词筛选。
func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	categoryID, ok := optionalID(w, query.Get("categoryId"), "categoryId")
	if !ok {
		return
	}
	tagID, ok := optionalID(w, query.Get("tagId"), "tagId")
	if !ok {
		return
	}

	user := currentUser(r.Context())
	notes, err := s.notes.List(r.Context(), user.ID, categoryID, tagID, query.Get("q"))
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, notes)
}

// handleGetNote 查询单条笔记。
func (s *Server) handleGetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	user := currentUser(r.Context())
	note, err := s.notes.Get(r.Context(), user.ID, id)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// handleCreateNote 创建笔记。
func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	var req noteRequest
	if err := decodeJSON(w, r, &req); err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	user := currentUser(r.Context())
	note, err := s.notes.Create(r.Context(), user.ID, req.toPayload())
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

// handleUpdateNote 更新笔记。
func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req noteRequest
	if err := decodeJSON(w, r, &req); err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	user := currentUser(r.Context())
	note, err := s.notes.Update(r.Context(), user.ID, id, req.toPayload())
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// handleDeleteNote 删除笔记。
func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	user := currentUser(r.Context())
	if err := s.notes.Delete(r.Context(), user.ID, id); err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// optionalID 解析可选的数字查询参数。
// 允许 0：categoryId=0 表示「未分类」筛选条件。
func optionalID(w http.ResponseWriter, raw, name string) (*int64, bool) {
	if raw == "" {
		return nil, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 0 {
		writeError(w, http.StatusBadRequest, "查询参数 "+name+" 无效")
		return nil, false
	}
	return &id, true
}
