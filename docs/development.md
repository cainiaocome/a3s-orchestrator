# Development

Development guide for the `a3s-orchestrator` repository.

## Repository layout

```text
.
├── cmd/orchestrator/main.go     Process entrypoint/wiring
├── internal/
│   ├── api/
│   │   ├── server.go            Router, auth, health, overview, SSE, helpers
│   │   ├── agents.go            Agent CRUD/lifecycle handlers
│   │   ├── sessions.go          Session/message/cancel/delete handlers
│   │   ├── ops.go               Exec and shell handlers
│   │   ├── web.go               Embedded SPA serving/fallback
│   │   ├── api_test.go          Helpers + core/auth/overview/SSE tests
│   │   ├── agents_test.go       Agent API + ops helper tests
│   │   └── sessions_test.go     Session API + steering/cancel tests
│   ├── backend/
│   │   ├── orchestrator.go      Scheduler, runs, sandbox lifecycle, cancellation
│   │   ├── sandbox.go           Agent files, env/base helpers, platform/diff
│   │   ├── runtime.go           Runtime JSONL parsing/event application
│   │   └── runtime_test.go      Runtime/helper tests
│   ├── config/config.go         Environment config loader
│   ├── hub/hub.go               SSE fanout
│   ├── model/model.go           Domain types/masking/status derivation
│   ├── store/store.go           JSON state store
│   └── store/store_test.go      Migration + interrupted recovery tests
├── ui/
│   ├── embed.go                 `//go:embed public` shim (package ui)
│   ├── public/                  index.html, app.js, styles.css, icon.svg
│   ├── tests/                   Playwright specs + helpers + local static server
│   ├── package.json / package-lock.json
│   └── playwright.config.js
├── docs/                        this documentation
├── Dockerfile
├── go.mod / go.sum
├── .dockerignore / .gitignore
├── AGENTS.md
└── .github/workflows/{ci.yml,images.yml}
```

Go code lives only under `cmd/` and `internal/` (plus the small `ui/embed.go` embed
shim so browser assets remain isolated under `ui/`). Node/npm/Playwright tooling lives
only under `ui/`.

## Prerequisites

- Go 1.22+ (`go.mod` declares `go 1.22`; CI uses `actions/setup-go` with
  `go-version-file: go.mod`).
- Node.js 22+ / npm for UI tests (CI uses Node 22).
- Chromium for Playwright:
  `cd ui && npx playwright install --with-deps chromium`.
- Docker only for image builds; local unit/UI tests do not require Docker/OpenSandbox.
- Python 3 only for root repo examples (not needed for orchestrator tests).

## Running and checking

```bash
go mod download
gofmt -w cmd internal ui/embed.go
go vet ./...
go build ./...
go test ./...
```

Additional guards used before commits:

```bash
git diff --check
node --check ui/public/app.js
node --check ui/tests/helpers.js
```

### Go tests

All Go tests are self-contained and fast; no live OpenSandbox server is required.

- `internal/api/api_test.go`:
  - `testAPI` test harness: temp state file, `config.Config` with API key and sandbox
    domain `127.0.0.1:1`, in-process `httptest.NewServer(server.Handler())`, cleanup
    closes server and calls `orch.Shutdown()`.
  - Helpers: `do`, `requestJSON`, `expectError`, `createAgent`, `createSession`,
    `sendMessage`.
  - Tests: health/version, web UI/fallback, auth modes (X-API-Key/Bearer/query GET),
    auth disabled, overview stats/recent limit/masking, SSE stream, legacy/masking etc.
- `internal/api/agents_test.go`:
  - Agent CRUD/masking/redaction round-trip, runtime field round-trip, files/maps
    cleanup, delete cascade to sessions, validation table, shell/exec validation and
    stop path, `appendLimited`/`exitCodeFromExecution` helpers.
- `internal/api/sessions_test.go`:
  - Session create/list/filter/get/patch/delete/events, validation errors, message add
    modes, queued cancel and idle cancel error, title derivation/truncation, scoped
    agent endpoint, steering/cancel with simulated active runs via
    `orch.SetActiveRun`/`ClearActiveRun` and store-updated message states.
- `internal/backend/runtime_test.go`:
  - `runtimeLineBuffer` LF/CRLF/partial lines, `runtimeResultText` extraction,
    `applyRuntimeEvent` persistence/truncation/usage/error state, `RuntimeCommand`
    default/custom, `AgentBaseEnv`.
- `internal/store/store_test.go`:
  - Legacy version 1 state migration (agents preserved, tasks dropped, version 2),
    `MarkInterruptedSessions` behavior (running failed, queued preserved, error event,
    derived session status).

Simulating sandbox/run state without OpenSandbox:

```go
// Mark an agent running with a fake sandbox id
store.UpdateAgent(id, func(a *model.Agent) error {
    a.Status = model.AgentStatusRunning
    a.SandboxID = "sb-123"
    return nil
})

