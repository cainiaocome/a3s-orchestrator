# a3s-orchestrator

Control plane, scheduler, OpenSandbox client, HTTP API and web cockpit for
[a3s](https://github.com/cainiaocome/a3s).

The orchestrator runs in the same Docker Compose stack as the OpenSandbox server.
It launches Pi agents in isolated OpenSandbox containers, queues conversational turns
per agent, streams live transcripts over SSE, supports interrupt-and-resume steering,
one-shot sandbox commands and container shell discovery, and serves the embedded web UI.

## Repository layout

```text
.
├── *.go                      Go orchestrator service (HTTP API, scheduler, OpenSandbox client)
├── *_test.go                 Go HTTP API and helper tests
├── Dockerfile
├── go.mod / go.sum
├── ui/                       Everything browser-related (Node tooling lives only here)
│   ├── public/               Runtime web cockpit assets embedded into the Go binary
│   │   ├── index.html
│   │   ├── app.js
│   │   ├── styles.css
│   │   └── icon.svg
│   ├── tests/                Playwright UI tests and local static test server
│   ├── package.json
│   ├── package-lock.json
│   └── playwright.config.js
└── .github/workflows/        CI and container image publishing
```

The Go service embeds only `ui/public/`; Node modules, Playwright tests and test configs
are never included in the binary or container image.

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

The Go tests in `api_test.go`, `agents_api_test.go` and `tasks_api_test.go` exercise the
HTTP API with an in-process test server and temporary state file. They cover auth,
agent CRUD/validation/masking, files and env patches, task lifecycle, messages/steering,
overview stats, SSE streaming, web asset serving and SPA fallback routes.

### Web UI tests

All UI tooling and tests live under `ui/`. The Playwright suite in `ui/tests/` covers
authentication, dashboard, navigation, agent creation/editing/actions, task
launch/validation, task detail, steering, deletion, live SSE updates, modal scrolling
and responsive layouts. The tests run against a local static server with mocked
orchestrator API responses, so they require no OpenSandbox server, agents or credentials.

```bash
cd ui
npm ci
npx playwright install --with-deps chromium
npm run test:ui
```

CI runs Go checks/tests and the UI suite (`.github/workflows/ci.yml`) on every push and
pull request.

The orchestrator starts with no agents and reads no agent image/provider/model/resource
defaults from its environment. Each agent's image, `env`, `files` and OpenSandbox options
are passed in the `POST /api/v1/agents` request. Pi provider/model/thinking settings and
credentials live in the agent's `files` and `env` maps (for example
`/root/.pi/agent/settings.json` and `CORALBRICKS_API_KEY`).

See the parent [a3s repository](https://github.com/cainiaocome/a3s) for Compose
deployment, environment configuration, agent API examples and API usage.
