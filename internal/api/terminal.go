package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/model"
)

var terminalIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

type terminalExecInput struct {
	TerminalID     string `json:"terminalId"`
	Command        string `json:"command"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

func (s *Server) handleAgentTerminalExec(w http.ResponseWriter, r *http.Request) {
	if !s.acquireSandboxOp(r) {
		return
	}
	defer s.releaseSandboxOp()
	id := r.PathValue("id")
	agent, ok := s.store.GetAgent(id)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	var in terminalExecInput
	if !decodeJSON(w, r, &in) {
		return
	}
	terminalID := strings.TrimSpace(in.TerminalID)
	if !terminalIDPattern.MatchString(terminalID) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "terminalId is required (letters, digits, _ or -, max 100)")
		return
	}
	command := strings.TrimSpace(in.Command)
	if command == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "command is required")
		return
	}
	timeoutSeconds := in.TimeoutSeconds
	if timeoutSeconds == 0 {
		timeoutSeconds = 300
	}
	if timeoutSeconds < 1 || timeoutSeconds > 3600 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "timeoutSeconds must be between 1 and 3600")
		return
	}
	if agent.Status != model.AgentStatusRunning || agent.SandboxID == "" {
		writeError(w, http.StatusConflict, "AGENT_NOT_RUNNING", "Start the agent sandbox before opening a terminal")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	sb, err := s.orch.EnsureSandbox(ctx, agent)
	if err != nil {
		writeError(w, http.StatusBadGateway, "SANDBOX_UNAVAILABLE", err.Error())
		return
	}
	if err := s.orch.StartTerminalCommand(agent, sb, terminalID, command, time.Duration(timeoutSeconds)*time.Second); err != nil {
		if errors.Is(err, backend.ErrTerminalBusy) {
			writeError(w, http.StatusConflict, "TERMINAL_BUSY", "terminal is already running a command")
			return
		}
		writeError(w, http.StatusInternalServerError, "TERMINAL_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"accepted":   true,
		"agentId":    agent.ID,
		"terminalId": terminalID,
	})
}
