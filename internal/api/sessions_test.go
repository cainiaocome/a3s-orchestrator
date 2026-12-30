package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"a3s/orchestrator/internal/model"
)

func TestSessionsAPI(t *testing.T) {
	api := newTestAPI(t, nil)

	// A session must belong to an existing agent.
	api.expectError(http.MethodPost, "/api/v1/sessions", map[string]any{"message": "hi"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "agentId is required")
	api.expectError(http.MethodPost, "/api/v1/sessions", map[string]any{"agentId": "missing"}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")

	alpha := api.createProject("Alpha")
	beta := api.createProject("Beta")
	adam := api.createAgent(map[string]any{"projectId": alpha.ID, "name": "Adam", "image": "example/adam:latest"})
	atlas := api.createAgent(map[string]any{"projectId": beta.ID, "name": "Atlas", "image": "example/atlas:latest"})

	api.expectError(http.MethodPost, "/api/v1/sessions", "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, "/api/v1/agents/missing/sessions", map[string]any{}, nil, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")

	var empty model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions", map[string]any{"agentId": adam.ID}, nil, http.StatusCreated, &empty)
	if !strings.HasPrefix(empty.ID, "ses_") {
		t.Errorf("session id = %q", empty.ID)
	}
	if empty.AgentID != adam.ID || empty.AgentName != "Adam" || empty.Status != model.SessionStatusIdle || empty.Title != "" {
		t.Errorf("empty session fields = %+v", empty)
	}
	if len(empty.Messages) != 0 || len(empty.Events) != 0 {
		t.Errorf("empty session should have no messages/events: %+v", empty)
	}

	// Creating a session can include the first message; the title is derived from it.
	var first model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions", map[string]any{
		"agentId": adam.ID,
		"title":   "  ",
		"message": "  First line\nSecond line  ",
	}, nil, http.StatusCreated, &first)
	if first.Title != "First line" || first.AgentID != adam.ID || first.AgentName != "Adam" || first.Status != model.SessionStatusQueued {
		t.Errorf("first session = %+v", first)
	}
	if len(first.Messages) != 1 || first.Messages[0].Prompt != "First line\nSecond line" || first.Messages[0].Status != model.MessageStatusQueued {
		t.Errorf("first session messages = %+v", first.Messages)
	}
	if len(first.Events) != 1 || first.Events[0].Type != "user" || first.Events[0].Text != "First line\nSecond line" || first.Events[0].MessageID != first.Messages[0].ID {
		t.Errorf("first session events = %+v", first.Events)
	}

	// Custom title, defaulting to another agent and truncating long titles.
	var second model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions", map[string]any{"agentId": atlas.ID, "title": "Custom", "message": "Do it"}, nil, http.StatusCreated, &second)
	if second.AgentID != atlas.ID || second.Title != "Custom" {
		t.Errorf("custom session = %+v", second)
	}
	longPrompt := strings.Repeat("a", 100)
	var longSession model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions", map[string]any{"agentId": atlas.ID, "message": longPrompt}, nil, http.StatusCreated, &longSession)
	if len(longSession.Title) != 80 || !strings.HasSuffix(longSession.Title, "...") {
		t.Errorf("long title = %q (len %d)", longSession.Title, len(longSession.Title))
	}

	// Agent-scoped endpoint overrides any agentId in the body.
	var scoped model.Session
	api.requestJSON(http.MethodPost, "/api/v1/agents/"+atlas.ID+"/sessions", map[string]any{"agentId": adam.ID, "message": "Scoped"}, nil, http.StatusCreated, &scoped)
	if scoped.AgentID != atlas.ID || scoped.AgentName != "Atlas" {
		t.Errorf("scoped session = %+v", scoped)
	}

	// List, filter, get and events.
	var list struct {
		Items []model.SessionSummary `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 5 {
		t.Fatalf("list len = %d, want 5", len(list.Items))
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?agentId="+atlas.ID, nil, nil, http.StatusOK, &list)
	if len(list.Items) != 3 {
		t.Fatalf("agent filter len = %d, want 3", len(list.Items))
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?status=queued", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 4 {
		t.Fatalf("status filter len = %d, want 4", len(list.Items))
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?status=idle", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].ID != empty.ID {
		t.Fatalf("idle filter = %#v", list.Items)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?projectId="+alpha.ID, nil, nil, http.StatusOK, &list)
	if len(list.Items) != 2 {
		t.Fatalf("project filter len = %d, want 2: %#v", len(list.Items), list.Items)
	}
	for _, item := range list.Items {
		if item.AgentID != adam.ID {
			t.Fatalf("project filter returned non-project session: %#v", item)
		}
	}

	var got model.Session
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+first.ID, nil, nil, http.StatusOK, &got)
	if got.ID != first.ID || got.Title != first.Title || len(got.Messages) != 1 || len(got.Events) != 1 {
		t.Errorf("get session = %+v", got)
	}
	api.expectError(http.MethodGet, "/api/v1/sessions/missing", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	api.expectError(http.MethodGet, "/api/v1/sessions/missing/events", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	api.expectError(http.MethodPatch, "/api/v1/sessions/missing", map[string]any{"title": "x"}, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	api.expectError(http.MethodDelete, "/api/v1/sessions/missing", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	api.expectError(http.MethodPost, "/api/v1/sessions/missing/messages", map[string]any{"message": "hi"}, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	api.expectError(http.MethodPost, "/api/v1/sessions/missing/cancel", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")

	var events struct {
		Items []model.Event `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+first.ID+"/events", nil, nil, http.StatusOK, &events)
	if len(events.Items) != 1 || events.Items[0].Type != "user" {
		t.Errorf("initial events = %#v", events.Items)
	}

	// Rename a session.
	var renamed model.Session
	api.requestJSON(http.MethodPatch, "/api/v1/sessions/"+empty.ID, map[string]any{"title": "  Renamed  "}, nil, http.StatusOK, &renamed)
	if renamed.Title != "Renamed" || renamed.UpdatedAt.Before(empty.UpdatedAt) {
		t.Errorf("renamed session = %+v", renamed)
	}
	api.expectError(http.MethodPatch, "/api/v1/sessions/"+empty.ID, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")

	// Add a message: validation and success.
	msgPath := "/api/v1/sessions/" + empty.ID + "/messages"
	api.expectError(http.MethodPost, msgPath, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, msgPath, map[string]any{"message": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "message is required")
	api.expectError(http.MethodPost, msgPath, map[string]any{"message": "hi", "mode": "explode"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "mode must be auto, queue, steer or follow_up")
	var withMessage model.Session
	api.requestJSON(http.MethodPost, msgPath, map[string]any{"message": "  Hello there\nsecond line  "}, nil, http.StatusCreated, &withMessage)
	if len(withMessage.Messages) != 1 || withMessage.Title != "Renamed" || withMessage.Status != model.SessionStatusQueued {
		t.Errorf("message session = %+v", withMessage)
	}
	if len(withMessage.Events) != 1 || withMessage.Events[0].Type != "user" || withMessage.Events[0].Text != "Hello there\nsecond line" {
		t.Errorf("message events = %#v", withMessage.Events)
	}
	for _, mode := range []string{"queue", "follow_up"} {
		updated := api.sendMessage(empty.ID, "mode "+mode, mode)
		if updated.Status != model.SessionStatusQueued {
			t.Errorf("mode %s status = %q", mode, updated.Status)
		}
		last := updated.Messages[len(updated.Messages)-1]
		if last.Status != model.MessageStatusQueued || last.SteerOf != "" {
			t.Errorf("mode %s message = %+v", mode, last)
		}
	}

	// Cancel a queued session.
	var cancelled model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions/"+first.ID+"/cancel", nil, nil, http.StatusOK, &cancelled)
	if cancelled.Status != model.SessionStatusIdle || len(cancelled.Messages) != 1 || cancelled.Messages[0].Status != model.MessageStatusCancelled || cancelled.Messages[0].FinishedAt == nil {
		t.Errorf("cancelled session = %+v", cancelled)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+first.ID+"/events", nil, nil, http.StatusOK, &events)
	if len(events.Items) != 2 || events.Items[1].Type != "status" || !strings.Contains(events.Items[1].Text, "cancelled before start") {
		t.Errorf("cancel events = %#v", events.Items)
	}
	api.expectError(http.MethodPost, "/api/v1/sessions/"+first.ID+"/cancel", nil, nil, http.StatusBadRequest, "CANCEL_FAILED", "session is idle")

	// Delete a session.
	var deleted map[string]any
	api.requestJSON(http.MethodDelete, "/api/v1/sessions/"+second.ID, nil, nil, http.StatusOK, &deleted)
	if deleted["ok"] != true {
		t.Errorf("delete response = %#v", deleted)
	}
	api.expectError(http.MethodGet, "/api/v1/sessions/"+second.ID, nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
}

func TestSessionMessagesAndSteering(t *testing.T) {
	api := newTestAPI(t, nil)
	adam := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})

	session := api.createSession(adam.ID, map[string]any{"title": "Steer test"})
	initial := api.sendMessage(session.ID, "Hello", "auto")
	if len(initial.Messages) != 1 || initial.Messages[0].Status != model.MessageStatusQueued || initial.Messages[0].SteerOf != "" {
		t.Fatalf("initial message = %+v", initial)
	}

	// Simulate the first message running for this agent.
	old := initial.Messages[0]
	now := time.Now().UTC()
	if _, err := api.store.UpdateSession(session.ID, func(s *model.Session) error {
		idx := s.FindMessage(old.ID)
		s.Messages[idx].Status = model.MessageStatusRunning
		s.Messages[idx].StartedAt = &now
		return nil
	}); err != nil {
		t.Fatalf("mark message running: %v", err)
	}
	api.orch.SetActiveRun(session.ID, old.ID, adam.ID)
	t.Cleanup(func() { api.orch.ClearActiveRun(session.ID, old.ID) })

	// queue mode does not interrupt the busy message.
	queued := api.sendMessage(session.ID, "wait", "queue")
	last := queued.Messages[len(queued.Messages)-1]
	if last.SteerOf != "" || last.Status != model.MessageStatusQueued {
		t.Errorf("queued message = %+v", last)
	}
	var oldAfterQueue model.Session
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID, nil, nil, http.StatusOK, &oldAfterQueue)
	if oldAfterQueue.Messages[0].Status != model.MessageStatusRunning {
		t.Errorf("queue mode changed running message to %q", oldAfterQueue.Messages[0].Status)
	}

	// auto mode while a message is running cancels it and links the new message.
	steered := api.sendMessage(session.ID, "steer now", "auto")
	last = steered.Messages[len(steered.Messages)-1]
	if last.SteerOf != old.ID || last.Prompt != "steer now" || last.Status != model.MessageStatusQueued {
		t.Errorf("steered message = %+v", last)
	}
	var oldAfterSteer model.Session
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID, nil, nil, http.StatusOK, &oldAfterSteer)
	if oldAfterSteer.Messages[0].Status != model.MessageStatusCancelled || oldAfterSteer.Messages[0].FinishedAt == nil {
		t.Errorf("old message status = %+v", oldAfterSteer.Messages[0])
	}
	if !strings.Contains(oldAfterSteer.Events[len(oldAfterSteer.Events)-2].Text, "Turn cancelled") {
		t.Errorf("steer did not append cancel event: %#v", oldAfterSteer.Events)
	}

	// Clear the fake run so we can simulate a second active message.
	api.orch.ClearActiveRun(session.ID, old.ID)
	newOld := last
	if _, err := api.store.UpdateSession(session.ID, func(s *model.Session) error {
		idx := s.FindMessage(newOld.ID)
		s.Messages[idx].Status = model.MessageStatusRunning
		s.Messages[idx].StartedAt = &now
		return nil
	}); err != nil {
		t.Fatalf("mark second message running: %v", err)
	}
	api.orch.SetActiveRun(session.ID, newOld.ID, adam.ID)
	t.Cleanup(func() { api.orch.ClearActiveRun(session.ID, newOld.ID) })

	explicit := api.sendMessage(session.ID, "explicit steer", "steer")
	last = explicit.Messages[len(explicit.Messages)-1]
	if last.SteerOf != newOld.ID || last.Prompt != "explicit steer" {
		t.Errorf("explicit steer message = %+v", last)
	}
	var secondOldAfter model.Session
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID, nil, nil, http.StatusOK, &secondOldAfter)
	for _, m := range secondOldAfter.Messages {
		if m.ID == newOld.ID && m.Status != model.MessageStatusCancelled {
			t.Errorf("second old message status = %q, want cancelled", m.Status)
		}
	}

	// cancel endpoint marks running and queued messages cancelled in one call.
	second := api.createSession(adam.ID, map[string]any{"message": "run and wait"})
	msg := second.Messages[0]
	if _, err := api.store.UpdateSession(second.ID, func(s *model.Session) error {
		idx := s.FindMessage(msg.ID)
		s.Messages[idx].Status = model.MessageStatusRunning
		s.Messages[idx].StartedAt = &now
		return nil
	}); err != nil {
		t.Fatalf("mark second session running: %v", err)
	}
	api.orch.SetActiveRun(second.ID, msg.ID, adam.ID)
	t.Cleanup(func() { api.orch.ClearActiveRun(second.ID, msg.ID) })
	api.sendMessage(second.ID, "queued behind", "queue")
	var cancelled model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions/"+second.ID+"/cancel", nil, nil, http.StatusOK, &cancelled)
	if cancelled.Status != model.SessionStatusIdle {
		t.Errorf("cancelled session status = %q", cancelled.Status)
	}
	for _, m := range cancelled.Messages {
		if m.Status != model.MessageStatusCancelled {
			t.Errorf("message %s status = %q, want cancelled", m.ID, m.Status)
		}
	}
	foundTurnCancel := false
	foundQueuedCancel := false
	for _, ev := range cancelled.Events {
		if strings.Contains(ev.Text, "Turn cancelled") {
			foundTurnCancel = true
		}
		if strings.Contains(ev.Text, "Message cancelled before start") {
			foundQueuedCancel = true
		}
	}
	if !foundTurnCancel || !foundQueuedCancel {
		t.Errorf("cancel events missing markers: %#v", cancelled.Events)
	}
}
