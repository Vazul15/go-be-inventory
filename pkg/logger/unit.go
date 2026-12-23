package logger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"reflect"
	"strings"

	"github.com/caarlos0/env/v11"
)

// ErrConfiguration identifies invalid logger settings or options.
var ErrConfiguration = errors.New("logger: invalid configuration")

// ContextExtractor returns structured attributes for the current context.
type ContextExtractor func(context.Context) []slog.Attr

// Option configures logger and handler construction.
type Option func(*options) error

type options struct {
	writer     io.Writer
	level      slog.Leveler
	extractors []ContextExtractor
}

// WithWriter sets the destination for structured log records.
func WithWriter(writer io.Writer) Option {
	return func(opts *options) error {
		if nilValue(writer) {
			return fmt.Errorf("%w: nil writer", ErrConfiguration)
		}
		opts.writer = writer
		return nil
	}
}

// WithLeveler overrides the configured minimum log level.
func WithLeveler(level slog.Leveler) Option {
	return func(opts *options) error {
		if nilValue(level) {
			return fmt.Errorf("%w: nil leveler", ErrConfiguration)
		}
		opts.level = level
		return nil
	}
}

// WithContextExtractor appends an extractor to run in registration order.
func WithContextExtractor(extractor ContextExtractor) Option {
	return func(opts *options) error {
		if extractor == nil {
			return fmt.Errorf("%w: nil extractor", ErrConfiguration)
		}
		opts.extractors = append(opts.extractors, extractor)
		return nil
	}
}

func nilValue(value any) bool {
	if value == nil {
		return true
	}
	ref := reflect.ValueOf(value)
	switch ref.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Func, reflect.Slice, reflect.Chan:
		return ref.IsNil()
	}
	return false
}

// Configuration

// Config holds static logger settings.
// CFG-05 deviation: keep the small configuration and loaders beside the
// constructors so defaults, validation, and option resolution are easy to compare.
type Config struct {
	AppName       string     `env:"APP_NAME"`
	AppVersionTag string     `env:"APP_VERSION_TAG"`
	AppID         string     `env:"APP_ID"`
	SourceIP      string     `env:"SOURCE_IP"`
	LogLevel      slog.Level `env:"LOG_LEVEL" envDefault:"INFO"`
	err           error
}

// NewConfig returns defaults without reading environment variables.
func NewConfig() Config {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	return Config{SourceIP: hostname, LogLevel: slog.LevelInfo}
}

// LoadConfigFromEnv applies environment overrides to the defaults.
func LoadConfigFromEnv() (Config, error) {
	cfg := NewConfig()
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("%w: %w", ErrConfiguration, err)
	}
	if cfg.SourceIP == "" {
		cfg.SourceIP = NewConfig().SourceIP
	}
	return cfg, nil
}

// EnvConfig loads environment settings and defers loading errors to Validate.
func EnvConfig() Config {
	cfg, err := LoadConfigFromEnv()
	cfg.err = err
	return cfg
}

// Validate returns any deferred configuration loading error.
func (cfg *Config) Validate() error { return cfg.err }

// ServiceID joins the application name and version when both are set.
func (cfg Config) ServiceID() string {
	if cfg.AppName == "" {
		return cfg.AppVersionTag
	}
	if cfg.AppVersionTag == "" {
		return cfg.AppName
	}
	return strings.Join([]string{cfg.AppName, cfg.AppVersionTag}, "-")
}

// Construction

// New constructs a structured logger without changing the process default.
func New(cfg Config, opts ...Option) (*slog.Logger, error) {
	handler, err := NewHandler(cfg, opts...)
	if err != nil {
		return nil, err
	}
	return slog.New(handler), nil
}

// MustNew constructs a logger or panics on a startup configuration error.
func MustNew(cfg Config, opts ...Option) *slog.Logger {
	logger, err := New(cfg, opts...)
	if err != nil {
		panic(err)
	}
	return logger
}

// NewHandler constructs a corporate JSON handler for use with slog.New.
func NewHandler(cfg Config, opts ...Option) (*Handler, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	resolved := options{writer: os.Stdout, level: cfg.LogLevel}
	for index, option := range opts {
		if option == nil {
			return nil, fmt.Errorf("%w: nil option at index %d", ErrConfiguration, index)
		}
		if err := option(&resolved); err != nil {
			return nil, err
		}
	}
	return &Handler{cfg: cfg, extractors: resolved.extractors, backend: slog.NewJSONHandler(resolved.writer, &slog.HandlerOptions{Level: resolved.level, ReplaceAttr: replaceBuiltin})}, nil
}
