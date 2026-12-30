package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

type projectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type projectPatch struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (s *Server) projectNameTaken(name, excludeID string) bool {
	for _, p := range s.store.ListProjects() {
		if p.ID != excludeID && strings.EqualFold(strings.TrimSpace(p.Name), name) {
			return true
		}
	}
	return false
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, ok := parseListLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 500")
		return
	}
	items, total, next, err := s.store.ListProjectsPage(store.ProjectFilter{
		Query:  q.Get("q"),
		Cursor: q.Get("cursor"),
		Limit:  limit,
	})
	if writePageError(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, newListPage(items, total, limit, next))
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var in projectInput
	if !decodeJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")
		return
	}
	if s.projectNameTaken(name, "") {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "a project with this name already exists")
		return
	}
	now := time.Now().UTC()
	project := &model.Project{
		ID:          model.NewID("prj"),
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	saved, err := s.store.AddProject(project)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	s.orch.BroadcastProject(saved)
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	project, ok := s.store.GetProject(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.GetProject(id); !ok {
		writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
		return
	}
	var in projectPatch
	if !decodeJSON(w, r, &in) {
		return
	}
	var newName string
	if in.Name != nil {
		newName = strings.TrimSpace(*in.Name)
		if newName == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name cannot be empty")
			return
		}
		if s.projectNameTaken(newName, id) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "a project with this name already exists")
			return
		}
	}
	updated, err := s.store.UpdateProject(id, func(p *model.Project) error {
		if in.Name != nil {
			p.Name = newName
		}
		if in.Description != nil {
			p.Description = strings.TrimSpace(*in.Description)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	s.orch.BroadcastProject(updated)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	project, existed, err := s.store.DeleteProject(id)
	if err != nil {
		if errors.Is(err, store.ErrProjectNotEmpty) {
			writeError(w, http.StatusConflict, "PROJECT_NOT_EMPTY", "Move or delete the project's agents before deleting the project")
			return
		}
		writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error())
		return
	}
	if !existed {
		writeError(w, http.StatusNotFound, "PROJECT_NOT_FOUND", "Project not found")
		return
	}
	s.hub.Broadcast("project.deleted", map[string]any{"projectId": project.ID})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
