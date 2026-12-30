# Orchestrator architecture

The orchestrator is a single Go binary with an embedded dependency-free web SPA. It
owns the orchestrator state file, schedules session message runs, talks to OpenSandbox,
consumes agent runtime JSONL events and broadcasts live updates over SSE.

## Process startup

`cmd/orchestrator/main.go`:

1. Configures UTC logging (`log.LstdFlags | log.LUTC`).
2. Loads configuration from the environment (`internal/config`).
3. Opens the JSON store (`internal/store`), migrating legacy state if needed.
4. Creates the SSE hub (`internal/hub`).
5. Creates the backend orchestrator (`internal/backend`) and starts it:
   - `MarkInterruptedSessions()` marks messages that were running as failed,
   - starts `schedulerLoop()` (wake channel + 2s ticker),
   - starts `reconcileSandboxes()` for agents marked running,
   - wakes the scheduler.
6. Creates the HTTP server (`internal/api`) with routes and logging middleware.
7. Listens on `ORCHESTRATOR_ADDR` (default `0.0.0.0:4321`), with `ReadHeaderTimeout`
   10s and `IdleTimeout` 120s.
8. On `SIGINT`/`SIGTERM`: `orch.Shutdown()` (cancels root context so active runs stop),
   then graceful `httpServer.Shutdown` with a 10s timeout.

## Package layout

| Package | Files | Responsibility |
| --- | --- | --- |
| `cmd/orchestrator` | `main.go` | Process entrypoint/wiring/signal handling. |
| `internal/config` | `config.go` | Environment configuration loader. |
| `internal/model` | `model.go` | Domain types: Agent, Session, SessionMessage, Event, Usage, masking/copy helpers, ID generation and session status derivation. |
| `internal/store` | `store.go` | JSON file persistence with RWMutex, atomic writes, session/agent CRUD, queued message listing, legacy migration and interrupted-session recovery. |
| `internal/hub` | `hub.go` | In-process SSE fanout with bounded per-client channels (128 messages; drops oldest on slow client). |
| `internal/backend` | `orchestrator.go` | Scheduler, active run tracking, sandbox ensure/stop, cancellation/steering, workspace/runtime request prep, message execution and persistence. |
| | `sandbox.go` | Sandbox agent file validation/upload, runtime command default, base env, platform/config diff helpers. |
| | `runtime.go` | Runtime JSONL event types/parsing helpers and event-to-store application. |
| `internal/api` | `server.go` | Router, auth, middleware, health, overview, SSE, JSON/error helpers. |
| | `agents.go` | Agent CRUD/config patch/start/stop/delete and cascade to sessions. |
| | `sessions.go` | Session CRUD, message send/steer, cancel/delete, events. |
| | `ops.go` | One-shot `exec` endpoint and container shell discovery. |
| | `web.go` | Embedded asset serving and SPA fallback routing. |
| `ui` | `embed.go`, `public/`, `tests/` | `go:embed public` assets and Playwright UI tests/tooling (Node tooling isolated under `ui/`). |

Dependency direction: `api` → `backend`/`store`/`hub`/`model`/`config`; `backend` →
`store`/`hub`/`model`/`config`; `store` → `model`; `model` has no internal deps.

## Configuration

`internal/config.LoadConfig` reads:

| Env var | Default | Notes |
| --- | --- | --- |
| `ORCHESTRATOR_ADDR` | `0.0.0.0:4321` | HTTP listen address. |
| `ORCHESTRATOR_STATE_PATH` | `/data/state.json` | Store file path. |
| `ORCHESTRATOR_API_KEY` | empty | API auth key; empty disables auth. |
| `OPEN_SANDBOX_DOMAIN` | `opensandbox-server:8080` | OpenSandbox endpoint. |
| `OPEN_SANDBOX_PROTOCOL` | `http` | OpenSandbox protocol. |
| `OPEN_SANDBOX_API_KEY` | empty | OpenSandbox client key. |
| `ORCHESTRATOR_SANDBOX_ENDPOINT_HOST` | `host.docker.internal` | Rewrites `host.docker.internal` in sandbox endpoints returned by the SDK. |
| `ORCHESTRATOR_MAX_PARALLEL` | `4` | Positive integer concurrency cap across all runs; invalid/non-positive values keep 4. |

`connectionConfig()` builds the OpenSandbox Go SDK `ConnectionConfig` with
`RequestTimeout: 30s` and `EndpointHostRewrite` mapping `host.docker.internal` to
`ORCHESTRATOR_SANDBOX_ENDPOINT_HOST` when configured.

## Backend state and concurrency

`backend.Orchestrator` fields:

