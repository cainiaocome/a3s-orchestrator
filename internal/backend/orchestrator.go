package backend

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	opensandbox "github.com/alibaba/OpenSandbox/sdks/sandbox/go"

	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

// Orchestrator owns the OpenSandbox connections, the task scheduler and the SSE hub.
type Orchestrator struct {
	cfg   config.Config
	store *store.Store
	hub   *hub.Hub

	rootCtx    context.Context
	rootCancel context.CancelFunc

	mu          sync.Mutex
	lifecycleMu sync.Mutex
	sandboxes   map[string]*opensandbox.Sandbox // agentID -> connected sandbox
	running     map[string]context.CancelFunc   // taskID -> cancel
	busyAgents  map[string]string               // agentID -> taskID

	wake chan struct{}
}

func NewOrchestrator(cfg config.Config, store *store.Store, hub *hub.Hub) *Orchestrator {
	ctx, cancel := context.WithCancel(context.Background())
	return &Orchestrator{
		cfg:        cfg,
		store:      store,
		hub:        hub,
		rootCtx:    ctx,
		rootCancel: cancel,
		sandboxes:  make(map[string]*opensandbox.Sandbox),
		running:    make(map[string]context.CancelFunc),
		busyAgents: make(map[string]string),
		wake:       make(chan struct{}, 1),
	}
}

func (o *Orchestrator) connectionConfig() opensandbox.ConnectionConfig {
	rewrite := map[string]string{}
	if o.cfg.SandboxEndpointHost != "" {
		rewrite["host.docker.internal"] = o.cfg.SandboxEndpointHost
	}
	return opensandbox.ConnectionConfig{
		Domain:              o.cfg.SandboxDomain,
		Protocol:            o.cfg.SandboxProtocol,
		APIKey:              o.cfg.SandboxAPIKey,
		EndpointHostRewrite: rewrite,
		RequestTimeout:      30 * time.Second,
	}
}

func (o *Orchestrator) Start() {
	o.store.MarkInterruptedTasks()
	go o.schedulerLoop()
	go o.reconcileSandboxes()
	o.Wake()
}

func (o *Orchestrator) Shutdown() {
	o.rootCancel()
}

func (o *Orchestrator) Wake() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

func (o *Orchestrator) BusyTaskID(agentID string) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.busyAgents[agentID]
}

// SetBusyTask sets or clears the in-memory busy task marker for an agent.
// Normal scheduling manages this automatically; tests use it to simulate an
// in-flight task without starting a sandbox.
func (o *Orchestrator) SetBusyTask(agentID, taskID string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if taskID == "" {
		delete(o.busyAgents, agentID)
		return
	}
	o.busyAgents[agentID] = taskID
}

func (o *Orchestrator) BroadcastAgent(a model.Agent) {
	o.hub.Broadcast("agent.updated", a.View())
}

func (o *Orchestrator) BroadcastTask(t model.Task) {
	o.hub.Broadcast("task.updated", t.Summary())
}

func (o *Orchestrator) appendTaskEvent(taskID string, ev model.Event) {
	saved, task, err := o.store.AppendEvent(taskID, ev)
	if err != nil {
		return
	}
	o.hub.Broadcast("task.event", map[string]any{
		"taskId": taskID,
		"event":  saved,
	})
	o.hub.Broadcast("task.updated", task.Summary())
}

func (o *Orchestrator) reconcileSandboxes() {
	agents := o.store.ListAgents()
	for _, view := range agents {
		if view.SandboxID == "" || view.Status != model.AgentStatusRunning {
			continue
		}
		go func(id, sandboxID string) {
			ctx, cancel := context.WithTimeout(o.rootCtx, 8*time.Second)
			defer cancel()
			sb, err := opensandbox.ConnectSandbox(ctx, o.connectionConfig(), sandboxID, opensandbox.ReadyOptions{Timeout: 8 * time.Second})
			if err != nil {
				_, _ = o.store.UpdateAgent(id, func(a *model.Agent) error {
					if a.SandboxID == sandboxID {
						a.SandboxID = ""
						a.Status = model.AgentStatusStopped
					}
					return nil
				})
				if updated, ok := o.store.GetAgent(id); ok {
					o.BroadcastAgent(updated)
				}
				return
			}
			o.mu.Lock()
			o.sandboxes[id] = sb
			o.mu.Unlock()
		}(view.ID, view.SandboxID)
	}
}

