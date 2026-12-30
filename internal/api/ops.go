package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	opensandbox "github.com/alibaba/OpenSandbox/sdks/sandbox/go"

	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/model"
)

type execInput struct {
	Command        string   `json:"command"`
	Argv           []string `json:"argv"`
	Cwd            string   `json:"cwd"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
}

const maxExecOutputBytes = 256 * 1024

func appendLimited(b *strings.Builder, text string) {
	const marker = "\n...[output truncated]\n"
	if b.Len() >= maxExecOutputBytes {
		return
	}
	if b.Len()+len(text) > maxExecOutputBytes {
		remaining := maxExecOutputBytes - b.Len()
		if remaining > 0 {
			b.WriteString(text[:remaining])
		}
		if !strings.HasSuffix(b.String(), marker) {
			b.WriteString(marker)
		}
		return
	}
	b.WriteString(text)
}

func exitCodeFromExecution(exec *opensandbox.Execution, runErr error) (int, string) {
	exitCode := 0
	if exec != nil && exec.ExitCode != nil {
		exitCode = *exec.ExitCode
	}
	if exec != nil && exec.Error != nil && exitCode == 0 && exec.Error.ExitCode != nil {
		exitCode = *exec.Error.ExitCode
	}
	failure := ""
	if runErr != nil {
		failure = runErr.Error()
	}
	if failure == "" && exitCode != 0 {
		failure = fmt.Sprintf("command exited with code %d", exitCode)
	}
	if exec != nil && exec.Error != nil && failure == "" {
		failure = exec.Error.Name + ": " + exec.Error.Value
	}
	return exitCode, failure
}

func (s *Server) handleAgentExec(w http.ResponseWriter, r *http.Request) {
	if !s.acquireSandboxOp(r) {
		return
	}
	defer s.releaseSandboxOp()
	id := r.PathValue("id")
	agent, ok := s.store.GetAgent(id)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	var in execInput
	if !decodeJSON(w, r, &in) {
		return
	}
	command := strings.TrimSpace(in.Command)
	if command == "" && len(in.Argv) == 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "command or argv is required")
		return
	}
	if command != "" && len(in.Argv) > 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "provide only one of command or argv")
		return
	}
	timeoutSeconds := in.TimeoutSeconds
	if timeoutSeconds == 0 {
		timeoutSeconds = 30
	}
	if timeoutSeconds < 1 || timeoutSeconds > 300 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "timeoutSeconds must be between 1 and 300")
		return
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(r.Context(), timeout+10*time.Second)
	defer cancel()

	sb, err := s.orch.EnsureSandbox(ctx, agent)
	if err != nil {
		writeError(w, http.StatusBadGateway, "SANDBOX_UNAVAILABLE", err.Error())
		return
	}

	var stdout, stderr strings.Builder
	handlers := &opensandbox.ExecutionHandlers{
		SkipAccumulation: true,
		OnStdout: func(m opensandbox.OutputMessage) error {
			appendLimited(&stdout, m.Text)
			return nil
		},
		OnStderr: func(m opensandbox.OutputMessage) error {
			appendLimited(&stderr, m.Text)
			return nil
		},
	}
	cwd := strings.TrimSpace(in.Cwd)
	if cwd == "" {
		cwd = "/workspace"
	}
	req := opensandbox.RunCommandRequest{
		Cwd:     cwd,
		Timeout: timeout.Milliseconds(),
		Envs:    backend.AgentBaseEnv(agent),
	}
	if len(in.Argv) > 0 {
		req.Argv = in.Argv
	} else {
		req.Command = command
	}
	execResult, runErr := sb.RunCommandWithOpts(ctx, req, handlers)
	if ctx.Err() != nil {
		writeError(w, http.StatusGatewayTimeout, "EXEC_TIMEOUT", "command timed out or was cancelled")
		return
	}
	exitCode, failure := exitCodeFromExecution(execResult, runErr)
	if runErr != nil && execResult == nil && !errors.Is(runErr, opensandbox.ErrIncompleteCommand) {
		writeError(w, http.StatusBadGateway, "EXEC_FAILED", runErr.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stdout":   stdout.String(),
		"stderr":   stderr.String(),
		"exitCode": exitCode,
		"error":    failure,
	})
}

func (s *Server) handleAgentShell(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	agent, ok := s.store.GetAgent(id)
	if !ok {
		writeError(w, http.StatusNotFound, "AGENT_NOT_FOUND", "Agent not found")
		return
	}
	if agent.SandboxID == "" || agent.Status != model.AgentStatusRunning {
		writeError(w, http.StatusConflict, "AGENT_NOT_RUNNING", "Start the agent sandbox before opening a shell")
		return
	}
	container := "sandbox-" + agent.SandboxID
	argv := []string{"docker", "exec", "-it", container, "/bin/bash"}
	writeJSON(w, http.StatusOK, map[string]any{
		"agentId":   agent.ID,
		"sandboxId": agent.SandboxID,
		"container": container,
		"command":   strings.Join(argv, " "),
		"argv":      argv,
	})
}
