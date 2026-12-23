package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	starterdb "github.com/Vazul15/starter-lib/pkg/db"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"inventory/internal/connector/db/inventoryRepository"
	"inventory/internal/connector/db/sqlc"
	"inventory/internal/connector/restserver/endpoint/availability/get_pack_availability"
	"inventory/internal/connector/restserver/endpoint/availability/get_product_availability"
	"inventory/internal/connector/restserver/endpoint/receipt/get_pack_summary"
	"inventory/internal/connector/restserver/endpoint/receipt/get_stock_receipt"
	"inventory/internal/connector/restserver/endpoint/receipt/post_stock_receipt"
	"inventory/internal/connector/restserver/router"
	"inventory/internal/logic/availability"
	"inventory/internal/logic/stockreceipt"

	logger "github.com/Vazul15/go-lib-logger"
	restserver "github.com/Vazul15/go-lib-restserver"
)

func Init() (*app, error) {
	cfg, err := loadConfigFromEnv()
	if err != nil {
		return nil, err
	}
	log, err := logger.New(cfg.logger)
	if err != nil {
		return nil, fmt.Errorf("configure logger: %w", err)
	}
	slog.SetDefault(log)
	log.Info("initializing", "application", cfg.logger.AppName)

	server, err := restserver.New(cfg.server)
	if err != nil {
		return nil, fmt.Errorf("configure REST server: %w", err)
	}

	database, err := starterdb.Connect(cfg.database)
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	if err := migrateDatabase(database); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("db migrate: %w", err)
	}

	queries := sqlc.New(database)
	inventoryRepo := inventoryRepository.MustNew(database, queries)

	// -- Orchestration
	availabilityOrchestrator := availability.MustNew(inventoryRepo)
	receiptOrchestrator := stockreceipt.MustNew(inventoryRepo)

	// -- HTTP endpoints
	getPackAvailability := get_pack_availability.MustNew(availabilityOrchestrator)
	getProductAvailability := get_product_availability.MustNew(availabilityOrchestrator)
	createStockReceipt := post_stock_receipt.MustNew(receiptOrchestrator)
	getStockReceipt := get_stock_receipt.MustNew(receiptOrchestrator)
	getPackSummary := get_pack_summary.MustNew(receiptOrchestrator)

	applicationRouter := router.MustNew(
		getPackAvailability,
		getProductAvailability,
		createStockReceipt,
		getStockReceipt,
		getPackSummary,
	)

	return &app{
		database: database,
		server:   server,
		router:   applicationRouter,
	}, nil
}

func migrateDatabase(db *sql.DB) error {
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 120))
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dbMigrationPath), goose.WithSessionLocker(locker), goose.WithTableName("inventory_goose_db_version"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err = provider.Up(ctx)
	return err
}
