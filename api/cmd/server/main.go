// Command server serves GET /v1/dashboard from the contract fixture.
//
//	go run ./cmd/server                      # 127.0.0.1:8080, ../contract/dashboard.sample.json
//	go run ./cmd/server -addr :8080          # also reachable from other devices on the network
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/navirevenge/finance-widget/api/internal/dashboard"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address (use :8080 to accept connections from other devices)")
	fixture := flag.String("fixture", "../contract/dashboard.sample.json", "path to the dashboard JSON, re-read on every request")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	if _, err := os.Stat(*fixture); err != nil {
		log.Error("fixture not found", "path", *fixture, "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/v1/dashboard", dashboard.Handler{Load: dashboard.FileLoader(*fixture), Log: log})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           dashboard.LogRequests(mux, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("listening", "addr", *addr, "fixture", *fixture)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
	}
}
