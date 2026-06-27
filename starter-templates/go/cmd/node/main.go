// Command node is the Krato node entrypoint.
//
// This starter compiles and boots an HTTP server bound to the --http port, satisfying the very
// first checks of Stage B1. Everything else is yours to build: follow the stages in
// course/stages/ in order, growing this file (and, soon, internal/node/app.go) into the full
// distributed node.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Minimal config read. Stage B6 replaces this with a Viper-based config.Load().
	httpPort := flag.String("http", envOr("KRATO_HTTP", "8080"), "HTTP API port")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// TODO(B2+): mount /keys/{key} and /api/keys, backed by your store.

	srv := &http.Server{Addr: ":" + *httpPort, Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("node started", "http_port", *httpPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
