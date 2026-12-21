package httpapi

import (
	"net/http"
	"strconv"
)

// nameRequest 分类或标签的创建请求体。
type nameRequest struct {
	Name string `json:"name"`
}

// handleListCategories 查询当前用户的分类。
func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r.Context())
	categories, err := s.library.ListCategories(r.Context(), user.ID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

// handleCreateCategory 创建分类。
func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req nameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	user := currentUser(r.Context())
	category, err := s.library.CreateCategory(r.Context(), user.ID, req.Name)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, category)
}

// handleDeleteCategory 删除分类。
func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	user := currentUser(r.Context())
	if err := s.library.DeleteCategory(r.Context(), user.ID, id); err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleListTags 查询当前用户的标签。
func (s *Server) handleListTags(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r.Context())
	tags, err := s.library.ListTags(r.Context(), user.ID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

// handleCreateTag 创建标签。
func (s *Server) handleCreateTag(w http.ResponseWriter, r *http.Request) {
	var req nameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	user := currentUser(r.Context())
	tag, err := s.library.CreateTag(r.Context(), user.ID, req.Name)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, tag)
}

// handleDeleteTag 删除标签。
func (s *Server) handleDeleteTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	user := currentUser(r.Context())
	if err := s.library.DeleteTag(r.Context(), user.ID, id); err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// pathID 解析路径中的数字 ID。
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "无效的资源 ID")
		return 0, false
	}
	return id, true
}
