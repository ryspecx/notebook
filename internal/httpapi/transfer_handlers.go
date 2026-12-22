package httpapi

import "net/http"

// handleExportNotes 将当前用户的全部笔记导出到导出目录。
func (s *Server) handleExportNotes(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r.Context())
	result, err := s.notes.Export(r.Context(), user.ID, s.exportDir)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	s.logger.Info("笔记导出完成", "userId", user.ID, "dir", result.Dir, "count", result.Count)
	writeJSON(w, http.StatusOK, result)
}

// handleImportNotes 从导入目录导入笔记。
func (s *Server) handleImportNotes(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r.Context())
	result, err := s.notes.Import(r.Context(), user.ID, s.importDir)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}
	s.logger.Info("笔记导入完成", "userId", user.ID, "dir", s.importDir,
		"imported", result.Imported, "skipped", result.Skipped, "usedManifest", result.UsedManifest)
	writeJSON(w, http.StatusOK, result)
}
