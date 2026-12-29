package api

import (
	"io/fs"
	"net/http"
	"strings"

	"a3s/orchestrator/ui"
)

func (s *Server) handleWeb(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "index.html" {
		s.serveEmbedded(w, "public/index.html", "text/html; charset=utf-8")
		return
	}
	clean := strings.TrimPrefix(path, "./")
	if info, err := fs.Stat(ui.Assets, "public/"+clean); err == nil && !info.IsDir() {
		ct := "application/octet-stream"
		switch {
		case strings.HasSuffix(clean, ".css"):
			ct = "text/css; charset=utf-8"
		case strings.HasSuffix(clean, ".js"):
			ct = "application/javascript; charset=utf-8"
		case strings.HasSuffix(clean, ".svg"):
			ct = "image/svg+xml"
		}
		s.serveEmbedded(w, "public/"+clean, ct)
		return
	}
	// Client-side routes all fall back to the SPA shell.
	s.serveEmbedded(w, "public/index.html", "text/html; charset=utf-8")
}

func (s *Server) serveEmbedded(w http.ResponseWriter, name, contentType string) {
	data, err := ui.Assets.ReadFile(name)
	if err != nil {
		http.NotFound(w, &http.Request{})
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}
