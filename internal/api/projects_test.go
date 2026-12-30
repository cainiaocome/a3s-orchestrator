package api

import (
	"net/http"
	"strings"
	"testing"

	"a3s/orchestrator/internal/model"
)

func TestProjectsAPI(t *testing.T) {
	api := newTestAPI(t, nil)

	// Validation and auth-guarded CRUD.
	api.expectError(http.MethodPost, "/api/v1/projects", "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
	api.expectError(http.MethodPost, "/api/v1/projects", map[string]any{"name": "   "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")

	var alpha model.Project
	api.requestJSON(http.MethodPost, "/api/v1/projects", map[string]any{"name": "  Alpha  ", "description": "  Core swarm  "}, nil, http.StatusCreated, &alpha)
	if !strings.HasPrefix(alpha.ID, "prj_") || alpha.Name != "Alpha" || alpha.Description != "Core swarm" {
		t.Fatalf("created project = %+v", alpha)
	}
	api.expectError(http.MethodPost, "/api/v1/projects", map[string]any{"name": "alpha"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "already exists")

	var beta model.Project
	api.requestJSON(http.MethodPost, "/api/v1/projects", map[string]any{"name": "Beta"}, nil, http.StatusCreated, &beta)

	var list struct {
		Items []model.Project `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/projects", nil, nil, http.StatusOK, &list)
	if len(list.Items) != 2 || list.Items[0].ID != alpha.ID || list.Items[1].ID != beta.ID {
		t.Fatalf("project list = %#v", list.Items)
	}
	var got model.Project
	api.requestJSON(http.MethodGet, "/api/v1/projects/"+alpha.ID, nil, nil, http.StatusOK, &got)
	if got.ID != alpha.ID || got.Name != "Alpha" {
		t.Fatalf("get project = %+v", got)
	}
	api.expectError(http.MethodGet, "/api/v1/projects/missing", nil, nil, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")

	var renamed model.Project
	api.requestJSON(http.MethodPatch, "/api/v1/projects/"+alpha.ID, map[string]any{"name": "  Alpha Prime  ", "description": "  Updated  "}, nil, http.StatusOK, &renamed)
	if renamed.Name != "Alpha Prime" || renamed.Description != "Updated" {
		t.Fatalf("updated project = %+v", renamed)
	}
	api.expectError(http.MethodPatch, "/api/v1/projects/"+alpha.ID, map[string]any{"name": "  "}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "name cannot be empty")
	api.expectError(http.MethodPatch, "/api/v1/projects/"+alpha.ID, map[string]any{"name": "BETA"}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "already exists")
	api.expectError(http.MethodPatch, "/api/v1/projects/missing", map[string]any{"name": "x"}, nil, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
	api.expectError(http.MethodPatch, "/api/v1/projects/"+alpha.ID, "{", nil, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")

	// Agents belong to exactly one project and can be moved between projects.
	adam := api.createAgent(map[string]any{"projectId": alpha.ID, "name": "Adam", "image": "example/adam:latest"})
	atlas := api.createAgent(map[string]any{"projectId": beta.ID, "name": "Atlas", "image": "example/atlas:latest"})

	var agents struct {
		Items []model.AgentView `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/agents?projectId="+alpha.ID, nil, nil, http.StatusOK, &agents)
	if len(agents.Items) != 1 || agents.Items[0].ID != adam.ID {
		t.Fatalf("agents project filter = %#v", agents.Items)
	}
	api.expectError(http.MethodPatch, "/api/v1/agents/"+adam.ID, map[string]any{"projectId": ""}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "projectId cannot be empty")
	api.expectError(http.MethodPatch, "/api/v1/agents/"+adam.ID, map[string]any{"projectId": "prj_missing"}, nil, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")

	// Deleting a non-empty project is rejected.
	api.expectError(http.MethodDelete, "/api/v1/projects/"+alpha.ID, nil, nil, http.StatusConflict, "PROJECT_NOT_EMPTY", "Move or delete the project's agents")

	// Move Adam to Beta, then Alpha is empty and deletable.
	session := api.createSession(adam.ID, map[string]any{"title": "Under Adam"})
	var moved model.AgentView
	api.requestJSON(http.MethodPatch, "/api/v1/agents/"+adam.ID, map[string]any{"projectId": beta.ID}, nil, http.StatusOK, &moved)
	if moved.ProjectID != beta.ID {
		t.Fatalf("moved agent projectId = %q, want %q", moved.ProjectID, beta.ID)
	}
	var sessions struct {
		Items []model.SessionSummary `json:"items"`
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?projectId="+beta.ID, nil, nil, http.StatusOK, &sessions)
	found := false
	for _, s := range sessions.Items {
		if s.ID == session.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("session did not move with agent project: %#v", sessions.Items)
	}
	api.requestJSON(http.MethodGet, "/api/v1/sessions?projectId="+alpha.ID, nil, nil, http.StatusOK, &sessions)
	if len(sessions.Items) != 0 {
		t.Fatalf("old project sessions should be empty: %#v", sessions.Items)
	}
	api.requestJSON(http.MethodGet, "/api/v1/agents?projectId="+alpha.ID, nil, nil, http.StatusOK, &agents)
	if len(agents.Items) != 0 {
		t.Fatalf("old project agents should be empty: %#v", agents.Items)
	}
	var deleted map[string]any
	api.requestJSON(http.MethodDelete, "/api/v1/projects/"+alpha.ID, nil, nil, http.StatusOK, &deleted)
	if deleted["ok"] != true {
		t.Fatalf("delete project response = %#v", deleted)
	}
	api.expectError(http.MethodGet, "/api/v1/projects/"+alpha.ID, nil, nil, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
	api.expectError(http.MethodDelete, "/api/v1/projects/"+alpha.ID, nil, nil, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
	_ = atlas.ID
}
