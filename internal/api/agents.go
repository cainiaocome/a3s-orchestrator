package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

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

func cleanPlatform(in *model.AgentPlatform) *model.AgentPlatform {
	if in == nil {
		return nil
	}
	osName := strings.TrimSpace(in.OS)
	arch := strings.TrimSpace(in.Arch)
	if osName == "" && arch == "" {
		return nil
	}
	return &model.AgentPlatform{OS: osName, Arch: arch}
}

func validateEnvValues(env map[string]string) error {
	for k, v := range env {
		if v == model.RedactedEnvValue {
			return fmt.Errorf("env %s cannot use the redacted placeholder", k)
		}
	}
	return nil
}

func mergeEnvPatch(old map[string]string, incoming map[string]string) (map[string]string, error) {
	cleaned := cleanEnvMap(incoming)
	for k, v := range cleaned {
		if v != model.RedactedEnvValue {
			continue
		}
		if !model.IsSensitiveEnvKey(k) {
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
	ProjectID        string               `json:"projectId"`
	Name             string               `json:"name"`
	Role             string               `json:"role"`
	Description      string               `json:"description"`
	SystemPrompt     string               `json:"systemPrompt"`
	Image            string               `json:"image"`
	Runtime          []string             `json:"runtime"`
	Entrypoint       []string             `json:"entrypoint"`
	Env              map[string]string    `json:"env"`
	Files            []model.AgentFile    `json:"files"`
	ResourceLimits   map[string]string    `json:"resourceLimits"`
	ResourceRequests map[string]string    `json:"resourceRequests"`
	Metadata         map[string]string    `json:"metadata"`
	Extensions       map[string]string    `json:"extensions"`
	Platform         *model.AgentPlatform `json:"platform"`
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
	projectID := strings.TrimSpace(in.ProjectID)
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "projectId is required")
		return
	}
	if _, ok := s.store.GetProject(projectID); !ok {
		writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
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
	if err := backend.ValidateAgentFiles(in.Files); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	env := cleanEnvMap(in.Env)
	if err := validateEnvValues(env); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	now := time.Now().UTC()
	agent := &model.Agent{
		ID:               model.NewID("agt"),
		ProjectID:        projectID,
		Name:             name,
		Role:             role,
		Description:      strings.TrimSpace(in.Description),
		SystemPrompt:     strings.TrimSpace(in.SystemPrompt),
		Image:            image,
		Runtime:          model.CopyStrings(in.Runtime),
		Entrypoint:       model.CopyStrings(in.Entrypoint),
		Env:              env,
		Files:            model.CopyAgentFiles(in.Files),
		ResourceLimits:   cleanMap(in.ResourceLimits),
		ResourceRequests: cleanMap(in.ResourceRequests),
		Metadata:         cleanMap(in.Metadata),
		Extensions:       cleanMap(in.Extensions),
		Platform:         cleanPlatform(in.Platform),
		Status:           model.AgentStatusStopped,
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
	ProjectID        *string              `json:"projectId"`
	Name             *string              `json:"name"`
	Role             *string              `json:"role"`
	Description      *string              `json:"description"`
	SystemPrompt     *string              `json:"systemPrompt"`
	Image            *string              `json:"image"`
	Runtime          *[]string            `json:"runtime"`
	Entrypoint       *[]string            `json:"entrypoint"`
	Env              *map[string]string   `json:"env"`
	Files            *[]model.AgentFile   `json:"files"`
	ResourceLimits   *map[string]string   `json:"resourceLimits"`
	ResourceRequests *map[string]string   `json:"resourceRequests"`
	Metadata         *map[string]string   `json:"metadata"`
	Extensions       *map[string]string   `json:"extensions"`
	Platform         *model.AgentPlatform `json:"platform"`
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
	nextProjectID := ""
	if in.ProjectID != nil {
		nextProjectID = strings.TrimSpace(*in.ProjectID)
		if nextProjectID == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "projectId cannot be empty")
			return
		}
		if _, ok := s.store.GetProject(nextProjectID); !ok {
			writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
			return
		}
	}
	updated, err := s.store.UpdateAgent(id, func(a *model.Agent) error {
		if in.ProjectID != nil {
			a.ProjectID = nextProjectID
		}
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
		if in.Runtime != nil {
			a.Runtime = model.CopyStrings(*in.Runtime)
		}
		if in.Entrypoint != nil {
			a.Entrypoint = model.CopyStrings(*in.Entrypoint)
		}
		if in.Env != nil {
			env, err := mergeEnvPatch(a.Env, *in.Env)
			if err != nil {
				return err
			}
			a.Env = env
		}
		if in.Files != nil {
			if err := backend.ValidateAgentFiles(*in.Files); err != nil {
				return err
			}
			a.Files = model.CopyAgentFiles(*in.Files)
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
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	s.orch.BroadcastAgent(updated)
	if backend.SandboxConfigChanged(old, updated) && updated.SandboxID != "" {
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
	if !s.acquireSandboxOp(r) {
		return
	}
	defer s.releaseSandboxOp()
	id := r.PathValue("id")
	if _, ok := s.store.GetAgent(id); !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	_, _ = s.orch.StopAgent(ctx, id)
	cancel()
	deletedSessions, err := s.store.DeleteSessionsForAgent(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	if _, ok, err := s.store.DeleteAgent(id); err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	} else if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	for _, sessionID := range deletedSessions {
		removeSessionAttachments(s.cfg.StatePath, sessionID)
		s.hub.Broadcast("session.deleted", map[string]any{"sessionId": sessionID})
	}
	s.hub.Broadcast("agent.deleted", map[string]any{"agentId": id})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleStartAgent(w http.ResponseWriter, r *http.Request) {
	if !s.acquireSandboxOp(r) {
		return
	}
	defer s.releaseSandboxOp()
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Second)
	defer cancel()
	view, err := s.orch.StartAgent(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusBadGateway, "SANDBOX_START_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleStopAgent(w http.ResponseWriter, r *http.Request) {
	if !s.acquireSandboxOp(r) {
		return
	}
	defer s.releaseSandboxOp()
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	view, err := s.orch.StopAgent(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "AGENT_STOP_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}
