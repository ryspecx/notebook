package httpapi

import (
	"net/http"

	"github.com/ryspecx/notebook/internal/version"
)

// metaResponse 应用元信息响应。
type metaResponse struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Author     string `json:"author"`
	Repository string `json:"repository"`
}

// handleMeta 返回版本、作者与仓库信息。
func (s *Server) handleMeta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, metaResponse{
		Name:       version.Name,
		Version:    version.Version,
		Author:     version.Author,
		Repository: version.Repository,
	})
}
