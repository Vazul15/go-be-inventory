package main

import (
	"errors"
	"fmt"
	"strings"

	logger "github.com/Vazul15/go-lib-logger"
	restserver "github.com/Vazul15/go-lib-restserver"
	starterdb "github.com/Vazul15/starter-lib/pkg/db"
	"github.com/caarlos0/env/v11"
)

const (
	appName         = "inventory"
	dbMigrationPath = "internal/connector/db/migrations"
)

type serviceConfig struct {
	logger   logger.Config
	server   restserver.Config
	database starterdb.Config
}

func loadConfigFromEnv() (serviceConfig, error) {
	logConfig, err := logger.LoadConfigFromEnv()
	if err != nil {
		return serviceConfig{}, fmt.Errorf("load logger config: %w", err)
	}
	if logConfig.AppName == "" {
		logConfig.AppName = appName
	}
	serverConfig, err := restserver.LoadConfigFromEnv()
	if err != nil {
		return serviceConfig{}, fmt.Errorf("load REST config: %w", err)
	}
	if serverConfig.Application == "" {
		serverConfig.Application = logConfig.AppName
	}
	var database starterdb.Config
	if err := env.Parse(&database); err != nil || strings.TrimSpace(database.URL) == "" {
		return serviceConfig{}, errors.New("load database config: check DB_URL and pool settings")
	}
	return serviceConfig{logger: logConfig, server: serverConfig, database: database}, nil
}
