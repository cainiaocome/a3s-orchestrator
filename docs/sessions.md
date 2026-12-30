# Sessions and messages

The orchestrator's interaction model is a **session**: a persistent conversation with one
agent. There is no task entity. This document describes session and message lifecycle,
steering/cancellation, event transcripts and scheduling behavior in detail.

## Session model

```go
type Session struct {
    ID           string           // ses_...
    Title        string
    AgentID      string
    AgentName    string
    Status       string           // idle | queued | running | error
    CreatedAt    time.Time
    UpdatedAt    time.Time
    LastActiveAt *time.Time
    LastError    string
    SandboxID    string
    Usage        Usage            // cumulative across all messages
    Messages     []SessionMessage
    Events       []Event
}
```

### Creating a session

- `POST /api/v1/sessions` requires an existing `agentId`; `title` and opening `message`
  are optional. `POST /api/v1/agents/{id}/sessions` fixes the agent id from the path.
- With no opening message: session is `idle` with empty messages/events.
- With an opening message: a `user` event and a queued message are created, title is
  derived from the first line if unspecified (trimmed, max 80 chars with `...`),
  session status becomes `queued`, and the scheduler is woken.
- A session has its own runtime state directory:
  `/workspace/.a3s/sessions/<session-id>`. Multiple sessions can target the same agent;
  each keeps independent conversation context in the runtime (for Adam, a separate
  persisted Pi session file pointer inside that directory).

### Session status derivation

`Session.RefreshStatus()` runs after store mutations:

1. any message `running` → `running`
2. else any message `queued` → `queued`
3. else last message `failed` → `error` and `LastError = last.Error`
4. else `idle` and `LastError = ""`

`LastError` therefore represents the current error state (last message failed), not a
permanent history; past errors remain in the transcript as `error` events and in each
message's `error` field.

### Session summary

List/overview/SSE use `SessionSummary` with `id`, `title`, `agentId`, `agentName`,
`status`, timestamps, `lastError`, cumulative `usage`, `messageCount` and `eventCount`.
`GET /api/v1/sessions` sorts summaries by `updatedAt` descending. `updatedAt` changes on
message adds, events, runtime updates, title patches and run completion.

## Message model

```go
type SessionMessage struct {
    ID         string     // msg_...
    Prompt     string
    Status     string     // queued | running | completed | failed | cancelled
    SteerOf    string     // id of the message this steer cancelled, if any
    CreatedAt  time.Time
    StartedAt  *time.Time
    FinishedAt *time.Time
    ExitCode   *int
    Error      string
    Usage      Usage      // usage for this turn
}
```

Message lifecycle:

```text
queued ──(scheduler picks)──► running ──(runtime ok)──────► completed
  │                              ├──(runtime failure)─────► failed
  │                              └──(cancel/steer/stop)────► cancelled
  ├──(session cancel)──────────► cancelled
  └──(agent missing)───────────► failed
```

- A session can have multiple queued messages; they are considered globally oldest
  first by the scheduler.
- A session has at most one active running message (enforced by `activeBySession`).
- An agent has at most one active running message across all its sessions (enforced by
  `busyAgents`); other sessions of the same agent wait in queue.
- On orchestrator restart, running messages become `failed` with error
  `interrupted by orchestrator restart` and an error event; queued messages remain
  queued and resume. See `MarkInterruptedSessions`.

## Sending messages and modes

`POST /api/v1/sessions/{id}/messages` with `{"message": "...", "mode": "auto"}`.

| Mode | Behavior |
| --- | --- |
| `auto` (default) | If this session currently has an active running message, cancel it and queue the new message with `steerOf = <cancelled message id>`. Otherwise add a queued message without interrupting anything else. |
| `queue` | Add a queued message; do not interrupt. |
| `follow_up` | Same as `queue` (accepted for Pi terminology compatibility). |
| `steer` | If this session has an active running message, cancel it and queue the new message with `steerOf`. If idle, just queue the message. |

Important details:

- `auto`/`steer` only look at the active run for **this session** (`ActiveMessageID`).
  They never cancel a message running in a different session of the same agent; the new
  message simply queues behind that agent's busy run.
- Cancelling the active message during steering:
  - marks the running message `cancelled`, sets `Error="cancelled"`, `FinishedAt=now`,
  - appends a status event `Turn cancelled` linked to that message id,
  - broadcasts the event and updated session,
  - cancels the run context (interrupting the runtime command),
  - returns the cancelled message id to attach to the new message's `steerOf`.
- If the active message completes between the active check and cancellation, the
  cancellation callback finds it no longer running and leaves it alone; `steerOf` may
  still reference that message id while its status is completed (safe audit link).
- Each new message appends a `user` event with the message text and `messageId`.
- If the session title is empty, the new message's first line becomes the title.

### Steering semantics

Steering is **interrupt-and-resume at turn boundaries**:

1. The current runtime process is cancelled; the orchestrator marks the message
   cancelled and records `Turn cancelled`.
2. The new message is queued; when the run slot and agent are released, the scheduler
   picks it and starts a **new** runtime process in the same sandbox.
3. The runtime receives the same `A3S_SESSION_DIR` and session id, so it can reopen the
   persisted conversation state (Adam reopens its Pi session file pointer).
4. This preserves conversation context but is not mid-token injection into an in-flight
   model request.