- `cfg`, `store`, `hub`
- `rootCtx` / `rootCancel` — lifecycle cancellation
- `lifecycleMu` — serializes `EnsureSandbox`/`StopAgent` sandbox lifecycle
- `mu` — protects in-memory run maps:
  - `sandboxes map[agentID]*opensandbox.Sandbox` — cached connected sandboxes
  - `running map[runKey]*activeRun` — active runs (`runKey = sessionID + ":" + messageID`)
  - `activeBySession map[sessionID]*activeRun` — at most one active run per session
  - `busyAgents map[agentID]*activeRun` — at most one active run per agent
- `wake chan struct{}` — coalesced scheduler wake signal (capacity 1)

`activeRun` holds `key`, `sessionID`, `messageID`, `agentID`, `cancel` function. A run is
reserved in all three maps before marking the message running and starting the
goroutine; `releaseRun` cancels the context and removes matching entries from all maps.

There is no database or external queue: scheduling state is derived from
`store.ListQueuedMessages()` (queued session messages ordered by creation time) plus
in-memory run maps.

## Scheduling algorithm

```text
dispatch loop:
  while root not cancelled and len(running) < MaxParallel:
    queued = store.ListQueuedMessages()   # oldest first, only queued messages
    for each pending in queued:
      agent = store.GetAgent(pending.AgentID)
      if agent missing:
        failQueuedMessage("assigned agent no longer exists")
        continue
      lock mu:
        if agent has busyAgents[agentID]: skip
        if session has activeBySession[sessionID]: skip
        if key already in running: skip
        if len(running) >= MaxParallel: return
        create cancellable ctx; insert activeRun into running/activeBySession/busyAgents
      mark message running (StartedAt=now) in store via UpdateSession
        if no longer queued / missing: releaseRun and continue
      broadcast session.updated
      go runMessage(ctx, sessionID, messageID, agent)
      break to outer loop (re-evaluate cap)
    if no message started: return
```

- `wake` is triggered on session create, message add, cancel/delete and run completion.
- A 2s ticker calls `dispatch` as a fallback.
- `failQueuedMessage` marks a queued message failed with error text and appends an error
  event when the assigned agent disappeared.

## Sandbox lifecycle

### EnsureSandbox

`EnsureSandbox(ctx, agent)` serialized by `lifecycleMu`:

1. If a cached sandbox exists and agent has a sandbox id, ping with 5s timeout; on
   success return it. On ping failure evict cache and clear `agent.SandboxID`.
2. If agent has a sandbox id (not cached), try `opensandbox.ConnectSandbox` with 10s
   timeout; cache and return on success; otherwise clear id and continue.
3. Update agent status to `starting`, clear `lastError`, broadcast `agent.updated`.
4. Require non-empty image; on missing/empty image set status `error` with
   `lastError`, broadcast, return error.
5. Create sandbox via `opensandbox.CreateSandbox` with:
   - `Image: agent.Image`
   - `Entrypoint: agent.Entrypoint`
   - `ResourceLimits` / `ResourceRequests` from non-empty maps
   - `Env: AgentBaseEnv(agent)` (`A3S_AGENT_ID`, `A3S_AGENT_NAME`, `A3S_WORKSPACE`,
     `HOME=/root`, plus agent env)
   - `Metadata`: agent metadata with `a3s.agent.id` and `a3s.agent.name` added
   - `Extensions`, `Platform`
   - `ManualCleanup: true`, `ReadyTimeout: 120s`, `HealthCheckInterval: 500ms`
   - create context timeout 180s.
   On error: status `error`, `lastError`, `sandboxId` empty, broadcast, return.
6. Upload agent `files` with a 60s timeout (`uploadAgentFiles`); create parent dirs with
   `mkdir -p`, upload files with mode/owner/group. On error: kill sandbox, set error
   status, broadcast, return error.
7. Cache sandbox, update agent `status=running`, `sandboxId=sb.ID()`, clear
   `lastError`, broadcast `agent.updated`.

### StopAgent

- Cancels the active run for that agent (`cancelAgentRun`), if any.
- Removes cached sandbox under lifecycle lock.
- If sandbox id exists but not cached, tries connecting (10s) to kill it.
- Kills sandbox (20s context); logs kill failures.
- Updates agent to `stopped`, clears `sandboxId`/`lastError`, broadcasts. Active message
  run observes context cancellation and finishes cancelled.

### Config change detection

`SandboxConfigChanged(old, updated)` compares:

- `Image`, `Entrypoint`, `Env`, `Files`, `ResourceLimits`, `ResourceRequests`,
  `Metadata`, `Extensions`, `Platform`.

It intentionally excludes `SystemPrompt` and `Runtime` (hot-applied to later turns) and
descriptive fields. `PATCH/PUT /agents/{id}` stops the existing sandbox when this returns
true and the agent has a sandbox id, so the next run recreates it with new config.

### Startup reconciliation

