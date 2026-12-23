package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"
)

func Entry(app *app) {
	app.router.Register(app.server.Router())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.server.Entry(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.ErrorContext(ctx, "server exited with error", "err", err)
	}
	if err := app.database.Close(); err != nil {
		slog.ErrorContext(ctx, "database pool close failed", "err", err)
	}
}
