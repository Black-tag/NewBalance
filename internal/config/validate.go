package config

import (
	"fmt"
	"net/url"
	"strings"
)

const algorithmRoundRobin = "round_robin"

// Validate checks configuration semantics after YAML unmarshaling.
func (c *Config) Validate() error {
	if err := c.validateListener(); err != nil {
		return err
	}
	if err := c.validateBackends(); err != nil {
		return err
	}
	if err := c.validateBalancer(); err != nil {
		return err
	}
	if err := c.validateHealthCheck(); err != nil {
		return err
	}
	if err := c.validateLogging(); err != nil {
		return err
	}
	return nil
}

func (c *Config) validateListener() error {
	host := strings.TrimSpace(c.Listener.Host)
	if host == "" {
		return fmt.Errorf("listener.host is required")
	}
	if c.Listener.Port < 1 || c.Listener.Port > 65535 {
		return fmt.Errorf("listener.port must be between 1 and 65535, got %d", c.Listener.Port)
	}
	if c.Listener.ReadTimeout.Duration <= 0 {
		return fmt.Errorf("listener.read_timeout must be positive")
	}
	if c.Listener.WriteTimeout.Duration <= 0 {
		return fmt.Errorf("listener.write_timeout must be positive")
	}
	if c.Listener.IdleTimeout.Duration <= 0 {
		return fmt.Errorf("listener.idle_timeout must be positive")
	}
	return nil
}

func (c *Config) validateBackends() error {
	if len(c.Backends) == 0 {
		return fmt.Errorf("at least one backend is required")
	}
	seen := make(map[string]struct{}, len(c.Backends))
	for i, b := range c.Backends {
		id := strings.TrimSpace(b.ID)
		if id == "" {
			return fmt.Errorf("backends[%d].id is required", i)
		}
		if _, dup := seen[id]; dup {
			return fmt.Errorf("duplicate backend id %q", id)
		}
		seen[id] = struct{}{}

		raw := strings.TrimSpace(b.URL)
		if raw == "" {
			return fmt.Errorf("backends[%d].url is required", i)
		}
		u, err := url.Parse(raw)
		if err != nil {
			return fmt.Errorf("backends[%d].url: %w", i, err)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("backends[%d].url must use http or https scheme", i)
		}
		if u.Host == "" {
			return fmt.Errorf("backends[%d].url must include host", i)
		}
		if u.Path != "" && u.Path != "/" {
			return fmt.Errorf("backends[%d].url must not include a path (got %q)", i, u.Path)
		}
		if b.Weight < 0 {
			return fmt.Errorf("backends[%d].weight must be non-negative", i)
		}
	}
	return nil
}

func (c *Config) validateBalancer() error {
	algo := strings.TrimSpace(c.Balancer.Algorithm)
	if algo == "" {
		c.Balancer.Algorithm = algorithmRoundRobin
		return nil
	}
	if algo != algorithmRoundRobin {
		return fmt.Errorf("balancer.algorithm %q is not supported (MVP: %s)", algo, algorithmRoundRobin)
	}
	return nil
}

func (c *Config) validateHealthCheck() error {
	hc := c.HealthCheck
	if !hc.Enabled {
		return nil
	}
	path := strings.TrimSpace(hc.Path)
	if path == "" {
		return fmt.Errorf("health_check.path is required when health_check.enabled is true")
	}
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("health_check.path must start with /")
	}
	if hc.Interval.Duration <= 0 {
		return fmt.Errorf("health_check.interval must be positive when enabled")
	}
	if hc.Timeout.Duration <= 0 {
		return fmt.Errorf("health_check.timeout must be positive when enabled")
	}
	if hc.HealthyThreshold < 1 {
		return fmt.Errorf("health_check.healthy_threshold must be at least 1")
	}
	if hc.UnhealthyThreshold < 1 {
		return fmt.Errorf("health_check.unhealthy_threshold must be at least 1")
	}
	return nil
}

func (c *Config) validateLogging() error {
	level := strings.TrimSpace(c.Logging.Level)
	if level == "" {
		c.Logging.Level = "info"
	} else {
		switch level {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("logging.level %q is invalid", level)
		}
	}

	format := strings.TrimSpace(c.Logging.Format)
	if format == "" {
		c.Logging.Format = "text"
	} else {
		switch format {
		case "text", "json":
		default:
			return fmt.Errorf("logging.format %q is invalid", format)
		}
	}
	return nil
}