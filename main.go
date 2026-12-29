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
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	cfg := LoadConfig()
	store, err := NewStore(cfg.StatePath)
	if err != nil {
		log.Fatalf("state: %v", err)
	}
	hub := NewHub()
	orch := NewOrchestrator(cfg, store, hub)
	orch.Start()
	server := NewServer(cfg, store, orch, hub)

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("a3s orchestrator listening on %s (sandbox=%s, max_parallel=%d, auth=%v)", cfg.Addr, cfg.SandboxDomain, cfg.MaxParallel, cfg.APIKey != "")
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
}
