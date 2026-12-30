package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"a3s/orchestrator/internal/model"
)

func TestNewStoreMigratesLegacyTaskState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	legacy := map[string]any{
		"version": 1,
		"agents": []map[string]any{
			{"id": "agt_old", "name": "Adam", "role": "Builder", "image": "example/adam:latest", "status": "stopped"},
		},
		"tasks": []map[string]any{
			{"id": "tsk_old", "title": "Old task", "prompt": "hi", "agentId": "agt_old", "status": "completed"},
		},
	}
	raw, _ := json.Marshal(legacy)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if len(st.ListAgents()) != 1 || st.ListAgents()[0].ID != "agt_old" {
		t.Fatalf("agents not preserved: %#v", st.ListAgents())
	}
	projects := st.ListProjects()
	if len(projects) != 1 || projects[0].Name != "Default" {
		t.Fatalf("legacy agents should migrate into a default project: %#v", projects)
	}
	if st.ListAgents()[0].ProjectID != projects[0].ID {
		t.Fatalf("legacy agent not assigned to default project: %#v", st.ListAgents()[0])
	}
	if len(st.ListSessions("", "")) != 0 {
		t.Fatalf("legacy tasks should not become sessions: %#v", st.ListSessions("", ""))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["version"].(float64) != currentStateVersion {
		t.Errorf("version = %v", saved["version"])
	}
	if _, exists := saved["tasks"]; exists {
		t.Errorf("legacy tasks field was not dropped")
	}
}

func TestMarkInterruptedSessions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := &model.Session{
		ID:      "ses_1",
		AgentID: "agt_1",
		Messages: []model.SessionMessage{
			{ID: "msg_run", Prompt: "run", Status: model.MessageStatusRunning, StartedAt: &now},
			{ID: "msg_queue", Prompt: "wait", Status: model.MessageStatusQueued, CreatedAt: now},
		},
	}
	session.Status = model.SessionStatusRunning
	if _, err := st.AddSession(session); err != nil {
		t.Fatal(err)
	}
	st.MarkInterruptedSessions()
	got, ok := st.GetSession("ses_1")
	if !ok {
		t.Fatal("session missing")
	}
	if got.Messages[0].Status != model.MessageStatusFailed || got.Messages[0].Error != "interrupted by orchestrator restart" || got.Messages[0].FinishedAt == nil {
		t.Errorf("running message = %#v", got.Messages[0])
	}
	if got.Messages[1].Status != model.MessageStatusQueued {
		t.Errorf("queued message changed: %#v", got.Messages[1])
	}
	if got.Status != model.SessionStatusQueued {
		t.Errorf("session status = %q, want queued (queued work remains)", got.Status)
	}
	if len(got.Events) == 0 || got.Events[len(got.Events)-1].Type != "error" {
		t.Errorf("interruption error event missing: %#v", got.Events)
	}
}
