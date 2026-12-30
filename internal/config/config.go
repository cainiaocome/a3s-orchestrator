package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr                string
	StatePath           string
	APIKey              string
	SandboxDomain       string
	SandboxProtocol     string
	SandboxAPIKey       string
	SandboxEndpointHost string
	MaxParallel         int
	MaxSandboxOps       int
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func LoadConfig() Config {
	maxParallel := 4
	if raw := strings.TrimSpace(os.Getenv("ORCHESTRATOR_MAX_PARALLEL")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxParallel = n
		}
	}
	maxSandboxOps := 8
	if raw := strings.TrimSpace(os.Getenv("ORCHESTRATOR_MAX_SANDBOX_OPS")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxSandboxOps = n
		}
	}
	return Config{
		Addr:                envOr("ORCHESTRATOR_ADDR", "0.0.0.0:4321"),
		StatePath:           envOr("ORCHESTRATOR_STATE_PATH", "/data/state.json"),
		APIKey:              strings.TrimSpace(os.Getenv("ORCHESTRATOR_API_KEY")),
		SandboxDomain:       envOr("OPEN_SANDBOX_DOMAIN", "opensandbox-server:8080"),
		SandboxProtocol:     envOr("OPEN_SANDBOX_PROTOCOL", "http"),
		SandboxAPIKey:       strings.TrimSpace(os.Getenv("OPEN_SANDBOX_API_KEY")),
		SandboxEndpointHost: envOr("ORCHESTRATOR_SANDBOX_ENDPOINT_HOST", "host.docker.internal"),
		MaxParallel:         maxParallel,
		MaxSandboxOps:       maxSandboxOps,
	}
}
