package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"a3s/orchestrator/internal/model"
)

func TestAgentCRUDAndMasking(t *testing.T) {
	api := newTestAPI(t, nil)
	project := api.createProject("Alpha")

	create := map[string]any{
		"projectId":    project.ID,
		"name":         "  Adam  ",
		"role":         "  ",
		"description":  "  Builder  ",
		"systemPrompt": "  Be careful.  ",
		"image":        "  ghcr.io/example/adam:latest  ",
		"runtime":      []string{"node", "/opt/a3s/agent/agent.ts"},
		"entrypoint":   []string{"tail", "-f", "/dev/null"},
		"env": map[string]string{
			"EDITOR":              "nano",
			"CORALBRICKS_API_KEY": "cb_real_secret",
			"CUSTOM_TOKEN":        "tok_real_secret",
			"PLAIN":               "visible",
		},
		"files": []map[string]any{
			{"path": "/root/.pi/agent/settings.json", "content": "{}", "mode": "0600"},
			{"path": "notes.md", "content": "hello"},
		},
		"resourceLimits":   map[string]string{"cpu": " 1 ", "memory": "", "gpu": "1"},
		"resourceRequests": map[string]string{"cpu": "500m"},
		"metadata":         map[string]string{"team": " a3s "},
		"extensions":       map[string]string{"ext": " v1 "},
		"platform":         map[string]string{"os": "linux", "arch": "amd64"},
	}
	var created model.AgentView
	raw := api.requestJSON(http.MethodPost, "/api/v1/agents", create, nil, http.StatusCreated, &created)
	if !strings.HasPrefix(created.ID, "agt_") {
		t.Fatalf("id = %q", created.ID)
	}
	if created.Name != "Adam" || created.Role != "Agent" || created.Description != "Builder" || created.SystemPrompt != "Be careful." {
		t.Errorf("unexpected trimmed fields: %+v", created)
	}
	if created.Image != "ghcr.io/example/adam:latest" {
		t.Errorf("image = %q", created.Image)
	}
	if created.ProjectID != project.ID {
		t.Errorf("projectId = %q, want %q", created.ProjectID, project.ID)
	}
	if len(created.Runtime) != 2 || created.Runtime[0] != "node" || created.Runtime[1] != "/opt/a3s/agent/agent.ts" {
		t.Errorf("runtime = %#v", created.Runtime)
	}
	if created.Status != model.AgentStatusStopped {
		t.Errorf("status = %q", created.Status)
	}
	if len(created.Entrypoint) != 3 || created.Entrypoint[0] != "tail" {
		t.Errorf("entrypoint = %#v", created.Entrypoint)
	}
	if created.Env["CORALBRICKS_API_KEY"] != model.RedactedEnvValue || created.Env["CUSTOM_TOKEN"] != model.RedactedEnvValue {
		t.Errorf("secrets not masked in create response: %#v", created.Env)
	}
	if created.Env["EDITOR"] != "nano" || created.Env["PLAIN"] != "visible" {
		t.Errorf("plain env values changed: %#v", created.Env)
	}
	if strings.Contains(string(raw), "cb_real_secret") || strings.Contains(string(raw), "tok_real_secret") {
		t.Fatalf("create response leaked secret: %s", raw)
	}
	if len(created.Files) != 2 || created.Files[1].Path != "notes.md" {
		t.Errorf("files = %#v", created.Files)
	}
	if created.ResourceLimits["cpu"] != "1" || created.ResourceLimits["gpu"] != "1" {
		t.Errorf("resourceLimits = %#v", created.ResourceLimits)
	}
	if _, exists := created.ResourceLimits["memory"]; exists {
		t.Errorf("empty resource limit should be dropped: %#v", created.ResourceLimits)
	}
	if created.ResourceRequests["cpu"] != "500m" || created.Metadata["team"] != "a3s" || created.Extensions["ext"] != "v1" {
		t.Errorf("maps not cleaned: requests=%#v metadata=%#v extensions=%#v", created.ResourceRequests, created.Metadata, created.Extensions)
	}
	if created.Platform == nil || created.Platform.OS != "linux" || created.Platform.Arch != "amd64" {
		t.Errorf("platform = %#v", created.Platform)
	}

	stored, ok := api.store.GetAgent(created.ID)
	if !ok {
		t.Fatal("agent not stored")
	}
	if stored.Env["CORALBRICKS_API_KEY"] != "cb_real_secret" || stored.Env["CUSTOM_TOKEN"] != "tok_real_secret" {
		t.Fatalf("stored secrets should remain unmasked: %#v", stored.Env)
	}

	var list struct {
		Items []model.AgentView `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/agents", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].Env["CORALBRICKS_API_KEY"] != model.RedactedEnvValue {
		t.Fatalf("list response = %#v", list.Items)
	}
	var fetched model.AgentView
	api.requestJSON(http.MethodGet, "/api/v1/agents/"+created.ID, nil, nil, http.StatusOK, &fetched)
	if fetched.Env["CUSTOM_TOKEN"] != model.RedactedEnvValue {
		t.Fatalf("get response did not mask token: %#v", fetched.Env)
	}

	patch := map[string]any{
		"name":           "Adam 2",
		"role":           "Reviewer",
		"description":    "Updated",
		"systemPrompt":   "New prompt",
		"image":          "ghcr.io/example/adam:v2",
		"runtime":        []string{"/usr/local/bin/a3s-runtime"},
		"entrypoint":     []string{"/bin/sh"},
		"env":            map[string]string{"CORALBRICKS_API_KEY": model.RedactedEnvValue, "EDITOR": "vim", "NEW": "1"},
		"files":          []map[string]any{{"path": "/tmp/new.txt", "content": "new", "mode": "0o755"}},
		"resourceLimits": map[string]string{"cpu": "2", "memory": "1Gi"},
		"metadata":       map[string]string{"team": "core"},
		"platform":       map[string]string{"os": "", "arch": ""},
	}
	var updated model.AgentView
	api.requestJSON(http.MethodPatch, "/api/v1/agents/"+created.ID, patch, nil, http.StatusOK, &updated)
	if updated.Name != "Adam 2" || updated.Role != "Reviewer" || updated.Description != "Updated" || updated.SystemPrompt != "New prompt" {
		t.Errorf("patch did not apply fields: %+v", updated)
	}
	if updated.Image != "ghcr.io/example/adam:v2" || len(updated.Entrypoint) != 1 || updated.Entrypoint[0] != "/bin/sh" {
		t.Errorf("patch sandbox fields = %+v", updated)
	}
	if len(updated.Runtime) != 1 || updated.Runtime[0] != "/usr/local/bin/a3s-runtime" {
		t.Errorf("patch runtime = %#v", updated.Runtime)
	}
	if updated.Env["CORALBRICKS_API_KEY"] != model.RedactedEnvValue || updated.Env["EDITOR"] != "vim" || updated.Env["NEW"] != "1" {
		t.Errorf("patch env view = %#v", updated.Env)
	}
	if _, exists := updated.Env["CUSTOM_TOKEN"]; exists {
		t.Errorf("patch env should replace the env map: %#v", updated.Env)
	}
	if updated.Platform != nil {
		t.Errorf("empty platform should be nil: %#v", updated.Platform)
	}
	if len(updated.Files) != 1 || updated.Files[0].Mode != "0o755" {
		t.Errorf("patch files = %#v", updated.Files)
	}
	stored, _ = api.store.GetAgent(created.ID)
	if stored.Env["CORALBRICKS_API_KEY"] != "cb_real_secret" {
		t.Errorf("masked PATCH did not preserve stored secret: %#v", stored.Env)
	}

	var partial model.AgentView
	api.requestJSON(http.MethodPatch, "/api/v1/agents/"+created.ID, map[string]any{"systemPrompt": "Only prompt"}, nil, http.StatusOK, &partial)
	if partial.SystemPrompt != "Only prompt" || partial.Env["EDITOR"] != "vim" || partial.Description != "Updated" {
		t.Errorf("partial patch changed unrelated fields: %+v", partial)
	}
	if len(partial.Runtime) != 1 || partial.Runtime[0] != "/usr/local/bin/a3s-runtime" {
		t.Errorf("partial patch lost runtime: %#v", partial.Runtime)
	}

	var viaPut model.AgentView
	api.requestJSON(http.MethodPut, "/api/v1/agents/"+created.ID+"/config", map[string]any{"description": "via put"}, nil, http.StatusOK, &viaPut)
	if viaPut.Description != "via put" || viaPut.SystemPrompt != "Only prompt" {
		t.Errorf("PUT config = %+v", viaPut)
	}

	// Invalid PATCHes.
	api.expectError(http.MethodPatch, "/api/v1/agents/"+created.ID, map[string]any{"env": map[string]string{"EDITOR": model.RedactedEnvValue}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "cannot use the redacted placeholder")
	api.expectError(http.MethodPatch, "/api/v1/agents/"+created.ID, map[string]any{"env": map[string]string{"NEW_TOKEN": model.RedactedEnvValue}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "has no stored value")
	api.expectError(http.MethodPatch, "/api/v1/agents/"+created.ID, map[string]any{"name": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "name cannot be empty")
	api.expectError(http.MethodPatch, "/api/v1/agents/"+created.ID, map[string]any{"image": "  "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "image cannot be empty")
	api.expectError(http.MethodPatch, "/api/v1/agents/missing", map[string]any{"description": "x"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodPatch, "/api/v1/agents/"+created.ID, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")

	// Delete cascades to sessions owned by the agent.
	api.createSession(created.ID, map[string]any{"message": "hello"})
	var deleted map[string]any
	api.requestJSON(http.MethodDelete, "/api/v1/agents/"+created.ID, nil, nil, http.StatusOK, &deleted)
	if deleted["ok"] != true {
		t.Errorf("delete response = %#v", deleted)
	}
	var sessions struct {
		Items []model.SessionSummary `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?agentId="+created.ID, nil, nil, http.StatusOK, &sessions)
	if len(sessions.Items) != 0 {
		t.Errorf("sessions not deleted with agent: %#v", sessions.Items)
	}
	api.expectError(http.MethodGet, "/api/v1/agents/"+created.ID, nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodDelete, "/api/v1/agents/"+created.ID, nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodGet, "/api/v1/agents/missing", nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
}

func TestAgentCreateValidation(t *testing.T) {
	api := newTestAPI(t, nil)
	project := api.createProject("Validation")
	valid := func() map[string]any {
		return map[string]any{"projectId": project.ID, "name": "Agent", "image": "example/image:latest"}
	}
	with := func(extra map[string]any) map[string]any {
		body := valid()
		for k, v := range extra {
			if v == nil {
				delete(body, k)
			} else {
				body[k] = v
			}
		}
		return body
	}

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{"invalid json", "{", http.StatusBadRequest, "INVALID_JSON", "Invalid request body"},
		{"missing projectId", with(map[string]any{"projectId": nil}), http.StatusBadRequest, "VALIDATION_ERROR", "projectId is required"},
		{"unknown projectId", with(map[string]any{"projectId": "prj_missing"}), http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found"},
		{"missing name", with(map[string]any{"name": nil}), http.StatusBadRequest, "VALIDATION_ERROR", "name is required"},
		{"missing image", with(map[string]any{"image": nil}), http.StatusBadRequest, "VALIDATION_ERROR", "image is required"},
		{"redacted env on create", with(map[string]any{"env": map[string]string{"API_KEY": model.RedactedEnvValue}}), http.StatusBadRequest, "VALIDATION_ERROR", "cannot use the redacted placeholder"},
		{"empty file path", with(map[string]any{"files": []map[string]any{{"path": "  ", "content": "x"}}}), http.StatusBadRequest, "VALIDATION_ERROR", "file path is required"},
		{"file path escape", with(map[string]any{"files": []map[string]any{{"path": "../../etc/passwd", "content": "x"}}}), http.StatusBadRequest, "VALIDATION_ERROR", "escapes /workspace"},
		{"bad file mode digits", with(map[string]any{"files": []map[string]any{{"path": "/tmp/x", "content": "x", "mode": "648"}}}), http.StatusBadRequest, "VALIDATION_ERROR", "must contain only octal permission digits"},
		{"bad file mode too large", with(map[string]any{"files": []map[string]any{{"path": "/tmp/x", "content": "x", "mode": "10000"}}}), http.StatusBadRequest, "VALIDATION_ERROR", "is not a valid file mode"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api.expectError(http.MethodPost, "/api/v1/agents", tc.body, nil, tc.wantStatus, tc.wantCode, tc.wantMessage)
		})
	}

	body := valid()
	body["files"] = []map[string]any{{"path": "scripts/run.sh", "content": "echo hi"}}
	body["platform"] = map[string]string{"os": "  ", "arch": ""}
	var view model.AgentView
	api.requestJSON(http.MethodPost, "/api/v1/agents", body, nil, http.StatusCreated, &view)
	if len(view.Files) != 1 || view.Files[0].Mode != "" || view.Platform != nil {
		t.Fatalf("valid edge case response = %+v", view)
	}
}

func TestAgentShellAndExecValidation(t *testing.T) {
	api := newTestAPI(t, nil)
	agent := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})

	api.expectError(http.MethodGet, "/api/v1/agents/"+agent.ID+"/shell", nil, nil, http.StatusConflict, "AGENT_NOT_RUNNING", "Start the agent sandbox")
	api.expectError(http.MethodGet, "/api/v1/agents/missing/shell", nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")

	if _, err := api.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusRunning
		a.SandboxID = "sb-123"
		return nil
	}); err != nil {
		t.Fatalf("mark agent running: %v", err)
	}
	var shell struct {
		AgentID   string   `json:"agentId"`
		SandboxID string   `json:"sandboxId"`
		Container string   `json:"container"`
		Command   string   `json:"command"`
		Argv      []string `json:"argv"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/agents/"+agent.ID+"/shell", nil, nil, http.StatusOK, &shell)
	if shell.AgentID != agent.ID || shell.SandboxID != "sb-123" || shell.Container != "sandbox-sb-123" {
		t.Errorf("shell response = %+v", shell)
	}
	if shell.Command != "docker exec -it sandbox-sb-123 /bin/bash" {
		t.Errorf("shell command = %q", shell.Command)
	}
	if len(shell.Argv) != 5 || shell.Argv[0] != "docker" || shell.Argv[4] != "/bin/bash" {
		t.Errorf("shell argv = %#v", shell.Argv)
	}

	execPath := "/api/v1/agents/" + agent.ID + "/exec"
	api.expectError(http.MethodPost, "/api/v1/agents/missing/exec", map[string]any{"command": "echo hi"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodPost, execPath, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, execPath, map[string]any{}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "command or argv is required")
	api.expectError(http.MethodPost, execPath, map[string]any{"command": "echo hi", "argv": []string{"echo", "hi"}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "provide only one of command or argv")
	api.expectError(http.MethodPost, execPath, map[string]any{"command": "echo hi", "timeoutSeconds": -1}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "timeoutSeconds must be between 1 and 300")
	api.expectError(http.MethodPost, execPath, map[string]any{"command": "echo hi", "timeoutSeconds": 301}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "timeoutSeconds must be between 1 and 300")
	api.expectError(http.MethodPost, execPath, map[string]any{"argv": []string{}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "command or argv is required")

	api.expectError(http.MethodPost, "/api/v1/agents/missing/start", nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodPost, "/api/v1/agents/missing/stop", nil, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	var stopped model.AgentView
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+agent.ID+"/stop", nil, nil, http.StatusOK, &stopped)
	if stopped.Status != model.AgentStatusStopped || stopped.SandboxID != "" {
		t.Errorf("stop response = %+v", stopped)
	}
}

func TestAPIHelpers(t *testing.T) {
	var b strings.Builder
	appendLimited(&b, "hello")
	if b.String() != "hello" {
		t.Fatalf("appendLimited short = %q", b.String())
	}
	appendLimited(&b, strings.Repeat("x", maxExecOutputBytes+100))
	if len(b.String()) > maxExecOutputBytes+len("\n...[output truncated]\n") {
		t.Fatalf("appendLimited exceeded cap: %d", len(b.String()))
	}
	if !strings.HasSuffix(b.String(), "...[output truncated]\n") {
		t.Fatalf("appendLimited missing truncation marker")
	}
	before := b.Len()
	appendLimited(&b, "more")
	if b.Len() != before {
		t.Fatalf("appendLimited wrote after cap")
	}

	if code, failure := exitCodeFromExecution(nil, nil); code != 0 || failure != "" {
		t.Fatalf("exitCodeFromExecution(nil,nil) = %d, %q", code, failure)
	}
	if code, failure := exitCodeFromExecution(nil, context.DeadlineExceeded); code != 0 || failure != context.DeadlineExceeded.Error() {
		t.Fatalf("exitCodeFromExecution(nil,err) = %d, %q", code, failure)
	}
}
