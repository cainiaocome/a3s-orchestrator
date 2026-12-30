# Runtime protocol (orchestrator side)

This document specifies how the orchestrator invokes and consumes an agent image's
runtime. For agent-author guidance and examples see the parent stack docs and the
`a3s-agent` repository's `docs/runtime-protocol.md`; the wire contract is identical.

## Runtime command resolution

- Agent field `runtime` is a `[]string` argv prefix (optional).
- `backend.RuntimeCommand(agent)` returns a copy of `agent.Runtime` when non-empty, else
  `[]string{DefaultRuntimeCommand}` where `DefaultRuntimeCommand = "/opt/a3s/agent/run"`.
- At execution, the first element is trimmed; if empty the run fails with
  `agent runtime command is empty`.
- The orchestrator appends the request file path as the final argument and runs with
  `Cwd: "/workspace"` and the run environment described below.

## Files created in the sandbox per run

Before invoking the runtime, `runMessage` ensures sandbox and calls
`prepareWorkspace` + `uploadRuntimeRequest`:

- Directories:
  - `/workspace/.a3s/sessions/<session-id>/`
  - `/workspace/.a3s/requests/`
  - `/root/.pi/agent/` (created for Pi-based agents; harmless for other runtimes)
- System prompt: `/workspace/.a3s/system-prompt.md` (mode `0644`), containing
  `strings.TrimSpace(agent.SystemPrompt)` or default:
  `You are a helpful AI agent running inside an OpenSandbox container. Work in /workspace.`
- Request: `/workspace/.a3s/requests/<message-id>.json` (mode `0600`) with JSON:

  ```json
  {
    "protocolVersion": 1,
    "sessionId": "ses_...",
    "messageId": "msg_...",
    "message": "trimmed user message",
    "sessionTitle": "current session title or empty",
    "agentId": "agt_...",
    "agentName": "Agent name",
    "systemPromptFile": "/workspace/.a3s/system-prompt.md",
    "sessionDir": "/workspace/.a3s/sessions/ses_...",
    "cwd": "/workspace"
  }
  ```

Agent `files` are uploaded once when the sandbox is created (`EnsureSandbox`), not per
run; system prompt and request files are overwritten/added per run.

## Environment at sandbox creation and run

Sandbox creation env (`AgentBaseEnv(agent)`):

```text
A3S_AGENT_ID=<agent id>
A3S_AGENT_NAME=<agent name>
A3S_WORKSPACE=/workspace
HOME=/root
<agent.Env...>            # applied after base names (may override at container env level)
```

Run command env is built from `AgentBaseEnv(agent)` then reserved keys are assigned,
so the runtime always sees the orchestrator-authoritative values for the current run:

```text
A3S_AGENT_ID=<agent id>
A3S_AGENT_NAME=<agent name>
A3S_SESSION_ID=<session id>
A3S_SESSION_TITLE=<session title>
A3S_MESSAGE_ID=<message id>
A3S_SESSION_DIR=/workspace/.a3s/sessions/<session-id>
A3S_SYSTEM_PROMPT_FILE=/workspace/.a3s/system-prompt.md
A3S_REQUEST_FILE=/workspace/.a3s/requests/<message-id>.json
A3S_WORKSPACE=/workspace
NO_COLOR=1
<agent.Env...>
```

`PI_SKIP_VERSION_CHECK` is no longer injected by the orchestrator; Adam's image sets it
itself.

## Stdout/stderr handling

- `sb.RunCommandWithOpts` is called with `SkipAccumulation: true` and streaming
  handlers; the orchestrator sets up `OnInit` to capture the exec command id for
  interruption.
- stdout chunks are fed to `runtimeLineBuffer`, which concatenates partial chunks and
  yields complete LF-delimited lines (trimming a trailing `\r`); blank lines are skipped.
  Remaining partial output is flushed after the command returns.
- Each stdout line is parsed as JSON into `runtimeEvent`. A line that is not valid JSON
  is persisted as a `log` event (truncated 4,000 bytes) and does not fail the run by
  itself.
- stderr chunks are line-buffered similarly. Each non-empty line is:
  - ignored if it starts with `Warning: No project session found with id` (benign Pi
    first-run warning from older CLI-based agents),
  - appended to a bounded tail buffer (first 8,000 bytes),
  - persisted as a `log` event (truncated 4,000 bytes).

## Normalized event schema consumed by the orchestrator

```go
type runtimeEvent struct {
    Type       string       `json:"type"`
    Kind       string       `json:"kind,omitempty"`
    Text       string       `json:"text,omitempty"`
    ToolName   string       `json:"toolName,omitempty"`
    ToolCallID string       `json:"toolCallId,omitempty"`
    Args       any          `json:"args,omitempty"`
    Result     any          `json:"result,omitempty"`
    IsError    bool         `json:"isError,omitempty"`
    DurationMs *int64       `json:"durationMs,omitempty"`
    Usage      *model.Usage `json:"usage,omitempty"`
}
```

`model.Usage` JSON: `input`, `output`, `cacheRead`, `cacheWrite`, `totalTokens`, `cost`.
Each event is applied via `applyRuntimeEvent(sessionID, messageID, st, ev)`:

