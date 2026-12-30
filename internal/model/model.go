package model

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// NewID returns a short random identifier with the given prefix.
func NewID(prefix string) string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b)
}

const (
	AgentStatusStopped  = "stopped"
	AgentStatusStarting = "starting"
	AgentStatusRunning  = "running"
	AgentStatusError    = "error"

	SessionStatusIdle    = "idle"
	SessionStatusQueued  = "queued"
	SessionStatusRunning = "running"
	SessionStatusError   = "error"

	MessageStatusQueued    = "queued"
	MessageStatusRunning   = "running"
	MessageStatusCompleted = "completed"
	MessageStatusFailed    = "failed"
	MessageStatusCancelled = "cancelled"
)

// AgentFile is a file written into a sandbox before the agent starts.
type AgentFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Mode    string `json:"mode,omitempty"`
	Owner   string `json:"owner,omitempty"`
	Group   string `json:"group,omitempty"`
}

// Attachment is a file uploaded with a session message. The bytes are kept in
// the orchestrator data directory and uploaded into the sandbox before the
// runtime runs the turn.
type Attachment struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType,omitempty"`
}

// CopyAttachments returns a copy of an attachment slice.
func CopyAttachments(in []Attachment) []Attachment {
	if in == nil {
		return nil
	}
	return append([]Attachment(nil), in...)
}

// AgentPlatform constrains the sandbox platform.
type AgentPlatform struct {
	OS   string `json:"os,omitempty"`
	Arch string `json:"arch,omitempty"`
}

// Project groups a swarm of agents. An agent belongs to exactly one project.
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (p Project) Clone() Project {
	return p
}

