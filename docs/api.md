# HTTP API reference

Base URL in the Compose stack:

```text
http://<ORCHESTRATOR_API_BIND>:4321
```

All JSON request bodies are limited to 2 MiB (`http.MaxBytesReader`). Responses use
`Content-Type: application/json; charset=utf-8` unless noted. Error responses have the
shape:

```json
{"code": "VALIDATION_ERROR", "message": "human readable message"}
```

## Authentication

- `/health` and the web UI/static assets are public.
- Every `/api/v1/*` route is wrapped in API-key auth **unless** `ORCHESTRATOR_API_KEY`
  is empty (auth disabled).
- Accepted credentials:
  - `X-API-Key: <key>`
  - `Authorization: Bearer <key>` (scheme matched case-insensitively)
  - `?api_key=<key>` on **GET only** (for browser `EventSource`)
- Missing/invalid key → HTTP `401`:

  ```json
  {"code":"UNAUTHORIZED","message":"Invalid or missing API key. Send X-API-Key or Authorization: Bearer."}
  ```

The UI stores the key in `localStorage` (`a3s-api-key`) and sends it as `X-API-Key`.

## Conventions

- IDs are prefixed random hex:
  - agents `agt_...`
  - sessions `ses_...`
  - messages `msg_...`
- Timestamps are RFC 3339 UTC strings.
- JSON field names are camelCase.
- Booleans/pointers omitted with `omitempty` are absent when empty/false.
- `PATCH` bodies only update supplied (non-null) fields. `PUT /agents/{id}/config` is an
  alias for the same patch handler.
- Agent env values whose key looks sensitive are masked in every API response as
  `********` (`model.RedactedEnvValue`). Sensitive detection uppercases the key and
  checks for markers `API_KEY`, `APIKEY`, `TOKEN`, `SECRET`, `PASSWORD`, `PASSWD`,
  `CREDENTIAL`, or suffixes `_KEY` / `_AUTH` (only non-empty values are masked).
- Agent `files` are returned verbatim.

## Error codes

| HTTP | `code` | Typical message / cause |
| --- | --- | --- |
| 400 | `INVALID_JSON` | `Invalid request body: ...` — malformed JSON / wrong types. |
| 400 | `VALIDATION_ERROR` | Field validation (missing name/image/agentId/message, invalid mode, bad file path/mode, masked env misuse, command/argv/timeout errors, empty name/image on PATCH). |
| 400 | `CANCEL_FAILED` | `session is idle` — cancel a session with no running/queued messages. |
| 401 | `UNAUTHORIZED` | Invalid/missing API key. |
| 404 | `NOT_FOUND` | Unknown `/api/...` endpoint (including SPA fallback path check). |
| 404 | `AGENT_NOT_FOUND` | `Agent not found`. |
| 404 | `SESSION_NOT_FOUND` | `Session not found`. |
| 409 | `AGENT_NOT_RUNNING` | `Start the agent sandbox before opening a shell`. |
| 500 | `STORE_ERROR` | Store persistence/update failure. |
| 500 | `STREAM_UNAVAILABLE` | Response writer does not support flushing (SSE). |
| 500 | `AGENT_STOP_FAILED` | Stop agent failure. |
| 500 | `STEER_FAILED` | Cancelling active message during steering failed. |
| 500 | `CANCEL_FAILED` | Unexpected cancel failure. |
| 500 | `DELETE_FAILED` | Session delete failure. |
| 502 | `SANDBOX_START_FAILED` | Start agent sandbox failed. |
| 502 | `SANDBOX_UNAVAILABLE` | Exec could not obtain/start sandbox. |
| 502 | `EXEC_FAILED` | Exec command execution failed before producing a result. |
| 504 | `EXEC_TIMEOUT` | Exec context deadline/cancellation. |

## Health

### `GET /health`

Public. Returns:

```json
{
  "status": "ok",
  "service": "a3s-orchestrator",
  "version": "0.2.0",
  "time": "2026-01-01T00:00:00Z"
}
```

## Overview and SSE

### `GET /api/v1/overview`

Returns dashboard summary:

```json
{
  "version": "0.2.0",
  "stats": {
    "agentsTotal": 1,
    "agentsRunning": 1,
    "agentsError": 0,
    "sessionsTotal": 2,
    "sessionsActive": 1,
    "sessionsQueued": 0,
    "sessionsRunning": 1,
    "sessionsIdle": 1,
    "sessionsError": 0,
    "totalTokens": 1550,
    "totalCost": 0.0007
  },
  "agents": ["/* AgentView[] sorted createdAt asc */"],
  "recentSessions": ["/* SessionSummary[] sorted updatedAt desc, max 8 */"],
  "maxParallel": 4
}
```