| `type` | Persistence / broadcast | Notes |
| --- | --- | --- |
| `delta` | Broadcast `session.delta` `{sessionId,messageId,kind,text}` | Not persisted. `kind` defaults to `text`; empty text ignored. |
| `assistant` | `session.event` type `assistant`, `text` truncated 30,000 bytes | Updates `st.finalText` (full event text) used only internally. |
| `thinking` | `session.event` type `thinking`, trunc 12,000 bytes | Empty ignored. |
| `tool_start` | `session.event` type `tool_start` with `toolName`, `toolCallId`, `args` | `args` marshaled, truncated to 16,000 bytes string if too large, else decoded JSON. |
| `tool_result` | `session.event` type `tool_result` with `toolName`, `toolCallId`, `result` text, `isError`, `durationMs` | `result` extraction order: map `content` (text blocks), map `text`, map `output`, else JSON string; truncated 12,000 bytes. Missing duration becomes 0 pointer. |
| `status` | `session.event` type `status`, text trunc 4,000 | Empty ignored. |
| `log` | `session.event` type `log`, text trunc 4,000 | Empty ignored. |
| `error` | `session.event` type `error`, text trunc 8,000 | Empty becomes `agent runtime reported an error`. Sets `st.hadError=true`, `st.lastError`. |
| `usage` | Adds to `st.usage`; total derived from input/output/cache when totalTokens is 0 | Does not emit a transcript event. |
| unknown | Ignored | Allows forward-compatible metadata records. |

All persisted runtime events include `messageId` and go through
`store.AppendSessionEvent`, which assigns `seq` and timestamp and updates session
`updatedAt`/`lastActiveAt`; each triggers SSE `session.event` and `session.updated`.

## Exit, failure and usage finalization

After the command returns (and buffers flushed):

1. If the run context is cancelled (`ctx.Err() != nil`):
   - call `interruptCommand(sb, commandID)` (uses execd endpoint and
     `ExecdClient.InterruptCommand`),
   - `finishMessage(..., cancelled, "cancelled", nil, st.usage)`, which only transitions
     if the message is still running (if cancel/steer/cancel-session already marked it,
     no duplicate event is added),
   - touch agent last active, return.
2. Determine `exitCode`:
   - `Execution.ExitCode` if present,
   - else `Execution.Error.ExitCode` if exit code still 0.
3. Determine failure:
   - `runErr` text if non-nil;
   - else non-zero exit code → `agent runtime exited with code <N>`;
   - else `st.hadError` → `st.lastError` and force exit code to 1;
   - if failure and stderr tail non-empty, append `: <truncated stderr tail 2,000>`;
   - else `Execution.Error.Name + ": " + Value` if present.
4. Call `finishMessage(sessionID, messageID, status, error, &exitCode, st.usage)`:
   - inside `UpdateSession` callback: find message; if its status is not `running`, do
     nothing (`changed=false`, return); otherwise set status (`completed` or `failed`),
     `error`, `finishedAt=now`, `exitCode`, and if usage nonzero set message usage and
     `addUsage(&session.Usage, usage)`.
   - `UpdateSession` refreshes session status and saves, returns updated session.
   - if changed: broadcast `session.updated`; duplicate-error suppression: for failed
     status, if an existing `error` event for this message already matches the final
     failure text (exact or substring), do not append another error event; otherwise
     append `complete` (`Turn completed`) / `error` / `status` (`Turn cancelled`) event
     via `appendSessionEvent` (which broadcasts `session.event` + `session.updated`).
5. `touchAgent` updates `agent.LastActiveAt` and broadcasts `agent.updated`.
6. Deferred run cleanup releases in-memory run markers and calls `Wake()`.

Usage is cumulative per session: each message's final `usage` (if nonzero) is added once
to `session.usage`; per-message usage is stored on the message. Runtime `usage` events
are additive within a turn; runtimes should emit one usage record per turn.

## Cancellation and interruption

- Context cancellation comes from session cancel, steering cancellation, agent stop,
  session delete, agent delete, or orchestrator shutdown.
- Cancelling the Go context stops waiting on execd/RunCommand; the orchestrator then
  attempts `interruptCommand` via OpenSandbox execd's interrupt endpoint
  (`sb.GetEndpoint(ctx, opensandbox.DefaultExecdPort=44772)`, URL rewritten with the
  connection config, `ExecdClient.InterruptCommand`). Interrupt failures are ignored.
- `cancelActiveMessage` and `cancelSession` pre-mark messages cancelled and append their
  status events inline (broadcasting collected events after store update), then cancel
  the run context. When the run goroutine finishes it sees the message is no longer
  running and does not emit duplicate events.
- If runtime state is persisted under `A3S_SESSION_DIR` before interruption, the next
  message in the same session can continue from it. If sandbox itself is stopped/deleted
  or config changes recreate it, sandbox-local state is lost while orchestrator
  transcript remains.

## Error handling summary

- Missing image/empty runtime command/sandbox creation failure/workspace upload failure
  fail the message with a descriptive error event and status `failed`.
- Runtime non-zero exit or `error` event marks the message failed; exit code/error text
  are returned and persisted.
- Malformed stdout lines are logged, not fatal.
- A runtime that emits `error` but exits 0 is still treated as failed (`st.hadError`
  forces failure and exit code 1 if code was 0).
- If a runtime emits `error` and exits non-zero, final failure text comes from run error
  or exit code plus stderr tail; duplicate error event suppression preserves one error
  card when the runtime's error text matches the final failure.

## Testing the protocol

- `internal/backend/runtime_test.go` tests line buffering, result extraction,
  `applyRuntimeEvent` persistence/truncation/usage/error state, runtime command default
  and base env.
- API session tests simulate runs without sandbox/runtime.
- Live verification is done via the deployed stack: build/publish agent image, pull on
  Docker host, recreate agent sandbox, create session with a smoke prompt, inspect
  status/events/usage and send a follow-up to verify session persistence.