`reconcileSandboxes` iterates agents with `sandboxId != ""` and `status == running` and
connects (8s timeout) in goroutines. If connection fails, it clears `sandboxId`, sets
status `stopped` (only if the stored id still matches) and broadcasts. Successful
connections repopulate the sandbox cache.

## Message execution pipeline (`runMessage`)

1. Load current session/message; if missing return.
2. Append status event `Starting turn on <AgentName>`.
3. If context already cancelled → finish cancelled and touch agent.
4. `EnsureSandbox(ctx, agent)`; failure (unless context cancelled) fails message with
   `could not start agent sandbox: <err>`.
5. Update session `sandboxId` to the sandbox id, broadcast `session.updated`.
6. `prepareWorkspace(ctx, sb, agent, sessionID)`:
   - `mkdir -p /workspace/.a3s/sessions/<sessionID> /workspace/.a3s/requests /root/.pi/agent`
   - upload `/workspace/.a3s/system-prompt.md` (mode 0644) containing
     `agent.SystemPrompt` trimmed, or default:
     `You are a helpful AI agent running inside an OpenSandbox container. Work in /workspace.`
   - returns session dir path.
7. `uploadRuntimeRequest(...)`: marshal `runtimeRequest` (protocolVersion 1, ids, message,
   title, agent info, system prompt path, session dir, cwd `/workspace`) and upload to
   `/workspace/.a3s/requests/<messageID>.json` (mode 0600).
8. Resolve runtime command via `RuntimeCommand(agent)`:
   `agent.Runtime` if non-empty, else `["/opt/a3s/agent/run"]`. Trim executable; error if
   empty. Append request file path as final argument.
9. Build env from `AgentBaseEnv(agent)`, then set reserved run vars (`A3S_AGENT_ID`,
   `A3S_AGENT_NAME`, `A3S_SESSION_ID`, `A3S_SESSION_TITLE`, `A3S_MESSAGE_ID`,
   `A3S_SESSION_DIR`, `A3S_SYSTEM_PROMPT_FILE`, `A3S_REQUEST_FILE`,
   `A3S_WORKSPACE=/workspace`) and `NO_COLOR=1`.
10. Execute via `sb.RunCommandWithOpts(ctx, RunCommandRequest{Argv: args, Cwd: "/workspace", Envs: envs}, handlers)`:
    - `SkipAccumulation: true`
    - `OnInit` records execution command id (for interrupt)
    - `OnStdout` feeds `runtimeLineBuffer` (buffers partial lines, splits LF, trims CR)
      and parses each line as `runtimeEvent`; malformed JSON becomes a `log` event
    - `OnStderr` line-buffers, skips the benign prefix `Warning: No project session
      found with id`, appends lines to a bounded stderr tail (8,000 bytes) and persists
      each line as a `log` event
11. Flush partial stdout/stderr lines.
12. If context cancelled: call `interruptCommand` (execd client `InterruptCommand` via
    sandbox execd endpoint), finish message cancelled with partial usage, touch agent.
13. Determine exit code (from `Execution.ExitCode` or `Execution.Error.ExitCode`), failure
    text from run error, non-zero code, runtime `error` event (`st.hadError`), stderr
    tail, or exec error.
14. Finish message:
    - failed: `finishMessage(...failed, failure, &exitCode, st.usage)`
    - success: `finishMessage(...completed, "", &exitCode, st.usage)`
    - `finishMessage` only updates if the message is still `running`; sets status,
      error, finishedAt, exitCode, per-message usage and adds usage to session totals;
      broadcasts session; appends `complete`/`error`/`status` event unless a matching
      runtime error event already exists; appends event via `AppendSessionEvent` which
      also broadcasts `session.event` + `session.updated`.
15. `touchAgent` updates `agent.LastActiveAt` and broadcasts `agent.updated`.
16. Deferred `releaseRun` clears in-memory run markers and calls `Wake()`.

### Runtime event parsing

`internal/backend/runtime.go` maps normalized runtime events:

| Runtime `type` | Action |
| --- | --- |
| `delta` | Broadcast `session.delta` (`sessionId`, `messageId`, `kind` default `text`, `text`); not persisted. |
| `assistant` | Persist `assistant` event, truncate 30,000 bytes, update `st.finalText`. |
| `thinking` | Persist `thinking` event, truncate 12,000 bytes. |
| `tool_start` | Persist `tool_start` with cleaned/truncated (16,000 bytes) `args`. |
| `tool_result` | Persist `tool_result` with extracted text result (12,000 bytes), `isError`, `durationMs` (defaults to 0). |
| `status` | Persist `status` text (4,000 bytes). |
| `log` | Persist `log` text (4,000 bytes). |
| `error` | Persist `error` text (8,000 bytes), mark run error state to fail turn. |
| `usage` | Add `model.Usage` fields to run usage (if `totalTokens` 0 derives from input/output/cache). |
| unknown | Ignored (forward-compatible metadata). |

