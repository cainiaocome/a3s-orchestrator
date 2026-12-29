FROM golang:1.24-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/a3s-orchestrator ./cmd/orchestrator

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

COPY --from=build /out/a3s-orchestrator /usr/local/bin/a3s-orchestrator

ENV ORCHESTRATOR_ADDR=0.0.0.0:4321
ENV ORCHESTRATOR_STATE_PATH=/data/state.json

EXPOSE 4321
VOLUME ["/data"]

ENTRYPOINT ["/usr/local/bin/a3s-orchestrator"]
