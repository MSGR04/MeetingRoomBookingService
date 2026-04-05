package main

import (
	"context"
	"log/slog"
	"os"

	"test-backend-msgr04/internal/app"
)

func main() {
	cfg := app.MustLoadConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	if err := app.RunSeed(context.Background(), cfg, logger); err != nil {
		logger.Error("seed failed", "error", err)
		os.Exit(1)
	}
}
