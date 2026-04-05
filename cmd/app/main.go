// Room Booking API.
//
// @title Room Booking API
// @version 1.0
// @description API for booking meeting rooms, schedules, slots, and reservations.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
//
//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d .,../../internal -o ../../docs --parseInternal --outputTypes go,json,yaml
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	// Register generated Swagger spec.
	_ "test-backend-msgr04/docs"
	"test-backend-msgr04/internal/app"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	cfg := app.MustLoadConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	container, err := app.NewContainer(cfg, logger)
	if err != nil {
		logger.Error("failed to build container", "error", err)
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := container.Run(ctx); err != nil {
		logger.Error("application stopped with error", "error", err)
		return err
	}

	return nil
}