Partial events already persisted before cancellation remain in the transcript; the
runtime may not emit final usage for an interrupted turn. State written by the runtime
before cancellation remains in the session directory.

### Cancelling a session

`POST /api/v1/sessions/{id}/cancel`:

- Marks every running message cancelled with `Error="cancelled"`, `FinishedAt=now`, and
  appends `Turn cancelled` status event.
- Marks every queued message cancelled with `Error="cancelled"`, `FinishedAt=now`, and
  appends `Message cancelled before start` status event.
- Cancels the active run context, broadcasts events + updated session; session status is
  derived (normally `idle`; if last message failed previously? cancelled messages are not
  failed, so `idle`).
- If there are no running/queued messages, returns `400 CANCEL_FAILED` `session is idle`
  and does not modify the session.
- The session and transcript remain; you can send new messages later.

### Deleting a session / deleting an agent

- `DELETE /api/v1/sessions/{id}` cancels the active run, removes the session from state,
  and broadcasts `session.deleted`. Sandbox files under the session directory are not
  actively removed from a running sandbox.
- `DELETE /api/v1/agents/{id}` stops the agent sandbox, cancels active run, deletes all
  sessions of that agent from state (broadcasting `session.deleted` for each), then
  deletes the agent (`agent.deleted`).

## Transcript events

Every session has an append-only `events` slice. `seq` is 1-based; each event carries
`messageId` (or is omitted if created outside a message, though all current events are
message-linked). Timestamp defaults to now UTC if unset.

| `type` | Created by | Fields / meaning |
| --- | --- | --- |
| `user` | Session `AddMessage` | `text` = trimmed prompt; one per user message. |
| `assistant` | Runtime `assistant` event | `text` truncated to 30,000 bytes. |
| `thinking` | Runtime `thinking` event | `text` truncated to 12,000 bytes. |
| `tool_start` | Runtime `tool_start` | `toolName`, `toolCallId`, `args` (JSON cleaned/truncated 16,000 bytes). |
| `tool_result` | Runtime `tool_result` | `toolName`, `toolCallId`, `result` text (≤12,000 bytes), `isError`, `durationMs`. |
| `status` | Orchestrator or runtime | `text`: `Starting turn on <agent>`, `Turn cancelled`, `Message cancelled before start`, runtime retries/compaction status. |
| `log` | Runtime stderr / malformed stdout / `log` event | `text` ≤4,000 bytes. Benign Pi warning prefix is filtered. |
| `error` | Runtime error event or orchestrator failure/cancel | `text` error message (≤8,000 bytes), optional `exitCode`. |
| `complete` | Orchestrator on successful finish | `text = "Turn completed"`, optional `exitCode`. |

`Event` JSON fields: `seq`, `messageId`, `type`, `timestamp`, `text`, `toolName`,
`toolCallId`, `args`, `result`, `isError`, `durationMs`, `exitCode` (empty fields
omitted except `seq`/`type`/`timestamp` etc.).

### Orchestrator-added events sequence for a typical turn

1. `user` — appended when message is added.
2. `status` — `Starting turn on <agentName>` when run starts.
3. runtime events in arrival order (`thinking`, `assistant`, `tool_start`/`tool_result`,
   `status`, `log`).
4. On success: `complete` (`Turn completed`, exitCode).
   On failure: `error` (failure text) unless a matching runtime `error` event for this
   message was already persisted (duplicate suppression checks exact text or substring).
   On cancel: `status` `Turn cancelled` unless caller already appended it when
   cancelling.

Runtime event parsing/truncation details are in [Runtime protocol](runtime-protocol.md).

## Data flow and SSE

- `UpdateSession` in the store refreshes session status and saves atomically.
- Backend `BroadcastSession` emits `session.updated` with `SessionSummary`.
- `appendSessionEvent` writes event via `AppendSessionEvent` (assigns seq/timestamp,
  updates session timestamps) and emits `session.event` + `session.updated`.
- Live runtime deltas emit `session.delta` only (not persisted); UI appends them to live
  streaming bubble until a completed `assistant`/`thinking` event arrives.
- Inline events created inside a store callback (cancel/steer paths) are collected and
  broadcast as `session.event` after the store update, followed by one `session.updated`.
- Runtime completion/failure broadcasts `session.updated` and then appends the final
  event which broadcasts `session.event` + `session.updated`.

## Scheduling fairness and concurrency

- Global cap: `ORCHESTRATOR_MAX_PARALLEL` concurrent runs across all agents (default 4).
- Agent cap: one active message per agent, regardless of session count.
- Session cap: one active message per session; messages remain queued in creation order
  within the session.
- Scheduler picks pending messages globally oldest first; if an agent/session is busy it
  skips to the next pending message. A queued session on a free agent can run even if
  another agent is busy.
- Race safety: reservation happens under `mu`; store update verifies message is still
  queued; if it changed (e.g. cancelled concurrently), the run slot is released and the
  candidate skipped.
- `failQueuedMessage` marks a queued message failed if its assigned agent no longer
  exists.

## State and migration notes

State version 2 stores `agents` and `sessions`. Old version 1 `tasks` are ignored and
dropped when the state file is rewritten; agents are preserved. There is no task-to-
session conversion. Session/message IDs are generated with `crypto/rand` hex (6 bytes, 12
hex chars) prefixed `ses_`/`msg_`; fallback uses UnixNano if rand fails.
