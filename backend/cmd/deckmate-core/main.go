package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const service = "deckmate-core"

var version = "0.1.0"

type versionResponse struct {
	Service string `json:"service"`
	Version string `json:"version"`
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, versionResponse{Service: service, Version: version})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func serve(ctx context.Context, socketPath string, logger *slog.Logger) error {
	parent, err := os.Stat(filepath.Dir(socketPath))
	if err != nil {
		return fmt.Errorf("inspect socket directory: %w", err)
	}
	if !parent.IsDir() || parent.Mode().Perm()&0o077 != 0 {
		return errors.New("socket directory must be private")
	}
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()
	if err := os.Chmod(socketPath, 0o600); err != nil {
		return fmt.Errorf("restrict socket permissions: %w", err)
	}

	server := &http.Server{
		Handler:           handler(),
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      2 * time.Second,
		IdleTimeout:       10 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	logger.Info("service ready", "version", version)
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func main() {
	socketPath := flag.String("socket", "", "Path to a Unix socket in a private directory")
	supervised := flag.Bool("supervised", false, "Stop when the parent closes stdin")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("component", service)
	if *socketPath == "" {
		logger.Error("the -socket flag is required")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *supervised {
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			stop()
		}()
	}
	if err := serve(ctx, *socketPath, logger); err != nil {
		logger.Error("service stopped with an error", "error", err)
		os.Exit(1)
	}
	logger.Info("service stopped")
}
