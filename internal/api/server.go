package api

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

type Server struct {
	cfg   config.Config
	store *store.Store
	orch  *backend.Orchestrator
	hub   *hub.Hub
}

func NewServer(cfg config.Config, store *store.Store, orch *backend.Orchestrator, hub *hub.Hub) *Server {
	return &Server{cfg: cfg, store: store, orch: orch, hub: hub}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/overview", s.auth(s.handleOverview))
	mux.HandleFunc("GET /api/v1/events", s.auth(s.handleEvents))

	mux.HandleFunc("GET /api/v1/projects", s.auth(s.handleListProjects))
	mux.HandleFunc("POST /api/v1/projects", s.auth(s.handleCreateProject))
	mux.HandleFunc("GET /api/v1/projects/{id}", s.auth(s.handleGetProject))
	mux.HandleFunc("PATCH /api/v1/projects/{id}", s.auth(s.handleUpdateProject))
	mux.HandleFunc("DELETE /api/v1/projects/{id}", s.auth(s.handleDeleteProject))

	mux.HandleFunc("GET /api/v1/agents", s.auth(s.handleListAgents))
	mux.HandleFunc("POST /api/v1/agents", s.auth(s.handleCreateAgent))
	mux.HandleFunc("GET /api/v1/agents/{id}", s.auth(s.handleGetAgent))
	mux.HandleFunc("PATCH /api/v1/agents/{id}", s.auth(s.handleUpdateAgent))
	mux.HandleFunc("PUT /api/v1/agents/{id}/config", s.auth(s.handleUpdateAgent))
	mux.HandleFunc("DELETE /api/v1/agents/{id}", s.auth(s.handleDeleteAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/start", s.auth(s.handleStartAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/stop", s.auth(s.handleStopAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/sessions", s.auth(s.handleCreateAgentSession))
	mux.HandleFunc("POST /api/v1/agents/{id}/terminal/exec", s.auth(s.handleAgentTerminalExec))
	mux.HandleFunc("POST /api/v1/agents/{id}/exec", s.auth(s.handleAgentExec))
	mux.HandleFunc("GET /api/v1/agents/{id}/shell", s.auth(s.handleAgentShell))

	mux.HandleFunc("GET /api/v1/sessions", s.auth(s.handleListSessions))
	mux.HandleFunc("POST /api/v1/sessions", s.auth(s.handleCreateSession))
	mux.HandleFunc("GET /api/v1/sessions/{id}", s.auth(s.handleGetSession))
	mux.HandleFunc("PATCH /api/v1/sessions/{id}", s.auth(s.handleUpdateSession))
	mux.HandleFunc("DELETE /api/v1/sessions/{id}", s.auth(s.handleDeleteSession))
	mux.HandleFunc("POST /api/v1/sessions/{id}/messages", s.auth(s.handleSessionMessage))
	mux.HandleFunc("POST /api/v1/sessions/{id}/cancel", s.auth(s.handleCancelSession))
	mux.HandleFunc("GET /api/v1/sessions/{id}/events", s.auth(s.handleSessionEvents))
	mux.HandleFunc("GET /api/v1/sessions/{id}/attachments/{messageId}/{name}", s.auth(s.handleSessionAttachment))

	mux.HandleFunc("/", s.handleWeb)
	return loggingMiddleware(mux)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
			log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
		}
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.APIKey == "" {
			next(w, r)
			return
		}
		key := strings.TrimSpace(r.Header.Get("X-API-Key"))
		if key == "" {
			auth := r.Header.Get("Authorization")
			if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
				key = strings.TrimSpace(auth[7:])
			}
		}
		if key == "" && r.Method == http.MethodGet {
			key = strings.TrimSpace(r.URL.Query().Get("api_key"))
		}
		if subtle.ConstantTimeCompare([]byte(key), []byte(s.cfg.APIKey)) != 1 {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or missing API key. Send X-API-Key or Authorization: Bearer.")
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	return decodeJSONLimit(w, r, dst, 2<<20)
}

func decodeJSONLimit(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body: "+err.Error())
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "a3s-orchestrator",
		"version": "0.4.0",
		"time":    time.Now().UTC(),
	})
}

type OverviewStats struct {
	ProjectsTotal   int     `json:"projectsTotal"`
	AgentsTotal     int     `json:"agentsTotal"`
	AgentsRunning   int     `json:"agentsRunning"`
	AgentsError     int     `json:"agentsError"`
	SessionsTotal   int     `json:"sessionsTotal"`
	SessionsActive  int     `json:"sessionsActive"`
	SessionsQueued  int     `json:"sessionsQueued"`
	SessionsRunning int     `json:"sessionsRunning"`
	SessionsIdle    int     `json:"sessionsIdle"`
	SessionsError   int     `json:"sessionsError"`
	TotalTokens     int     `json:"totalTokens"`
	TotalCost       float64 `json:"totalCost"`
}

type Overview struct {
	Version        string                 `json:"version"`
	Stats          OverviewStats          `json:"stats"`
	Projects       []model.Project        `json:"projects"`
	Agents         []model.AgentView      `json:"agents"`
	RecentSessions []model.SessionSummary `json:"recentSessions"`
	MaxParallel    int                    `json:"maxParallel"`
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	projects := s.store.ListProjects()
	agents := s.store.ListAgents()
	sessions := s.store.ListSessions("", "")
	stats := OverviewStats{ProjectsTotal: len(projects), AgentsTotal: len(agents), SessionsTotal: len(sessions)}
	for _, a := range agents {
		switch a.Status {
		case model.AgentStatusRunning:
			stats.AgentsRunning++
		case model.AgentStatusError:
			stats.AgentsError++
		}
	}
	for _, session := range sessions {
		switch session.Status {
		case model.SessionStatusQueued:
			stats.SessionsQueued++
		case model.SessionStatusRunning:
			stats.SessionsRunning++
		case model.SessionStatusIdle:
			stats.SessionsIdle++
		case model.SessionStatusError:
			stats.SessionsError++
		}
		stats.TotalTokens += session.Usage.TotalTokens
		stats.TotalCost += session.Usage.Cost
	}
	stats.SessionsActive = stats.SessionsQueued + stats.SessionsRunning
	recent := sessions
	if len(recent) > 8 {
		recent = recent[:8]
	}
	writeJSON(w, http.StatusOK, Overview{
		Version:        "0.4.0",
		Stats:          stats,
		Projects:       projects,
		Agents:         agents,
		RecentSessions: recent,
		MaxParallel:    s.cfg.MaxParallel,
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "STREAM_UNAVAILABLE", "Streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := s.hub.Subscribe()
	defer s.hub.Unsubscribe(ch)
	fmt.Fprintf(w, "data: {\"type\":\"connected\",\"data\":{\"time\":%q}}\n\n", time.Now().UTC().Format(time.RFC3339))
	flusher.Flush()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		case <-ticker.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			flusher.Flush()
		}
	}
}

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	projectID := strings.TrimSpace(r.URL.Query().Get("projectId"))
	agents := s.store.ListAgents()
	if projectID != "" {
		filtered := agents[:0]
		for _, a := range agents {
			if a.ProjectID == projectID {
				filtered = append(filtered, a)
			}
		}
		agents = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": agents})
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	a, ok := s.store.GetAgent(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	writeJSON(w, http.StatusOK, a.View())
}
