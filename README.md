# a3s-orchestrator

Control plane, task scheduler, OpenSandbox client, HTTP API and web cockpit for
[a3s](https://github.com/cainiaocome/a3s).

The orchestrator runs in the same Docker Compose stack as the OpenSandbox server.
It launches Pi agents in isolated OpenSandbox containers, queues tasks per agent,
streams live transcripts over SSE, and serves the embedded web UI.

## Image

Built and published to GitHub Container Registry by GitHub Actions
(`.github/workflows/images.yml`):

- `ghcr.io/<owner>/a3s-orchestrator`

## Development

```bash
go mod download
go build ./...
go vet ./...
```

The orchestrator starts with no agents and reads no agent image/model/resource defaults
from its environment. Each agent's image, provider, model, environment variables, files
and OpenSandbox options are passed in the `POST /api/v1/agents` request.

See the parent [a3s repository](https://github.com/cainiaocome/a3s) for Compose
deployment, environment configuration, agent API examples and API usage.
