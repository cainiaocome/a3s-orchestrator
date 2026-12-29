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
	AgentImage          string
	DefaultProvider     string
	DefaultModel        string
	DefaultThinking     string
	DefaultCPU          string
	DefaultMemory       string
	DefaultAPIKey       string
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
		AgentImage:          envOr("A3S_AGENT_IMAGE", "ghcr.io/cainiaocome/a3s-agent/adam:latest"),
		DefaultProvider:     envOr("A3S_DEFAULT_PROVIDER", "vercel-ai-gateway"),
		DefaultModel:        envOr("A3S_DEFAULT_MODEL", "deepseek/deepseek-v4.1-flash-1214"),
		DefaultThinking:     envOr("A3S_DEFAULT_THINKING", ""),
		DefaultCPU:          envOr("A3S_DEFAULT_CPU", "1"),
		DefaultMemory:       envOr("A3S_DEFAULT_MEMORY", "1Gi"),
		DefaultAPIKey:       strings.TrimSpace(os.Getenv("A3S_DEFAULT_API_KEY")),
		MaxParallel:         maxParallel,
	}
}
