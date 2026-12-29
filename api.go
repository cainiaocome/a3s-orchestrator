package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
)

//go:embed ui/public
var webAssets embed.FS

type Server struct {
	cfg   Config
	store *Store
	orch  *Orchestrator
	hub   *Hub
}

func NewServer(cfg Config, store *Store, orch *Orchestrator, hub *Hub) *Server {
	return &Server{cfg: cfg, store: store, orch: orch, hub: hub}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/overview", s.auth(s.handleOverview))
	mux.HandleFunc("GET /api/v1/events", s.auth(s.handleEvents))

	mux.HandleFunc("GET /api/v1/agents", s.auth(s.handleListAgents))
	mux.HandleFunc("POST /api/v1/agents", s.auth(s.handleCreateAgent))
	mux.HandleFunc("GET /api/v1/agents/{id}", s.auth(s.handleGetAgent))
	mux.HandleFunc("PATCH /api/v1/agents/{id}", s.auth(s.handleUpdateAgent))
	mux.HandleFunc("PUT /api/v1/agents/{id}/config", s.auth(s.handleUpdateAgent))
	mux.HandleFunc("DELETE /api/v1/agents/{id}", s.auth(s.handleDeleteAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/start", s.auth(s.handleStartAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/stop", s.auth(s.handleStopAgent))
	mux.HandleFunc("POST /api/v1/agents/{id}/messages", s.auth(s.handleAgentMessage))
	mux.HandleFunc("POST /api/v1/agents/{id}/exec", s.auth(s.handleAgentExec))
	mux.HandleFunc("GET /api/v1/agents/{id}/shell", s.auth(s.handleAgentShell))
	mux.HandleFunc("POST /api/v1/agents/{id}/tasks", s.auth(s.handleCreateAgentTask))

	mux.HandleFunc("GET /api/v1/tasks", s.auth(s.handleListTasks))
	mux.HandleFunc("POST /api/v1/tasks", s.auth(s.handleCreateTask))
	mux.HandleFunc("GET /api/v1/tasks/{id}", s.auth(s.handleGetTask))
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", s.auth(s.handleDeleteTask))
	mux.HandleFunc("POST /api/v1/tasks/{id}/cancel", s.auth(s.handleCancelTask))
	mux.HandleFunc("GET /api/v1/tasks/{id}/events", s.auth(s.handleTaskEvents))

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
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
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
		"version": "0.1.0",
		"time":    time.Now().UTC(),
	})
}

type OverviewStats struct {
	AgentsTotal    int     `json:"agentsTotal"`
	AgentsRunning  int     `json:"agentsRunning"`
	AgentsError    int     `json:"agentsError"`
	TasksTotal     int     `json:"tasksTotal"`
	TasksActive    int     `json:"tasksActive"`
	TasksQueued    int     `json:"tasksQueued"`
	TasksRunning   int     `json:"tasksRunning"`
	TasksCompleted int     `json:"tasksCompleted"`
	TasksFailed    int     `json:"tasksFailed"`
	TotalTokens    int     `json:"totalTokens"`
	TotalCost      float64 `json:"totalCost"`
}

