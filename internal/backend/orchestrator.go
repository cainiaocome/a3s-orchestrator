package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path"
	"strings"
	"sync"
	"time"

	opensandbox "github.com/alibaba/OpenSandbox/sdks/sandbox/go"

	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

var (
	// ErrSessionIdle is returned when cancelling a session with no active or queued messages.
	ErrSessionIdle      = errors.New("session is idle")
	errMessageNotQueued = errors.New("message is not queued")
)

type activeRun struct {
	key       string
	sessionID string
	messageID string
	agentID   string
	cancel    context.CancelFunc
}

// Orchestrator owns the OpenSandbox connections, the session message scheduler and the SSE hub.
type Orchestrator struct {
	cfg   config.Config
	store *store.Store
	hub   *hub.Hub

	rootCtx    context.Context
	rootCancel context.CancelFunc

	mu              sync.Mutex
	lifecycleLockMu sync.Mutex
	lifecycleLocks  map[string]*sync.Mutex          // agentID -> per-agent sandbox lifecycle lock
	sandboxes       map[string]*opensandbox.Sandbox // agentID -> connected sandbox
	sandboxChecked  map[string]time.Time            // agentID -> last successful ping/connect
	running         map[string]*activeRun           // runKey -> active message run
	activeBySession map[string]*activeRun           // sessionID -> active run
	busyAgents      map[string]*activeRun           // agentID -> active run

	terminalMu       sync.Mutex
	terminalSessions map[string]string             // agentID:terminalID -> execd bash session id
	terminalRunning  map[string]bool               // agentID:terminalID -> active command
	terminalCancel   map[string]context.CancelFunc // agentID:terminalID -> cancel active command

	wake chan struct{}
}