// Agent is the persisted configuration and runtime state of one worker.
type Agent struct {
	ID               string            `json:"id"`
	ProjectID        string            `json:"projectId"`
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description,omitempty"`
	SystemPrompt     string            `json:"systemPrompt,omitempty"`
	Image            string            `json:"image"`
	Runtime          []string          `json:"runtime,omitempty"`
	Entrypoint       []string          `json:"entrypoint,omitempty"`
	Env              map[string]string `json:"env,omitempty"`
	Files            []AgentFile       `json:"files,omitempty"`
	ResourceLimits   map[string]string `json:"resourceLimits,omitempty"`
	ResourceRequests map[string]string `json:"resourceRequests,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Extensions       map[string]string `json:"extensions,omitempty"`
	Platform         *AgentPlatform    `json:"platform,omitempty"`
	Status           string            `json:"status"`
	SandboxID        string            `json:"sandboxId,omitempty"`
	LastError        string            `json:"lastError,omitempty"`
	CreatedAt        time.Time         `json:"createdAt"`
	UpdatedAt        time.Time         `json:"updatedAt"`
	LastActiveAt     *time.Time        `json:"lastActiveAt,omitempty"`
}

// AgentView is the API-safe representation: sensitive env values are masked.
type AgentView struct {
	ID               string            `json:"id"`
	ProjectID        string            `json:"projectId"`
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description,omitempty"`
	SystemPrompt     string            `json:"systemPrompt,omitempty"`
	Image            string            `json:"image"`
	Runtime          []string          `json:"runtime,omitempty"`
	Entrypoint       []string          `json:"entrypoint,omitempty"`
	Env              map[string]string `json:"env,omitempty"`
	Files            []AgentFile       `json:"files,omitempty"`
	ResourceLimits   map[string]string `json:"resourceLimits,omitempty"`
	ResourceRequests map[string]string `json:"resourceRequests,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Extensions       map[string]string `json:"extensions,omitempty"`
	Platform         *AgentPlatform    `json:"platform,omitempty"`
	Status           string            `json:"status"`
	SandboxID        string            `json:"sandboxId,omitempty"`
	LastError        string            `json:"lastError,omitempty"`
	CreatedAt        time.Time         `json:"createdAt"`
	UpdatedAt        time.Time         `json:"updatedAt"`
	LastActiveAt     *time.Time        `json:"lastActiveAt,omitempty"`
}

const RedactedEnvValue = "********"

// IsSensitiveEnvKey reports whether an env variable name normally holds a secret.
func IsSensitiveEnvKey(key string) bool {
	k := strings.ToUpper(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, marker := range []string{"API_KEY", "APIKEY", "TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL"} {
		if strings.Contains(k, marker) {
			return true
		}
	}
	return strings.HasSuffix(k, "_KEY") || strings.HasSuffix(k, "_AUTH")
}

// MaskEnv returns a copy of env with sensitive values replaced by a placeholder.
func MaskEnv(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if IsSensitiveEnvKey(k) && v != "" {
			out[k] = RedactedEnvValue
		} else {
			out[k] = v
		}
	}
	return out
}

// CopyStringMap returns a shallow copy of a string map.
func CopyStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// CopyStrings returns a copy of a string slice.
func CopyStrings(in []string) []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in...)
}

// CopyAgentFiles returns a copy of an agent file list.
func CopyAgentFiles(in []AgentFile) []AgentFile {
	if in == nil {
		return nil
	}
	return append([]AgentFile(nil), in...)
}

// CopyPlatform returns a copy of an agent platform constraint.
func CopyPlatform(in *AgentPlatform) *AgentPlatform {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func copyTimePtr(in *time.Time) *time.Time {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func copyIntPtr(in *int) *int {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func copyInt64Ptr(in *int64) *int64 {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func (a Agent) View() AgentView {
	return AgentView{
		ID:               a.ID,
		ProjectID:        a.ProjectID,
		Name:             a.Name,
		Role:             a.Role,
		Description:      a.Description,
		SystemPrompt:     a.SystemPrompt,
		Image:            a.Image,
		Runtime:          CopyStrings(a.Runtime),
		Entrypoint:       CopyStrings(a.Entrypoint),
		Env:              MaskEnv(a.Env),
		Files:            CopyAgentFiles(a.Files),
		ResourceLimits:   CopyStringMap(a.ResourceLimits),
		ResourceRequests: CopyStringMap(a.ResourceRequests),
		Metadata:         CopyStringMap(a.Metadata),
		Extensions:       CopyStringMap(a.Extensions),
		Platform:         CopyPlatform(a.Platform),
		Status:           a.Status,
		SandboxID:        a.SandboxID,
		LastError:        a.LastError,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
		LastActiveAt:     copyTimePtr(a.LastActiveAt),
	}
}

func (a Agent) Clone() Agent {
	a.Runtime = CopyStrings(a.Runtime)
	a.Entrypoint = CopyStrings(a.Entrypoint)
	a.Env = CopyStringMap(a.Env)
	a.Files = CopyAgentFiles(a.Files)
	a.ResourceLimits = CopyStringMap(a.ResourceLimits)
	a.ResourceRequests = CopyStringMap(a.ResourceRequests)
	a.Metadata = CopyStringMap(a.Metadata)
	a.Extensions = CopyStringMap(a.Extensions)
	a.Platform = CopyPlatform(a.Platform)
	a.LastActiveAt = copyTimePtr(a.LastActiveAt)
	return a
}

// Usage is provider-reported token usage and cost.
type Usage struct {
	Input       int     `json:"input"`
	Output      int     `json:"output"`
	CacheRead   int     `json:"cacheRead"`
	CacheWrite  int     `json:"cacheWrite"`
	TotalTokens int     `json:"totalTokens"`
	Cost        float64 `json:"cost"`
}

// Event is a persisted, UI-friendly session transcript event.
type Event struct {
	Seq         int          `json:"seq"`
	MessageID   string       `json:"messageId,omitempty"`
	Type        string       `json:"type"`
	Timestamp   time.Time    `json:"timestamp"`
	Text        string       `json:"text,omitempty"`
	ToolName    string       `json:"toolName,omitempty"`
	ToolID      string       `json:"toolCallId,omitempty"`
	Args        any          `json:"args,omitempty"`
	Result      string       `json:"result,omitempty"`
	IsError     bool         `json:"isError,omitempty"`
	DurationMs  *int64       `json:"durationMs,omitempty"`
	ExitCode    *int         `json:"exitCode,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// SessionMessage is one user message and the run produced for it.
type SessionMessage struct {
	ID          string       `json:"id"`
	Prompt      string       `json:"prompt"`
	Status      string       `json:"status"`
	SteerOf     string       `json:"steerOf,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	StartedAt   *time.Time   `json:"startedAt,omitempty"`
	FinishedAt  *time.Time   `json:"finishedAt,omitempty"`
	ExitCode    *int         `json:"exitCode,omitempty"`
	Error       string       `json:"error,omitempty"`
	Usage       Usage        `json:"usage"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// Session is a persistent conversation with an agent. It owns messages,
// cumulative usage and the transcript shown in the cockpit.
type Session struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	AgentID      string           `json:"agentId"`
	AgentName    string           `json:"agentName,omitempty"`
	Status       string           `json:"status"`
	CreatedAt    time.Time        `json:"createdAt"`
	UpdatedAt    time.Time        `json:"updatedAt"`
	LastActiveAt *time.Time       `json:"lastActiveAt,omitempty"`
	LastError    string           `json:"lastError,omitempty"`
	SandboxID    string           `json:"sandboxId,omitempty"`
	Usage        Usage            `json:"usage"`
	Messages     []SessionMessage `json:"messages"`
	Events       []Event          `json:"events"`
}

// SessionSummary is the list/SSE representation of a session.
type SessionSummary struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	AgentID      string     `json:"agentId"`
	AgentName    string     `json:"agentName,omitempty"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	LastActiveAt *time.Time `json:"lastActiveAt,omitempty"`
	LastError    string     `json:"lastError,omitempty"`
	Usage        Usage      `json:"usage"`
	MessageCount int        `json:"messageCount"`
	EventCount   int        `json:"eventCount"`
}

// PendingMessage identifies a queued session message for the scheduler.
type PendingMessage struct {
	SessionID string
	MessageID string
	AgentID   string
	AgentName string
	CreatedAt time.Time
}

// TitleFromPrompt derives a compact session title from the first message.
func TitleFromPrompt(prompt string) string {
	title := strings.TrimSpace(prompt)
	if idx := strings.IndexAny(title, "\n\r"); idx >= 0 {
		title = title[:idx]
	}
	title = strings.TrimSpace(title)
	runes := []rune(title)
	if len(runes) > 80 {
		return string(runes[:77]) + "..."
	}
	return title
}

func (s *Session) RefreshStatus() {
	running := false
	queued := false
	for i := range s.Messages {
		switch s.Messages[i].Status {
		case MessageStatusRunning:
			running = true
		case MessageStatusQueued:
			queued = true
		}
	}
	lastFailed := false
	if len(s.Messages) > 0 {
		last := &s.Messages[len(s.Messages)-1]
		lastFailed = last.Status == MessageStatusFailed
	}
	switch {
	case running:
		s.Status = SessionStatusRunning
	case queued:
		s.Status = SessionStatusQueued
	case lastFailed:
		s.Status = SessionStatusError
		s.LastError = s.Messages[len(s.Messages)-1].Error
	default:
		s.Status = SessionStatusIdle
		s.LastError = ""
	}
}

// AddMessage appends a queued user message and its transcript event.
func (s *Session) AddMessage(id, prompt, steerOf string) SessionMessage {
	return s.AddMessageWithAttachments(id, prompt, steerOf, nil)
}

// AddMessageWithAttachments appends a queued user message, its attachments
// metadata and its transcript event.
func (s *Session) AddMessageWithAttachments(id, prompt, steerOf string, attachments []Attachment) SessionMessage {
	now := time.Now().UTC()
	msg := SessionMessage{
		ID:          id,
		Prompt:      prompt,
		Status:      MessageStatusQueued,
		SteerOf:     steerOf,
		CreatedAt:   now,
		Attachments: CopyAttachments(attachments),
	}
	s.Messages = append(s.Messages, msg)
	if strings.TrimSpace(s.Title) == "" {
		s.Title = TitleFromPrompt(prompt)
	}
	s.AppendEvent(Event{
		MessageID:   id,
		Type:        "user",
		Text:        prompt,
		Attachments: CopyAttachments(attachments),
		Timestamp:   now,
	})
	s.UpdatedAt = now
	s.LastActiveAt = &now
	s.RefreshStatus()
	return msg
}

// AppendEvent appends a transcript event and assigns its sequence number.
func (s *Session) AppendEvent(ev Event) Event {
	now := time.Now().UTC()
	ev.Seq = len(s.Events) + 1
	if ev.Timestamp.IsZero() {
		ev.Timestamp = now
	}
	s.Events = append(s.Events, ev)
	s.UpdatedAt = now
	s.LastActiveAt = &now
	return ev
}

// FindMessage returns the index of a message by ID, or -1.
func (s *Session) FindMessage(id string) int {
	for i := range s.Messages {
		if s.Messages[i].ID == id {
			return i
		}
	}
	return -1
}

func (s Session) Summary() SessionSummary {
	return SessionSummary{
		ID:           s.ID,
		Title:        s.Title,
		AgentID:      s.AgentID,
		AgentName:    s.AgentName,
		Status:       s.Status,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
		LastActiveAt: copyTimePtr(s.LastActiveAt),
		LastError:    s.LastError,
		Usage:        s.Usage,
		MessageCount: len(s.Messages),
		EventCount:   len(s.Events),
	}
}

// CloneMeta copies session metadata and messages without copying the event
// transcript. Use Clone when the full transcript is required.
func (s Session) CloneMeta() Session {
	s.LastActiveAt = copyTimePtr(s.LastActiveAt)
	messages := make([]SessionMessage, len(s.Messages))
	for i := range s.Messages {
		msg := s.Messages[i]
		msg.StartedAt = copyTimePtr(msg.StartedAt)
		msg.FinishedAt = copyTimePtr(msg.FinishedAt)
		msg.ExitCode = copyIntPtr(msg.ExitCode)
		msg.Attachments = CopyAttachments(msg.Attachments)
		messages[i] = msg
	}
	s.Messages = messages
	s.Events = nil
	return s
}

func (s Session) Clone() Session {
	s.LastActiveAt = copyTimePtr(s.LastActiveAt)
	messages := make([]SessionMessage, len(s.Messages))
	for i := range s.Messages {
		msg := s.Messages[i]
		msg.StartedAt = copyTimePtr(msg.StartedAt)
		msg.FinishedAt = copyTimePtr(msg.FinishedAt)
		msg.ExitCode = copyIntPtr(msg.ExitCode)
		msg.Attachments = CopyAttachments(msg.Attachments)
		messages[i] = msg
	}
	s.Messages = messages
	events := make([]Event, len(s.Events))
	for i := range s.Events {
		ev := s.Events[i]
		ev.DurationMs = copyInt64Ptr(ev.DurationMs)
		ev.ExitCode = copyIntPtr(ev.ExitCode)
		ev.Attachments = CopyAttachments(ev.Attachments)
		events[i] = ev
	}
	s.Events = events
	return s
}

type State struct {
	Version  int        `json:"version"`
	Projects []*Project `json:"projects"`
	Agents   []*Agent   `json:"agents"`
	Sessions []*Session `json:"sessions"`
}
