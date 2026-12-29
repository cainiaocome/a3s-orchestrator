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

	TaskStatusQueued    = "queued"
	TaskStatusRunning   = "running"
	TaskStatusCompleted = "completed"
	TaskStatusFailed    = "failed"
	TaskStatusCancelled = "cancelled"
)

// AgentFile is a file written into a sandbox before the agent starts.
type AgentFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Mode    string `json:"mode,omitempty"`
	Owner   string `json:"owner,omitempty"`
	Group   string `json:"group,omitempty"`
}

// AgentPlatform constrains the sandbox platform.
type AgentPlatform struct {
	OS   string `json:"os,omitempty"`
	Arch string `json:"arch,omitempty"`
}

// Agent is the persisted configuration and runtime state of one Pi worker.
type Agent struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description,omitempty"`
	SystemPrompt     string            `json:"systemPrompt,omitempty"`
	Image            string            `json:"image"`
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
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description,omitempty"`
	SystemPrompt     string            `json:"systemPrompt,omitempty"`
	Image            string            `json:"image"`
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

// IsSensitiveEnvKey is a shared model helper.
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

// MaskEnv is a shared model helper.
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

// CopyStringMap is a shared model helper.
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

// CopyStrings is a shared model helper.
func CopyStrings(in []string) []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in...)
}

// CopyAgentFiles is a shared model helper.
func CopyAgentFiles(in []AgentFile) []AgentFile {
	if in == nil {
		return nil
	}
	return append([]AgentFile(nil), in...)
}

// CopyPlatform is a shared model helper.
func CopyPlatform(in *AgentPlatform) *AgentPlatform {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func (a Agent) View() AgentView {
	return AgentView{
		ID:               a.ID,
		Name:             a.Name,
		Role:             a.Role,
		Description:      a.Description,
		SystemPrompt:     a.SystemPrompt,
		Image:            a.Image,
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
		LastActiveAt:     a.LastActiveAt,
	}
}

func (a Agent) Clone() Agent {
	a.Entrypoint = CopyStrings(a.Entrypoint)
	a.Env = CopyStringMap(a.Env)
	a.Files = CopyAgentFiles(a.Files)
	a.ResourceLimits = CopyStringMap(a.ResourceLimits)
	a.ResourceRequests = CopyStringMap(a.ResourceRequests)
	a.Metadata = CopyStringMap(a.Metadata)
	a.Extensions = CopyStringMap(a.Extensions)
	a.Platform = CopyPlatform(a.Platform)
	return a
}

// Usage is the cumulative provider-reported usage for a task.
type Usage struct {
	Input       int     `json:"input"`
	Output      int     `json:"output"`
	CacheRead   int     `json:"cacheRead"`
	CacheWrite  int     `json:"cacheWrite"`
	TotalTokens int     `json:"totalTokens"`
	Cost        float64 `json:"cost"`
}

// Event is a persisted, UI-friendly task transcript event.
type Event struct {
	Seq        int       `json:"seq"`
	Type       string    `json:"type"`
	Timestamp  time.Time `json:"timestamp"`
	Text       string    `json:"text,omitempty"`
	ToolName   string    `json:"toolName,omitempty"`
	ToolID     string    `json:"toolCallId,omitempty"`
	Args       any       `json:"args,omitempty"`
	Result     string    `json:"result,omitempty"`
	IsError    bool      `json:"isError,omitempty"`
	DurationMs *int64    `json:"durationMs,omitempty"`
	ExitCode   *int      `json:"exitCode,omitempty"`
}

// Task is a prompt assigned to an agent and executed inside its OpenSandbox.
type Task struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Prompt     string     `json:"prompt"`
	AgentID    string     `json:"agentId"`
	AgentName  string     `json:"agentName,omitempty"`
	SteerOf    string     `json:"steerOf,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	ExitCode   *int       `json:"exitCode,omitempty"`
	Error      string     `json:"error,omitempty"`
	FinalText  string     `json:"finalText,omitempty"`
	Usage      Usage      `json:"usage"`
	SandboxID  string     `json:"sandboxId,omitempty"`
	Events     []Event    `json:"events,omitempty"`
}

type TaskSummary struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	AgentID    string     `json:"agentId"`
	AgentName  string     `json:"agentName,omitempty"`
	SteerOf    string     `json:"steerOf,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	ExitCode   *int       `json:"exitCode,omitempty"`
	Error      string     `json:"error,omitempty"`
	FinalText  string     `json:"finalText,omitempty"`
	Usage      Usage      `json:"usage"`
	EventCount int        `json:"eventCount"`
}

func (t Task) Summary() TaskSummary {
	return TaskSummary{
		ID:         t.ID,
		Title:      t.Title,
		AgentID:    t.AgentID,
		AgentName:  t.AgentName,
		SteerOf:    t.SteerOf,
		Status:     t.Status,
		CreatedAt:  t.CreatedAt,
		StartedAt:  t.StartedAt,
		FinishedAt: t.FinishedAt,
		ExitCode:   t.ExitCode,
		Error:      t.Error,
		FinalText:  t.FinalText,
		Usage:      t.Usage,
		EventCount: len(t.Events),
	}
}

func (t Task) Clone() Task {
	t.Events = append([]Event(nil), t.Events...)
	return t
}

type State struct {
	Version int      `json:"version"`
	Agents  []*Agent `json:"agents"`
	Tasks   []*Task  `json:"tasks"`
}