- Session counts are based on session status; `sessionsActive = sessionsQueued +
  sessionsRunning`; `totalTokens`/`totalCost` sum cumulative session usage.
- Agent env values are masked; recent session summaries include `usage`, counts and
  `lastError`.

### `GET /api/v1/events`

Server-Sent Events stream (`text/event-stream`). See SSE section below.

## Agents

### Agent object (`AgentView`)

```json
{
  "id": "agt_112233445566",
  "name": "Adam",
  "role": "Builder",
  "description": "The first a3s agent",
  "systemPrompt": "You are Adam...",
  "image": "ghcr.io/cainiaocome/a3s-agent/adam:latest",
  "runtime": ["/opt/a3s/agent/run"],
  "entrypoint": ["tail", "-f", "/dev/null"],
  "env": {
    "CORALBRICKS_API_KEY": "********",
    "EDITOR": "nano"
  },
  "files": [
    {
      "path": "/root/.pi/agent/settings.json",
      "content": "{...}\n",
      "mode": "0600",
      "owner": "",
      "group": ""
    }
  ],
  "resourceLimits": {"cpu": "1", "memory": "1Gi"},
  "resourceRequests": {"cpu": "500m", "memory": "512Mi"},
  "metadata": {"team": "a3s"},
  "extensions": {},
  "platform": {"os": "linux", "arch": "amd64"},
  "status": "running",
  "sandboxId": "sb-...",
  "lastError": "",
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastActiveAt": "2026-01-01T00:00:00Z"
}
```

Agent statuses: `stopped`, `starting`, `running`, `error`.

Agent input fields (create):

| Field | Type | Notes |
| --- | --- | --- |
| `name` | string | Required after trim. |
| `role` | string | Optional; trimmed; defaults to `Agent` if empty. |
| `description` | string | Optional; trimmed. |
| `systemPrompt` | string | Optional; trimmed; written to `/workspace/.a3s/system-prompt.md` per run. |
| `image` | string | Required after trim; OpenSandbox image. |
| `runtime` | []string | Optional argv prefix for agent runtime; default `["/opt/a3s/agent/run"]` when empty. |
| `entrypoint` | []string | Optional container entrypoint (OpenSandbox defaults to keep-alive entrypoint if empty). |
| `env` | map[string]string | Optional; keys trimmed, empty keys dropped; values preserved (including empty string). `********` is rejected on create for any key. |
| `files` | []AgentFile | Optional; `{path, content, mode?, owner?, group?}`. |
| `resourceLimits` | map[string]string | Optional; keys/values trimmed, empty keys/values dropped. |
| `resourceRequests` | map[string]string | Same as resourceLimits. |
| `metadata` | map[string]string | Same. Orchestrator adds `a3s.agent.id`/`a3s.agent.name` at sandbox creation. |
| `extensions` | map[string]string | Same. |
| `platform` | object | Optional `{os?, arch?}`; whitespace trimmed; both empty → `null`. |

Agent file validation:

- `path` required; NUL rejected; absolute paths cleaned and allowed; relative paths must
  not be empty/`.`/`..` or start with `../` after `path.Clean`, then joined under
  `/workspace`.
- `mode` optional; default `644`; accepts octal digits, optional `0o`/`0O` prefix; value
  `<= 7777`; non-octal or too large fails with validation error.
- Parent directories are created on upload; `owner`/`group` optional strings passed to
  OpenSandbox file metadata.

### `GET /api/v1/agents`

Returns `{ "items": [AgentView...] }` sorted by `createdAt` ascending.

### `POST /api/v1/agents`

Creates an agent with status `stopped`. Returns `201` with `AgentView`.

Validation errors: missing name (`name is required`), missing image (`image is required`),
bad file path/mode, redacted env placeholder on create (`env <KEY> cannot use the
redacted placeholder`). Invalid JSON → 400 `INVALID_JSON`.

### `GET /api/v1/agents/{id}`

Returns `200 AgentView` or `404 AGENT_NOT_FOUND`.

### `PATCH /api/v1/agents/{id}` / `PUT /api/v1/agents/{id}/config`

