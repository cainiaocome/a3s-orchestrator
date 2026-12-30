package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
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

func TestStoreWALReplayAndCloseCompaction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	project := &model.Project{ID: "prj_1", Name: "Alpha"}
	if _, err := st.AddProject(project); err != nil {
		t.Fatal(err)
	}
	agent := &model.Agent{ID: "agt_1", ProjectID: "prj_1", Name: "Adam", Image: "img"}
	if _, err := st.AddAgent(agent); err != nil {
		t.Fatal(err)
	}
	session := &model.Session{
		ID: "ses_1", AgentID: "agt_1", AgentName: "Adam", Title: "Initial",
		Messages: []model.SessionMessage{{ID: "msg_1", Prompt: "hello", Status: model.MessageStatusQueued, CreatedAt: now}},
	}
	if _, err := st.AddSession(session); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateSession("ses_1", func(s *model.Session) error {
		s.Title = "Renamed"
		idx := s.FindMessage("msg_1")
		s.Messages[idx].Status = model.MessageStatusRunning
		s.Messages[idx].StartedAt = &now
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := st.AppendSessionEvent("ses_1", model.Event{MessageID: "msg_1", Type: "assistant", Text: "chunk"}); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate an abrupt stop: WAL must contain deltas even before Close.
	if info, err := os.Stat(path + ".wal"); err != nil || info.Size() == 0 {
		t.Fatalf("wal missing/empty after mutations: info=%v err=%v", info, err)
	}

	reopened, err := NewStore(path)
	if err != nil {
		t.Fatalf("reopen with WAL: %v", err)
	}
	got, ok := reopened.GetSession("ses_1")
	if !ok {
		t.Fatal("session missing after replay")
	}
	if got.Title != "Renamed" || len(got.Events) != 3 || got.Events[2].Type != "assistant" || got.Events[2].Seq != 3 {
		t.Fatalf("replayed session = %#v", got)
	}
	if got.Messages[0].Status != model.MessageStatusRunning || got.Status != model.SessionStatusRunning {
		t.Fatalf("replayed message/status = %+v / %q", got.Messages[0], got.Status)
	}
	if queued := reopened.ListQueuedMessages(); len(queued) != 0 {
		t.Fatalf("running message should not be queued: %#v", queued)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".wal"); !os.IsNotExist(err) {
		t.Fatalf("wal should be removed after Close; err=%v", err)
	}
	final, err := NewStore(path)
	if err != nil {
		t.Fatalf("reopen after close: %v", err)
	}
	defer final.Close()
	got, _ = final.GetSession("ses_1")
	if len(got.Events) != 3 || got.Title != "Renamed" {
		t.Fatalf("session after compaction = %#v", got)
	}
}

func TestStorePaginationSearchAndQueuedIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	base := time.Now().UTC().Add(-time.Hour)
	for i := 0; i < 5; i++ {
		name := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"}[i]
		if _, err := st.AddProject(&model.Project{ID: "prj_" + name, Name: name, Description: "project " + name}); err != nil {
			t.Fatal(err)
		}
		if _, err := st.AddAgent(&model.Agent{ID: "agt_" + name, ProjectID: "prj_" + name, Name: name, Role: "Builder", Image: "img"}); err != nil {
			t.Fatal(err)
		}
		session := &model.Session{
			ID:        "ses_" + name,
			Title:     name + " session",
			AgentID:   "agt_" + name,
			AgentName: name,
			CreatedAt: base.Add(time.Duration(i) * time.Minute),
			Usage:     model.Usage{TotalTokens: i * 100},
			Messages: []model.SessionMessage{{
				ID: "msg_" + name, Prompt: "prompt", Status: model.MessageStatusQueued, CreatedAt: base.Add(time.Duration(i) * time.Minute),
			}},
		}
		if _, err := st.AddSession(session); err != nil {
			t.Fatal(err)
		}
	}
	// Add events to one session for window/page tests.
	for i := 0; i < 10; i++ {
		if _, _, err := st.AppendSessionEvent("ses_Alpha", model.Event{Type: "log", Text: "line"}); err != nil {
			t.Fatal(err)
		}
	}
	if queued := st.ListQueuedMessages(); len(queued) != 5 || queued[0].SessionID != "ses_Alpha" {
		t.Fatalf("queued index = %#v", queued)
	}
	if _, err := st.UpdateSession("ses_Alpha", func(s *model.Session) error {
		s.Messages[0].Status = model.MessageStatusCompleted
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if queued := st.ListQueuedMessages(); len(queued) != 4 {
		t.Fatalf("queued index after update = %d, want 4", len(queued))
	}

	// Projects pagination + search.
	page1, total, next, err := st.ListProjectsPage(ProjectFilter{Limit: 2})
	if err != nil || total != 5 || len(page1) != 2 || next == "" {
		t.Fatalf("project page1 = %#v total=%d next=%q err=%v", page1, total, next, err)
	}
	page2, _, next2, err := st.ListProjectsPage(ProjectFilter{Limit: 2, Cursor: next})
	if err != nil || len(page2) != 2 || page2[0].ID == page1[0].ID || next2 == "" {
		t.Fatalf("project page2 = %#v next=%q err=%v", page2, next2, err)
	}
	search, total, _, err := st.ListProjectsPage(ProjectFilter{Query: "gam"})
	if err != nil || total != 1 || len(search) != 1 || search[0].Name != "Gamma" {
		t.Fatalf("project search = %#v total=%d err=%v", search, total, err)
	}
	if _, _, _, err := st.ListProjectsPage(ProjectFilter{Cursor: "bad"}); err != ErrInvalidCursor {
		t.Fatalf("invalid cursor err = %v", err)
	}

	// Agents pagination + status filter.
	agentItems, agentTotal, _, err := st.ListAgentsPage(AgentFilter{ProjectID: "prj_Beta", Limit: 10})
	if err != nil || agentTotal != 1 || len(agentItems) != 1 || agentItems[0].Name != "Beta" {
		t.Fatalf("agent page = %#v total=%d err=%v", agentItems, agentTotal, err)
	}
	agentItems, agentTotal, _, err = st.ListAgentsPage(AgentFilter{Query: "builder", Limit: 2, Cursor: encodeCursor(2)})
	if err != nil || agentTotal != 5 || len(agentItems) != 2 {
		t.Fatalf("agent search page = %#v total=%d err=%v", agentItems, agentTotal, err)
	}

	// Sessions pagination, sort and search.
	sessionItems, sessionTotal, sessionNext, err := st.ListSessionsPage(SessionFilter{Limit: 2, Sort: "tokens_desc"})
	if err != nil || sessionTotal != 5 || len(sessionItems) != 2 || sessionNext == "" || sessionItems[0].ID != "ses_Epsilon" {
		t.Fatalf("session tokens page = %#v total=%d next=%q err=%v", sessionItems, sessionTotal, sessionNext, err)
	}
	sessionItems, sessionTotal, _, err = st.ListSessionsPage(SessionFilter{Query: "gamma", Limit: 10})
	if err != nil || sessionTotal != 1 || len(sessionItems) != 1 || sessionItems[0].ID != "ses_Gamma" {
		t.Fatalf("session search = %#v total=%d err=%v", sessionItems, sessionTotal, err)
	}
	sessionItems, _, _, err = st.ListSessionsPage(SessionFilter{Status: model.SessionStatusQueued, Limit: 10})
	if err != nil || len(sessionItems) != 4 {
		t.Fatalf("session status filter = %#v err=%v", sessionItems, err)
	}

	// Event window and pages.
	win, evTotal, hasMore, oldest, newest, ok := st.GetSessionWindow("ses_Alpha", 4, 0)
	if !ok || evTotal != 10 || !hasMore || len(win.Events) != 4 || oldest != 7 || newest != 10 || win.Events[3].Seq != 10 {
		t.Fatalf("window = %#v total=%d hasMore=%v oldest=%d newest=%d ok=%v", win.Events, evTotal, hasMore, oldest, newest, ok)
	}
	older, evTotal, hasMore, oldest, newest, ok := st.ListSessionEvents("ses_Alpha", 0, 7, 4)
	if !ok || evTotal != 10 || !hasMore || len(older) != 4 || oldest != 3 || newest != 6 {
		t.Fatalf("older page = %#v total=%d hasMore=%v oldest=%d newest=%d", older, evTotal, hasMore, oldest, newest)
	}
	newer, _, hasMore, oldest, newest, ok := st.ListSessionEvents("ses_Alpha", 7, 0, 10)
	if !ok || hasMore || len(newer) != 3 || oldest != 8 || newest != 10 {
		t.Fatalf("newer page = %#v hasMore=%v oldest=%d newest=%d", newer, hasMore, oldest, newest)
	}
	stats := st.Stats()
	if stats.ProjectsTotal != 5 || stats.AgentsTotal != 5 || stats.SessionsTotal != 5 || stats.SessionsQueued != 4 || stats.SessionsIdle != 1 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestStoreConcurrentAppendsAndReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.AddAgent(&model.Agent{ID: "agt_1", ProjectID: "prj_1", Name: "Adam", Image: "img"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddSession(&model.Session{ID: "ses_1", AgentID: "agt_1", AgentName: "Adam"}); err != nil {
		t.Fatal(err)
	}
	const writers = 8
	const perWriter = 40
	done := make(chan struct{})
	go func() {
		for i := 0; i < 100; i++ {
			_, _ = st.GetSession("ses_1")
			_, _, _, _ = st.ListSessionsPage(SessionFilter{Limit: 10})
			_ = st.Stats()
			_ = st.ListQueuedMessages()
		}
		close(done)
	}()
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				if _, _, err := st.AppendSessionEvent("ses_1", model.Event{Type: "log", Text: "line"}); err != nil {
					t.Errorf("append: %v", err)
					return
				}
			}
		}(w)
	}
	wg.Wait()
	<-done
	got, ok := st.GetSession("ses_1")
	if !ok {
		t.Fatal("session missing")
	}
	if len(got.Events) != writers*perWriter {
		t.Fatalf("events = %d, want %d", len(got.Events), writers*perWriter)
	}
	for i, ev := range got.Events {
		if ev.Seq != i+1 {
			t.Fatalf("event %d seq = %d", i, ev.Seq)
		}
	}
	// Reopen from WAL without Close to verify replay of concurrent appends.
	reopened, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	replayed, _ := reopened.GetSession("ses_1")
	if len(replayed.Events) != writers*perWriter {
		t.Fatalf("replayed events = %d, want %d", len(replayed.Events), writers*perWriter)
	}
}