func NewOrchestrator(cfg config.Config, store *store.Store, hub *hub.Hub) *Orchestrator {
	ctx, cancel := context.WithCancel(context.Background())
	return &Orchestrator{
		cfg:              cfg,
		store:            store,
		hub:              hub,
		rootCtx:          ctx,
		rootCancel:       cancel,
		lifecycleLocks:   make(map[string]*sync.Mutex),
		sandboxes:        make(map[string]*opensandbox.Sandbox),
		sandboxChecked:   make(map[string]time.Time),
		running:          make(map[string]*activeRun),
		activeBySession:  make(map[string]*activeRun),
		busyAgents:       make(map[string]*activeRun),
		terminalSessions: make(map[string]string),
		terminalRunning:  make(map[string]bool),
		terminalCancel:   make(map[string]context.CancelFunc),
		wake:             make(chan struct{}, 1),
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

// agentLifecycleLock returns a per-agent mutex so sandbox lifecycle work for
// different agents can proceed concurrently while operations on the same agent
// remain serialized.
func (o *Orchestrator) agentLifecycleLock(agentID string) *sync.Mutex {
	o.lifecycleLockMu.Lock()
	defer o.lifecycleLockMu.Unlock()
	lock := o.lifecycleLocks[agentID]
	if lock == nil {
		lock = &sync.Mutex{}
		o.lifecycleLocks[agentID] = lock
	}
	return lock
}

const sandboxPingTTL = 20 * time.Second

func (o *Orchestrator) Start() {
	o.store.MarkInterruptedSessions()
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

func makeRunKey(sessionID, messageID string) string {
	return sessionID + ":" + messageID
}

// ActiveMessageID returns the running message ID for a session, if any.
func (o *Orchestrator) ActiveMessageID(sessionID string) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if run := o.activeBySession[sessionID]; run != nil {
		return run.messageID
	}
	return ""
}

// SetActiveRun marks a session message as active in memory for tests that
// simulate a running agent without starting a real sandbox.
func (o *Orchestrator) SetActiveRun(sessionID, messageID, agentID string) {
	ctx, cancel := context.WithCancel(o.rootCtx)
	_ = ctx
	key := makeRunKey(sessionID, messageID)
	run := &activeRun{key: key, sessionID: sessionID, messageID: messageID, agentID: agentID, cancel: cancel}
	o.mu.Lock()
	o.running[key] = run
	o.activeBySession[sessionID] = run
	o.busyAgents[agentID] = run
	o.mu.Unlock()
}

// ClearActiveRun clears an in-memory active run marker created by SetActiveRun.
func (o *Orchestrator) ClearActiveRun(sessionID, messageID string) {
	o.releaseRun(makeRunKey(sessionID, messageID))
}

func (o *Orchestrator) BroadcastAgent(a model.Agent) {
	o.hub.Broadcast("agent.updated", a.View())
}

func (o *Orchestrator) BroadcastProject(p model.Project) {
	o.hub.Broadcast("project.updated", p)
}

func (o *Orchestrator) BroadcastSession(s model.Session) {
	o.hub.Broadcast("session.updated", s.Summary())
}

func (o *Orchestrator) broadcastSessionEvent(sessionID string, ev model.Event) {
	o.hub.Broadcast("session.event", map[string]any{
		"sessionId": sessionID,
		"event":     ev,
	})
}

func (o *Orchestrator) appendSessionEvent(sessionID string, ev model.Event) {
	saved, summary, err := o.store.AppendSessionEventSummary(sessionID, ev)
	if err != nil {
		return
	}
	o.broadcastSessionEvent(sessionID, saved)
	o.hub.Broadcast("session.updated", summary)
}

func (o *Orchestrator) reconcileSandboxes() {
	agents := o.store.ListAgents()
	const reconcileConcurrency = 8
	sem := make(chan struct{}, reconcileConcurrency)
	for _, view := range agents {
		if view.SandboxID == "" || view.Status != model.AgentStatusRunning {
			continue
		}
		sem <- struct{}{}
		go func(id, sandboxID string) {
			defer func() { <-sem }()
			lock := o.agentLifecycleLock(id)
			lock.Lock()
			defer lock.Unlock()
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
			o.sandboxChecked[id] = time.Now()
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
	if o.rootCtx.Err() != nil {
		return
	}
	queued := o.store.ListQueuedMessages()
	if len(queued) == 0 {
		return
	}
	for _, pending := range queued {
		if o.rootCtx.Err() != nil {
			return
		}
		o.mu.Lock()
		if len(o.running) >= o.cfg.MaxParallel {
			o.mu.Unlock()
			return
		}
		o.mu.Unlock()

		agent, ok := o.store.GetAgent(pending.AgentID)
		if !ok {
			o.failQueuedMessage(pending.SessionID, pending.MessageID, "assigned agent no longer exists")
			continue
		}
		key := makeRunKey(pending.SessionID, pending.MessageID)
		o.mu.Lock()
		if _, busy := o.busyAgents[agent.ID]; busy {
			o.mu.Unlock()
			continue
		}
		if _, active := o.activeBySession[pending.SessionID]; active {
			o.mu.Unlock()
			continue
		}
		if _, exists := o.running[key]; exists {
			o.mu.Unlock()
			continue
		}
		if len(o.running) >= o.cfg.MaxParallel {
			o.mu.Unlock()
			return
		}
		ctx, cancel := context.WithCancel(o.rootCtx)
		run := &activeRun{
			key:       key,
			sessionID: pending.SessionID,
			messageID: pending.MessageID,
			agentID:   agent.ID,
			cancel:    cancel,
		}
		o.running[key] = run
		o.activeBySession[pending.SessionID] = run
		o.busyAgents[agent.ID] = run
		o.mu.Unlock()

		now := time.Now().UTC()
		updated, err := o.store.UpdateSession(pending.SessionID, func(s *model.Session) error {
			idx := s.FindMessage(pending.MessageID)
			if idx < 0 {
				return store.ErrNotFound
			}
			m := &s.Messages[idx]
			if m.Status != model.MessageStatusQueued {
				return errMessageNotQueued
			}
			m.Status = model.MessageStatusRunning
			m.StartedAt = &now
			m.Error = ""
			s.AgentName = agent.Name
			return nil
		})
		if err != nil {
			o.releaseRun(key)
			if errors.Is(err, errMessageNotQueued) || errors.Is(err, store.ErrNotFound) {
				continue
			}
			log.Printf("dispatch %s/%s: %v", pending.SessionID, pending.MessageID, err)
			continue
		}
		o.BroadcastSession(updated)
		go o.runMessage(ctx, pending.SessionID, pending.MessageID, agent)
	}
}

func (o *Orchestrator) failQueuedMessage(sessionID, messageID, reason string) {
	now := time.Now().UTC()
	changed := false
	_, err := o.store.UpdateSession(sessionID, func(s *model.Session) error {
		idx := s.FindMessage(messageID)
		if idx < 0 {
			return store.ErrNotFound
		}
		m := &s.Messages[idx]
		if m.Status != model.MessageStatusQueued {
			return errMessageNotQueued
		}
		m.Status = model.MessageStatusFailed
		m.Error = reason
		m.FinishedAt = &now
		changed = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errMessageNotQueued) || errors.Is(err, store.ErrNotFound) {
			return
		}
		log.Printf("fail queued message %s/%s: %v", sessionID, messageID, err)
		return
	}
	if changed {
		o.appendSessionEvent(sessionID, model.Event{MessageID: messageID, Type: "error", Text: reason, Timestamp: now})
	}
}

func (o *Orchestrator) releaseRun(key string) {
	o.mu.Lock()
	run := o.running[key]
	if run != nil {
		delete(o.running, key)
		if o.activeBySession[run.sessionID] == run {
			delete(o.activeBySession, run.sessionID)
		}
		if o.busyAgents[run.agentID] == run {
			delete(o.busyAgents, run.agentID)
		}
	}
	o.mu.Unlock()
	if run != nil && run.cancel != nil {
		run.cancel()
	}
}

// EnsureSandbox returns a connected sandbox for the agent, creating it when needed.
func (o *Orchestrator) EnsureSandbox(ctx context.Context, agent model.Agent) (*opensandbox.Sandbox, error) {
	lock := o.agentLifecycleLock(agent.ID)
	lock.Lock()
	defer lock.Unlock()

	o.mu.Lock()
	cached := o.sandboxes[agent.ID]
	checkedAt := o.sandboxChecked[agent.ID]
	o.mu.Unlock()
	if cached != nil && agent.SandboxID != "" {
		if time.Since(checkedAt) < sandboxPingTTL {
			return cached, nil
		}
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := cached.Ping(pingCtx)
		cancel()
		if err == nil {
			o.mu.Lock()
			o.sandboxChecked[agent.ID] = time.Now()
			o.mu.Unlock()
			return cached, nil
		}
		o.mu.Lock()
		delete(o.sandboxes, agent.ID)
		delete(o.sandboxChecked, agent.ID)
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
			o.sandboxChecked[agent.ID] = time.Now()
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
	o.sandboxChecked[agent.ID] = time.Now()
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
	o.clearTerminalState(agentID)
	o.cancelAgentRun(agentID)

	lock := o.agentLifecycleLock(agentID)
	lock.Lock()
	o.mu.Lock()
	sb := o.sandboxes[agentID]
	delete(o.sandboxes, agentID)
	delete(o.sandboxChecked, agentID)
	o.mu.Unlock()
	lock.Unlock()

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

func (o *Orchestrator) cancelAgentRun(agentID string) {
	o.mu.Lock()
	run := o.busyAgents[agentID]
	o.mu.Unlock()
	if run != nil {
		run.cancel()
	}
}

// CancelActiveMessage cancels the running message in a session, used for steering.
func (o *Orchestrator) CancelActiveMessage(sessionID string) (string, error) {
	o.mu.Lock()
	run := o.activeBySession[sessionID]
	o.mu.Unlock()
	if run == nil {
		return "", nil
	}

	now := time.Now().UTC()
	var events []model.Event
	updated, err := o.store.UpdateSession(sessionID, func(s *model.Session) error {
		idx := s.FindMessage(run.messageID)
		if idx < 0 {
			return store.ErrNotFound
		}
		m := &s.Messages[idx]
		if m.Status != model.MessageStatusRunning {
			return nil
		}
		m.Status = model.MessageStatusCancelled
		m.Error = "cancelled"
		m.FinishedAt = &now
		events = append(events, s.AppendEvent(model.Event{
			MessageID: m.ID,
			Type:      "status",
			Text:      "Turn cancelled",
			Timestamp: now,
		}))
		return nil
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return run.messageID, nil
		}
		return "", err
	}
	for _, ev := range events {
		o.broadcastSessionEvent(sessionID, ev)
	}
	o.BroadcastSession(updated)
	run.cancel()
	return run.messageID, nil
}

// CancelSession cancels the active and queued messages of a session.
func (o *Orchestrator) CancelSession(sessionID string) (model.Session, error) {
	if _, ok := o.store.GetSession(sessionID); !ok {
		return model.Session{}, store.ErrNotFound
	}
	o.mu.Lock()
	run := o.activeBySession[sessionID]
	o.mu.Unlock()

	now := time.Now().UTC()
	var events []model.Event
	updated, err := o.store.UpdateSession(sessionID, func(s *model.Session) error {
		cancelledAny := false
		for i := range s.Messages {
			m := &s.Messages[i]
			switch m.Status {
			case model.MessageStatusRunning:
				m.Status = model.MessageStatusCancelled
				m.Error = "cancelled"
				m.FinishedAt = &now
				events = append(events, s.AppendEvent(model.Event{
					MessageID: m.ID,
					Type:      "status",
					Text:      "Turn cancelled",
					Timestamp: now,
				}))
				cancelledAny = true
			case model.MessageStatusQueued:
				m.Status = model.MessageStatusCancelled
				m.Error = "cancelled"
				m.FinishedAt = &now
				events = append(events, s.AppendEvent(model.Event{
					MessageID: m.ID,
					Type:      "status",
					Text:      "Message cancelled before start",
					Timestamp: now,
				}))
				cancelledAny = true
			}
		}
		if !cancelledAny {
			return ErrSessionIdle
		}
		return nil
	})
	if err != nil {
		return model.Session{}, err
	}
	for _, ev := range events {
		o.broadcastSessionEvent(sessionID, ev)
	}
	o.BroadcastSession(updated)
	if run != nil {
		run.cancel()
	}
	return updated, nil
}

// DeleteSession cancels and deletes a session and its persisted history.
func (o *Orchestrator) DeleteSession(ctx context.Context, sessionID string) (bool, error) {
	if _, ok := o.store.GetSession(sessionID); !ok {
		return false, nil
	}
	o.mu.Lock()
	run := o.activeBySession[sessionID]
	o.mu.Unlock()
	if run != nil {
		run.cancel()
	}
	_, deleted, err := o.store.DeleteSession(sessionID)
	if err != nil {
		return false, err
	}
	if deleted {
		o.hub.Broadcast("session.deleted", map[string]any{"sessionId": sessionID})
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

const systemPromptPath = "/workspace/.a3s/system-prompt.md"

func (o *Orchestrator) prepareWorkspace(ctx context.Context, sb *opensandbox.Sandbox, agent model.Agent, sessionID string) (string, error) {
	sessionDir := path.Join("/workspace/.a3s/sessions", sessionID)
	if _, err := sb.RunCommand(ctx, "mkdir -p "+shellQuote(sessionDir)+" /workspace/.a3s/requests /root/.pi/agent", nil); err != nil {
		return "", fmt.Errorf("create workspace directories: %w", err)
	}
	systemPrompt := strings.TrimSpace(agent.SystemPrompt)
	if systemPrompt == "" {
		systemPrompt = "You are a helpful AI agent running inside an OpenSandbox container. Work in /workspace."
	}
	if err := sb.UploadFile(ctx, strings.NewReader(systemPrompt+"\n"), opensandbox.UploadFileOptions{
		FileName: "system-prompt.md",
		Metadata: opensandbox.FileMetadata{Path: systemPromptPath, Mode: 644},
	}); err != nil {
		return "", fmt.Errorf("upload system prompt: %w", err)
	}
	return sessionDir, nil
}

type runtimeAttachment struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType,omitempty"`
}

type runtimeRequest struct {
	ProtocolVersion  int                 `json:"protocolVersion"`
	SessionID        string              `json:"sessionId"`
	MessageID        string              `json:"messageId"`
	Message          string              `json:"message"`
	SessionTitle     string              `json:"sessionTitle,omitempty"`
	AgentID          string              `json:"agentId"`
	AgentName        string              `json:"agentName"`
	SystemPromptFile string              `json:"systemPromptFile"`
	SessionDir       string              `json:"sessionDir"`
	Cwd              string              `json:"cwd"`
	Attachments      []runtimeAttachment `json:"attachments,omitempty"`
}

func (o *Orchestrator) uploadRuntimeRequest(ctx context.Context, sb *opensandbox.Sandbox, agent model.Agent, session model.Session, message model.SessionMessage, sessionDir string) (string, error) {
	reqMessage := message.Prompt
	var attachments []runtimeAttachment
	if len(message.Attachments) > 0 {
		var note strings.Builder
		note.WriteString(reqMessage)
		note.WriteString("\n\nAttached files are available in the workspace:\n")
		for _, a := range message.Attachments {
			mime := a.MimeType
			if mime == "" {
				mime = "application/octet-stream"
			}
			fmt.Fprintf(&note, "- %s (%s, %d bytes): %s\n", a.Name, mime, a.Size, a.Path)
			attachments = append(attachments, runtimeAttachment{
				Name:     a.Name,
				Path:     a.Path,
				Size:     a.Size,
				MimeType: a.MimeType,
			})
		}
		reqMessage = note.String()
	}
	req := runtimeRequest{
		ProtocolVersion:  1,
		SessionID:        session.ID,
		MessageID:        message.ID,
		Message:          reqMessage,
		SessionTitle:     session.Title,
		AgentID:          agent.ID,
		AgentName:        agent.Name,
		SystemPromptFile: systemPromptPath,
		SessionDir:       sessionDir,
		Cwd:              "/workspace",
		Attachments:      attachments,
	}
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return "", err
	}
	dest := path.Join("/workspace/.a3s/requests", message.ID+".json")
	if err := sb.UploadFile(ctx, strings.NewReader(string(data)), opensandbox.UploadFileOptions{
		FileName: message.ID + ".json",
		Metadata: opensandbox.FileMetadata{Path: dest, Mode: 600},
	}); err != nil {
		return "", fmt.Errorf("upload runtime request: %w", err)
	}
	return dest, nil
}

func (o *Orchestrator) touchAgent(agentID string) {
	now := time.Now().UTC()
	updated, err := o.store.UpdateAgent(agentID, func(a *model.Agent) error {
		a.LastActiveAt = &now
		return nil
	})
	if err == nil {
		o.BroadcastAgent(updated)
	}
}

func (o *Orchestrator) finishMessage(sessionID, messageID, status, errText string, exitCode *int, usage model.Usage) bool {
	now := time.Now().UTC()
	changed := false
	updated, err := o.store.UpdateSession(sessionID, func(s *model.Session) error {
		idx := s.FindMessage(messageID)
		if idx < 0 {
			return store.ErrNotFound
		}
		m := &s.Messages[idx]
		if m.Status != model.MessageStatusRunning {
			return nil
		}
		m.Status = status
		m.Error = errText
		m.FinishedAt = &now
		m.ExitCode = exitCode
		if usage.TotalTokens != 0 || usage.Cost != 0 {
			m.Usage = usage
			addUsage(&s.Usage, usage)
		}
		changed = true
		return nil
	})
	if err != nil {
		return false
	}
	if !changed {
		return false
	}
	o.BroadcastSession(updated)
	// A runtime error event may already be in the transcript; avoid a duplicate
	// error card when it matches the final failure message.
	if status == model.MessageStatusFailed {
		for _, existing := range updated.Events {
			if existing.MessageID == messageID && existing.Type == "error" && (existing.Text == errText || strings.Contains(errText, existing.Text)) {
				return true
			}
		}
	}
	var ev model.Event
	ev.MessageID = messageID
	ev.ExitCode = exitCode
	switch status {
	case model.MessageStatusCompleted:
		ev.Type = "complete"
		ev.Text = "Turn completed"
	case model.MessageStatusFailed:
		ev.Type = "error"
		ev.Text = errText
	case model.MessageStatusCancelled:
		ev.Type = "status"
		ev.Text = "Turn cancelled"
	}
	o.appendSessionEvent(sessionID, ev)
	return true
}

func (o *Orchestrator) runMessage(ctx context.Context, sessionID, messageID string, agent model.Agent) {
	defer func() {
		o.releaseRun(makeRunKey(sessionID, messageID))
		o.Wake()
	}()

	session, ok := o.store.GetSessionMeta(sessionID)
	if !ok {
		return
	}
	idx := session.FindMessage(messageID)
	if idx < 0 {
		return
	}
	message := session.Messages[idx]

	o.appendSessionEvent(sessionID, model.Event{
		MessageID: messageID,
		Type:      "status",
		Text:      "Starting turn on " + agent.Name,
	})

	if ctx.Err() != nil {
		o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
		o.touchAgent(agent.ID)
		return
	}

	fail := func(msg string, exitCode *int) {
		o.finishMessage(sessionID, messageID, model.MessageStatusFailed, msg, exitCode, model.Usage{})
		o.touchAgent(agent.ID)
	}

	sb, err := o.EnsureSandbox(ctx, agent)
	if err != nil {
		if ctx.Err() != nil {
			o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
			o.touchAgent(agent.ID)
			return
		}
		fail("could not start agent sandbox: "+err.Error(), nil)
		return
	}
	if updated, err := o.store.UpdateSession(sessionID, func(s *model.Session) error {
		s.SandboxID = sb.ID()
		return nil
	}); err == nil {
		o.BroadcastSession(updated)
	}
	if ctx.Err() != nil {
		o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
		o.touchAgent(agent.ID)
		return
	}

	sessionDir, err := o.prepareWorkspace(ctx, sb, agent, sessionID)
	if err != nil {
		if ctx.Err() != nil {
			o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
			o.touchAgent(agent.ID)
			return
		}
		fail("could not prepare agent workspace: "+err.Error(), nil)
		return
	}
	if err := o.uploadMessageAttachments(ctx, sb, sessionID, messageID, message.Attachments); err != nil {
		if ctx.Err() != nil {
			o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
			o.touchAgent(agent.ID)
			return
		}
		fail("could not upload message attachments: "+err.Error(), nil)
		return
	}
	requestPath, err := o.uploadRuntimeRequest(ctx, sb, agent, session, message, sessionDir)
	if err != nil {
		if ctx.Err() != nil {
			o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, model.Usage{})
			o.touchAgent(agent.ID)
			return
		}
		fail("could not prepare agent request: "+err.Error(), nil)
		return
	}

	runtimeCmd := RuntimeCommand(agent)
	if len(runtimeCmd) == 0 || strings.TrimSpace(runtimeCmd[0]) == "" {
		fail("agent runtime command is empty", nil)
		return
	}
	runtimeCmd[0] = strings.TrimSpace(runtimeCmd[0])
	args := append(runtimeCmd, requestPath)

	envs := AgentBaseEnv(agent)
	envs["A3S_AGENT_ID"] = agent.ID
	envs["A3S_AGENT_NAME"] = agent.Name
	envs["A3S_SESSION_ID"] = session.ID
	envs["A3S_SESSION_TITLE"] = session.Title
	envs["A3S_MESSAGE_ID"] = message.ID
	envs["A3S_SESSION_DIR"] = sessionDir
	envs["A3S_SYSTEM_PROMPT_FILE"] = systemPromptPath
	envs["A3S_REQUEST_FILE"] = requestPath
	envs["A3S_WORKSPACE"] = "/workspace"
	envs["NO_COLOR"] = "1"

	st := &runtimeRunState{}
	var stderrTail strings.Builder
	var commandID string
	stdoutLines := &runtimeLineBuffer{}
	stderrLines := &runtimeLineBuffer{}

	handleStdoutLine := func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}
		var ev runtimeEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			o.appendSessionEvent(sessionID, model.Event{
				MessageID: messageID,
				Type:      "log",
				Text:      truncateString(line, 4000),
			})
			return
		}
		o.applyRuntimeEvent(sessionID, messageID, st, ev)
	}
	handleStderrLine := func(line string) {
		text := strings.TrimSpace(line)
		if text == "" {
			return
		}
		if strings.HasPrefix(text, "Warning: No project session found with id") {
			return
		}
		if stderrTail.Len() < 8000 {
			stderrTail.WriteString(text)
			stderrTail.WriteByte('\n')
		}
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "log",
			Text:      truncateString(text, 4000),
		})
	}
	handlers := &opensandbox.ExecutionHandlers{
		SkipAccumulation: true,
		OnInit: func(e opensandbox.ExecutionInit) error {
			commandID = e.ID
			return nil
		},
		OnStdout: func(m opensandbox.OutputMessage) error {
			stdoutLines.feed(m.Text, handleStdoutLine)
			return nil
		},
		OnStderr: func(m opensandbox.OutputMessage) error {
			stderrLines.feed(m.Text, handleStderrLine)
			return nil
		},
	}

	execResult, runErr := sb.RunCommandWithOpts(ctx, opensandbox.RunCommandRequest{
		Argv: args,
		Cwd:  "/workspace",
		Envs: envs,
	}, handlers)

	stdoutLines.flush(handleStdoutLine)
	stderrLines.flush(handleStderrLine)

	if ctx.Err() != nil {
		o.interruptCommand(sb, commandID)
		o.finishMessage(sessionID, messageID, model.MessageStatusCancelled, "cancelled", nil, st.usage)
		o.touchAgent(agent.ID)
		return
	}

	exitCode := 0
	if execResult != nil && execResult.ExitCode != nil {
		exitCode = *execResult.ExitCode
	}
	if execResult != nil && execResult.Error != nil && exitCode == 0 && execResult.Error.ExitCode != nil {
		exitCode = *execResult.Error.ExitCode
	}
	var failure string
	if runErr != nil {
		failure = runErr.Error()
	}
	if failure == "" && exitCode != 0 {
		failure = fmt.Sprintf("agent runtime exited with code %d", exitCode)
	}
	if failure == "" && st.hadError {
		failure = st.lastError
		exitCode = 1
	}
	if failure != "" && stderrTail.Len() > 0 {
		failure += ": " + truncateString(strings.TrimSpace(stderrTail.String()), 2000)
	}
	if failure == "" && execResult != nil && execResult.Error != nil {
		failure = execResult.Error.Name + ": " + execResult.Error.Value
	}

	if failure != "" {
		o.finishMessage(sessionID, messageID, model.MessageStatusFailed, failure, &exitCode, st.usage)
	} else {
		o.finishMessage(sessionID, messageID, model.MessageStatusCompleted, "", &exitCode, st.usage)
	}
	o.touchAgent(agent.ID)
}
