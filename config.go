package main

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
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func LoadConfig() Config {
	maxParallel := 4
	if raw := strings.TrimSpace(os.Getenv("A3S_MAX_PARALLEL")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxParallel = n
		}
	}
	return Config{
		Addr:                envOr("A3S_ADDR", "0.0.0.0:4321"),
		StatePath:           envOr("A3S_STATE_PATH", "/data/state.json"),
		APIKey:              strings.TrimSpace(os.Getenv("A3S_API_KEY")),
		SandboxDomain:       envOr("OPEN_SANDBOX_DOMAIN", "opensandbox-server:8080"),
		SandboxProtocol:     envOr("OPEN_SANDBOX_PROTOCOL", "http"),
		SandboxAPIKey:       strings.TrimSpace(os.Getenv("OPEN_SANDBOX_API_KEY")),
		SandboxEndpointHost: envOr("A3S_SANDBOX_ENDPOINT_HOST", "host.docker.internal"),
		MaxParallel:         maxParallel,
	}
}
