package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"a3s/orchestrator/internal/model"
)

type projectPageResponse struct {
	Items      []model.Project `json:"items"`
	Total      int             `json:"total"`
	Limit      int             `json:"limit"`
	NextCursor string          `json:"nextCursor"`
	HasMore    bool            `json:"hasMore"`
}

type agentPageResponse struct {
	Items      []model.AgentView `json:"items"`
	Total      int               `json:"total"`
	Limit      int               `json:"limit"`
	NextCursor string            `json:"nextCursor"`
	HasMore    bool              `json:"hasMore"`
}

type sessionPageResponse struct {
	Items      []model.SessionSummary `json:"items"`
	Total      int                    `json:"total"`
	Limit      int                    `json:"limit"`
	NextCursor string                 `json:"nextCursor"`
	HasMore    bool                   `json:"hasMore"`
}

func TestListPaginationAndSearch(t *testing.T) {
	api := newTestAPI(t, nil)
	names := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"}
	projects := make([]model.Project, 0, len(names))
	for _, name := range names {
		p := api.createProject(name)
		projects = append(projects, p)
		var agent model.AgentView
		api.requestJSON(http.MethodPost, "/api/v1/agents", map[string]any{
			"projectId": p.ID, "name": name + " Agent", "role": "Builder", "image": "img/" + strings.ToLower(name),
			"metadata": map[string]string{"team": name},
		}, nil, http.StatusCreated, &agent)
		var session model.Session
		api.requestJSON(http.MethodPost, "/api/v1/sessions", map[string]any{
			"agentId": agent.ID, "title": name + " session", "message": "hello " + name,
		}, nil, http.StatusCreated, &session)
	}

	// Projects: page through with cursor, total stays stable, search narrows.
	var p1 projectPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/projects?limit=2", nil, nil, http.StatusOK, &p1)
	if p1.Total != 5 || len(p1.Items) != 2 || !p1.HasMore || p1.NextCursor == "" || p1.Limit != 2 {
		t.Fatalf("project page1 = %+v", p1)
	}
	var p2 projectPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/projects?limit=2&cursor="+url.QueryEscape(p1.NextCursor), nil, nil, http.StatusOK, &p2)
	if p2.Total != 5 || len(p2.Items) != 2 || !p2.HasMore || p2.Items[0].ID == p1.Items[0].ID {
		t.Fatalf("project page2 = %+v", p2)
	}
	var p3 projectPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/projects?limit=2&cursor="+url.QueryEscape(p2.NextCursor), nil, nil, http.StatusOK, &p3)
	if p3.Total != 5 || len(p3.Items) != 1 || p3.HasMore || p3.NextCursor != "" {
		t.Fatalf("project page3 = %+v", p3)
	}
	var pSearch projectPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/projects?q=gam", nil, nil, http.StatusOK, &pSearch)
	if pSearch.Total != 1 || len(pSearch.Items) != 1 || pSearch.Items[0].Name != "Gamma" {
		t.Fatalf("project search = %+v", pSearch)
	}
	api.expectError(http.MethodGet, "/api/v1/projects?cursor=bad", nil, nil, http.StatusBadRequest, "VALIDATION_ERROR", "cursor is invalid")
	api.expectError(http.MethodGet, "/api/v1/projects?limit=0", nil, nil, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 500")

	// Agents: pagination, project/status/query filters.
	var aPage agentPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/agents?limit=2", nil, nil, http.StatusOK, &aPage)
	if aPage.Total != 5 || len(aPage.Items) != 2 || !aPage.HasMore || aPage.NextCursor == "" {
		t.Fatalf("agent page = %+v", aPage)
	}
	var aFiltered agentPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/agents?projectId="+projects[1].ID, nil, nil, http.StatusOK, &aFiltered)
	if aFiltered.Total != 1 || len(aFiltered.Items) != 1 || aFiltered.Items[0].Name != "Beta Agent" {
		t.Fatalf("agent project filter = %+v", aFiltered)
	}
	var aSearch agentPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/agents?q=delta", nil, nil, http.StatusOK, &aSearch)
	if aSearch.Total != 1 || len(aSearch.Items) != 1 || aSearch.Items[0].Name != "Delta Agent" {
		t.Fatalf("agent search = %+v", aSearch)
	}
	var aStopped agentPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/agents?status=stopped&limit=1", nil, nil, http.StatusOK, &aStopped)
	if aStopped.Total != 5 || len(aStopped.Items) != 1 || aStopped.Items[0].Status != model.AgentStatusStopped {
		t.Fatalf("agent status page = %+v", aStopped)
	}

	// Sessions: pagination, status/project/query filters, sort.
	var sPage sessionPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/sessions?limit=2&sort=created_asc", nil, nil, http.StatusOK, &sPage)
	if sPage.Total != 5 || len(sPage.Items) != 2 || !sPage.HasMore || !strings.HasPrefix(sPage.Items[0].Title, "Alpha") {
		t.Fatalf("session page = %+v", sPage)
	}
	var sSearch sessionPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/sessions?q=epsilon", nil, nil, http.StatusOK, &sSearch)
	if sSearch.Total != 1 || len(sSearch.Items) != 1 || sSearch.Items[0].Title != "Epsilon session" {
		t.Fatalf("session search = %+v", sSearch)
	}
	var sProject sessionPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/sessions?projectId="+projects[2].ID, nil, nil, http.StatusOK, &sProject)
	if sProject.Total != 1 || len(sProject.Items) != 1 || sProject.Items[0].AgentName != "Gamma Agent" {
		t.Fatalf("session project filter = %+v", sProject)
	}
	// Searches are case-insensitive.
	var sCase sessionPageResponse
	api.requestJSON(http.MethodGet, "/api/v1/sessions?q=GAMMA", nil, nil, http.StatusOK, &sCase)
	if sCase.Total != 1 || len(sCase.Items) != 1 {
		t.Fatalf("case-insensitive session search = %+v", sCase)
	}
}

func TestSessionEventWindowAndPagination(t *testing.T) {
	api := newTestAPI(t, nil)
	project := api.createProject("Scale")
	agent := api.createAgent(map[string]any{"projectId": project.ID, "name": "Adam", "image": "img"})
	session := api.createSession(agent.ID, map[string]any{"title": "Long transcript"})
	for i := 0; i < 12; i++ {
		if _, _, err := api.store.AppendSessionEvent(session.ID, model.Event{
			Type: "log", Text: "line", MessageID: "msg",
		}); err != nil {
			t.Fatalf("append event %d: %v", i, err)
		}
	}

	// Detail defaults to the latest window (200) but supports eventsLimit/beforeSeq.
	var detail struct {
		model.Session
		EventsTotal    int  `json:"eventsTotal"`
		HasMoreEvents  bool `json:"hasMoreEvents"`
		OldestEventSeq int  `json:"oldestEventSeq"`
		NewestEventSeq int  `json:"newestEventSeq"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"?eventsLimit=5", nil, nil, http.StatusOK, &detail)
	if detail.EventsTotal != 12 || !detail.HasMoreEvents || len(detail.Events) != 5 || detail.OldestEventSeq != 8 || detail.NewestEventSeq != 12 || detail.Events[4].Seq != 12 {
		t.Fatalf("session detail window = %+v", detail)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"?eventsLimit=5&beforeSeq=8", nil, nil, http.StatusOK, &detail)
	if detail.EventsTotal != 12 || !detail.HasMoreEvents || len(detail.Events) != 5 || detail.OldestEventSeq != 3 || detail.NewestEventSeq != 7 {
		t.Fatalf("session detail before window = %+v", detail)
	}

	// Events endpoint pagination: latest page, older page with beforeSeq, newer with afterSeq.
	var eventsResp struct {
		Items     []model.Event `json:"items"`
		Total     int           `json:"total"`
		Limit     int           `json:"limit"`
		HasMore   bool          `json:"hasMore"`
		OldestSeq int           `json:"oldestSeq"`
		NewestSeq int           `json:"newestSeq"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"/events?limit=4", nil, nil, http.StatusOK, &eventsResp)
	if eventsResp.Total != 12 || len(eventsResp.Items) != 4 || !eventsResp.HasMore || eventsResp.OldestSeq != 9 || eventsResp.NewestSeq != 12 {
		t.Fatalf("events latest = %+v", eventsResp)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"/events?limit=4&beforeSeq=9", nil, nil, http.StatusOK, &eventsResp)
	if eventsResp.Total != 12 || len(eventsResp.Items) != 4 || !eventsResp.HasMore || eventsResp.OldestSeq != 5 || eventsResp.NewestSeq != 8 {
		t.Fatalf("events before = %+v", eventsResp)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"/events?limit=10&afterSeq=10", nil, nil, http.StatusOK, &eventsResp)
	if eventsResp.Total != 12 || len(eventsResp.Items) != 2 || eventsResp.HasMore || eventsResp.OldestSeq != 11 || eventsResp.NewestSeq != 12 {
		t.Fatalf("events after = %+v", eventsResp)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions/"+session.ID+"/events?limit=2&beforeSeq=2", nil, nil, http.StatusOK, &eventsResp)
	if len(eventsResp.Items) != 1 || eventsResp.OldestSeq != 1 || eventsResp.NewestSeq != 1 {
		t.Fatalf("events first page = %+v", eventsResp)
	}

	api.expectError(http.MethodGet, "/api/v1/sessions/"+session.ID+"?eventsLimit=0", nil, nil, http.StatusBadRequest, "VALIDATION_ERROR", "eventsLimit must be between 1 and 500")
	api.expectError(http.MethodGet, "/api/v1/sessions/"+session.ID+"?beforeSeq=abc", nil, nil, http.StatusBadRequest, "VALIDATION_ERROR", "beforeSeq must be a non-negative integer")
	api.expectError(http.MethodGet, "/api/v1/sessions/"+session.ID+"/events?limit=501", nil, nil, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 500")
	api.expectError(http.MethodGet, "/api/v1/sessions/missing/events?limit=2", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
}

func TestOverviewDoesNotCloneTranscriptsAndReturnsRecent(t *testing.T) {
	api := newTestAPI(t, nil)
	project := api.createProject("P")
	agent := api.createAgent(map[string]any{"projectId": project.ID, "name": "Adam", "image": "img"})
	base := time.Now().UTC()
	for i := 0; i < 3; i++ {
		s := &model.Session{
			ID: model.NewID("ses"), AgentID: agent.ID, AgentName: agent.Name, Title: "S",
			CreatedAt: base.Add(time.Duration(i) * time.Second),
			UpdatedAt: base.Add(time.Duration(i) * time.Second),
			Messages:  []model.SessionMessage{{ID: "m" + string(rune('a'+i)), Status: model.MessageStatusCompleted}},
		}
		if _, err := api.store.AddSession(s); err != nil {
			t.Fatal(err)
		}
	}
	resp, raw := api.do(http.MethodGet, "/api/v1/overview?agentsLimit=1&projectsLimit=1", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("overview status %d: %s", resp.StatusCode, raw)
	}
	var overview Overview
	if err := json.Unmarshal(raw, &overview); err != nil {
		t.Fatal(err)
	}
	if len(overview.Agents) != 1 || len(overview.Projects) != 1 || len(overview.RecentSessions) != 3 {
		t.Fatalf("overview limits/recent = agents=%d projects=%d recent=%d", len(overview.Agents), len(overview.Projects), len(overview.RecentSessions))
	}
	if overview.Stats.SessionsTotal != 3 || overview.Stats.AgentsTotal != 1 {
		t.Fatalf("overview stats = %+v", overview.Stats)
	}
}