// Mark a session message running, then simulate an active run for steering tests
store.UpdateSession(sessionID, func(s *model.Session) error {
    idx := s.FindMessage(messageID)
    s.Messages[idx].Status = model.MessageStatusRunning
    return nil
})
orch.SetActiveRun(sessionID, messageID, agentID)
defer orch.ClearActiveRun(sessionID, messageID)
```

### UI tests

```bash
cd ui
npm ci
npx playwright install --with-deps chromium
npm run test:ui
```

- Playwright config (`ui/playwright.config.js`) starts `node tests/server.mjs` as the
  web server on `http://127.0.0.1:4173` and serves `ui/public` with SPA fallback for
  extension-less routes.
- `tests/helpers.js` `mockApp(page, options)` intercepts all `**/api/v1/**` requests,
  records requests (`lastRequest`), supports one-shot failures (`state.failNext`), and
  serves SSE fixtures (`options.sse`, `sseDelayMs`). `makeDefaultAgents()` and
  `makeDefaultSessions()` provide realistic fixtures.
- Specs:
  - `auth.spec.js` — login screen/invalid key/valid key/storage restore/lock.
  - `dashboard.spec.js` — stats, navigation dashboard/swarm/sessions/settings, deep
    links/back-forward, empty states, theme persistence, refresh.
  - `agents.spec.js` — create/edit/validation/API errors/start/stop/delete/shell copy/
    modal close/scroll on desktop+mobile.
  - `sessions.spec.js` — start session modal, agent-card preset, empty idle session,
    API error draft preservation, backdrop/inside click, short viewport, filters and
    empty filtered view.
  - `session-detail.spec.js` — multi-turn transcript markdown/thinking/tools/logs/
    usage, failed session, composer follow-up, steering, empty message rejection,
    cancel, delete confirm, missing session error.
  - `sse.spec.js` — live `session.delta`, `session.event`, `session.updated`, and
    `agent.updated` updates.
- Run one test: `npx playwright test tests/sessions.spec.js --reporter=line`.
- Single test: append `:line` after file path or use `--grep`.
- Test results/artifacts (`ui/test-results`, `ui/playwright-report`) are gitignored; CI
  uploads Playwright report on failure.

When changing UI behavior, update `ui/public/app.js`/`styles.css` and the mocked API in
`tests/helpers.js` plus relevant specs. Keep `index.html` title/meta and SPA routes in
sync with `parseRoute` in `app.js` and server fallback handling.

### Adding/changing API endpoints

1. Add route in `internal/api/server.go` (`mux.HandleFunc("METHOD /path", s.auth(...))`)
   and handler in domain file (`agents.go`, `sessions.go`, `ops.go`).
2. Add request/response validation and error codes; use `decodeJSON`, `writeJSON`,
   `writeError`, and `expectError` conventions.
3. Add/extend tests in `internal/api/*_test.go` (validation, not found, success, auth
   already covered by middleware).
