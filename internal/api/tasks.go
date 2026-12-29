package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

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

func (s *Server) enqueueTask(agent model.Agent, prompt, title, steerOf string) (model.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = defaultTaskTitle(prompt)
	}
	task := &model.Task{
		ID:        model.NewID("tsk"),
		Title:     title,
		Prompt:    prompt,
		AgentID:   agent.ID,
		AgentName: agent.Name,
		SteerOf:   steerOf,
		Status:    model.TaskStatusQueued,
		CreatedAt: time.Now().UTC(),
	}
	saved, err := s.store.AddTask(task)
	if err != nil {
		return model.Task{}, err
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
	var agent model.Agent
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
		if errors.Is(err, store.ErrNotFound) {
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