Partial update. Only supplied fields change. Supported fields: `name`, `role`,
`description`, `systemPrompt`, `image`, `runtime`, `entrypoint`, `env`, `files`,
`resourceLimits`, `resourceRequests`, `metadata`, `extensions`, `platform`.

Validation/semantics:

- `name` cannot be empty after trim; `image` cannot be empty after trim.
- `env` PATCH replaces the env map with the cleaned incoming map:
  - incoming key with value `********` must be sensitive and have a stored old value;
    the old value is preserved in state, response still masks it;
  - non-sensitive key with `********` → `env <KEY> cannot use the redacted placeholder`;
  - sensitive key with `********` and no stored value → `env <KEY> uses the redacted
    placeholder but has no stored value`;
  - keys omitted from incoming env are removed.
- `files` validated as above.
- `entrypoint`/`runtime` arrays copied (send `[]` to clear); maps cleaned; `platform`
  `{}`/both empty clears to `null`.
- If sandbox-relevant fields changed (`image`, `entrypoint`, `env`, `files`,
  `resourceLimits`, `resourceRequests`, `metadata`, `extensions`, `platform`) and the
  agent had a sandbox id, the API stops the sandbox (30s timeout) before responding; the
  response then reflects the stopped agent (`status: stopped`, no sandbox id). Changes
  to `systemPrompt`, `runtime`, `name`, `role`, `description` do not recreate a sandbox.
- Returns `200 AgentView`; `404 AGENT_NOT_FOUND` if missing; `400 INVALID_JSON` /
  `VALIDATION_ERROR` on bad input.

### `DELETE /api/v1/agents/{id}`

- Stops the agent sandbox (40s context, ignores stop errors), deletes all sessions owned
  by the agent, broadcasts `session.deleted` for each deleted session id, deletes the
  agent, broadcasts `agent.deleted`.
- Returns `200 {"ok": true}`; `404 AGENT_NOT_FOUND` if missing; `500 STORE_ERROR` on
  store failures.

### `POST /api/v1/agents/{id}/start`

Ensures the agent sandbox exists/is connected (up to ~200s request context). Returns
`200 AgentView` (status `running`), `404 AGENT_NOT_FOUND`, or `502
SANDBOX_START_FAILED` with error text.

### `POST /api/v1/agents/{id}/stop`

Cancels active run, kills sandbox if present/connectable, resets agent to `stopped`
(clears sandbox id/last error). Returns `200 AgentView`, `404 AGENT_NOT_FOUND`, or `500
AGENT_STOP_FAILED`.

### `POST /api/v1/agents/{id}/exec`

Runs a one-shot command inside the agent sandbox (calls `EnsureSandbox`, so it starts a
sandbox if needed).

Request:

```json
{
  "command": "ls -la /workspace",
  "cwd": "/workspace",
  "timeoutSeconds": 30
}
```

- Provide exactly one of `command` (string) or `argv` (string array); empty/missing both
  → `command or argv is required`; both present → `provide only one of command or argv`.
- `cwd` defaults to `/workspace`.
- `timeoutSeconds` defaults to `30`; must be between 1 and 300.
- Request context timeout is `timeoutSeconds + 10s`; command timeout passed to execd is
  `timeoutSeconds * 1000` ms.
- Output is streamed and accumulated up to 256 KiB each for stdout/stderr, appending
  `\n...[output truncated]\n` when exceeded.
- Success response `200`:

  ```json
  {"stdout": "...", "stderr": "...", "exitCode": 0, "error": ""}
  ```

  Non-zero exit codes still return `200` with `exitCode` and `error` text (unless
  transport/setup failed).
- Errors: `404 AGENT_NOT_FOUND`, `400 VALIDATION_ERROR`/`INVALID_JSON`, `502
  SANDBOX_UNAVAILABLE`, `504 EXEC_TIMEOUT`, `502 EXEC_FAILED`.

### `GET /api/v1/agents/{id}/shell`

Requires agent status `running` and a non-empty `sandboxId`; otherwise `409
AGENT_NOT_RUNNING` with `Start the agent sandbox before opening a shell`. Returns `200`:

```json
{
  "agentId": "agt_...",
  "sandboxId": "sb-...",
  "container": "sandbox-sb-...",
  "command": "docker exec -it sandbox-sb-... /bin/bash",
  "argv": ["docker", "exec", "-it", "sandbox-sb-...", "/bin/bash"]
}
```

## Sessions

