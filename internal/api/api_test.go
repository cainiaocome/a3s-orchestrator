package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

type testAPI struct {
	t     *testing.T
	cfg   config.Config
	store *store.Store
	hub   *hub.Hub
	orch  *backend.Orchestrator
	srv   *httptest.Server
}

func newTestAPI(t *testing.T, mutate func(*config.Config)) *testAPI {
	t.Helper()
	cfg := config.Config{
		Addr:                "127.0.0.1:0",
		StatePath:           filepath.Join(t.TempDir(), "state.json"),
		APIKey:              "test-key",
		SandboxDomain:       "127.0.0.1:1",
		SandboxProtocol:     "http",
		SandboxEndpointHost: "host.docker.internal",
		MaxParallel:         4,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	store, err := store.NewStore(cfg.StatePath)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	hub := hub.NewHub()
	orch := backend.NewOrchestrator(cfg, store, hub)
	server := NewServer(cfg, store, orch, hub)
	srv := httptest.NewServer(server.Handler())
	t.Cleanup(func() {
		orch.Shutdown()
		srv.Close()
	})
	return &testAPI{t: t, cfg: cfg, store: store, hub: hub, orch: orch, srv: srv}
}

func (a *testAPI) do(method, path string, body any, headers map[string]string) (*http.Response, []byte) {
	a.t.Helper()
	var reader io.Reader
	switch v := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(v)
	case []byte:
		reader = bytes.NewReader(v)
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			a.t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, a.srv.URL+path, reader)
	if err != nil {
		a.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if headers == nil {
		if a.cfg.APIKey != "" {
			req.Header.Set("X-API-Key", a.cfg.APIKey)
		}
	} else {
		for k, v := range headers {
			if v != "" {
				req.Header.Set(k, v)
			}
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		a.t.Fatalf("read response body: %v", err)
	}
	return resp, raw
}

func (a *testAPI) requestJSON(method, path string, body any, headers map[string]string, wantStatus int, out any) []byte {
	a.t.Helper()
	resp, raw := a.do(method, path, body, headers)
	if resp.StatusCode != wantStatus {
		a.t.Fatalf("%s %s: status %d, want %d; body=%s", method, path, resp.StatusCode, wantStatus, string(raw))
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			a.t.Fatalf("%s %s: decode response %s: %v", method, path, string(raw), err)
		}
	}
	return raw
}

func (a *testAPI) expectError(method, path string, body any, headers map[string]string, wantStatus int, wantCode, wantMessagePart string) {
	a.t.Helper()
	resp, raw := a.do(method, path, body, headers)
	if resp.StatusCode != wantStatus {
		a.t.Fatalf("%s %s: status %d, want %d; body=%s", method, path, resp.StatusCode, wantStatus, string(raw))
	}
	var got struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		a.t.Fatalf("%s %s: error response is not JSON: %s", method, path, string(raw))
	}
	if got.Code != wantCode {
		a.t.Fatalf("%s %s: error code %q, want %q; body=%s", method, path, got.Code, wantCode, string(raw))
	}
	if wantMessagePart != "" && !strings.Contains(got.Message, wantMessagePart) {
		a.t.Fatalf("%s %s: error message %q does not contain %q", method, path, got.Message, wantMessagePart)
	}
}

func (a *testAPI) createProject(name string) model.Project {
	a.t.Helper()
	var project model.Project
	a.requestJSON(http.MethodPost, "/api/v1/projects", map[string]any{"name": name}, nil, http.StatusCreated, &project)
	return project
}

func (a *testAPI) createAgent(body map[string]any) model.AgentView {
	a.t.Helper()
	if _, ok := body["projectId"]; !ok {
		projects := a.store.ListProjects()
		var projectID string
		if len(projects) == 0 {
			projectID = a.createProject("Test Project").ID
		} else {
			projectID = projects[0].ID
		}
		body["projectId"] = projectID
	}
	var view model.AgentView
	a.requestJSON(http.MethodPost, "/api/v1/agents", body, nil, http.StatusCreated, &view)
	return view
}

func (a *testAPI) createSession(agentID string, body map[string]any) model.Session {
	a.t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	body["agentId"] = agentID
	var session model.Session
	a.requestJSON(http.MethodPost, "/api/v1/sessions", body, nil, http.StatusCreated, &session)
	return session
}

func (a *testAPI) sendMessage(sessionID, message, mode string) model.Session {
	a.t.Helper()
	var session model.Session
	body := map[string]any{"message": message}
	if mode != "" {
		body["mode"] = mode
	}
	a.requestJSON(http.MethodPost, "/api/v1/sessions/"+sessionID+"/messages", body, nil, http.StatusCreated, &session)
	return session
}

