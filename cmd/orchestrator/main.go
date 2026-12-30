package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"a3s/orchestrator/internal/api"
	"a3s/orchestrator/internal/backend"
	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/store"
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	cfg := config.LoadConfig()
	st, err := store.NewStore(cfg.StatePath)
	if err != nil {
		log.Fatalf("state: %v", err)
	}
	h := hub.NewHub()
	orch := backend.NewOrchestrator(cfg, st, h)
	orch.Start()
	server := api.NewServer(cfg, st, orch, h)

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("a3s orchestrator listening on %s (sandbox=%s, max_parallel=%d, max_sandbox_ops=%d, auth=%v)", cfg.Addr, cfg.SandboxDomain, cfg.MaxParallel, cfg.MaxSandboxOps, cfg.APIKey != "")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("shutting down orchestrator")
	orch.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	if err := st.Close(); err != nil {
		log.Printf("store close: %v", err)
	}
}
