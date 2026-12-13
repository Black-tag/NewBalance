package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blacktag/newbalance/internal/config"
)

func TestLoadFromFile_example(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "example.yaml")
	cfg, err := config.LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if cfg.Listener.Port != 8080 {
		t.Fatalf("listener.port = %d, want 8080", cfg.Listener.Port)
	}
	if len(cfg.Backends) != 3 {
		t.Fatalf("len(backends) = %d, want 3", len(cfg.Backends))
	}
	if cfg.Balancer.Algorithm != "round_robin" {
		t.Fatalf("balancer.algorithm = %q, want round_robin", cfg.Balancer.Algorithm)
	}
}

func TestLoad_noBackends(t *testing.T) {
	yaml := `
listener:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 5s
  write_timeout: 5s
  idle_timeout: 5s
backends: []
balancer:
  algorithm: round_robin
health_check:
  enabled: false
logging:
  level: info
  format: text
`
	_, err := config.Load([]byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "at least one backend") {
		t.Fatalf("Load() error = %v, want backend requirement error", err)
	}
}

func TestLoad_duplicateBackendID(t *testing.T) {
	yaml := `
listener:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 5s
  write_timeout: 5s
  idle_timeout: 5s
backends:
  - id: a
    url: http://127.0.0.1:1
  - id: a
    url: http://127.0.0.1:2
balancer:
  algorithm: round_robin
health_check:
  enabled: false
logging:
  level: info
  format: text
`
	_, err := config.Load([]byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "duplicate backend id") {
		t.Fatalf("Load() error = %v, want duplicate id error", err)
	}
}

func TestLoad_badBackendURL(t *testing.T) {
	yaml := strings.Replace(minimalYAML(t), "http://127.0.0.1:9001", "://bad", 1)
	_, err := config.Load([]byte(yaml))
	if err == nil {
		t.Fatal("Load() expected error for bad URL")
	}
}

func TestLoad_unsupportedAlgorithm(t *testing.T) {
	yaml := strings.Replace(minimalYAML(t), "round_robin", "least_conn", 1)
	_, err := config.Load([]byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("Load() error = %v, want unsupported algorithm", err)
	}
}

func TestLoad_healthCheckPath(t *testing.T) {
	yaml := minimalYAML(t)
	yaml = strings.Replace(yaml, "enabled: false", "enabled: true", 1)
	yaml = strings.Replace(yaml, "path: /health", "path: health", 1)
	_, err := config.Load([]byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "must start with /") {
		t.Fatalf("Load() error = %v, want path prefix error", err)
	}
}

func TestLoad_defaultsBalancerAndLogging(t *testing.T) {
	yaml := `
listener:
  host: "127.0.0.1"
  port: 9000
  read_timeout: 1s
  write_timeout: 1s
  idle_timeout: 1s
backends:
  - id: only
    url: http://127.0.0.1:1
health_check:
  enabled: false
`
	cfg, err := config.Load([]byte(yaml))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Balancer.Algorithm != "round_robin" {
		t.Fatalf("balancer.algorithm = %q, want default round_robin", cfg.Balancer.Algorithm)
	}
	if cfg.Logging.Level != "info" || cfg.Logging.Format != "text" {
		t.Fatalf("logging defaults: level=%q format=%q", cfg.Logging.Level, cfg.Logging.Format)
	}
}

func minimalYAML(t *testing.T) string {
	t.Helper()
	return `
listener:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 5s
  write_timeout: 5s
  idle_timeout: 5s
backends:
  - id: backend-a
    url: http://127.0.0.1:9001
balancer:
  algorithm: round_robin
health_check:
  enabled: false
  path: /health
  interval: 5s
  timeout: 2s
  healthy_threshold: 2
  unhealthy_threshold: 2
logging:
  level: info
  format: text
`
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}