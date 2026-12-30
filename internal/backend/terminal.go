package backend

import (
	"context"
	"errors"
	"strings"
	"time"

	opensandbox "github.com/alibaba/OpenSandbox/sdks/sandbox/go"

	"a3s/orchestrator/internal/model"
)

// ErrTerminalBusy is returned when a terminal already has a command running.
var ErrTerminalBusy = errors.New("terminal is busy")

func terminalKey(agentID, terminalID string) string {
	return agentID + ":" + terminalID
}

func (o *Orchestrator) clearTerminalState(agentID string) {
	prefix := agentID + ":"
	o.terminalMu.Lock()
	var cancels []context.CancelFunc
	for key, cancel := range o.terminalCancel {
		if strings.HasPrefix(key, prefix) {
			cancels = append(cancels, cancel)
		}
	}
	for key := range o.terminalSessions {
		if strings.HasPrefix(key, prefix) {
			delete(o.terminalSessions, key)
		}
	}
	for key := range o.terminalRunning {
		if strings.HasPrefix(key, prefix) {
			delete(o.terminalRunning, key)
		}
	}
	for key := range o.terminalCancel {
		if strings.HasPrefix(key, prefix) {
			delete(o.terminalCancel, key)
		}
	}
	o.terminalMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func (o *Orchestrator) ensureTerminalSession(ctx context.Context, sb *opensandbox.Sandbox, key string) (string, error) {
	o.terminalMu.Lock()
	sessionID := o.terminalSessions[key]
	o.terminalMu.Unlock()
	if sessionID != "" {
		return sessionID, nil
	}
	session, err := sb.CreateSession(ctx)
	if err != nil {
		return "", err
	}
	sessionID = session.ID
	if sessionID == "" {
		return "", errors.New("execd returned an empty session id")
	}
	// Start terminal sessions in the workspace. Ignore the result; the prompt
	// will show an explicit error if the session cannot be used.
	_, _ = sb.RunInSession(ctx, sessionID, opensandbox.RunInSessionRequest{Command: "cd /workspace"}, nil)
	o.terminalMu.Lock()
	o.terminalSessions[key] = sessionID
	o.terminalMu.Unlock()
	return sessionID, nil
}

func (o *Orchestrator) forgetTerminalSession(key string) {
	o.terminalMu.Lock()
	delete(o.terminalSessions, key)
	o.terminalMu.Unlock()
}

func terminalResult(exec *opensandbox.Execution, runErr error, ctx context.Context) (int, string) {
	exitCode := 0
	if exec != nil && exec.ExitCode != nil {
		exitCode = *exec.ExitCode
	}
	if exec != nil && exec.Error != nil && exitCode == 0 && exec.Error.ExitCode != nil {
		exitCode = *exec.Error.ExitCode
	}
	if ctx.Err() == context.DeadlineExceeded {
		return exitCode, "command timed out"
	}
	if ctx.Err() == context.Canceled {
		return exitCode, "command cancelled"
	}
	if runErr != nil && !errors.Is(runErr, opensandbox.ErrIncompleteCommand) {
		return exitCode, runErr.Error()
	}
	if exitCode != 0 {
		return exitCode, ""
	}
	if exec != nil && exec.Error != nil {
		return exitCode, exec.Error.Name + ": " + exec.Error.Value
	}
	return exitCode, ""
}

// StartTerminalCommand runs one shell command in a persistent bash session
// for the agent/terminal and streams output over SSE. It returns immediately
// after reserving the terminal slot.
func (o *Orchestrator) StartTerminalCommand(agent model.Agent, sb *opensandbox.Sandbox, terminalID, command string, timeout time.Duration) error {
	if sb == nil {
		return errors.New("sandbox is not connected")
	}
	key := terminalKey(agent.ID, terminalID)
	o.terminalMu.Lock()
	if o.terminalRunning[key] {
		o.terminalMu.Unlock()
		return ErrTerminalBusy
	}
	ctx, cancel := context.WithTimeout(o.rootCtx, timeout)
	o.terminalRunning[key] = true
	o.terminalCancel[key] = cancel
	o.terminalMu.Unlock()

	go func() {
		defer func() {
			cancel()
			o.terminalMu.Lock()
			delete(o.terminalRunning, key)
			delete(o.terminalCancel, key)
			o.terminalMu.Unlock()
		}()

		finish := func(exitCode int, failure string) {
			payload := map[string]any{
				"agentId":    agent.ID,
				"terminalId": terminalID,
				"exitCode":   exitCode,
			}
			if failure != "" {
				payload["error"] = failure
			}
			o.hub.Broadcast("terminal.completed", payload)
		}

		handlers := &opensandbox.ExecutionHandlers{
			SkipAccumulation: true,
			OnStdout: func(m opensandbox.OutputMessage) error {
				if m.Text != "" {
					o.hub.Broadcast("terminal.output", map[string]any{
						"agentId":    agent.ID,
						"terminalId": terminalID,
						"stream":     "stdout",
						"text":       m.Text,
					})
				}
				return nil
			},
			OnStderr: func(m opensandbox.OutputMessage) error {
				if m.Text != "" {
					o.hub.Broadcast("terminal.output", map[string]any{
						"agentId":    agent.ID,
						"terminalId": terminalID,
						"stream":     "stderr",
						"text":       m.Text,
					})
				}
				return nil
			},
		}

		sessionID, err := o.ensureTerminalSession(ctx, sb, key)
		if err != nil {
			finish(1, "could not create terminal session: "+err.Error())
			return
		}
		req := opensandbox.RunInSessionRequest{
			Command: command,
			Timeout: timeout.Milliseconds(),
		}
		exec, runErr := sb.RunInSession(ctx, sessionID, req, handlers)
		if runErr != nil && ctx.Err() == nil && !errors.Is(runErr, opensandbox.ErrIncompleteCommand) {
			// The execd session may have been lost (for example after a
			// sandbox reconnect); retry once with a fresh bash session.
			o.forgetTerminalSession(key)
			sessionID, err = o.ensureTerminalSession(ctx, sb, key)
			if err == nil {
				exec, runErr = sb.RunInSession(ctx, sessionID, req, handlers)
			}
		}
		exitCode, failure := terminalResult(exec, runErr, ctx)
		finish(exitCode, failure)
	}()
	return nil
}
