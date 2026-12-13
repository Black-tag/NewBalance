package server_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/blacktag/newbalance/internal/config"
	"github.com/blacktag/newbalance/internal/server"
)

func TestAdminHealth(t *testing.T) {
	cfg := testListenerConfig()
	ln := mustListen(t)
	defer ln.Close()

	srv := server.New(cfg, nil, slog.Default())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run(ctx, ln) }()

	base := "http://" + ln.Addr().String()
	waitForTCP(t, ln.Addr().String())

	resp, err := http.Get(base + "/-/health")
	if err != nil {
		t.Fatalf("GET /-/health: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "ok\n" {
		t.Fatalf("status=%d body=%q", resp.StatusCode, string(body))
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestConcurrentRequests(t *testing.T) {
	cfg := testListenerConfig()
	ln := mustListen(t)
	defer ln.Close()

	srv := server.New(cfg, nil, slog.Default())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = srv.Run(ctx, ln) }()
	waitForTCP(t, ln.Addr().String())
	base := "http://" + ln.Addr().String()

	const n = 32
	var wg sync.WaitGroup
	wg.Add(n)
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			resp, err := http.Get(base + "/-/health")
			if err != nil {
				errs <- err
				return
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs <- errStatus(resp.StatusCode)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	cancel()
}

func testListenerConfig() *config.Config {
	return &config.Config{
		Listener: config.Listener{
			Host:         "127.0.0.1",
			Port:         8080,
			ReadTimeout:  config.Duration{Duration: 5 * time.Second},
			WriteTimeout: config.Duration{Duration: 5 * time.Second},
			IdleTimeout:  config.Duration{Duration: 5 * time.Second},
		},
	}
}

func mustListen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return ln
}

func waitForTCP(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("tcp %s not ready", addr)
}

type errStatus int

func (e errStatus) Error() string {
	return "unexpected status: " + http.StatusText(int(e))
}