### Session object (`GET /api/v1/sessions/{id}`)

```json
{
  "id": "ses_ab12cd34ef56",
  "title": "Build notes",
  "agentId": "agt_112233445566",
  "agentName": "Adam",
  "status": "idle",
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastActiveAt": "2026-01-01T00:00:00Z",
  "lastError": "",
  "sandboxId": "sb-...",
  "usage": {
    "input": 1543,
    "output": 7,
    "cacheRead": 0,
    "cacheWrite": 0,
    "totalTokens": 1550,
    "cost": 0.00070695
  },
  "messages": [
    {
      "id": "msg_9a8b7c6d5e4f",
      "prompt": "Reply with exactly: SESSION_RUNTIME_OK",
      "status": "completed",
      "steerOf": "",
      "createdAt": "2026-01-01T00:00:00Z",
      "startedAt": "2026-01-01T00:00:01Z",
      "finishedAt": "2026-01-01T00:00:05Z",
      "exitCode": 0,
      "error": "",
      "usage": {
        "input": 1543,
        "output": 7,
        "cacheRead": 0,
        "cacheWrite": 0,
        "totalTokens": 1550,
        "cost": 0.00070695
      }
    }
  ],
  "events": [
    {
      "seq": 1,
      "messageId": "msg_9a8b7c6d5e4f",
      "type": "user",
      "timestamp": "2026-01-01T00:00:00Z",
      "text": "Reply with exactly: SESSION_RUNTIME_OK"
    }
  ]
}
```

Session statuses: `idle`, `queued`, `running`, `error`. Message statuses: `queued`,
`running`, `completed`, `failed`, `cancelled`.

### Session summary (`GET /api/v1/sessions`, SSE `session.updated`, overview)

```json
{
  "id": "ses_ab12cd34ef56",
  "title": "Build notes",
  "agentId": "agt_112233445566",
  "agentName": "Adam",
  "status": "idle",
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastActiveAt": "2026-01-01T00:00:00Z",
  "lastError": "",
  "usage": {"input": 0, "output": 0, "cacheRead": 0, "cacheWrite": 0, "totalTokens": 0, "cost": 0},
  "messageCount": 1,
  "eventCount": 2
}
```

### Transcript event

```json
{
  "seq": 3,
  "messageId": "msg_9a8b7c6d5e4f",
  "type": "assistant",
  "timestamp": "2026-01-01T00:00:02Z",
  "text": "SESSION_RUNTIME_OK",
  "toolName": "",
  "toolCallId": "",
  "args": null,
  "result": "",
  "isError": false,
  "durationMs": null,
  "exitCode": null
}
```

Persisted event types: `user`, `assistant`, `thinking`, `tool_start`, `tool_result`,
`status`, `log`, `error`, `complete`. Fields `toolName`, `toolCallId`, `args`,
`result`, `isError`, `durationMs`, `exitCode` are only present when applicable.
`seq` is 1-based per session; events are append-only.

### `GET /api/v1/sessions`

Query params (both optional): `agentId` exact match; `status` exact match. Returns:

```json
{"items": [/* SessionSummary sorted updatedAt desc */]}
```

### `POST /api/v1/sessions`

Request:

```json
{
  "agentId": "agt_112233445566",
  "title": "Optional title",
  "message": "Optional opening message"
}
```

- `agentId` required (`agentId is required`); must exist (`404 AGENT_NOT_FOUND`).
- `title` trimmed; may be empty. If empty and `message` supplied, title is derived from
  the first line of the message (trimmed, max 80 characters with `...`).
- `message` trimmed; if non-empty, creates one queued message (`msg_...`) with a `user`
  event; session starts `queued` and scheduler is woken.
- If no message, session starts `idle` with empty `messages`/`events`.
- Returns `201` with the full Session (including messages/events). Broadcasts
  `session.updated`; for an opening message also `session.event` for the user event.

### `POST /api/v1/agents/{id}/sessions`

Same create behavior, with `agentId` forced to path `{id}` (ignores any `agentId` in
body). Returns `404 AGENT_NOT_FOUND` if path agent is missing.

### `GET /api/v1/sessions/{id}`

Returns full Session or `404 SESSION_NOT_FOUND`.

### `PATCH /api/v1/sessions/{id}`

Request `{ "title": "New title" }` (trimmed; omitted leaves unchanged; empty clears
title). Returns updated full Session; broadcasts `session.updated`. `404
SESSION_NOT_FOUND`, `400 INVALID_JSON`.