type Overview struct {
	Version     string        `json:"version"`
	Stats       OverviewStats `json:"stats"`
	Agents      []AgentView   `json:"agents"`
	RecentTasks []TaskSummary `json:"recentTasks"`
	MaxParallel int           `json:"maxParallel"`
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	agents := s.store.ListAgents()
	tasks := s.store.ListTasks("", "")
	stats := OverviewStats{AgentsTotal: len(agents), TasksTotal: len(tasks)}
	for _, a := range agents {
		switch a.Status {
		case AgentStatusRunning:
			stats.AgentsRunning++
		case AgentStatusError:
			stats.AgentsError++
		}
	}
	for _, t := range tasks {
		switch t.Status {
		case TaskStatusQueued:
			stats.TasksQueued++
		case TaskStatusRunning:
			stats.TasksRunning++
		case TaskStatusCompleted:
			stats.TasksCompleted++
		case TaskStatusFailed:
			stats.TasksFailed++
		}
		stats.TotalTokens += t.Usage.TotalTokens
		stats.TotalCost += t.Usage.Cost
	}
	stats.TasksActive = stats.TasksQueued + stats.TasksRunning
	recent := tasks
	if len(recent) > 8 {
		recent = recent[:8]
	}
	writeJSON(w, http.StatusOK, Overview{
		Version:     "0.1.0",
		Stats:       stats,
		Agents:      agents,
		RecentTasks: recent,
		MaxParallel: s.cfg.MaxParallel,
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
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListAgents()})
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	a, ok := s.store.GetAgent(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	writeJSON(w, http.StatusOK, a.View())
}

func cleanEnvMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanPlatform(in *AgentPlatform) *AgentPlatform {
	if in == nil {
		return nil
	}
	osName := strings.TrimSpace(in.OS)
	arch := strings.TrimSpace(in.Arch)
	if osName == "" && arch == "" {
		return nil
	}
	return &AgentPlatform{OS: osName, Arch: arch}
}

func validateEnvValues(env map[string]string) error {
	for k, v := range env {
		if v == redactedEnvValue {
			return fmt.Errorf("env %s cannot use the redacted placeholder", k)
		}
	}
	return nil
}

func mergeEnvPatch(old map[string]string, incoming map[string]string) (map[string]string, error) {
	cleaned := cleanEnvMap(incoming)
	for k, v := range cleaned {
		if v != redactedEnvValue {
			continue
		}
		if !isSensitiveEnvKey(k) {
			return nil, fmt.Errorf("env %s cannot use the redacted placeholder", k)
		}
		oldValue := old[k]
		if oldValue == "" {
			return nil, fmt.Errorf("env %s uses the redacted placeholder but has no stored value", k)
		}
		cleaned[k] = oldValue
	}
	return cleaned, nil
}

type agentInput struct {
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description"`
	SystemPrompt     string            `json:"systemPrompt"`
	Image            string            `json:"image"`
	Entrypoint       []string          `json:"entrypoint"`
	Env              map[string]string `json:"env"`
	Files            []AgentFile       `json:"files"`
	ResourceLimits   map[string]string `json:"resourceLimits"`
	ResourceRequests map[string]string `json:"resourceRequests"`
	Metadata         map[string]string `json:"metadata"`
	Extensions       map[string]string `json:"extensions"`
	Platform         *AgentPlatform    `json:"platform"`
}

func (s *Server) handleCreateAgent(w http.ResponseWriter, r *http.Request) {
	var in agentInput
	if !decodeJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")
		return
	}
	role := strings.TrimSpace(in.Role)
	if role == "" {
		role = "Agent"
	}
	image := strings.TrimSpace(in.Image)
	if image == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "image is required")
		return
	}
	if err := validateAgentFiles(in.Files); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	env := cleanEnvMap(in.Env)
	if err := validateEnvValues(env); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	now := time.Now().UTC()
	agent := &Agent{
		ID:               newID("agt"),
		Name:             name,
		Role:             role,
		Description:      strings.TrimSpace(in.Description),
		SystemPrompt:     strings.TrimSpace(in.SystemPrompt),
		Image:            image,
		Entrypoint:       copyStrings(in.Entrypoint),
		Env:              env,
		Files:            copyAgentFiles(in.Files),
		ResourceLimits:   cleanMap(in.ResourceLimits),
		ResourceRequests: cleanMap(in.ResourceRequests),
		Metadata:         cleanMap(in.Metadata),
		Extensions:       cleanMap(in.Extensions),
		Platform:         cleanPlatform(in.Platform),
		Status:           AgentStatusStopped,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	saved, err := s.store.AddAgent(agent)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	s.orch.BroadcastAgent(saved)
	writeJSON(w, http.StatusCreated, saved.View())
}

