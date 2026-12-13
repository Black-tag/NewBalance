// Package server owns the front listener, HTTP server wiring, and graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/blacktag/newbalance/internal/config"
)

const (
	adminHealthPath     = "/-/health"
	defaultShutdownWait = 30 * time.Second
)

// Server accepts client connections and serves HTTP. Each connection is handled
// concurrently by net/http (one goroutine per active request).
type Server struct {
	cfg        *config.Config
	httpServer *http.Server
	log        *slog.Logger
}

// New builds a listener from configuration. proxy handles user requests; if nil,
// unmatched routes respond with 502 until a proxy is wired.
func New(cfg *config.Config, proxy http.Handler, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}

	mux := http.NewServeMux()
	mux.HandleFunc(adminHealthPath, handleAdminHealth)
	if proxy != nil {
		mux.Handle("/", proxy)
	} else {
		mux.Handle("/", http.HandlerFunc(handleNoBackend))
	}

	addr := net.JoinHostPort(cfg.Listener.Host, strconv.Itoa(cfg.Listener.Port))
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  cfg.Listener.ReadTimeout.Duration,
		WriteTimeout: cfg.Listener.WriteTimeout.Duration,
		IdleTimeout:  cfg.Listener.IdleTimeout.Duration,
	}

	return &Server{
		cfg:        cfg,
		httpServer: srv,
		log:        log,
	}
}

// Addr returns the configured listen address.
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

// Run starts listening in a background goroutine and blocks until ctx is canceled,
// then shuts down gracefully so in-flight requests can finish. If ln is non-nil,
// connections are accepted on ln (tests); otherwise the configured Addr is used.
func (s *Server) Run(ctx context.Context, ln net.Listener) error {
	errCh := make(chan error, 1)
	go func() {
		addr := s.httpServer.Addr
		if ln != nil {
			addr = ln.Addr().String()
		}
		s.log.Info("listener started", "addr", addr)
		var err error
		if ln != nil {
			err = s.httpServer.Serve(ln)
		} else {
			err = s.httpServer.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		return s.shutdown(context.Background())
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("listen: %w", err)
		}
		return nil
	}
}

// Shutdown stops accepting new connections and waits for active requests to complete.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.shutdown(ctx)
}

func (s *Server) shutdown(parent context.Context) error {
	if parent.Err() != nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, defaultShutdownWait)
	defer cancel()

	s.log.Info("listener shutting down", "addr", s.httpServer.Addr)
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	s.log.Info("listener stopped", "addr", s.httpServer.Addr)
	return nil
}

func handleAdminHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func handleNoBackend(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "no upstream proxy configured", http.StatusBadGateway)
}