4. Update `orchestrator/docs/api.md`, `docs/sessions.md`/`architecture.md` as relevant,
   root `docs/orchestrator.md`/`docs/agent-runtime.md`, and UI mock if cockpit uses it.
5. Update `orchestrator/README.md` if layout/behavior changed.

### Adding/changing runtime events

- Extend `runtimeEvent` and `applyRuntimeEvent` in `internal/backend/runtime.go`.
- Add/update tests in `internal/backend/runtime_test.go`.
- Update runtime protocol docs in `docs/runtime-protocol.md`, root
  `docs/agent-runtime.md`, and `a3s-agent/docs/runtime-protocol.md`.
- Update `agent/adam/src/agent.ts` emitter if Adam should emit the new event.

### State schema changes

- Update `model.State`/types, `store.NewStore` migration logic (bump
  `currentStateVersion`), and `store` tests. Existing deployments preserve state across
  upgrades; document migration/dropped fields clearly.

## UI architecture summary

`ui/public/app.js` is a dependency-free IIFE SPA using `fetch` and `EventSource`:

- State: agents/sessions arrays, route (`/`, `/swarm`, `/sessions`, `/sessions/:id`,
  `/settings`), active session detail, live streaming buffers, modal drafts, busy flags,
  theme, SSE connection.
- Auth: API key in `localStorage` (`a3s-api-key`); `api()` helper adds `X-API-Key`.
- Rendering: string templates into `#root`; modal root `#modal-root`; toast root
  `#toast-root`; no build step or framework.
- Event handling: delegated `click`/`submit` on root and modal root; links use
  `history.pushState`; modal submit prevention only for known forms; backdrop closes
  only when clicking backdrop itself; Escape closes modal.
- SSE: connects to `/api/v1/events?api_key=...`, handles `agent.*`, `session.updated`,
  `session.event`, `session.delta`, `session.deleted`; live deltas keyed by session id.
- UI tests assert DOM/behavior and mock API; no bundler/node runtime is included in the
  Go binary (only `public/` assets are embedded).

## Docker and CI

`Dockerfile` (multi-stage):

1. Go build stage uses module download/cache layers and builds
   `./cmd/orchestrator` with `CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w"` into
   `/out/a3s-orchestrator`.
2. Runtime stage copies the static binary and exposes/runs the orchestrator.

`.dockerignore` excludes tests/node modules/reports and UI tooling; only the Go source
and `ui/embed.go` + `ui/public` assets are required for the build.

GitHub Actions:

- `ci.yml`:
  - `actions/setup-go` from `go.mod`
  - `go vet ./...`, `go build ./...`, `go test ./...`
  - Node 22 with npm cache keyed on `ui/package-lock.json`
  - `npm ci` + `npx playwright install --with-deps chromium` + `npm run test:ui` in `ui/`
  - on failure uploads `ui/playwright-report/` (7-day retention)
- `images.yml`:
  - builds and pushes `ghcr.io/<lowercase owner>/a3s-orchestrator`
  - tags: `latest` on default branch, `sha-<short>`, branch ref, semver `v*`
  - pushes only when event is not `pull_request`
  - GitHub Actions cache `type=gha` scope `orchestrator`
  - uses `GITHUB_TOKEN` for GHCR login (workflow permissions `packages: write`).

## Conventions

- Keep Go code in `cmd/`/`internal/`; keep browser/Node tooling under `ui/`.
- Use `gofmt`, `go vet`, `go test`; avoid unchecked errors only where intentional and
  documented.
- IDs/prefixes: `agt_`, `ses_`, `msg_` via `model.NewID`.
- Time in UTC.
- Errors returned as `{code,message}` JSON; keep existing error code strings stable.
- No credentials in repo files, tests, fixtures or logs. Use placeholders like
  `cb_real_secret` only in state assertions that never leave test memory (and never in
  docs/examples).
- Update docs alongside behavior changes; docs are part of the project deliverable.