func (o *Orchestrator) schedulerLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-o.rootCtx.Done():
			return
		case <-o.wake:
			o.dispatch()
		case <-ticker.C:
			o.dispatch()
		}
	}
}

func (o *Orchestrator) dispatch() {
	for {
		if o.rootCtx.Err() != nil {
			return
		}
		o.mu.Lock()
		if len(o.running) >= o.cfg.MaxParallel {
			o.mu.Unlock()
			return
		}
		o.mu.Unlock()

		queued := o.store.ListTasks("", model.TaskStatusQueued)
		startedOne := false
		for _, summary := range queued {
			o.mu.Lock()
			if _, busy := o.busyAgents[summary.AgentID]; busy {
				o.mu.Unlock()
				continue
			}
			if _, exists := o.running[summary.ID]; exists {
				o.mu.Unlock()
				continue
			}
			if len(o.running) >= o.cfg.MaxParallel {
				o.mu.Unlock()
				return
			}
			ctx, cancel := context.WithCancel(o.rootCtx)
			o.running[summary.ID] = cancel
			o.busyAgents[summary.AgentID] = summary.ID
			o.mu.Unlock()

			agent, ok := o.store.GetAgent(summary.AgentID)
			if !ok {
				o.releaseTask(summary.ID, summary.AgentID)
				cancel()
				_, _ = o.store.UpdateTask(summary.ID, func(t *model.Task) error {
					if t.Status != model.TaskStatusQueued {
						return store.ErrTaskNotQueued
					}
					now := time.Now().UTC()
					t.Status = model.TaskStatusFailed
					t.Error = "assigned agent no longer exists"
					t.FinishedAt = &now
					return nil
				})
				continue
			}

			_, err := o.store.UpdateTask(summary.ID, func(t *model.Task) error {
				if t.Status != model.TaskStatusQueued {
					return store.ErrTaskNotQueued
				}
				now := time.Now().UTC()
				t.Status = model.TaskStatusRunning
				t.StartedAt = &now
				t.AgentName = agent.Name
				return nil
			})
			if err != nil {
				o.releaseTask(summary.ID, summary.AgentID)
				cancel()
				if errors.Is(err, store.ErrTaskNotQueued) {
					continue
				}
				log.Printf("dispatch %s: %v", summary.ID, err)
				continue
			}
			if task, ok := o.store.GetTask(summary.ID); ok {
				o.BroadcastTask(task)
			}
			go o.runTask(ctx, summary.ID, agent)
			startedOne = true
			break
		}
		if !startedOne {
			return
		}
	}
}

func (o *Orchestrator) releaseTask(taskID, agentID string) {
	o.mu.Lock()
	if cancel, ok := o.running[taskID]; ok {
		cancel()
		delete(o.running, taskID)
	}
	if busy, ok := o.busyAgents[agentID]; ok && busy == taskID {
		delete(o.busyAgents, agentID)
	}
	o.mu.Unlock()
}

