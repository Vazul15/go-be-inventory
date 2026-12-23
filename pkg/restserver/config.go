package restserver

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config holds the HTTP listener, logging and graceful shutdown settings.
type Config struct {
	// Port is the HTTP listen port Entry binds its *http.Server to,
	// set by PORT (default 8090).
	Port int `env:"PORT" envDefault:"8090"`

	// AccessLogEnabled controls request lifecycle access logs emitted by the
	// Gin middleware (env ACCESS_LOG_ENABLED, default true). Request-context
	// enrichment and correlation response headers remain enabled when access
	// logging is disabled.
	AccessLogEnabled bool `env:"ACCESS_LOG_ENABLED" envDefault:"true"`

	// Application is the optional APP_NAME identity for startup logging only.
	// The caller's metrics registerer owns all application metric labels.
	Application string `env:"APP_NAME"`

	// ShutdownTimeout bounds how long Entry waits for in-flight requests
	// to drain once its context is canceled (env SHUTDOWN_TIMEOUT, default 10s).
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`

	// err caches the result of Validate; see the go-coding-standard
	// deferred-Validate pattern.
	err error
}

// NewConfig returns the shared static defaults.
func NewConfig() Config {
	return Config{
		Port:             8090,
		AccessLogEnabled: true,
		ShutdownTimeout:  10 * time.Second,
	}
}

// LoadConfigFromEnv builds a Config from the environment.
func LoadConfigFromEnv() (Config, error) {
	cfg := NewConfig()
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// EnvConfig builds a Config from environment variables for direct use with
// New/MustNew. Loading failures are cached and surfaced by Config.Validate.
func EnvConfig() Config {
	cfg, err := LoadConfigFromEnv()
	if err != nil {
		cfg.err = err
	}
	return cfg
}

// Validate reports whether c is usable, caching the result so repeated
// calls don't redo the check.
func (c *Config) Validate() error {
	if c.err != nil {
		return c.err
	}
	c.Application = strings.TrimSpace(c.Application)
	if err := c.fieldErrors(); err != nil {
		c.err = err
	}
	return c.err
}

// fieldErrors runs the field-level checks, independently of whether a
// failure was already cached by Validate.
func (c Config) fieldErrors() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("restserver: Port must be between 1 and 65535, got %d", c.Port)
	}
	if c.ShutdownTimeout < 0 {
		return fmt.Errorf("restserver: ShutdownTimeout must be >= 0, got %s", c.ShutdownTimeout)
	}
	return nil
}
