// Package httpapi 提供笔记应用的 HTTP 接口与静态资源服务。
package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/ryspecx/notebook/internal/service"
	"github.com/ryspecx/notebook/internal/store"
)

// Server 聚合业务服务与路由。
type Server struct {
	auth      *service.AuthService
	notes     *service.NoteService
	library   *service.LibraryService
	logger    *slog.Logger
	assets    fs.FS
	exportDir string
	importDir string
}

// NewServer 创建 HTTP 服务。
func NewServer(
	auth *service.AuthService,
	notes *service.NoteService,
	library *service.LibraryService,
	logger *slog.Logger,
	assets fs.FS,
	exportDir string,
	importDir string,
) *Server {
	return &Server{
		auth:      auth,
		notes:     notes,
		library:   library,
		logger:    logger,
		assets:    assets,
		exportDir: exportDir,
		importDir: importDir,
	}
}

// Handler 构建完整的路由与中间件链。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/meta", s.handleMeta)

	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/users", s.handleListUsers)
	mux.HandleFunc("GET /api/auth/me", s.withUser(s.handleMe))

	mux.HandleFunc("GET /api/categories", s.withUser(s.handleListCategories))
	mux.HandleFunc("POST /api/categories", s.withUser(s.handleCreateCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", s.withUser(s.handleDeleteCategory))

	mux.HandleFunc("GET /api/tags", s.withUser(s.handleListTags))
	mux.HandleFunc("POST /api/tags", s.withUser(s.handleCreateTag))
	mux.HandleFunc("DELETE /api/tags/{id}", s.withUser(s.handleDeleteTag))

	mux.HandleFunc("GET /api/notes", s.withUser(s.handleListNotes))
	mux.HandleFunc("POST /api/notes", s.withUser(s.handleCreateNote))
	mux.HandleFunc("GET /api/notes/{id}", s.withUser(s.handleGetNote))
	mux.HandleFunc("PUT /api/notes/{id}", s.withUser(s.handleUpdateNote))
	mux.HandleFunc("DELETE /api/notes/{id}", s.withUser(s.handleDeleteNote))
	mux.HandleFunc("POST /api/notes/export", s.withUser(s.handleExportNotes))
	mux.HandleFunc("POST /api/notes/import", s.withUser(s.handleImportNotes))

	mux.HandleFunc("/", s.handleStatic)

	return s.recoverer(s.requestLogger(mux))
}

// writeJSON 输出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// 响应已开始写出，此处仅记录即可。
		return
	}
}

// writeError 输出统一格式的错误响应。
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON 解析请求体 JSON，限制请求体大小为 1MB。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		return serviceErrInvalid("请求内容格式错误")
	}
	return nil
}

// serviceErrInvalid 构造参数校验错误。
func serviceErrInvalid(message string) error {
	return &service.ValidationError{Message: message}
}

// writeServiceError 将业务错误映射为 HTTP 状态码。
func (s *Server) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *service.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, validation.Message)
	case errors.Is(err, service.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "内容不存在或无权访问")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, "内容已存在")
	default:
		s.logger.Error("请求处理失败", "method", r.Method, "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "服务器内部错误，请稍后重试")
	}
}

// handleHealth 健康检查接口。
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
