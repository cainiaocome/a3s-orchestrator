# a3s-orchestrator documentation

Component documentation for the Go orchestrator and embedded web cockpit in
[`cainiaocome/a3s-orchestrator`](https://github.com/cainiaocome/a3s-orchestrator).

## Guides

- [Architecture](architecture.md) — Go packages, runtime components, scheduling,
  concurrency, sandbox lifecycle, persistence and recovery.
- [HTTP API reference](api.md) — every endpoint, request/response shapes, status enums,
  error codes, SSE stream format and web routes.
- [Sessions and messages](sessions.md) — session model, message lifecycle, steering,
  cancellation, transcript events and event flow.
- [Runtime protocol](runtime-protocol.md) — how the orchestrator invokes an agent
  runtime, files/env it creates, JSONL events it consumes and how it persists them.
- [Development](development.md) — repository layout, tests (Go + Playwright), UI
  tooling, Docker/CI workflows and conventions.

## Quick reference

```bash
# Go checks
go vet ./...
go build ./...
go test ./...

# UI tests
cd ui
npm ci
npx playwright install --with-deps chromium
npm run test:ui

# Container image (built by GitHub Actions)
docker build -t a3s-orchestrator .
```

- Module: `a3s/orchestrator` (`go.mod` Go 1.22)
- OpenSandbox Go SDK: `github.com/alibaba/OpenSandbox/sdks/sandbox/go v1.3.1`
- Version reported by `/health` and `/api/v1/overview`: `0.2.0`
- Default listen address: `0.0.0.0:4321`
- Default state path: `/data/state.json`
- UI assets: `ui/public` embedded through `ui/embed.go`

Stack-level docs (deployment, security, operations) live in the parent repository's
`docs/` directory.