func TestHealthEndpoint(t *testing.T) {
	api := newTestAPI(t, nil)
	resp, raw := api.do(http.MethodGet, "/health", nil, map[string]string{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200; body=%s", resp.StatusCode, raw)
	}
	var health map[string]any
	if err := json.Unmarshal(raw, &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health["status"] != "ok" || health["service"] != "a3s-orchestrator" || health["version"] != "0.5.0" {
		t.Fatalf("unexpected health payload: %#v", health)
	}
	if _, ok := health["time"].(string); !ok {
		t.Fatalf("health time missing: %#v", health)
	}
}

func TestWebUIAndFallbackRoutes(t *testing.T) {
	api := newTestAPI(t, nil)
	resp, raw := api.do(http.MethodGet, "/", nil, map[string]string{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /: status %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("/ content-type = %q", ct)
	}
	if !strings.Contains(string(raw), "<title>a3s") || !strings.Contains(string(raw), "/app.js") {
		t.Fatalf("index.html not served correctly: %s", raw)
	}

	cases := []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/app.js", "application/javascript", "a3s cockpit"},
		{"/styles.css", "text/css", ".modal-backdrop"},
		{"/icon.svg", "image/svg+xml", "<svg"},
		{"/sessions/ses_deep_link", "text/html", "<title>a3s"},
		{"/swarm", "text/html", "/app.js"},
	}
	for _, tc := range cases {
		resp, raw := api.do(http.MethodGet, tc.path, nil, map[string]string{})
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", tc.path, resp.StatusCode)
			continue
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, tc.contentType) {
			t.Errorf("GET %s: content-type %q, want prefix %q", tc.path, ct, tc.contentType)
		}
		if !strings.Contains(string(raw), tc.contains) {
			t.Errorf("GET %s: body missing %q", tc.path, tc.contains)
		}
	}

	api.expectError(http.MethodGet, "/api/unknown", nil, nil, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
	api.expectError(http.MethodGet, "/api/v1/unknown", nil, nil, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
}

func TestAuthentication(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.APIKey = "s3cret-key" })

	api.expectError(http.MethodGet, "/api/v1/overview", nil, map[string]string{}, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or missing API key")
	api.expectError(http.MethodGet, "/api/v1/overview", nil, map[string]string{"X-API-Key": "wrong"}, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or missing API key")
	api.expectError(http.MethodPost, "/api/v1/agents", map[string]any{"name": "A", "image": "img"}, map[string]string{}, http.StatusUnauthorized, "UNAUTHORIZED", "")

	authCases := []struct {
		name    string
		path    string
		headers map[string]string
	}{
		{"x-api-key", "/api/v1/overview", map[string]string{"X-API-Key": "s3cret-key"}},
		{"bearer", "/api/v1/overview", map[string]string{"Authorization": "Bearer s3cret-key"}},
		{"bearer case insensitive", "/api/v1/overview", map[string]string{"Authorization": "bearer s3cret-key"}},
		{"query on GET", "/api/v1/overview?api_key=s3cret-key", map[string]string{}},
	}
	for _, tc := range authCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, raw := api.do(http.MethodGet, tc.path, nil, tc.headers)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status %d, want 200; body=%s", resp.StatusCode, raw)
			}
		})
	}

	// Query-string auth is only accepted for GET requests.
	api.expectError(http.MethodPost, "/api/v1/agents?api_key=s3cret-key", map[string]any{"name": "A", "image": "img"}, map[string]string{}, http.StatusUnauthorized, "UNAUTHORIZED", "")

	// Health and the static web UI are public.
	for _, path := range []string{"/health", "/"} {
		resp, _ := api.do(http.MethodGet, path, nil, map[string]string{})
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s without auth: status %d, want 200", path, resp.StatusCode)
		}
	}
}

func TestAuthenticationDisabled(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.APIKey = "" })
	var overview Overview
	api.requestJSON(http.MethodGet, "/api/v1/overview", nil, map[string]string{}, http.StatusOK, &overview)
	if overview.Version != "0.5.0" {
		t.Fatalf("version = %q", overview.Version)
	}
}

