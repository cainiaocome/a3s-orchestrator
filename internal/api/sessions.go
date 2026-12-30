package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	projectID := strings.TrimSpace(r.URL.Query().Get("projectId"))
	agentID := strings.TrimSpace(r.URL.Query().Get("agentId"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	sessions := s.store.ListSessionsFiltered(projectID, agentID, status)
	writeJSON(w, http.StatusOK, map[string]any{"items": sessions})
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	session, ok := s.store.GetSession(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (s *Server) handleSessionEvents(w http.ResponseWriter, r *http.Request) {
	session, ok := s.store.GetSession(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": session.Events})
}

type sessionInput struct {
	AgentID string `json:"agentId"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	s.createSession(w, r, "")
}

func (s *Server) handleCreateAgentSession(w http.ResponseWriter, r *http.Request) {
	s.createSession(w, r, r.PathValue("id"))
}

func (s *Server) createSession(w http.ResponseWriter, r *http.Request, agentIDOverride string) {
	var in sessionInput
	if !decodeJSON(w, r, &in) {
		return
	}
	agentID := strings.TrimSpace(in.AgentID)
	if agentIDOverride != "" {
		agentID = agentIDOverride
	}
	if agentID == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "agentId is required")
		return
	}
	agent, ok := s.store.GetAgent(agentID)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	now := time.Now().UTC()
	session := &model.Session{
		ID:        model.NewID("ses"),
		Title:     strings.TrimSpace(in.Title),
		AgentID:   agent.ID,
		AgentName: agent.Name,
		Status:    model.SessionStatusIdle,
		CreatedAt: now,
		UpdatedAt: now,
		Messages:  []model.SessionMessage{},
		Events:    []model.Event{},
	}
	if msg := strings.TrimSpace(in.Message); msg != "" {
		session.AddMessage(model.NewID("msg"), msg, "")
	}
	saved, err := s.store.AddSession(session)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	s.orch.BroadcastSession(saved)
	if len(saved.Events) > 0 {
		s.hub.Broadcast("session.event", map[string]any{
			"sessionId": saved.ID,
			"event":     saved.Events[len(saved.Events)-1],
		})
	}
	s.orch.Wake()
	writeJSON(w, http.StatusCreated, saved)
}

type sessionPatch struct {
	Title *string `json:"title"`
}

func (s *Server) handleUpdateSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.GetSession(id); !ok {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	var in sessionPatch
	if !decodeJSON(w, r, &in) {
		return
	}
	updated, err := s.store.UpdateSession(id, func(session *model.Session) error {
		if in.Title != nil {
			session.Title = strings.TrimSpace(*in.Title)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
			return
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	s.orch.BroadcastSession(updated)
	writeJSON(w, http.StatusOK, updated)
}

type messageInput struct {
	Message     string            `json:"message"`
	Mode        string            `json:"mode"`
	Attachments []attachmentInput `json:"attachments"`
}

func (s *Server) handleSessionMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.GetSession(id); !ok {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	var in messageInput
	if !decodeJSONLimit(w, r, &in, 16<<20) {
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
	preparedAttachments, err := validateAndDecodeAttachments(in.Attachments)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	activeID := s.orch.ActiveMessageID(id)
	steerOf := ""
	if activeID != "" && (mode == "steer" || mode == "auto") {
		cancelledID, err := s.orch.CancelActiveMessage(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "STEER_FAILED", err.Error())
			return
		}
		steerOf = cancelledID
	}

	messageID := model.NewID("msg")
	attachments, err := writeMessageAttachments(s.cfg.StatePath, id, messageID, preparedAttachments)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	updated, err := s.store.UpdateSession(id, func(session *model.Session) error {
		session.AddMessageWithAttachments(messageID, message, steerOf, attachments)
		return nil
	})
	if err != nil {
		removeMessageAttachmentDir(s.cfg.StatePath, id, messageID)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	if n := len(updated.Events); n > 0 {
		s.hub.Broadcast("session.event", map[string]any{
			"sessionId": updated.ID,
			"event":     updated.Events[n-1],
		})
	}
	s.orch.BroadcastSession(updated)
	s.orch.Wake()
	writeJSON(w, http.StatusCreated, updated)
}

func (s *Server) handleCancelSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	session, err := s.orch.CancelSession(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
			return
		}
		if errors.Is(err, backend.ErrSessionIdle) {
			writeError(w, http.StatusBadRequest, "CANCEL_FAILED", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "CANCEL_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	deleted, err := s.orch.DeleteSession(ctx, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	removeSessionAttachments(s.cfg.StatePath, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
