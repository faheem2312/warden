package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port           string
	Targets        []string
	ProbeInterval  time.Duration
	ProbeTimeout   time.Duration
	ShutdownPeriod time.Duration
	LogLevel       string
}

// Load reads environment variables, applies defaults, and validates values.
func Load() (Config, error) {
	cfg := Config{
		Port:           getEnv("WARDEN_PORT", "8080"),
		Targets:        parseTargets(getEnv("WARDEN_TARGETS", "https://example.com")),
		ProbeInterval:  15 * time.Second,
		ProbeTimeout:   5 * time.Second,
		ShutdownPeriod: 10 * time.Second,
		LogLevel:       strings.ToLower(getEnv("WARDEN_LOG_LEVEL", "info")),
	}

	var err error
	if v := os.Getenv("WARDEN_PROBE_INTERVAL"); v != "" {
		if cfg.ProbeInterval, err = time.ParseDuration(v); err != nil {
			return Config{}, fmt.Errorf("invalid WARDEN_PROBE_INTERVAL %q: %w", v, err)
		}
	}
	if v := os.Getenv("WARDEN_PROBE_TIMEOUT"); v != "" {
		if cfg.ProbeTimeout, err = time.ParseDuration(v); err != nil {
			return Config{}, fmt.Errorf("invalid WARDEN_PROBE_TIMEOUT %q: %w", v, err)
		}
	}
	if v := os.Getenv("WARDEN_SHUTDOWN_PERIOD"); v != "" {
		if cfg.ShutdownPeriod, err = time.ParseDuration(v); err != nil {
			return Config{}, fmt.Errorf("invalid WARDEN_SHUTDOWN_PERIOD %q: %w", v, err)
		}
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.Port == "" {
		return fmt.Errorf("WARDEN_PORT must not be empty")
	}
	if len(c.Targets) == 0 {
		return fmt.Errorf("WARDEN_TARGETS must contain at least one URL")
	}
	for _, t := range c.Targets {
		u, err := url.ParseRequestURI(t)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("invalid target URL %q: must use http or https", t)
		}
	}
	if c.ProbeInterval <= 0 {
		return fmt.Errorf("WARDEN_PROBE_INTERVAL must be positive")
	}
	if c.ProbeTimeout <= 0 {
		return fmt.Errorf("WARDEN_PROBE_TIMEOUT must be positive")
	}
	if c.ProbeTimeout >= c.ProbeInterval {
		return fmt.Errorf("WARDEN_PROBE_TIMEOUT (%s) must be less than WARDEN_PROBE_INTERVAL (%s)", c.ProbeTimeout, c.ProbeInterval)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid WARDEN_LOG_LEVEL %q: must be debug, info, warn, or error", c.LogLevel)
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseTargets(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}