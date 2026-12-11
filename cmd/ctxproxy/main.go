package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/proxy"
	"github.com/tahaghafuri/ctxproxy/internal/store"
)

func main() {
	cfg := config.LoadFromEnv()
	st := store.NewSessionStore(cfg.SessionTTL, cfg.MaxSessions)
	defer st.Close()

	srv, err := proxy.NewServer(cfg, st)
	if err != nil {
		log.Fatalf("failed to initialize proxy: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("ctxproxy listening on %s", cfg.ListenAddr)
		log.Printf("  anthropic upstream: %s", cfg.AnthropicUpstream)
		log.Printf("  openai upstream:    %s", cfg.OpenAIUpstream)
		log.Printf("  stats:              http://localhost%s/_ctxproxy/stats", cfg.ListenAddr)
		log.Printf("  health:             http://localhost%s/_ctxproxy/health", cfg.ListenAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server exited: %v", err)
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	log.Println("bye")
}
