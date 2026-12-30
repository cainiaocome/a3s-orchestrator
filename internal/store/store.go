package store

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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

// ErrProjectNotEmpty is returned when deleting a project that still has agents.
var ErrProjectNotEmpty = errors.New("project is not empty")

// ErrInvalidCursor is returned when a list cursor cannot be decoded.
var ErrInvalidCursor = errors.New("invalid cursor")

// Store persists orchestrator state using an in-memory index, a snapshot
// (state.json) and an append-only write-ahead log (state.json.wal). Mutations
// append small deltas to the WAL instead of rewriting the whole state; the log
// is compacted into a new snapshot on startup and periodically.
type Store struct {
	mu      sync.RWMutex
	path    string
	walPath string

	projects map[string]*model.Project
	agents   map[string]*model.Agent
	sessions map[string]*model.Session
	// queued maps sessionID -> messageID -> pending message for O(queued)
	// scheduler lookups without scanning every session transcript.
	queued map[string]map[string]model.PendingMessage

	wal        *os.File
	walRecords int
	walBytes   int64
	closed     bool
}

const currentStateVersion = 3

const (
	walCheckpointRecords = 5000
	walCheckpointBytes   = 32 << 20
	defaultPageLimit     = 100
	maxPageLimit         = 500
)

// ProjectFilter filters and paginates project listings.
type ProjectFilter struct {
	Query  string
	Cursor string
	Limit  int
}

// AgentFilter filters and paginates agent listings.
type AgentFilter struct {
	ProjectID string
	Status    string
	Query     string
	Cursor    string
	Limit     int
}

// SessionFilter filters and paginates session listings.
type SessionFilter struct {
	ProjectID string
	AgentID   string
	Status    string
	Query     string
	Sort      string
	Cursor    string
	Limit     int
}

// Stats is a lightweight aggregate computed without cloning transcripts.
type Stats struct {
	ProjectsTotal   int
	AgentsTotal     int
	AgentsRunning   int
	AgentsError     int
	SessionsTotal   int
	SessionsActive  int
	SessionsQueued  int
	SessionsRunning int
	SessionsIdle    int
	SessionsError   int
	TotalTokens     int
	TotalCost       float64
}

