package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"a3s/orchestrator/internal/model"
)

// ErrTaskNotQueued is returned when a task changes state before an update can apply.
var ErrTaskNotQueued = errors.New("task is no longer queued")

// Store persists the orchestrator state as a single JSON file in the mounted data volume.
type Store struct {
	mu    sync.RWMutex
	path  string
	state model.State
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err == nil && len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(data, &s.state); err != nil {
			return nil, fmt.Errorf("read state %s: %w", path, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if s.state.Version == 0 {
		s.state.Version = 1
	}
	if s.state.Agents == nil {
		s.state.Agents = []*model.Agent{}
	}
	if s.state.Tasks == nil {
		s.state.Tasks = []*model.Task{}
	}
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s, nil
}
func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(&s.state, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".state-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

func (s *Store) ListAgents() []model.AgentView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.AgentView, 0, len(s.state.Agents))
	for _, a := range s.state.Agents {
		out = append(out, a.View())
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (s *Store) GetAgent(id string) (model.Agent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.state.Agents {
		if a.ID == id {
			return a.Clone(), true
		}
	}
	return model.Agent{}, false
}

func (s *Store) AddAgent(a *model.Agent) (model.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	a.CreatedAt = now
	a.UpdatedAt = now
	if a.Status == "" {
		a.Status = model.AgentStatusStopped
	}
	cp := a.Clone()
	s.state.Agents = append(s.state.Agents, &cp)
	if err := s.saveLocked(); err != nil {
		return model.Agent{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateAgent(id string, fn func(*model.Agent) error) (model.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.state.Agents {
		if a.ID != id {
			continue
		}
		if err := fn(a); err != nil {
			return model.Agent{}, err
		}
		a.UpdatedAt = time.Now().UTC()
		if err := s.saveLocked(); err != nil {
			return model.Agent{}, err
		}
		return a.Clone(), nil
	}
	return model.Agent{}, ErrNotFound
}

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

func (s *Store) DeleteAgent(id string) (model.Agent, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, a := range s.state.Agents {
		if a.ID != id {
			continue
		}
		cp := a.Clone()
		s.state.Agents = append(s.state.Agents[:i], s.state.Agents[i+1:]...)
		if err := s.saveLocked(); err != nil {
			return model.Agent{}, false, err
		}
		return cp, true, nil
	}
	return model.Agent{}, false, nil
}

func (s *Store) ListTasks(agentID, status string) []model.TaskSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.TaskSummary, 0, len(s.state.Tasks))
	for _, t := range s.state.Tasks {
		if agentID != "" && t.AgentID != agentID {
			continue
		}
		if status != "" && t.Status != status {
			continue
		}
		out = append(out, t.Summary())
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (s *Store) GetTask(id string) (model.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.state.Tasks {
		if t.ID == id {
			return t.Clone(), true
		}
	}
	return model.Task{}, false
}

func (s *Store) AddTask(t *model.Task) (model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	if t.Status == "" {
		t.Status = model.TaskStatusQueued
	}
	cp := t.Clone()
	s.state.Tasks = append(s.state.Tasks, &cp)
	if err := s.saveLocked(); err != nil {
		return model.Task{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateTask(id string, fn func(*model.Task) error) (model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.state.Tasks {
		if t.ID != id {
			continue
		}
		if err := fn(t); err != nil {
			return model.Task{}, err
		}
		if err := s.saveLocked(); err != nil {
			return model.Task{}, err
		}
		return t.Clone(), nil
	}
	return model.Task{}, ErrNotFound
}

func (s *Store) AppendEvent(taskID string, ev model.Event) (model.Event, model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.state.Tasks {
		if t.ID != taskID {
			continue
		}
		ev.Seq = len(t.Events) + 1
		if ev.Timestamp.IsZero() {
			ev.Timestamp = time.Now().UTC()
		}
		t.Events = append(t.Events, ev)
		if err := s.saveLocked(); err != nil {
			return model.Event{}, model.Task{}, err
		}
		return ev, t.Clone(), nil
	}
	return model.Event{}, model.Task{}, ErrNotFound
}

func (s *Store) DeleteTask(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.state.Tasks {
		if t.ID != id {
			continue
		}
		s.state.Tasks = append(s.state.Tasks[:i], s.state.Tasks[i+1:]...)
		if err := s.saveLocked(); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// MarkInterruptedTasks marks tasks that were running when the previous process stopped.
func (s *Store) MarkInterruptedTasks() {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	now := time.Now().UTC()
	for _, t := range s.state.Tasks {
		if t.Status == model.TaskStatusRunning {
			t.Status = model.TaskStatusFailed
			t.Error = "interrupted by orchestrator restart"
			t.FinishedAt = &now
			changed = true
		}
	}
	if changed {
		_ = s.saveLocked()
	}
}
