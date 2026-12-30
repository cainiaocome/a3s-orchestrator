# a3s-orchestrator

Control plane, scheduler, OpenSandbox client, HTTP API and web cockpit for
[a3s](https://github.com/cainiaocome/a3s).

The orchestrator runs in the same Docker Compose stack as the OpenSandbox server. It
groups agents into **projects** (each agent belongs to exactly one project; a project can
contain a swarm of agents), launches agents in isolated OpenSandbox containers, manages
**persistent sessions** with those agents, queues messages per session, streams live
transcripts over SSE, supports interrupt-and-resume steering, one-shot sandbox commands
and container shell discovery, and serves the embedded web UI.

## Repository layout

```text
.
├── cmd/
│   └── orchestrator/
│       └── main.go           Process entrypoint, HTTP server setup and signal handling
├── internal/
│   ├── api/                  HTTP handlers, auth, web asset serving and API tests
│   │   ├── server.go         Router, middleware, auth, health, overview and SSE
│   │   ├── projects.go       Project CRUD, grouping and delete protection
│   │   ├── agents.go         Agent CRUD, config validation and lifecycle endpoints
│   │   ├── sessions.go       Session, message/steering, cancel and delete endpoints
│   │   ├── ops.go            One-shot exec and container shell endpoints
│   │   ├── web.go            Embedded SPA serving and fallback routing
│   │   ├── api_test.go       Core API, auth, overview and SSE tests
│   │   ├── projects_test.go  Project CRUD, grouping and agent move tests
│   │   ├── agents_test.go    Agent API tests
│   │   └── sessions_test.go  Session API and steering tests
│   ├── backend/              Orchestrator runtime (scheduler and OpenSandbox client)
│   │   ├── orchestrator.go   Scheduler, lifecycle, message runs and cancellation
│   │   ├── sandbox.go        Sandbox creation, files, env and config diffing
│   │   ├── runtime.go        Agent runtime JSONL protocol parsing
│   │   └── runtime_test.go   Runtime protocol/helper tests
│   ├── config/               Environment configuration loader
│   ├── hub/                  In-process SSE fanout
│   ├── model/                Shared domain types, sessions and masking helpers
│   └── store/                JSON-file state store (plus migration/interruption tests)
├── ui/                       Everything browser-related (Node tooling lives only here)
│   ├── embed.go              Go embed shim for public assets
│   ├── public/               Runtime web cockpit assets embedded into the Go binary
│   │   ├── index.html
│   │   ├── app.js
│   │   ├── styles.css
│   │   └── icon.svg
│   ├── tests/                Playwright UI tests and local static test server
│   ├── package.json
│   ├── package-lock.json
│   └── playwright.config.js
├── Dockerfile
├── go.mod / go.sum
└── .github/workflows/        CI and container image publishing
```

The Go service entrypoint is `cmd/orchestrator`, with API code in `internal/api` and the
runtime backend in `internal/backend`. The only embedded assets are `ui/public/`;
`ui/embed.go` exists only to satisfy Go's `embed` package locality rules. Node modules,
Playwright tests and test configs are never included in the binary or container image.

## Projects, agents and sessions

Projects group agents into swarms: a project has a name/description and many agents,
while every agent belongs to exactly one project (`projectId`). Agents in a project keep
independent sandboxes and sessions. Projects with agents cannot be deleted until agents
are moved or deleted; sessions filter by project via their agent
(`GET /api/v1/sessions?projectId=...`).

The core interaction model is a **session**: a persistent conversation with one agent.
Sessions own their messages, transcript events, cumulative usage and runtime state. There
is no task entity.

- `POST /api/v1/sessions` (or `POST /api/v1/agents/{id}/sessions`) creates a session with
  an optional title and optional opening message.
- `POST /api/v1/sessions/{id}/messages` adds a message to an existing session. Later
  messages continue the same conversation context.
- `POST /api/v1/sessions/{id}/cancel` cancels the active and queued messages.
- `GET/PATCH/DELETE /api/v1/sessions/{id}` inspect, rename or delete a session.
- Session statuses are `idle`, `queued`, `running` and `error`.

Each session gets its own runtime state directory and persistent model/session id (for
example `/workspace/.a3s/sessions/<session-id>`). Messages within a session are executed
one at a time; different agents can run in parallel up to `ORCHESTRATOR_MAX_PARALLEL`.

## Agent runtime protocol

The agent image owns its runtime code. The orchestrator invokes a runtime command per
message (default `/opt/a3s/agent/run`, override with the agent's `runtime` field), passes
a JSON request file, and reads normalized JSONL events from stdout. The request includes
the session id, message id, message text, system prompt file path, workspace and session
state directory. Runtimes can be written in any language and may use Pi RPC mode, the Pi
TypeScript SDK, or custom logic. See `agent/README.md` in the `a3s-agent` repository and
the parent `docs/orchestrator.md` for the full contract.

## Image

Built and published to GitHub Container Registry by GitHub Actions
(`.github/workflows/images.yml`):

- `ghcr.io/<owner>/a3s-orchestrator`

## Development

```bash
go mod download
go build ./...
go vet ./...
go test ./...
```

The Go tests in `internal/api/`, `internal/backend/` and `internal/store/` exercise the
HTTP API with an in-process test server and temporary state file. They cover auth, agent
CRUD/validation/masking, files/env patches, session CRUD, messages/steering/cancellation,
overview stats, SSE streaming, runtime event parsing, legacy state migration, web asset
serving and SPA fallback routes. No live OpenSandbox server is required.

### Web UI tests

All UI tooling and tests live under `ui/`. The Playwright suite in `ui/tests/` covers
authentication, dashboard, navigation, agent creation/editing/actions, session
creation/filtering, session detail, multi-turn composer, steering, cancellation,
deletion, live SSE updates, modal scrolling and responsive layouts. The tests run against
a local static server with mocked orchestrator API responses, so they require no
OpenSandbox server, agents or credentials.

```bash
cd ui
npm ci
npx playwright install --with-deps chromium
npm run test:ui
```

CI runs Go checks/tests and the UI suite (`.github/workflows/ci.yml`) on every push and
pull request.

The orchestrator starts with no agents and reads no agent image/provider/model/resource
defaults from its environment. Each agent's image, `runtime`, `env`, `files` and
OpenSandbox options are passed in the `POST /api/v1/agents` request. Provider/model/thinking
settings and credentials live in the agent's `files` and `env` maps (for example
`/root/.pi/agent/settings.json` and `CORALBRICKS_API_KEY`).

See the parent [a3s repository](https://github.com/cainiaocome/a3s) for Compose
deployment, environment configuration, agent API examples and API usage.
