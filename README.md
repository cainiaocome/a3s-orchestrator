# a3s-orchestrator

Control plane, scheduler, OpenSandbox client, HTTP API and web cockpit for
[a3s](https://github.com/cainiaocome/a3s).

The orchestrator runs in the same Docker Compose stack as the OpenSandbox server.
It launches Pi agents in isolated OpenSandbox containers, queues conversational turns
per agent, streams live transcripts over SSE, supports interrupt-and-resume steering,
one-shot sandbox commands and container shell discovery, and serves the embedded web UI.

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

### Web UI tests

The cockpit has a Playwright suite in `tests/ui/` covering authentication, dashboard,
navigation, agent creation/editing/actions, task launch/validation, task detail,
steering, deletion, live SSE updates, modal scrolling and responsive layouts. The tests
run against a local static server with mocked orchestrator API responses, so they require
no OpenSandbox server, agents or credentials.

```bash
npm ci
npx playwright install --with-deps chromium
npm run test:ui
```

CI runs these tests (`.github/workflows/ci.yml`) on every push and pull request.

The orchestrator starts with no agents and reads no agent image/provider/model/resource
defaults from its environment. Each agent's image, `env`, `files` and OpenSandbox options
are passed in the `POST /api/v1/agents` request. Pi provider/model/thinking settings and
credentials live in the agent's `files` and `env` maps (for example
`/root/.pi/agent/settings.json` and `CORALBRICKS_API_KEY`).

See the parent [a3s repository](https://github.com/cainiaocome/a3s) for Compose
deployment, environment configuration, agent API examples and API usage.
