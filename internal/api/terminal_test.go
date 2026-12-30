package api

import (
	"net/http"
	"testing"

	"a3s/orchestrator/internal/model"
)

func TestTerminalAPIValidation(t *testing.T) {
	api := newTestAPI(t, nil)
	agent := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})
	path := "/api/v1/agents/" + agent.ID + "/terminal/exec"

	api.expectError(http.MethodPost, "/api/v1/agents/missing/terminal/exec", map[string]any{"terminalId": "term_1", "command": "pwd"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodPost, path, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, path, map[string]any{"command": "pwd"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "terminalId is required")
	api.expectError(http.MethodPost, path, map[string]any{"terminalId": "bad id!", "command": "pwd"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "terminalId is required")
	api.expectError(http.MethodPost, path, map[string]any{"terminalId": "term_1", "command": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "command is required")
	api.expectError(http.MethodPost, path, map[string]any{"terminalId": "term_1", "command": "pwd", "timeoutSeconds": 3601}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "timeoutSeconds must be between 1 and 3600")
	api.expectError(http.MethodPost, path, map[string]any{"terminalId": "term_1", "command": "pwd"}, nil, http.StatusConflict, "AGENT_NOT_RUNNING", "Start the agent sandbox before opening a terminal")

	// A running status with no sandbox id is still not ready for a terminal.
	if _, err := api.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusRunning
		a.SandboxID = ""
		return nil
	}); err != nil {
		t.Fatalf("mark running: %v", err)
	}
	api.expectError(http.MethodPost, path, map[string]any{"terminalId": "term_1", "command": "pwd"}, nil, http.StatusConflict, "AGENT_NOT_RUNNING", "Start the agent sandbox before opening a terminal")
}
