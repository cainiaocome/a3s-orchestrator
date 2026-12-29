package api

import (
	"net/http"
	"strings"
	"testing"

	"a3s/orchestrator/internal/model"
)

func TestTasksAPI(t *testing.T) {
	api := newTestAPI(t, nil)

	// Without any agents, task creation is rejected.
	api.expectError(http.MethodPost, "/api/v1/tasks", map[string]any{"prompt": "hi"}, nil, http.StatusBadRequest, "NO_AGENT", "Create an agent before starting a task")

	adam := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})
	atlas := api.createAgent(map[string]any{"name": "Atlas", "image": "example/atlas:latest"})

	api.expectError(http.MethodPost, "/api/v1/tasks", "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, "/api/v1/tasks", map[string]any{"prompt": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "prompt is required")
	api.expectError(http.MethodPost, "/api/v1/tasks", map[string]any{"agentId": "missing", "prompt": "hi"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")

	var first model.Task
	api.requestJSON(http.MethodPost, "/api/v1/tasks", map[string]any{
		"agentId": adam.ID,
		"title":   "  ",
		"prompt":  "  First line\nSecond line  ",
	}, nil, http.StatusCreated, &first)
	if !strings.HasPrefix(first.ID, "tsk_") {
		t.Errorf("task id = %q", first.ID)
	}
	if first.Title != "First line" || first.Prompt != "First line\nSecond line" {
		t.Errorf("task title/prompt = %q / %q", first.Title, first.Prompt)
	}
	if first.AgentID != adam.ID || first.AgentName != "Adam" || first.Status != model.TaskStatusQueued || first.SteerOf != "" {
		t.Errorf("task fields = %+v", first)
	}

	// Defaulting to the first agent and custom titles.
	var second model.Task
	api.requestJSON(http.MethodPost, "/api/v1/tasks", map[string]any{"title": "Custom", "prompt": "Do it"}, nil, http.StatusCreated, &second)
	if second.AgentID != adam.ID || second.Title != "Custom" {
		t.Errorf("default agent task = %+v", second)
	}

	// Long titles are truncated to 80 characters.
	longPrompt := strings.Repeat("a", 100)
	var longTask model.Task
	api.requestJSON(http.MethodPost, "/api/v1/tasks", map[string]any{"agentId": atlas.ID, "prompt": longPrompt}, nil, http.StatusCreated, &longTask)
	if len(longTask.Title) != 80 || !strings.HasSuffix(longTask.Title, "...") {
		t.Errorf("long title = %q (len %d)", longTask.Title, len(longTask.Title))
	}

	// Agent-scoped endpoint overrides any agentId in the body.
	var scoped model.Task
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+atlas.ID+"/tasks", map[string]any{"agentId": adam.ID, "prompt": "Scoped"}, nil, http.StatusCreated, &scoped)
	if scoped.AgentID != atlas.ID || scoped.AgentName != "Atlas" {
		t.Errorf("scoped task = %+v", scoped)
	}
	api.expectError(http.MethodPost, "/api/v1/agents/missing/tasks", map[string]any{"prompt": "x"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")

	// List, filter, get and events.
	var list struct {
		Items []model.TaskSummary `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/tasks", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 4 {
		t.Fatalf("list len = %d, want 4", len(list.Items))
	}
	api.requestJSON(http.MethodGet, "/api/v1/tasks?agentId="+atlas.ID, nil, nil, http.StatusOK, &list)
	if len(list.Items) != 2 {
		t.Fatalf("agent filter len = %d, want 2", len(list.Items))
	}
	api.requestJSON(http.MethodGet, "/api/v1/tasks?status=queued", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 4 {
		t.Fatalf("status filter len = %d, want 4", len(list.Items))
	}

	var got model.Task
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+first.ID, nil, nil, http.StatusOK, &got)
	if got.ID != first.ID || got.Title != first.Title || len(got.Events) != 0 {
		t.Errorf("get task = %+v", got)
	}
	api.expectError(http.MethodGet, "/api/v1/tasks/missing", nil, nil, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
	api.expectError(http.MethodGet, "/api/v1/tasks/missing/events", nil, nil, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")

	var events struct {
		Items []model.Event `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+first.ID+"/events", nil, nil, http.StatusOK, &events)
	if len(events.Items) != 0 {
		t.Errorf("initial events = %#v", events.Items)
	}

	// Cancel a queued task.
	var cancelled model.Task
	api.requestJSON(http.MethodPost, "/api/v1/tasks/"+first.ID+"/cancel", nil, nil, http.StatusOK, &cancelled)
	if cancelled.Status != model.TaskStatusCancelled || cancelled.FinishedAt == nil {
		t.Errorf("cancelled task = %+v", cancelled)
	}
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+first.ID+"/events", nil, nil, http.StatusOK, &events)
	if len(events.Items) != 1 || events.Items[0].Type != "status" || !strings.Contains(events.Items[0].Text, "cancelled before start") {
		t.Errorf("cancel events = %#v", events.Items)
	}
	api.expectError(http.MethodPost, "/api/v1/tasks/"+first.ID+"/cancel", nil, nil, http.StatusBadRequest, "CANCEL_FAILED", "task is cancelled")
	api.expectError(http.MethodPost, "/api/v1/tasks/missing/cancel", nil, nil, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")

	// Delete a task.
	var deleted map[string]any
	api.requestJSON(http.MethodDelete, "/api/v1/tasks/"+second.ID, nil, nil, http.StatusOK, &deleted)
	if deleted["ok"] != true {
		t.Errorf("delete response = %#v", deleted)
	}
	api.expectError(http.MethodGet, "/api/v1/tasks/"+second.ID, nil, nil, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
	api.expectError(http.MethodDelete, "/api/v1/tasks/missing", nil, nil, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
}

func TestAgentMessagesAndSteering(t *testing.T) {
	api := newTestAPI(t, nil)
	adam := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})

	api.expectError(http.MethodPost, "/api/v1/agents/missing/messages", map[string]any{"message": "hi"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
	api.expectError(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "message is required")
	api.expectError(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "hi", "mode": "explode"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "mode must be auto, queue, steer or follow_up")
	api.expectError(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")

	// Default mode and title behavior.
	var msgTask model.Task
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "  Hello there\nsecond line  "}, nil, http.StatusCreated, &msgTask)
	if msgTask.Title != "Hello there" || msgTask.Prompt != "Hello there\nsecond line" || msgTask.AgentID != adam.ID {
		t.Errorf("message task = %+v", msgTask)
	}

	for _, mode := range []string{"queue", "follow_up", "steer"} {
		var task model.Task
		api.requestJSON(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "mode " + mode, "mode": mode, "title": "Mode " + mode}, nil, http.StatusCreated, &task)
		if task.Status != model.TaskStatusQueued || task.Title != "Mode "+mode {
			t.Errorf("mode %s task = %+v", mode, task)
		}
		if task.SteerOf != "" {
			t.Errorf("mode %s without busy task should not set steerOf: %+v", mode, task)
		}
	}

	// Simulate a busy running task for this agent.
	old := api.createTask(adam.ID, "Long running")
	api.orch.SetBusyTask(adam.ID, old.ID)
	t.Cleanup(func() { api.orch.SetBusyTask(adam.ID, "") })

	// queue mode should not interrupt the busy task.
	var queued model.Task
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "wait", "mode": "queue"}, nil, http.StatusCreated, &queued)
	if queued.SteerOf != "" {
		t.Errorf("queue mode set steerOf = %q", queued.SteerOf)
	}
	var oldAfterQueue model.Task
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+old.ID, nil, nil, http.StatusOK, &oldAfterQueue)
	if oldAfterQueue.Status != model.TaskStatusQueued {
		t.Errorf("queue mode changed busy task status to %q", oldAfterQueue.Status)
	}

	// auto mode while busy should interrupt and link the new task.
	var steered model.Task
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "steer now", "mode": "auto", "title": "Steered task"}, nil, http.StatusCreated, &steered)
	if steered.SteerOf != old.ID || steered.Title != "Steered task" || steered.Prompt != "steer now" {
		t.Errorf("steered task = %+v", steered)
	}
	var oldAfterSteer model.Task
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+old.ID, nil, nil, http.StatusOK, &oldAfterSteer)
	if oldAfterSteer.Status != model.TaskStatusCancelled {
		t.Errorf("old task status = %q, want cancelled", oldAfterSteer.Status)
	}

	// mode steer with a new busy task also links and cancels it.
	newOld := api.createTask(adam.ID, "Another running")
	api.orch.SetBusyTask(adam.ID, newOld.ID)
	var explicitSteer model.Task
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+adam.ID+"/messages", map[string]any{"message": "explicit steer", "mode": "steer"}, nil, http.StatusCreated, &explicitSteer)
	if explicitSteer.SteerOf != newOld.ID {
		t.Errorf("explicit steer steerOf = %q, want %q", explicitSteer.SteerOf, newOld.ID)
	}
	var newOldAfter model.Task
	api.requestJSON(http.MethodGet, "/api/v1/tasks/"+newOld.ID, nil, nil, http.StatusOK, &newOldAfter)
	if newOldAfter.Status != model.TaskStatusCancelled {
		t.Errorf("newOld status = %q, want cancelled", newOldAfter.Status)
	}
}
