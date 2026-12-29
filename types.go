package main

import "time"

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
	Provider         string            `json:"provider"`
	Model            string            `json:"model"`
	Thinking         string            `json:"thinking,omitempty"`
	BaseURL          string            `json:"baseUrl,omitempty"`
	APIKey           string            `json:"apiKey,omitempty"`
	APIKeyEnv        string            `json:"apiKeyEnv,omitempty"`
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

// AgentView is the API-safe representation: it never exposes the stored API key.
type AgentView struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Role             string            `json:"role"`
	Description      string            `json:"description,omitempty"`
	Provider         string            `json:"provider"`
	Model            string            `json:"model"`
	Thinking         string            `json:"thinking,omitempty"`
	BaseURL          string            `json:"baseUrl,omitempty"`
	HasAPIKey        bool              `json:"hasApiKey"`
	APIKeyEnv        string            `json:"apiKeyEnv,omitempty"`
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

func copyStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyStrings(in []string) []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in...)
}

func copyAgentFiles(in []AgentFile) []AgentFile {
	if in == nil {
		return nil
	}
	return append([]AgentFile(nil), in...)
}

func copyPlatform(in *AgentPlatform) *AgentPlatform {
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
		Provider:         a.Provider,
		Model:            a.Model,
		Thinking:         a.Thinking,
		BaseURL:          a.BaseURL,
		HasAPIKey:        a.APIKey != "",
		APIKeyEnv:        a.APIKeyEnv,
		SystemPrompt:     a.SystemPrompt,
		Image:            a.Image,
		Entrypoint:       copyStrings(a.Entrypoint),
		Env:              copyStringMap(a.Env),
		Files:            copyAgentFiles(a.Files),
		ResourceLimits:   copyStringMap(a.ResourceLimits),
		ResourceRequests: copyStringMap(a.ResourceRequests),
		Metadata:         copyStringMap(a.Metadata),
		Extensions:       copyStringMap(a.Extensions),
		Platform:         copyPlatform(a.Platform),
		Status:           a.Status,
		SandboxID:        a.SandboxID,
		LastError:        a.LastError,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
		LastActiveAt:     a.LastActiveAt,
	}
}

func (a Agent) Clone() Agent {
	a.Entrypoint = copyStrings(a.Entrypoint)
	a.Env = copyStringMap(a.Env)
	a.Files = copyAgentFiles(a.Files)
	a.ResourceLimits = copyStringMap(a.ResourceLimits)
	a.ResourceRequests = copyStringMap(a.ResourceRequests)
	a.Metadata = copyStringMap(a.Metadata)
	a.Extensions = copyStringMap(a.Extensions)
	a.Platform = copyPlatform(a.Platform)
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
