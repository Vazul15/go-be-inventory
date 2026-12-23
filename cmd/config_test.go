package main

import "testing"

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("DB_URL", "postgres://localhost/inventory")
	t.Setenv("PORT", "8123")
	t.Setenv("DB_MAX_OPEN_CONS", "7")
	t.Setenv("APP_NAME", "")
	cfg, err := loadConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.database.URL != "postgres://localhost/inventory" || cfg.database.MaxOpenConns != 7 || cfg.server.Port != 8123 || cfg.server.Application != appName || cfg.logger.AppName != appName {
		t.Fatal("database, port or application settings did not reach service config")
	}
	for _, setting := range []struct{ key, value string }{{"DB_URL", ""}, {"DB_MAX_OPEN_CONS", "invalid"}, {"PORT", "65536"}} {
		t.Run(setting.key, func(t *testing.T) {
			t.Setenv(setting.key, setting.value)
			if _, err := loadConfigFromEnv(); err == nil {
				t.Fatal("invalid setting accepted")
			}
		})
	}
}