type walRecord struct {
	Op           string         `json:"op"`
	Project      *model.Project `json:"project,omitempty"`
	ProjectID    string         `json:"projectId,omitempty"`
	Agent        *model.Agent   `json:"agent,omitempty"`
	AgentID      string         `json:"agentId,omitempty"`
	Session      *model.Session `json:"session,omitempty"`
	SessionID    string         `json:"sessionId,omitempty"`
	Event        *model.Event   `json:"event,omitempty"`
	Events       []model.Event  `json:"events,omitempty"`
	UpdatedAt    *time.Time     `json:"updatedAt,omitempty"`
	LastActiveAt *time.Time     `json:"lastActiveAt,omitempty"`
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path:     path,
		walPath:  path + ".wal",
		projects: make(map[string]*model.Project),
		agents:   make(map[string]*model.Agent),
		sessions: make(map[string]*model.Session),
		queued:   make(map[string]map[string]model.PendingMessage),
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}

	var state model.State
	data, err := os.ReadFile(path)
	if err == nil && len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &state); err != nil {
			return nil, fmt.Errorf("read state %s: %w", path, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, p := range state.Projects {
		if p != nil {
			cp := p.Clone()
			s.projects[cp.ID] = &cp
		}
	}
	for _, a := range state.Agents {
		if a != nil {
			cp := a.Clone()
			s.agents[cp.ID] = &cp
		}
	}
	for _, session := range state.Sessions {
		if session != nil {
			cp := session.Clone()
			s.sessions[cp.ID] = &cp
		}
	}

	// Replay the append-only journal on top of the last snapshot. A torn final
	// line (crash during write) is ignored; corruption earlier in the log is an
	// error rather than silently losing committed state.
	if err := s.replayWALLocked(); err != nil {
		return nil, err
	}

	// Version 2 replaced the old task model with sessions. Old tasks are not
	// migrated; agents, their sandbox state and configuration are preserved.
	// Version 3 adds projects. Existing agents without a project are moved into
	// a default project so every agent belongs to exactly one project.
	needsProject := false
	for _, a := range s.agents {
		if strings.TrimSpace(a.ProjectID) == "" {
			needsProject = true
			break
		}
	}
	if needsProject {
		var defaultID string
		if len(s.projects) == 0 {
			now := time.Now().UTC()
			project := &model.Project{
				ID:          model.NewID("prj"),
				Name:        "Default",
				Description: "Default project for existing agents",
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			s.projects[project.ID] = project
			defaultID = project.ID
		} else {
			projects := s.sortedProjectsLocked()
			defaultID = projects[0].ID
		}
		for _, a := range s.agents {
			if strings.TrimSpace(a.ProjectID) == "" {
				a.ProjectID = defaultID
			}
		}
	}
	s.rebuildQueuedLocked()

	// Start from a compact snapshot and an empty WAL. This also materializes
	// migrations and truncates any torn WAL tail.
	if err := s.checkpointLocked(true, true); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) replayWALLocked() error {
	f, err := os.Open(s.walPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()
	reader := bufio.NewReaderSize(f, 64*1024)
	lineNo := 0
	for {
		line, readErr := reader.ReadBytes('\n')
		lineNo++
		if len(bytes.TrimSpace(line)) > 0 {
			var rec walRecord
			if err := json.Unmarshal(bytes.TrimSpace(line), &rec); err != nil {
				if errors.Is(readErr, io.EOF) {
					// Torn final record from a process crash: ignore it.
					log.Printf("store: ignoring truncated WAL tail at line %d", lineNo)
					break
				}
				return fmt.Errorf("read wal %s line %d: %w", s.walPath, lineNo, err)
			}
			s.applyWALRecordLocked(rec)
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return readErr
		}
	}
	return nil
}

func (s *Store) applyWALRecordLocked(rec walRecord) {
	switch rec.Op {
	case "project_put":
		if rec.Project != nil {
			cp := rec.Project.Clone()
			s.projects[cp.ID] = &cp
		}
	case "project_delete":
		delete(s.projects, rec.ProjectID)
	case "agent_put":
		if rec.Agent != nil {
			cp := rec.Agent.Clone()
			s.agents[cp.ID] = &cp
		}
	case "agent_delete":
		delete(s.agents, rec.AgentID)
	case "session_put":
		if rec.Session != nil {
			cp := rec.Session.Clone()
			s.sessions[cp.ID] = &cp
			s.indexQueuedForSessionLocked(&cp)
		}
	case "session_update":
		if rec.Session != nil {
			existing := s.sessions[rec.Session.ID]
			if existing == nil {
				cp := rec.Session.Clone()
				s.sessions[cp.ID] = &cp
				s.indexQueuedForSessionLocked(&cp)
				return
			}
			events := existing.Events
			updated := rec.Session.Clone()
			updated.Events = append(events, rec.Events...)
			existing = &updated
			s.sessions[existing.ID] = existing
			s.indexQueuedForSessionLocked(existing)
		}
	case "event_append":
		if rec.Event != nil {
			if session := s.sessions[rec.SessionID]; session != nil {
				session.Events = append(session.Events, *rec.Event)
				if rec.UpdatedAt != nil {
					session.UpdatedAt = *rec.UpdatedAt
				}
				if rec.LastActiveAt != nil {
					session.LastActiveAt = copyTimePtr(rec.LastActiveAt)
				}
			}
		}
	case "session_delete":
		delete(s.sessions, rec.SessionID)
		delete(s.queued, rec.SessionID)
	}
}

func (s *Store) openWALLocked() error {
	f, err := os.OpenFile(s.walPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	s.wal = f
	s.walRecords = 0
	s.walBytes = 0
	return nil
}

func (s *Store) logLocked(rec walRecord) error {
	if s.closed {
		return errors.New("store is closed")
	}
	if s.wal == nil {
		if err := s.openWALLocked(); err != nil {
			return err
		}
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if _, err := s.wal.Write(data); err != nil {
		return err
	}
	s.walRecords++
	s.walBytes += int64(len(data))
	if s.walRecords >= walCheckpointRecords || s.walBytes >= walCheckpointBytes {
		return s.checkpointLocked(false, true)
	}
	return nil
}

// Close flushes and compacts the store. It is safe to call multiple times.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	err := s.checkpointLocked(true, false)
	s.closed = true
	return err
}

func (s *Store) sortedProjectsLocked() []*model.Project {
	out := make([]*model.Project, 0, len(s.projects))
	for _, p := range s.projects {
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Store) sortedAgentsLocked() []*model.Agent {
	out := make([]*model.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Store) sortedSessionsLocked() []*model.Session {
	out := make([]*model.Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		out = append(out, session)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// checkpointLocked writes a compact snapshot atomically and resets the WAL.
// When rotate is false the WAL file is truncated in place; when true it is
// closed and removed before reopening for the current process.
func (s *Store) checkpointLocked(rotate, reopen bool) error {
	state := model.State{
		Version:  currentStateVersion,
		Projects: s.sortedProjectsLocked(),
		Agents:   s.sortedAgentsLocked(),
		Sessions: s.sortedSessionsLocked(),
	}
	data, err := json.Marshal(&state)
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
	if err := os.Rename(tmpName, s.path); err != nil {
		return err
	}
	if s.wal != nil {
		if rotate {
			_ = s.wal.Close()
			s.wal = nil
		} else {
			if err := s.wal.Truncate(0); err != nil {
				return err
			}
			if _, err := s.wal.Seek(0, 0); err != nil {
				return err
			}
		}
	}
	if rotate {
		_ = os.Remove(s.walPath)
	}
	if !reopen {
		s.wal = nil
		return nil
	}
	return s.openWALLocked()
}

func copyTimePtr(in *time.Time) *time.Time {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func sessionForWAL(session *model.Session) *model.Session {
	// Shallow copy with events omitted: messages/fields are small relative to
	// transcripts, and events are logged separately or as incremental deltas.
	cp := *session
	cp.Events = nil
	return &cp
}

func (s *Store) indexQueuedForSessionLocked(session *model.Session) {
	if session == nil {
		return
	}
	entries := make(map[string]model.PendingMessage)
	for i := range session.Messages {
		msg := &session.Messages[i]
		if msg.Status != model.MessageStatusQueued {
			continue
		}
		entries[msg.ID] = model.PendingMessage{
			SessionID: session.ID,
			MessageID: msg.ID,
			AgentID:   session.AgentID,
			AgentName: session.AgentName,
			CreatedAt: msg.CreatedAt,
		}
	}
	if len(entries) == 0 {
		delete(s.queued, session.ID)
		return
	}
	s.queued[session.ID] = entries
}

func (s *Store) rebuildQueuedLocked() {
	s.queued = make(map[string]map[string]model.PendingMessage, len(s.sessions))
	for _, session := range s.sessions {
		s.indexQueuedForSessionLocked(session)
	}
}

func (s *Store) ListProjects() []model.Project {
	s.mu.RLock()
	defer s.mu.RUnlock()
	projects := s.sortedProjectsLocked()
	out := make([]model.Project, 0, len(projects))
	for _, p := range projects {
		out = append(out, p.Clone())
	}
	return out
}

func (s *Store) ListProjectsPage(filter ProjectFilter) ([]model.Project, int, string, error) {
	limit := normalizeLimit(filter.Limit)
	offset, err := decodeCursor(filter.Cursor)
	if err != nil {
		return nil, 0, "", err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	all := make([]model.Project, 0, len(s.projects))
	for _, p := range s.sortedProjectsLocked() {
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) &&
			!strings.Contains(strings.ToLower(p.Description), q) &&
			!strings.Contains(strings.ToLower(p.ID), q) {
			continue
		}
		all = append(all, p.Clone())
	}
	total := len(all)
	if offset >= total {
		return []model.Project{}, total, "", nil
	}
	items, next := pageSlice(all, offset, limit)
	return items, total, next, nil
}

func (s *Store) GetProject(id string) (model.Project, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.projects[id]; ok {
		return p.Clone(), true
	}
	return model.Project{}, false
}

func (s *Store) AddProject(p *model.Project) (model.Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	cp := p.Clone()
	s.projects[cp.ID] = &cp
	if err := s.logLocked(walRecord{Op: "project_put", Project: &cp}); err != nil {
		return model.Project{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateProject(id string, fn func(*model.Project) error) (model.Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.projects[id]
	if !ok {
		return model.Project{}, ErrNotFound
	}
	if err := fn(p); err != nil {
		return model.Project{}, err
	}
	p.UpdatedAt = time.Now().UTC()
	if err := s.logLocked(walRecord{Op: "project_put", Project: p}); err != nil {
		return model.Project{}, err
	}
	return p.Clone(), nil
}

// DeleteProject removes an empty project. Projects with agents must have their
// agents moved or deleted first.
func (s *Store) DeleteProject(id string) (model.Project, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.projects[id]
	if !ok {
		return model.Project{}, false, nil
	}
	for _, a := range s.agents {
		if a.ProjectID == id {
			return model.Project{}, true, ErrProjectNotEmpty
		}
	}
	cp := p.Clone()
	delete(s.projects, id)
	if err := s.logLocked(walRecord{Op: "project_delete", ProjectID: id}); err != nil {
		return model.Project{}, false, err
	}
	return cp, true, nil
}

func (s *Store) ListAgents() []model.AgentView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	agents := s.sortedAgentsLocked()
	out := make([]model.AgentView, 0, len(agents))
	for _, a := range agents {
		out = append(out, a.View())
	}
	return out
}

func (s *Store) ListAgentsFiltered(projectID string) []model.AgentView {
	if projectID == "" {
		return s.ListAgents()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	agents := s.sortedAgentsLocked()
	out := make([]model.AgentView, 0)
	for _, a := range agents {
		if a.ProjectID == projectID {
			out = append(out, a.View())
		}
	}
	return out
}

func (s *Store) ListAgentsPage(filter AgentFilter) ([]model.AgentView, int, string, error) {
	limit := normalizeLimit(filter.Limit)
	offset, err := decodeCursor(filter.Cursor)
	if err != nil {
		return nil, 0, "", err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	status := strings.TrimSpace(filter.Status)
	all := make([]model.AgentView, 0, len(s.agents))
	for _, a := range s.sortedAgentsLocked() {
		if filter.ProjectID != "" && a.ProjectID != filter.ProjectID {
			continue
		}
		if status != "" && a.Status != status {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(a.Name), q) &&
			!strings.Contains(strings.ToLower(a.Role), q) &&
			!strings.Contains(strings.ToLower(a.Description), q) &&
			!strings.Contains(strings.ToLower(a.Image), q) &&
			!strings.Contains(strings.ToLower(a.ID), q) {
			continue
		}
		all = append(all, a.View())
	}
	total := len(all)
	if offset >= total {
		return []model.AgentView{}, total, "", nil
	}
	items, next := pageSlice(all, offset, limit)
	return items, total, next, nil
}

func (s *Store) GetAgent(id string) (model.Agent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if a, ok := s.agents[id]; ok {
		return a.Clone(), true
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
	s.agents[cp.ID] = &cp
	if err := s.logLocked(walRecord{Op: "agent_put", Agent: &cp}); err != nil {
		return model.Agent{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateAgent(id string, fn func(*model.Agent) error) (model.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.agents[id]
	if !ok {
		return model.Agent{}, ErrNotFound
	}
	if err := fn(a); err != nil {
		return model.Agent{}, err
	}
	a.UpdatedAt = time.Now().UTC()
	if err := s.logLocked(walRecord{Op: "agent_put", Agent: a}); err != nil {
		return model.Agent{}, err
	}
	return a.Clone(), nil
}

func (s *Store) DeleteAgent(id string) (model.Agent, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.agents[id]
	if !ok {
		return model.Agent{}, false, nil
	}
	cp := a.Clone()
	delete(s.agents, id)
	if err := s.logLocked(walRecord{Op: "agent_delete", AgentID: id}); err != nil {
		return model.Agent{}, false, err
	}
	return cp, true, nil
}

func (s *Store) ListSessions(agentID, status string) []model.SessionSummary {
	return s.ListSessionsFiltered("", agentID, status)
}

// ListSessionsFiltered lists sessions filtered by project (via the session's
// agent), agent and status. Empty filters match everything.
func (s *Store) ListSessionsFiltered(projectID, agentID, status string) []model.SessionSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	agentProjects := s.agentProjectsLocked(projectID)
	out := make([]model.SessionSummary, 0, len(s.sessions))
	for _, session := range s.sessions {
		if agentID != "" && session.AgentID != agentID {
			continue
		}
		if projectID != "" && agentProjects[session.AgentID] != projectID {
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

func (s *Store) agentProjectsLocked(projectID string) map[string]string {
	if projectID == "" {
		return nil
	}
	projects := make(map[string]string, len(s.agents))
	for id, a := range s.agents {
		projects[id] = a.ProjectID
	}
	return projects
}

func (s *Store) ListSessionsPage(filter SessionFilter) ([]model.SessionSummary, int, string, error) {
	limit := normalizeLimit(filter.Limit)
	offset, err := decodeCursor(filter.Cursor)
	if err != nil {
		return nil, 0, "", err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	agentProjects := s.agentProjectsLocked(filter.ProjectID)
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	status := strings.TrimSpace(filter.Status)
	all := make([]model.SessionSummary, 0)
	for _, session := range s.sessions {
		if filter.AgentID != "" && session.AgentID != filter.AgentID {
			continue
		}
		if filter.ProjectID != "" && agentProjects[session.AgentID] != filter.ProjectID {
			continue
		}
		if status != "" && session.Status != status {
			continue
		}
		if q != "" {
			hay := strings.ToLower(session.Title + "\n" + session.AgentName + "\n" + session.LastError + "\n" + session.ID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		all = append(all, session.Summary())
	}
	sortOrder := strings.ToLower(strings.TrimSpace(filter.Sort))
	switch sortOrder {
	case "created_desc":
		sort.SliceStable(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	case "tokens_desc":
		sort.SliceStable(all, func(i, j int) bool {
			if all[i].Usage.TotalTokens == all[j].Usage.TotalTokens {
				return all[i].UpdatedAt.After(all[j].UpdatedAt)
			}
			return all[i].Usage.TotalTokens > all[j].Usage.TotalTokens
		})
	case "created_asc":
		sort.SliceStable(all, func(i, j int) bool { return all[i].CreatedAt.Before(all[j].CreatedAt) })
	default:
		sort.SliceStable(all, func(i, j int) bool { return all[i].UpdatedAt.After(all[j].UpdatedAt) })
	}
	total := len(all)
	if offset >= total {
		return []model.SessionSummary{}, total, "", nil
	}
	items, next := pageSlice(all, offset, limit)
	return items, total, next, nil
}

func (s *Store) RecentSessions(limit int) []model.SessionSummary {
	if limit <= 0 {
		limit = 8
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]model.SessionSummary, 0, len(s.sessions))
	for _, session := range s.sessions {
		all = append(all, session.Summary())
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].UpdatedAt.After(all[j].UpdatedAt) })
	if len(all) > limit {
		all = all[:limit]
	}
	return all
}

func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats := Stats{
		ProjectsTotal: len(s.projects),
		AgentsTotal:   len(s.agents),
		SessionsTotal: len(s.sessions),
	}
	for _, a := range s.agents {
		switch a.Status {
		case model.AgentStatusRunning:
			stats.AgentsRunning++
		case model.AgentStatusError:
			stats.AgentsError++
		}
	}
	for _, session := range s.sessions {
		switch session.Status {
		case model.SessionStatusQueued:
			stats.SessionsQueued++
		case model.SessionStatusRunning:
			stats.SessionsRunning++
		case model.SessionStatusIdle:
			stats.SessionsIdle++
		case model.SessionStatusError:
			stats.SessionsError++
		}
		stats.TotalTokens += session.Usage.TotalTokens
		stats.TotalCost += session.Usage.Cost
	}
	stats.SessionsActive = stats.SessionsQueued + stats.SessionsRunning
	return stats
}

func (s *Store) GetSession(id string) (model.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if session, ok := s.sessions[id]; ok {
		return session.Clone(), true
	}
	return model.Session{}, false
}

// GetSessionMeta returns session metadata and messages without copying the
// event transcript. It is used by hot paths that only need a specific message.
func (s *Store) GetSessionMeta(id string) (model.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if session, ok := s.sessions[id]; ok {
		return session.CloneMeta(), true
	}
	return model.Session{}, false
}

// GetSessionWindow returns a session with at most limit recent events (before
// beforeSeq when non-zero), plus total event count and whether older events
// exist. It avoids cloning the entire transcript for very large sessions.
func (s *Store) GetSessionWindow(id string, limit, beforeSeq int) (model.Session, int, bool, int, int, bool) {
	if limit <= 0 {
		limit = 200
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	if !ok {
		return model.Session{}, 0, false, 0, 0, false
	}
	eventsTotal := len(session.Events)
	end := eventsTotal
	if beforeSeq > 0 {
		end = sort.Search(eventsTotal, func(i int) bool { return session.Events[i].Seq >= beforeSeq })
	}
	start := end - limit
	if start < 0 {
		start = 0
	}
	window := cloneEvents(session.Events[start:end])
	cp := session.CloneMeta()
	cp.Events = window
	oldest, newest := 0, 0
	if len(window) > 0 {
		oldest = window[0].Seq
		newest = window[len(window)-1].Seq
	}
	hasMore := start > 0
	return cp, eventsTotal, hasMore, oldest, newest, true
}

// ListSessionEvents returns events for a session page.
//   - afterSeq > 0: events with seq > afterSeq, ascending from the oldest after it
//   - beforeSeq > 0: last limit events with seq < beforeSeq, ascending
//   - otherwise: last limit events ascending
//
// Returns items, total events, hasMore (older or newer depending on mode),
// oldest/newest seq in page, and found.
func (s *Store) ListSessionEvents(id string, afterSeq, beforeSeq, limit int) ([]model.Event, int, bool, int, int, bool) {
	if limit <= 0 {
		limit = 200
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	if !ok {
		return nil, 0, false, 0, 0, false
	}
	total := len(session.Events)
	var start, end int
	hasMore := false
	if afterSeq > 0 {
		start = sort.Search(total, func(i int) bool { return session.Events[i].Seq > afterSeq })
		end = start + limit
		if end > total {
			end = total
		}
		hasMore = end < total
	} else if beforeSeq > 0 {
		end = sort.Search(total, func(i int) bool { return session.Events[i].Seq >= beforeSeq })
		start = end - limit
		if start < 0 {
			start = 0
		}
		hasMore = start > 0
	} else {
		end = total
		start = end - limit
		if start < 0 {
			start = 0
		}
		hasMore = start > 0
	}
	items := cloneEvents(session.Events[start:end])
	oldest, newest := 0, 0
	if len(items) > 0 {
		oldest = items[0].Seq
		newest = items[len(items)-1].Seq
	}
	return items, total, hasMore, oldest, newest, true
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
	s.sessions[cp.ID] = &cp
	s.indexQueuedForSessionLocked(&cp)
	if err := s.logLocked(walRecord{Op: "session_put", Session: &cp}); err != nil {
		return model.Session{}, err
	}
	return cp.Clone(), nil
}

func (s *Store) UpdateSession(id string, fn func(*model.Session) error) (model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return model.Session{}, ErrNotFound
	}
	oldEventsLen := len(session.Events)
	if err := fn(session); err != nil {
		return model.Session{}, err
	}
	session.RefreshStatus()
	session.UpdatedAt = time.Now().UTC()
	s.indexQueuedForSessionLocked(session)
	var newEvents []model.Event
	if len(session.Events) > oldEventsLen {
		newEvents = append([]model.Event(nil), session.Events[oldEventsLen:]...)
	}
	rec := sessionForWAL(session)
	if err := s.logLocked(walRecord{Op: "session_update", Session: rec, Events: newEvents}); err != nil {
		return model.Session{}, err
	}
	return session.Clone(), nil
}

// AppendSessionEvent appends one transcript event and returns the saved event
// and full session clone.
func (s *Store) AppendSessionEvent(sessionID string, ev model.Event) (model.Event, model.Session, error) {
	ev, summary, err := s.AppendSessionEventSummary(sessionID, ev)
	if err != nil {
		return model.Event{}, model.Session{}, err
	}
	session, ok := s.GetSession(sessionID)
	if !ok {
		return ev, model.Session{ID: summary.ID, AgentID: summary.AgentID, AgentName: summary.AgentName, Title: summary.Title, Status: summary.Status}, nil
	}
	return ev, session, nil
}

// AppendSessionEventSummary appends one transcript event without cloning the
// full transcript. Hot paths use this and broadcast only the summary.
func (s *Store) AppendSessionEventSummary(sessionID string, ev model.Event) (model.Event, model.SessionSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return model.Event{}, model.SessionSummary{}, ErrNotFound
	}
	now := time.Now().UTC()
	ev.Seq = len(session.Events) + 1
	if ev.Timestamp.IsZero() {
		ev.Timestamp = now
	}
	session.Events = append(session.Events, ev)
	session.UpdatedAt = now
	session.LastActiveAt = &now
	updatedAt := now
	lastActive := now
	if err := s.logLocked(walRecord{
		Op:           "event_append",
		SessionID:    sessionID,
		Event:        &ev,
		UpdatedAt:    &updatedAt,
		LastActiveAt: &lastActive,
	}); err != nil {
		return model.Event{}, model.SessionSummary{}, err
	}
	return ev, session.Summary(), nil
}

func (s *Store) DeleteSession(id string) (model.Session, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return model.Session{}, false, nil
	}
	cp := session.Clone()
	delete(s.sessions, id)
	delete(s.queued, id)
	if err := s.logLocked(walRecord{Op: "session_delete", SessionID: id}); err != nil {
		return model.Session{}, false, err
	}
	return cp, true, nil
}

func (s *Store) DeleteSessionsForAgent(agentID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var deleted []string
	for id, session := range s.sessions {
		if session.AgentID != agentID {
			continue
		}
		deleted = append(deleted, id)
		delete(s.sessions, id)
		delete(s.queued, id)
		if err := s.logLocked(walRecord{Op: "session_delete", SessionID: id}); err != nil {
			return nil, err
		}
	}
	sort.Strings(deleted)
	return deleted, nil
}

// ListQueuedMessages returns queued session messages ordered oldest first.
func (s *Store) ListQueuedMessages() []model.PendingMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.PendingMessage, 0)
	for _, entries := range s.queued {
		for _, pending := range entries {
			out = append(out, pending)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].MessageID < out[j].MessageID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// MarkInterruptedSessions marks messages that were running when the previous
// orchestrator process stopped. Queued messages remain queued and resume.
func (s *Store) MarkInterruptedSessions() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for _, session := range s.sessions {
		oldEventsLen := len(session.Events)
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
		if !sessionChanged {
			continue
		}
		session.RefreshStatus()
		session.UpdatedAt = now
		if session.LastActiveAt == nil {
			session.LastActiveAt = &now
		}
		s.indexQueuedForSessionLocked(session)
		var newEvents []model.Event
		if len(session.Events) > oldEventsLen {
			newEvents = append([]model.Event(nil), session.Events[oldEventsLen:]...)
		}
		if err := s.logLocked(walRecord{Op: "session_update", Session: sessionForWAL(session), Events: newEvents}); err != nil {
			log.Printf("store: mark interrupted session %s: %v", session.ID, err)
		}
	}
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultPageLimit
	}
	if limit > maxPageLimit {
		return maxPageLimit
	}
	return limit
}

func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("v1:" + strconv.Itoa(offset)))
}

func decodeCursor(cursor string) (int, error) {
	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, ErrInvalidCursor
	}
	text := string(raw)
	if !strings.HasPrefix(text, "v1:") {
		return 0, ErrInvalidCursor
	}
	n, err := strconv.Atoi(strings.TrimPrefix(text, "v1:"))
	if err != nil || n < 0 {
		return 0, ErrInvalidCursor
	}
	return n, nil
}

func pageSlice[T any](items []T, offset, limit int) ([]T, string) {
	if offset > len(items) {
		offset = len(items)
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	out := make([]T, end-offset)
	copy(out, items[offset:end])
	if end < len(items) {
		return out, encodeCursor(end)
	}
	return out, ""
}

func cloneEvents(in []model.Event) []model.Event {
	out := make([]model.Event, len(in))
	for i := range in {
		ev := in[i]
		if ev.DurationMs != nil {
			v := *ev.DurationMs
			ev.DurationMs = &v
		}
		if ev.ExitCode != nil {
			v := *ev.ExitCode
			ev.ExitCode = &v
		}
		ev.Attachments = model.CopyAttachments(ev.Attachments)
		out[i] = ev
	}
	return out
}