func TestOverviewStatsAndRecentLimit(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.MaxParallel = 7 })

	alpha := api.createProject("Alpha")
	beta := api.createProject("Beta")
	adam := api.createAgent(map[string]any{
		"projectId": alpha.ID, "name": "Adam", "image": "example/adam:latest",
		"env": map[string]string{"CORALBRICKS_API_KEY": "secret-value", "EDITOR": "nano"},
	})
	atlas := api.createAgent(map[string]any{"projectId": beta.ID, "name": "Atlas", "image": "example/atlas:latest"})

	if _, err := api.store.UpdateAgent(adam.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusRunning
		return nil
	}); err != nil {
		t.Fatalf("update adam: %v", err)
	}
	if _, err := api.store.UpdateAgent(atlas.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusError
		a.LastError = "sandbox failed"
		return nil
	}); err != nil {
		t.Fatalf("update atlas: %v", err)
	}

	base := time.Now().UTC().Add(-time.Hour)
	now := time.Now().UTC()
	messageFor := func(id, status string) model.SessionMessage {
		msg := model.SessionMessage{ID: id, Prompt: "prompt", Status: status, CreatedAt: base}
		if status != model.MessageStatusQueued {
			msg.StartedAt = &base
		}
		if status == model.MessageStatusFailed {
			msg.Error = "provider returned 500"
		}
		if status == model.MessageStatusCompleted || status == model.MessageStatusFailed || status == model.MessageStatusCancelled {
			msg.FinishedAt = &base
		}
		return msg
	}
	type sessionSeed struct {
		status string
		msg    string
	}
	seeds := []sessionSeed{
		{model.SessionStatusQueued, model.MessageStatusQueued},
		{model.SessionStatusRunning, model.MessageStatusRunning},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusError, model.MessageStatusFailed},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
		{model.SessionStatusIdle, model.MessageStatusCompleted},
	}
	for i, seed := range seeds {
		session := &model.Session{
			ID:        model.NewID("ses"),
			Title:     "Over view session",
			AgentID:   adam.ID,
			AgentName: adam.Name,
			CreatedAt: base.Add(time.Duration(i) * time.Minute),
			UpdatedAt: base.Add(time.Duration(i) * time.Minute),
			Messages:  []model.SessionMessage{messageFor(model.NewID("msg"), seed.msg)},
			Usage: model.Usage{
				Input:       10 + i,
				Output:      5 + i,
				CacheRead:   1,
				CacheWrite:  1,
				TotalTokens: 17 + 2*i,
				Cost:        0.01 * float64(i+1),
			},
		}
		if seed.status == model.SessionStatusError {
			session.Messages[0].FinishedAt = &now
		}
		if _, err := api.store.AddSession(session); err != nil {
			t.Fatalf("add session %d: %v", i, err)
		}
	}

	var got Overview
	api.requestJSON(http.MethodGet, "/api/v1/overview", nil, nil, http.StatusOK, &got)
	if got.Version != "0.5.0" {
		t.Errorf("version = %q", got.Version)
	}
	if got.MaxParallel != 7 {
		t.Errorf("maxParallel = %d, want 7", got.MaxParallel)
	}
	if got.Stats.ProjectsTotal != 2 || len(got.Projects) != 2 {
		t.Errorf("project stats = %+v, projects=%#v", got.Stats, got.Projects)
	}
	if got.Stats.AgentsTotal != 2 || got.Stats.AgentsRunning != 1 || got.Stats.AgentsError != 1 {
		t.Errorf("agent stats = %+v", got.Stats)
	}
	if got.Stats.SessionsTotal != len(seeds) || got.Stats.SessionsQueued != 1 || got.Stats.SessionsRunning != 1 {
		t.Errorf("session queue stats = %+v", got.Stats)
	}
	if got.Stats.SessionsIdle != 7 || got.Stats.SessionsError != 1 || got.Stats.SessionsActive != 2 {
		t.Errorf("session completion stats = %+v", got.Stats)
	}
	wantTokens := 0
	wantCost := 0.0
	for i := range seeds {
		wantTokens += 17 + 2*i
		wantCost += 0.01 * float64(i+1)
	}
	if got.Stats.TotalTokens != wantTokens {
		t.Errorf("totalTokens = %d, want %d", got.Stats.TotalTokens, wantTokens)
	}
	if diff := got.Stats.TotalCost - wantCost; diff < -1e-9 || diff > 1e-9 {
		t.Errorf("totalCost = %v, want %v", got.Stats.TotalCost, wantCost)
	}
	if len(got.RecentSessions) != 8 {
		t.Errorf("recentSessions len = %d, want 8", len(got.RecentSessions))
	}
	if len(got.Agents) != 2 {
		t.Errorf("agents len = %d, want 2", len(got.Agents))
	}
	for _, a := range got.Agents {
		if a.ID == adam.ID && a.Env["CORALBRICKS_API_KEY"] != model.RedactedEnvValue {
			t.Errorf("overview leaked/served unmasked API key: %q", a.Env["CORALBRICKS_API_KEY"])
		}
	}
}

func TestSSEStream(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.APIKey = "sse-key" })
	api.expectError(http.MethodGet, "/api/v1/events", nil, map[string]string{}, http.StatusUnauthorized, "UNAUTHORIZED", "")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.srv.URL+"/api/v1/events?api_key=sse-key", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("SSE status %d, want 200; body=%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("SSE content-type = %q", ct)
	}

	reader := bufio.NewReader(resp.Body)
	readEvent := func() (string, map[string]any) {
		t.Helper()
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatalf("read SSE line: %v", err)
			}
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			payload := strings.TrimPrefix(line, "data: ")
			var msg map[string]any
			if err := json.Unmarshal([]byte(payload), &msg); err != nil {
				t.Fatalf("decode SSE payload %q: %v", payload, err)
			}
			msgType, _ := msg["type"].(string)
			return msgType, msg
		}
	}

	msgType, msg := readEvent()
	if msgType != "connected" {
		t.Fatalf("first SSE event type = %q, want connected; msg=%#v", msgType, msg)
	}
	api.hub.Broadcast("agent.updated", map[string]any{"id": "agt_live", "name": "Live"})
	msgType, msg = readEvent()
	if msgType != "agent.updated" {
		t.Fatalf("second SSE event type = %q, want agent.updated; msg=%#v", msgType, msg)
	}
	data, ok := msg["data"].(map[string]any)
	if !ok || data["id"] != "agt_live" {
		t.Fatalf("SSE event data = %#v", msg["data"])
	}
	cancel()
}
