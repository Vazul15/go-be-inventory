package restserver

import (
	"os"
	"testing"
	"time"
)

var configEnvNames = []string{
	"APP_NAME",
	"PORT",
	"ACCESS_LOG_ENABLED",
	"SHUTDOWN_TIMEOUT",
}

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, name := range configEnvNames {
		value, exists := os.LookupEnv(name)
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}
		t.Cleanup(func() {
			var err error
			if exists {
				err = os.Setenv(name, value)
			} else {
				err = os.Unsetenv(name)
			}
			if err != nil {
				t.Errorf("restore %s: %v", name, err)
			}
		})
	}
}

func validConfig() Config {
	cfg := NewConfig()
	cfg.Application = "example-app"
	return cfg
}

func TestNewConfig_Defaults(t *testing.T) {
	cfg := NewConfig()
	if cfg.Port != 8090 {
		t.Errorf("Port = %d, want 8090", cfg.Port)
	}
	if cfg.Application != "" {
		t.Errorf("Application = %q, want empty until explicitly supplied", cfg.Application)
	}
	if !cfg.AccessLogEnabled {
		t.Error("AccessLogEnabled = false, want true by default")
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("ShutdownTimeout = %s, want 10s", cfg.ShutdownTimeout)
	}
}

func TestLoadConfigFromEnv_Defaults(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("APP_NAME", " example-app ")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv() error = %v", err)
	}
	if cfg.Application != "example-app" {
		t.Errorf("Application = %q, want normalized name", cfg.Application)
	}
	defaults := NewConfig()
	if cfg.Port != defaults.Port || cfg.AccessLogEnabled != defaults.AccessLogEnabled || cfg.ShutdownTimeout != defaults.ShutdownTimeout {
		t.Errorf("loaded defaults differ from NewConfig(): %+v", cfg)
	}
}

func TestLoadConfigFromEnv_Overrides(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("APP_NAME", "custom-service")
	t.Setenv("PORT", "9090")
	t.Setenv("SHUTDOWN_TIMEOUT", "5s")
	t.Setenv("ACCESS_LOG_ENABLED", "false")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv() error = %v", err)
	}
	if cfg.Port != 9090 || cfg.Application != "custom-service" || cfg.AccessLogEnabled || cfg.ShutdownTimeout != 5*time.Second {
		t.Errorf("loaded core settings = %+v", cfg)
	}
}

func TestLoadConfigFromEnv_InvalidValues(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("APP_NAME", "example-app")
	t.Setenv("PORT", "not-a-number")

	if _, err := LoadConfigFromEnv(); err == nil {
		t.Error("expected LoadConfigFromEnv() to return a parse error")
	}
}

func TestLoadConfigFromEnv_ApplicationIsOptional(t *testing.T) {
	for _, application := range []string{"", " \t "} {
		t.Run(application, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("APP_NAME", application)
			if cfg, err := LoadConfigFromEnv(); err != nil || cfg.Application != "" {
				t.Fatalf("optional application: cfg=%+v err=%v", cfg, err)
			}
		})
	}
}

func TestEnvConfig_CachesParseFailure(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("APP_NAME", "example-app")
	t.Setenv("PORT", "not-a-number")

	cfg := EnvConfig()
	if cfg.Validate() == nil {
		t.Error("expected Validate() to surface the cached parse failure")
	}
}

func TestConfig_ValidateRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Config)
	}{
		{name: "port", edit: func(cfg *Config) { cfg.Port = 0 }},
		{name: "negative shutdown timeout", edit: func(cfg *Config) { cfg.ShutdownTimeout = -time.Second }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig()
			test.edit(&cfg)
			if cfg.Validate() == nil {
				t.Error("Validate() error = nil, want invalid setting rejected")
			}
		})
	}
}

func TestConfig_Validate_CachesResult(t *testing.T) {
	cfg := validConfig()
	cfg.Port = 0
	err1 := cfg.Validate()
	if err1 == nil {
		t.Fatal("expected error on first Validate()")
	}
	cfg.Port = 8090
	err2 := cfg.Validate()
	if err2 == nil || err2.Error() != err1.Error() {
		t.Errorf("Validate() second call = %v, want cached %v", err2, err1)
	}
}
