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

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// ErrMessageNotRunning is returned when a message is no longer in a state
// that allows a run-time update.
var ErrMessageNotRunning = errors.New("message is not running")

// Store persists the orchestrator state as a single JSON file in the mounted data volume.
type Store struct {
	mu    sync.RWMutex
	path  string
	state model.State
}

const currentStateVersion = 2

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
	// Version 2 replaces the old task model with sessions. Old tasks are not
	// migrated; agents, their sandbox state and configuration are preserved.
	s.state.Version = currentStateVersion
	if s.state.Agents == nil {
		s.state.Agents = []*model.Agent{}
	}
	if s.state.Sessions == nil {
		s.state.Sessions = []*model.Session{}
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

func (s *Store) ListSessions(agentID, status string) []model.SessionSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.SessionSummary, 0, len(s.state.Sessions))
	for _, session := range s.state.Sessions {
		if agentID != "" && session.AgentID != agentID {
			continue
		}
		if status != "" && session.Status != status {
			continue
		}
		out = append(out, session.Summary())
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out
}

func (s *Store) GetSession(id string) (model.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, session := range s.state.Sessions {
		if session.ID == id {
			return session.Clone(), true
		}
	}
	return model.Session{}, false
}

func (s *Store) AddSession(session *model.Session) (model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if session.CreatedAt.IsZero() {
		session.CreatedAt = now
	}
	session.UpdatedAt = now
	if session.Status == "" {
		session.Status = model.SessionStatusIdle
	}
	session.RefreshStatus()
	cp := session.Clone()
	s.state.Sessions = append(s.state.Sessions, &cp)
	if err := s.saveLocked(); err != nil {
		return model.Session{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateSession(id string, fn func(*model.Session) error) (model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.state.Sessions {
		if session.ID != id {
			continue
		}
		if err := fn(session); err != nil {
			return model.Session{}, err
		}
		session.RefreshStatus()
		session.UpdatedAt = time.Now().UTC()
		if err := s.saveLocked(); err != nil {
			return model.Session{}, err
		}
		return session.Clone(), nil
	}
	return model.Session{}, ErrNotFound
}

// AppendSessionEvent appends one transcript event and returns the saved event.
func (s *Store) AppendSessionEvent(sessionID string, ev model.Event) (model.Event, model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.state.Sessions {
		if session.ID != sessionID {
			continue
		}
		now := time.Now().UTC()
		ev.Seq = len(session.Events) + 1
		if ev.Timestamp.IsZero() {
			ev.Timestamp = now
		}
		session.Events = append(session.Events, ev)
		session.UpdatedAt = now
		session.LastActiveAt = &now
		if err := s.saveLocked(); err != nil {
			return model.Event{}, model.Session{}, err
		}
		return ev, session.Clone(), nil
	}
	return model.Event{}, model.Session{}, ErrNotFound
}

func (s *Store) DeleteSession(id string) (model.Session, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, session := range s.state.Sessions {
		if session.ID != id {
			continue
		}
		cp := session.Clone()
		s.state.Sessions = append(s.state.Sessions[:i], s.state.Sessions[i+1:]...)
		if err := s.saveLocked(); err != nil {
			return model.Session{}, false, err
		}
		return cp, true, nil
	}
	return model.Session{}, false, nil
}

func (s *Store) DeleteSessionsForAgent(agentID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]*model.Session, 0, len(s.state.Sessions))
	var deleted []string
	changed := false
	for _, session := range s.state.Sessions {
		if session.AgentID == agentID {
			deleted = append(deleted, session.ID)
			changed = true
			continue
		}
		kept = append(kept, session)
	}
	if !changed {
		return nil, nil
	}
	s.state.Sessions = kept
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return deleted, nil
}

// ListQueuedMessages returns queued session messages ordered oldest first.
func (s *Store) ListQueuedMessages() []model.PendingMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.PendingMessage
	for _, session := range s.state.Sessions {
		for i := range session.Messages {
			msg := &session.Messages[i]
			if msg.Status != model.MessageStatusQueued {
				continue
			}
			out = append(out, model.PendingMessage{
				SessionID: session.ID,
				MessageID: msg.ID,
				AgentID:   session.AgentID,
				AgentName: session.AgentName,
				CreatedAt: msg.CreatedAt,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// MarkInterruptedSessions marks messages that were running when the previous
// orchestrator process stopped. Queued messages remain queued and resume.
func (s *Store) MarkInterruptedSessions() {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	now := time.Now().UTC()
	for _, session := range s.state.Sessions {
		sessionChanged := false
		for i := range session.Messages {
			msg := &session.Messages[i]
			if msg.Status != model.MessageStatusRunning {
				continue
			}
			msg.Status = model.MessageStatusFailed
			msg.Error = "interrupted by orchestrator restart"
			msg.FinishedAt = &now
			msg.ExitCode = nil
			session.AppendEvent(model.Event{
				MessageID: msg.ID,
				Type:      "error",
				Text:      msg.Error,
				Timestamp: now,
			})
			sessionChanged = true
		}
		if sessionChanged {
			session.RefreshStatus()
			session.UpdatedAt = now
			if session.LastActiveAt == nil {
				session.LastActiveAt = &now
			}
			changed = true
		}
	}
	if changed {
		_ = s.saveLocked()
	}
}