type agentPatch struct {
	Name             *string            `json:"name"`
	Role             *string            `json:"role"`
	Description      *string            `json:"description"`
	SystemPrompt     *string            `json:"systemPrompt"`
	Image            *string            `json:"image"`
	Entrypoint       *[]string          `json:"entrypoint"`
	Env              *map[string]string `json:"env"`
	Files            *[]AgentFile       `json:"files"`
	ResourceLimits   *map[string]string `json:"resourceLimits"`
	ResourceRequests *map[string]string `json:"resourceRequests"`
	Metadata         *map[string]string `json:"metadata"`
	Extensions       *map[string]string `json:"extensions"`
	Platform         *AgentPlatform     `json:"platform"`
}

func (s *Server) handleUpdateAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	old, ok := s.store.GetAgent(id)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	var in agentPatch
	if !decodeJSON(w, r, &in) {
		return
	}
	updated, err := s.store.UpdateAgent(id, func(a *Agent) error {
		if in.Name != nil {
			n := strings.TrimSpace(*in.Name)
			if n == "" {
				return fmt.Errorf("name cannot be empty")
			}
			a.Name = n
		}
		if in.Role != nil {
			a.Role = strings.TrimSpace(*in.Role)
		}
		if in.Description != nil {
			a.Description = strings.TrimSpace(*in.Description)
		}
		if in.SystemPrompt != nil {
			a.SystemPrompt = strings.TrimSpace(*in.SystemPrompt)
		}
		if in.Image != nil {
			img := strings.TrimSpace(*in.Image)
			if img == "" {
				return fmt.Errorf("image cannot be empty")
			}
			a.Image = img
		}
		if in.Entrypoint != nil {
			a.Entrypoint = copyStrings(*in.Entrypoint)
		}
		if in.Env != nil {
			env, err := mergeEnvPatch(a.Env, *in.Env)
			if err != nil {
				return err
			}
			a.Env = env
		}
		if in.Files != nil {
			if err := validateAgentFiles(*in.Files); err != nil {
				return err
			}
			a.Files = copyAgentFiles(*in.Files)
		}
		if in.ResourceLimits != nil {
			a.ResourceLimits = cleanMap(*in.ResourceLimits)
		}
		if in.ResourceRequests != nil {
			a.ResourceRequests = cleanMap(*in.ResourceRequests)
		}
		if in.Metadata != nil {
			a.Metadata = cleanMap(*in.Metadata)
		}
		if in.Extensions != nil {
			a.Extensions = cleanMap(*in.Extensions)
		}
		if in.Platform != nil {
			a.Platform = cleanPlatform(in.Platform)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	s.orch.BroadcastAgent(updated)
	if sandboxConfigChanged(old, updated) && updated.SandboxID != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_, _ = s.orch.StopAgent(ctx, id)
		cancel()
		if stopped, ok := s.store.GetAgent(id); ok {
			s.orch.BroadcastAgent(stopped)
			updated = stopped
		}
	}
	writeJSON(w, http.StatusOK, updated.View())
}

func (s *Server) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.GetAgent(id); !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	_, _ = s.orch.StopAgent(ctx, id)
	cancel()
	if _, ok, err := s.store.DeleteAgent(id); err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	} else if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	s.hub.Broadcast("agent.deleted", map[string]any{"agentId": id})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleStartAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Second)
	defer cancel()
	view, err := s.orch.StartAgent(ctx, id)
	if err != nil {
		if errors.Is(err, errNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusBadGateway, "SANDBOX_START_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleStopAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	view, err := s.orch.StopAgent(ctx, id)
	if err != nil {
		if errors.Is(err, errNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "AGENT_STOP_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	agentID := strings.TrimSpace(r.URL.Query().Get("agentId"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	tasks := s.store.ListTasks(agentID, status)
	writeJSON(w, http.StatusOK, map[string]any{"items": tasks})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	task, ok := s.store.GetTask(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleTaskEvents(w http.ResponseWriter, r *http.Request) {
	task, ok := s.store.GetTask(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": task.Events})
}

type taskInput struct {
	AgentID string `json:"agentId"`
	Title   string `json:"title"`
	Prompt  string `json:"prompt"`
}

type messageInput struct {
	Message string `json:"message"`
	Title   string `json:"title"`
	Mode    string `json:"mode"`
}

func defaultTaskTitle(prompt string) string {
	title := prompt
	if idx := strings.IndexAny(title, "\n\r"); idx >= 0 {
		title = title[:idx]
	}
	if len(title) > 80 {
		title = title[:77] + "..."
	}
	return title
}

func (s *Server) enqueueTask(agent Agent, prompt, title, steerOf string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = defaultTaskTitle(prompt)
	}
	task := &Task{
		ID:        newID("tsk"),
		Title:     title,
		Prompt:    prompt,
		AgentID:   agent.ID,
		AgentName: agent.Name,
		SteerOf:   steerOf,
		Status:    TaskStatusQueued,
		CreatedAt: time.Now().UTC(),
	}
	saved, err := s.store.AddTask(task)
	if err != nil {
		return Task{}, err
	}
	s.orch.BroadcastTask(saved)
	s.orch.Wake()
	return saved, nil
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	s.createTask(w, r, "")
}

func (s *Server) handleCreateAgentTask(w http.ResponseWriter, r *http.Request) {
	s.createTask(w, r, r.PathValue("id"))
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request, agentIDOverride string) {
	var in taskInput
	if !decodeJSON(w, r, &in) {
		return
	}
	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "prompt is required")
		return
	}
	agentID := strings.TrimSpace(in.AgentID)
	if agentIDOverride != "" {
		agentID = agentIDOverride
	}
	var agent Agent
	var ok bool
	if agentID != "" {
		agent, ok = s.store.GetAgent(agentID)
		if !ok {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
	} else {
		agents := s.store.ListAgents()
		if len(agents) == 0 {
			writeError(w, http.StatusBadRequest, "NO_AGENT", "Create an agent before starting a task")
			return
		}
		agent, _ = s.store.GetAgent(agents[0].ID)
	}
	saved, err := s.enqueueTask(agent, prompt, in.Title, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleAgentMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	agent, ok := s.store.GetAgent(id)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	var in messageInput
	if !decodeJSON(w, r, &in) {
		return
	}
	message := strings.TrimSpace(in.Message)
	if message == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "message is required")
		return
	}
	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" {
		mode = "auto"
	}
	if mode != "auto" && mode != "queue" && mode != "steer" && mode != "follow_up" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "mode must be auto, queue, steer or follow_up")
		return
	}
	steerOf := ""
	if mode == "steer" || (mode == "auto" && s.orch.BusyTaskID(id) != "") {
		steerOf = s.orch.BusyTaskID(id)
		if steerOf != "" {
			_, _ = s.orch.CancelTask(steerOf)
		}
	}
	saved, err := s.enqueueTask(agent, message, in.Title, steerOf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	task, err := s.orch.CancelTask(id)
	if err != nil {
		if errors.Is(err, errNotFound) {
			writeError(w, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
			return
		}
		writeError(w, http.StatusBadRequest, "CANCEL_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	deleted, err := s.orch.DeleteTask(ctx, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeb(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "index.html" {
		s.serveEmbedded(w, "ui/public/index.html", "text/html; charset=utf-8")
		return
	}
	clean := strings.TrimPrefix(path, "./")
	if info, err := fs.Stat(webAssets, "ui/public/"+clean); err == nil && !info.IsDir() {
		ct := "application/octet-stream"
		switch {
		case strings.HasSuffix(clean, ".css"):
			ct = "text/css; charset=utf-8"
		case strings.HasSuffix(clean, ".js"):
			ct = "application/javascript; charset=utf-8"
		case strings.HasSuffix(clean, ".svg"):
			ct = "image/svg+xml"
		}
		s.serveEmbedded(w, "ui/public/"+clean, ct)
		return
	}
	// Client-side routes all fall back to the SPA shell.
	s.serveEmbedded(w, "ui/public/index.html", "text/html; charset=utf-8")
}

func (s *Server) serveEmbedded(w http.ResponseWriter, name, contentType string) {
	data, err := webAssets.ReadFile(name)
	if err != nil {
		http.NotFound(w, &http.Request{})
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

// sortedAgents is used by tests and any future audit views.
func sortedAgents(in []AgentView) []AgentView {
	out := append([]AgentView(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