// EnsureSandbox returns a connected sandbox for the agent, creating it when needed.
func (o *Orchestrator) EnsureSandbox(ctx context.Context, agent model.Agent) (*opensandbox.Sandbox, error) {
	o.lifecycleMu.Lock()
	defer o.lifecycleMu.Unlock()

	o.mu.Lock()
	cached := o.sandboxes[agent.ID]
	o.mu.Unlock()
	if cached != nil && agent.SandboxID != "" {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := cached.Ping(pingCtx)
		cancel()
		if err == nil {
			return cached, nil
		}
		o.mu.Lock()
		delete(o.sandboxes, agent.ID)
		o.mu.Unlock()
		agent.SandboxID = ""
	}

	if agent.SandboxID != "" {
		connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		sb, err := opensandbox.ConnectSandbox(connectCtx, o.connectionConfig(), agent.SandboxID, opensandbox.ReadyOptions{Timeout: 10 * time.Second})
		cancel()
		if err == nil {
			o.mu.Lock()
			o.sandboxes[agent.ID] = sb
			o.mu.Unlock()
			return sb, nil
		}
		agent.SandboxID = ""
	}

	_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusStarting
		a.LastError = ""
		return nil
	})
	if updated, ok := o.store.GetAgent(agent.ID); ok {
		o.BroadcastAgent(updated)
		agent = updated
	}

	image := strings.TrimSpace(agent.Image)
	if image == "" {
		err := fmt.Errorf("agent sandbox image is required")
		_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
			a.Status = model.AgentStatusError
			a.LastError = err.Error()
			a.SandboxID = ""
			return nil
		})
		if updated, ok := o.store.GetAgent(agent.ID); ok {
			o.BroadcastAgent(updated)
		}
		return nil, err
	}
	env := AgentBaseEnv(agent)
	metadata := model.CopyStringMap(agent.Metadata)
	if metadata == nil {
		metadata = map[string]string{}
	}
	metadata["a3s.agent.id"] = agent.ID
	metadata["a3s.agent.name"] = agent.Name
	createCtx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	sb, err := opensandbox.CreateSandbox(createCtx, o.connectionConfig(), opensandbox.SandboxCreateOptions{
		Image:               image,
		Entrypoint:          model.CopyStrings(agent.Entrypoint),
		ResourceLimits:      opensandbox.ResourceLimits(copyNonEmptyMap(agent.ResourceLimits)),
		ResourceRequests:    opensandbox.ResourceLimits(copyNonEmptyMap(agent.ResourceRequests)),
		Env:                 env,
		Metadata:            metadata,
		Extensions:          copyNonEmptyMap(agent.Extensions),
		Platform:            sdkPlatform(agent.Platform),
		ManualCleanup:       true,
		ReadyTimeout:        120 * time.Second,
		HealthCheckInterval: 500 * time.Millisecond,
	})
	if err != nil {
		_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
			a.Status = model.AgentStatusError
			a.LastError = err.Error()
			a.SandboxID = ""
			return nil
		})
		if updated, ok := o.store.GetAgent(agent.ID); ok {
			o.BroadcastAgent(updated)
		}
		return nil, fmt.Errorf("create sandbox: %w", err)
	}
	uploadCtx, uploadCancel := context.WithTimeout(ctx, 60*time.Second)
	uploadErr := o.uploadAgentFiles(uploadCtx, sb, agent)
	uploadCancel()
	if uploadErr != nil {
		killCtx, killCancel := context.WithTimeout(context.Background(), 20*time.Second)
		_ = sb.Kill(killCtx)
		killCancel()
		_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
			a.Status = model.AgentStatusError
			a.LastError = uploadErr.Error()
			a.SandboxID = ""
			return nil
		})
		if updated, ok := o.store.GetAgent(agent.ID); ok {
			o.BroadcastAgent(updated)
		}
		return nil, fmt.Errorf("prepare agent files: %w", uploadErr)
	}

	o.mu.Lock()
	o.sandboxes[agent.ID] = sb
	o.mu.Unlock()
	updated, err := o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
		a.Status = model.AgentStatusRunning
		a.SandboxID = sb.ID()
		a.LastError = ""
		return nil
	})
	if err == nil {
		o.BroadcastAgent(updated)
	}
	return sb, nil
}