All persisted runtime events include `messageId`; `AppendSessionEvent` assigns `seq` and
timestamp (now UTC if absent) and updates session `updatedAt`/`lastActiveAt`.

## Session cancellation and steering

- `ActiveMessageID(sessionID)` returns active run message id, or `""`.
- `CancelActiveMessage(sessionID)`:
  - finds active run for session; if none returns `"", nil`
  - inside `UpdateSession`: if message is running, marks it cancelled (`error:
    "cancelled"`, `finishedAt`), appends status event `Turn cancelled`
  - broadcasts event + session, cancels run context, returns cancelled message id
  - API uses returned id as `steerOf` for the new message.
- `CancelSession(sessionID)`:
  - requires existing session; returns `store.ErrNotFound` if missing
  - cancels all running and queued messages, appending `Turn cancelled` for running and
    `Message cancelled before start` for queued, sets error `cancelled`, finishedAt
  - if no running/queued messages returns `ErrSessionIdle` (API maps to 400
    `CANCEL_FAILED` "session is idle")
  - broadcasts events + updated session, cancels active run context.
- `DeleteSession(ctx, sessionID)` cancels active run, deletes from store, broadcasts
  `session.deleted`, wakes scheduler.
- `finishMessage` sees externally cancelled messages as not running and does not
  overwrite or append duplicate events; usage from cancelled runtime runs may be lost if
  the process was interrupted before emitting a final `usage` event.

## State store schema

`internal/model.State` (JSON):

```json
{
  "version": 2,
  "agents": [ /* *Agent */ ],
  "sessions": [ /* *Session */ ]
}
```

Store behavior:

- `NewStore(path)`:
  - creates parent dir `0700`
  - loads existing JSON if non-empty; unmarshal errors fail startup
  - sets `Version = 2`, initializes `agents`/`sessions` to empty slices if nil
  - writes normalized state immediately via `saveLocked` (legacy `tasks` field is
    ignored by unmarshal and dropped on next write)
- `saveLocked`: `json.MarshalIndent` → `os.CreateTemp` in state dir → chmod `0600` →
  write → `Sync` → close → rename over path.
- Locking: `sync.RWMutex` around all store operations; callbacks run under the write lock
  (must not call back into store or block).
- Agent methods: `ListAgents` (sorted createdAt asc), `GetAgent`, `AddAgent`,
  `UpdateAgent`, `DeleteAgent`.
- Session methods: `ListSessions(agentID, status)` (summaries sorted updatedAt desc),
  `GetSession` (deep clone), `AddSession`, `UpdateSession` (callback; always
  `RefreshStatus` + `UpdatedAt=now`), `AppendSessionEvent`, `DeleteSession`,
  `DeleteSessionsForAgent`, `ListQueuedMessages`, `MarkInterruptedSessions`.
- `UpdateSession` refreshes derived session status after the callback and saves;
  callbacks that return an error abort without saving.
- `MarkInterruptedSessions`: marks running messages failed with
  `interrupted by orchestrator restart`, `finishedAt=now`, `exitCode=nil`, appends an
  error event per message, refreshes session status/updatedAt, saves once if changed.
  Queued messages are untouched.

## SSE hub and stream

`internal/hub`:

- maps subscriber channels (buffer 128) under mutex
- `Broadcast(eventType, data)` marshals `{"type":...,"data":...}` and sends to all;
  if a client buffer is full it drops the oldest queued message and retries, so slow
  browsers never block backend execution
- `Unsubscribe` closes the channel; `handleEvents` exits when channel closes.

Backend broadcast helpers:

- `BroadcastAgent(a)` → `agent.updated` with `a.View()` (masked env)
- `BroadcastSession(s)` → `session.updated` with `s.Summary()`
- `appendSessionEvent` → `session.event` `{sessionId,event}` + `session.updated`
- inline cancel events use `broadcastSessionEvent` directly and then broadcast updated
  session once.

## Testing seams

- API tests construct a real `store.Store` temp file, `hub.Hub`, `backend.Orchestrator`
  and `api.Server` over `httptest.NewServer(server.Handler())`.
- No live OpenSandbox: tests mutate store directly (`UpdateAgent` to mark running/sandbox
  id, `UpdateSession` to mark messages running/cancelled) and use
  `orch.SetActiveRun`/`ClearActiveRun` to simulate an active run for steering tests.
- `backend` tests call `applyRuntimeEvent` directly against a temp store/session and
  test line buffering, result extraction and base env/runtime command helpers.
- `store` tests verify legacy version 1 migration and interrupted-session recovery.
- UI Playwright tests run against a static server and intercept all `/api/v1/**` calls;
  they do not start the Go binary or OpenSandbox.
