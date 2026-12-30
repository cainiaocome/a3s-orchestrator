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

const Version = "0.5.0"

type Server struct {
	cfg        config.Config
	store      *store.Store
	orch       *backend.Orchestrator
	hub        *hub.Hub
	sandboxOps chan struct{}
}

func NewServer(cfg config.Config, store *store.Store, orch *backend.Orchestrator, hub *hub.Hub) *Server {
	limit := cfg.MaxSandboxOps
	if limit <= 0 {
		limit = 8
	}
	return &Server{cfg: cfg, store: store, orch: orch, hub: hub, sandboxOps: make(chan struct{}, limit)}
}

// acquireSandboxOp bounds concurrent sandbox-heavy HTTP operations (start,
// stop, exec, terminal, delete) so bursts queue instead of exhausting the
// sandbox server. The request context cancels waiting.
func (s *Server) acquireSandboxOp(r *http.Request) bool {
	select {
	case s.sandboxOps <- struct{}{}:
		return true
	case <-r.Context().Done():
		return false
	}
}

func (s *Server) releaseSandboxOp() {
	select {
	case <-s.sandboxOps:
	default:
	}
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
	return loggingMiddleware(recoverMiddleware(mux))
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic handling %s %s: %v", r.Method, r.URL.Path, rec)
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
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
		"version": Version,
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
	storeStats := s.store.Stats()
	stats := OverviewStats{
		ProjectsTotal:   storeStats.ProjectsTotal,
		AgentsTotal:     storeStats.AgentsTotal,
		AgentsRunning:   storeStats.AgentsRunning,
		AgentsError:     storeStats.AgentsError,
		SessionsTotal:   storeStats.SessionsTotal,
		SessionsActive:  storeStats.SessionsActive,
		SessionsQueued:  storeStats.SessionsQueued,
		SessionsRunning: storeStats.SessionsRunning,
		SessionsIdle:    storeStats.SessionsIdle,
		SessionsError:   storeStats.SessionsError,
		TotalTokens:     storeStats.TotalTokens,
		TotalCost:       storeStats.TotalCost,
	}
	response := Overview{
		Version:        Version,
		Stats:          stats,
		Projects:       projects,
		Agents:         agents,
		RecentSessions: s.store.RecentSessions(8),
		MaxParallel:    s.cfg.MaxParallel,
	}
	if raw := r.URL.Query().Get("projectsLimit"); raw != "" {
		if limit, ok := parseListLimit(raw); ok && limit < len(response.Projects) {
			response.Projects = response.Projects[:limit]
		}
	}
	if raw := r.URL.Query().Get("agentsLimit"); raw != "" {
		if limit, ok := parseListLimit(raw); ok && limit < len(response.Agents) {
			response.Agents = response.Agents[:limit]
		}
	}
	writeJSON(w, http.StatusOK, response)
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
	q := r.URL.Query()
	limit, ok := parseListLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 500")
		return
	}
	items, total, next, err := s.store.ListAgentsPage(store.AgentFilter{
		ProjectID: strings.TrimSpace(q.Get("projectId")),
		Status:    strings.TrimSpace(q.Get("status")),
		Query:     q.Get("q"),
		Cursor:    q.Get("cursor"),
		Limit:     limit,
	})
	if writePageError(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, newListPage(items, total, limit, next))
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	a, ok := s.store.GetAgent(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	writeJSON(w, http.StatusOK, a.View())
}