func (o *Orchestrator) StartAgent(ctx context.Context, agentID string) (model.AgentView, error) {
	agent, ok := o.store.GetAgent(agentID)
	if !ok {
		return model.AgentView{}, store.ErrNotFound
	}
	if _, err := o.EnsureSandbox(ctx, agent); err != nil {
		return model.AgentView{}, err
	}
	agent, _ = o.store.GetAgent(agentID)
	return agent.View(), nil
}

func (o *Orchestrator) StopAgent(ctx context.Context, agentID string) (model.AgentView, error) {
	agent, ok := o.store.GetAgent(agentID)
	if !ok {
		return model.AgentView{}, store.ErrNotFound
	}
	o.cancelAgentTask(agentID)

	o.lifecycleMu.Lock()
	o.mu.Lock()
	sb := o.sandboxes[agentID]
	delete(o.sandboxes, agentID)
	o.mu.Unlock()
	o.lifecycleMu.Unlock()

	sandboxID := agent.SandboxID
	if sb == nil && sandboxID != "" {
		connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if connected, err := opensandbox.ConnectSandbox(connectCtx, o.connectionConfig(), sandboxID, opensandbox.ReadyOptions{Timeout: 10 * time.Second}); err == nil {
			sb = connected
		}
		cancel()
	}
	if sb != nil {
		killCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		err := sb.Kill(killCtx)
		cancel()
		if err != nil {
			log.Printf("stop agent %s: kill sandbox %s: %v", agentID, sb.ID(), err)
		}
	}
	updated, err := o.store.UpdateAgent(agentID, func(a *model.Agent) error {
		a.Status = model.AgentStatusStopped
		a.SandboxID = ""
		a.LastError = ""
		return nil
	})
	if err != nil {
		return model.AgentView{}, err
	}
	o.BroadcastAgent(updated)
	return updated.View(), nil
}