### `DELETE /api/v1/sessions/{id}`

Cancels active run context, deletes session from state, broadcasts `session.deleted`,
wakes scheduler. Returns `200 {"ok": true}` or `404 SESSION_NOT_FOUND`; errors `500
DELETE_FAILED`.

### `POST /api/v1/sessions/{id}/messages`

Request:

```json
{"message": "Now summarize it.", "mode": "auto"}
```

- `message` required after trim (`message is required`).
- `mode` default `auto`; allowed `auto`, `queue`, `steer`, `follow_up` (case-insensitive
  trimmed); invalid → `mode must be auto, queue, steer or follow_up`.
- Behavior:
  - If the session has an active running message and `mode` is `auto` or `steer`, the
    active message is cancelled via `CancelActiveMessage` (status `cancelled`, error
    `cancelled`, `finishedAt`, status event `Turn cancelled`, broadcasts). The new
    message gets `steerOf` = cancelled message id.
  - Otherwise the message is queued with no `steerOf` (steer when idle simply queues).
  - Adds a queued message (`msg_...`), fills empty session title from first line, appends
    a `user` event, refreshes session status, persists, broadcasts `session.event` (user
    event) and `session.updated`, wakes scheduler.
- Returns `201` full updated Session. Errors: `404 SESSION_NOT_FOUND`, `400
  VALIDATION_ERROR` / `INVALID_JSON`, `500 STEER_FAILED` / `STORE_ERROR`.
- Scheduling is asynchronous: response usually shows session `queued` (or `running` if
  another message still active); poll `GET /sessions/{id}` or subscribe to SSE for
  completion.

### `POST /api/v1/sessions/{id}/cancel`

- Cancels all running and queued messages in the session:
  - running → `cancelled`, error `cancelled`, `finishedAt=now`, status event
    `Turn cancelled`;
  - queued → `cancelled`, error `cancelled`, `finishedAt=now`, status event
    `Message cancelled before start`.
- Cancels active runtime context, broadcasts events and `session.updated`, returns `200`
  full Session (derived status normally `idle`).
- If no running/queued messages: `400 CANCEL_FAILED` `"session is idle"`.
- Missing session: `404 SESSION_NOT_FOUND`.

### `GET /api/v1/sessions/{id}/events`

Returns `{"items": [Event...]}` or `404 SESSION_NOT_FOUND`.

## SSE stream details

`GET /api/v1/events` (auth via header or `?api_key=`):

Response headers:

```text
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
X-Accel-Buffering: no
```

Frames are `data: <json>\n\n`. First frame:

```json
{"type":"connected","data":{"time":"2026-01-01T00:00:00Z"}}
```

Every 15 seconds a comment heartbeat is sent: `: ping\n\n`.

Event payloads:

| `type` | `data` | Emission |
| --- | --- | --- |
| `connected` | `{time}` | On stream open. |
| `agent.updated` | `AgentView` (masked) | Agent create/start/stop/update/config/last-active changes and reconcile resets. |
| `agent.deleted` | `{agentId}` | Agent delete. |
| `session.updated` | `SessionSummary` | Session create/update, message add/cancel/complete, runtime events appended, etc. |
| `session.event` | `{sessionId, event}` | Persisted transcript event appended. |
| `session.delta` | `{sessionId, messageId, kind: "text"|"thinking", text}` | Runtime `delta` event. |
| `session.deleted` | `{sessionId}` | Session delete or agent-delete cascade. |

Slow clients: each subscription has a 128-message buffer; when full, the hub drops the
oldest pending message and retries delivery, never blocking the run scheduler.

## Web routes

The SPA is served by `internal/api/web.go` from embedded `ui/public`:

- `/` — dashboard
- `/swarm` — agents
- `/sessions` — session list
- `/sessions/{id}` — session detail (multi-turn transcript + composer)
- `/settings` — connection/API reference/theme/security notes
- static files: `/app.js`, `/styles.css`, `/icon.svg`
- unknown paths without `/api/` prefix fall back to `index.html`
- paths starting with `/api/` return `404 {"code":"NOT_FOUND","message":"Endpoint not found"}`

Assets served with `Cache-Control: no-cache`; content types are set for `.css`
(`text/css; charset=utf-8`), `.js` (`application/javascript; charset=utf-8`), `.svg`
(`image/svg+xml`), otherwise `application/octet-stream` (and HTML for `index.html`).
