// Package config loads and validates YAML listener and backend definitions.
package config

import "time"

// Config is the root YAML document for NewBalance.
type Config struct {
	Listener    Listener    `yaml:"listener"`
	Backends    []Backend   `yaml:"backends"`
	Balancer    Balancer    `yaml:"balancer"`
	HealthCheck HealthCheck `yaml:"health_check"`
	Logging     Logging     `yaml:"logging"`
}

// Listener defines where the load balancer accepts client connections.
type Listener struct {
	Host         string   `yaml:"host"`
	Port         int      `yaml:"port"`
	ReadTimeout  Duration `yaml:"read_timeout"`
	WriteTimeout Duration `yaml:"write_timeout"`
	IdleTimeout  Duration `yaml:"idle_timeout"`
}

// Backend is an upstream origin.
type Backend struct {
	ID     string `yaml:"id"`
	URL    string `yaml:"url"`
	Weight int    `yaml:"weight"`
}

// Balancer selects which backend handles a request.
type Balancer struct {
	Algorithm string `yaml:"algorithm"`
}

// HealthCheck configures active probes against backends.
type HealthCheck struct {
	Enabled             bool     `yaml:"enabled"`
	Path                string   `yaml:"path"`
	Interval            Duration `yaml:"interval"`
	Timeout             Duration `yaml:"timeout"`
	HealthyThreshold    int      `yaml:"healthy_threshold"`
	UnhealthyThreshold  int      `yaml:"unhealthy_threshold"`
}

// Logging configures access and diagnostic output.
type Logging struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// Duration wraps time.Duration for YAML unmarshaling from strings like "5s".
type Duration struct {
	time.Duration
}