func (o *Orchestrator) cancelAgentTask(agentID string) {
	o.mu.Lock()
	taskID := o.busyAgents[agentID]
	cancel := o.running[taskID]
	o.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (o *Orchestrator) CancelTask(taskID string) (model.Task, error) {
	o.mu.Lock()
	cancel := o.running[taskID]
	o.mu.Unlock()
	if cancel != nil {
		cancel()
		if task, ok := o.store.GetTask(taskID); ok {
			return task, nil
		}
		return model.Task{}, store.ErrNotFound
	}
	task, err := o.store.UpdateTask(taskID, func(t *model.Task) error {
		if t.Status != model.TaskStatusQueued {
			return fmt.Errorf("task is %s", t.Status)
		}
		now := time.Now().UTC()
		t.Status = model.TaskStatusCancelled
		t.FinishedAt = &now
		return nil
	})
	if err != nil {
		return model.Task{}, err
	}
	o.appendTaskEvent(taskID, model.Event{Type: "status", Text: "Task cancelled before start"})
	if updated, ok := o.store.GetTask(taskID); ok {
		o.BroadcastTask(updated)
	}
	return task, nil
}

func (o *Orchestrator) DeleteTask(ctx context.Context, taskID string) (bool, error) {
	task, ok := o.store.GetTask(taskID)
	if !ok {
		return false, nil
	}
	if task.Status == model.TaskStatusRunning || task.Status == model.TaskStatusQueued {
		_, _ = o.CancelTask(taskID)
	}
	deleted, err := o.store.DeleteTask(taskID)
	if err != nil {
		return false, err
	}
	if deleted {
		o.hub.Broadcast("task.deleted", map[string]any{"taskId": taskID})
		o.Wake()
	}
	return deleted, nil
}

func (o *Orchestrator) interruptCommand(sb *opensandbox.Sandbox, commandID string) {
	if sb == nil || commandID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ep, err := sb.GetEndpoint(ctx, opensandbox.DefaultExecdPort)
	if err != nil {
		return
	}
	cfg := o.connectionConfig()
	url := cfg.RewriteEndpointURL(ep.Endpoint)
	if !strings.HasPrefix(url, "http") {
		url = cfg.GetProtocol() + "://" + url
	}
	client := opensandbox.NewExecdClient(url, "", opensandbox.WithHeaders(ep.Headers))
	_ = client.InterruptCommand(ctx, commandID)
}

func (o *Orchestrator) prepareWorkspace(ctx context.Context, sb *opensandbox.Sandbox, agent model.Agent) error {
	if _, err := sb.RunCommand(ctx, "mkdir -p /workspace/.a3s/sessions /root/.pi/agent", nil); err != nil {
		return fmt.Errorf("create workspace directories: %w", err)
	}
	systemPrompt := strings.TrimSpace(agent.SystemPrompt)
	if systemPrompt == "" {
		systemPrompt = "You are a helpful AI agent running inside an OpenSandbox container. Work in /workspace."
	}
	if err := sb.UploadFile(ctx, strings.NewReader(systemPrompt+"\n"), opensandbox.UploadFileOptions{
		FileName: "system-prompt.md",
		Metadata: opensandbox.FileMetadata{Path: "/workspace/.a3s/system-prompt.md", Mode: 644},
	}); err != nil {
		return fmt.Errorf("upload system prompt: %w", err)
	}
	return nil
}

func (o *Orchestrator) runTask(ctx context.Context, taskID string, agent model.Agent) {
	defer func() {
		o.releaseTask(taskID, agent.ID)
		o.Wake()
	}()

	task, ok := o.store.GetTask(taskID)
	if !ok {
		return
	}
	o.appendTaskEvent(taskID, model.Event{Type: "status", Text: "Starting task on " + agent.Name})

	failTask := func(msg string, exitCode *int) {
		now := time.Now().UTC()
		_, _ = o.store.UpdateTask(taskID, func(t *model.Task) error {
			t.Status = model.TaskStatusFailed
			t.Error = msg
			t.ExitCode = exitCode
			t.FinishedAt = &now
			return nil
		})
		o.appendTaskEvent(taskID, model.Event{Type: "error", Text: msg, ExitCode: exitCode})
		if updated, ok := o.store.GetTask(taskID); ok {
			o.BroadcastTask(updated)
		}
	}
	cancelTask := func() {
		now := time.Now().UTC()
		_, _ = o.store.UpdateTask(taskID, func(t *model.Task) error {
			t.Status = model.TaskStatusCancelled
			t.Error = "cancelled"
			t.FinishedAt = &now
			return nil
		})
		o.appendTaskEvent(taskID, model.Event{Type: "status", Text: "Task cancelled"})
		if updated, ok := o.store.GetTask(taskID); ok {
			o.BroadcastTask(updated)
		}
	}
	if ctx.Err() != nil {
		cancelTask()
		return
	}

	sb, err := o.EnsureSandbox(ctx, agent)
	if err != nil {
		if ctx.Err() != nil {
			cancelTask()
			return
		}
		failTask("could not start agent sandbox: "+err.Error(), nil)
		return
	}
	_, _ = o.store.UpdateTask(taskID, func(t *model.Task) error {
		t.SandboxID = sb.ID()
		return nil
	})
	if ctx.Err() != nil {
		cancelTask()
		return
	}
	if err := o.prepareWorkspace(ctx, sb, agent); err != nil {
		if ctx.Err() != nil {
			cancelTask()
			return
		}
		failTask("could not prepare agent workspace: "+err.Error(), nil)
		return
	}

	args := []string{
		"pi",
		"--mode", "json",
		"--approve",
		"--append-system-prompt", "/workspace/.a3s/system-prompt.md",
		"--session-dir", "/workspace/.a3s/sessions",
		"--session-id", "agent-" + agent.ID,
		"--name", agent.Name,
		"--", task.Prompt,
	}

	envs := AgentBaseEnv(agent)
	envs["NO_COLOR"] = "1"

	st := &piRunState{}
	var stderrTail strings.Builder
	var commandID string
	handlers := &opensandbox.ExecutionHandlers{
		SkipAccumulation: true,
		OnInit: func(e opensandbox.ExecutionInit) error {
			commandID = e.ID
			return nil
		},
		OnStdout: func(m opensandbox.OutputMessage) error {
			for _, line := range strings.Split(strings.TrimRight(m.Text, "\r\n"), "\n") {
				if strings.TrimSpace(line) == "" {
					continue
				}
				o.handlePiLine(taskID, st, line)
			}
			return nil
		},
		OnStderr: func(m opensandbox.OutputMessage) error {
			text := strings.TrimSpace(m.Text)
			if text == "" {
				return nil
			}
			// The first run of a new Pi session emits a benign informational warning.
			if strings.HasPrefix(text, "Warning: No project session found with id") {
				return nil
			}
			if stderrTail.Len() < 8000 {
				stderrTail.WriteString(text)
				stderrTail.WriteByte('\n')
			}
			o.appendTaskEvent(taskID, model.Event{Type: "log", Text: truncateString(text, 4000)})
			return nil
		},
	}

	execResult, runErr := sb.RunCommandWithOpts(ctx, opensandbox.RunCommandRequest{
		Argv: args,
		Cwd:  "/workspace",
		Envs: envs,
	}, handlers)

	if ctx.Err() != nil {
		o.interruptCommand(sb, commandID)
		cancelTask()
		if updated, ok := o.store.GetAgent(agent.ID); ok {
			now := time.Now().UTC()
			updated.LastActiveAt = &now
			_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error { a.LastActiveAt = &now; return nil })
		}
		return
	}

	exitCode := 0
	if execResult != nil && execResult.ExitCode != nil {
		exitCode = *execResult.ExitCode
	}
	if execResult != nil && execResult.Error != nil && exitCode == 0 {
		if execResult.Error.ExitCode != nil {
			exitCode = *execResult.Error.ExitCode
		}
	}
	var failure string
	if runErr != nil {
		failure = runErr.Error()
	}
	if failure == "" && exitCode != 0 {
		failure = fmt.Sprintf("pi exited with code %d", exitCode)
	}
	if failure != "" && stderrTail.Len() > 0 {
		failure += ": " + truncateString(strings.TrimSpace(stderrTail.String()), 2000)
	}
	if execResult != nil && execResult.Error != nil && failure == "" {
		failure = execResult.Error.Name + ": " + execResult.Error.Value
	}

	now := time.Now().UTC()
	if failure != "" {
		_, _ = o.store.UpdateTask(taskID, func(t *model.Task) error {
			t.Status = model.TaskStatusFailed
			t.Error = failure
			t.ExitCode = &exitCode
			t.FinishedAt = &now
			t.Usage = st.usage
			if st.finalText != "" {
				t.FinalText = st.finalText
			}
			return nil
		})
		o.appendTaskEvent(taskID, model.Event{Type: "error", Text: failure, ExitCode: &exitCode})
	} else {
		_, _ = o.store.UpdateTask(taskID, func(t *model.Task) error {
			t.Status = model.TaskStatusCompleted
			t.ExitCode = &exitCode
			t.FinishedAt = &now
			t.Usage = st.usage
			t.FinalText = st.finalText
			t.Error = ""
			return nil
		})
		o.appendTaskEvent(taskID, model.Event{Type: "complete", Text: "Task completed", ExitCode: &exitCode})
	}
	if updated, ok := o.store.GetTask(taskID); ok {
		o.BroadcastTask(updated)
	}
	_, _ = o.store.UpdateAgent(agent.ID, func(a *model.Agent) error {
		a.LastActiveAt = &now
		return nil
	})
	if updatedAgent, ok := o.store.GetAgent(agent.ID); ok {
		o.BroadcastAgent(updatedAgent)
	}
}
