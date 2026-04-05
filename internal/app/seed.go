package app

import (
	"context"
	"fmt"
	"log/slog"

	"test-backend-msgr04/internal/adapters/auth/password"
	"test-backend-msgr04/internal/adapters/storage/postgres"
)

func RunSeed(ctx context.Context, cfg Config, logger *slog.Logger) error {
	if logger == nil {
		return fmt.Errorf("logger is required")
	}

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		_ = db.Close()
	}()

	if err := postgres.Migrate(ctx, db, "migrations"); err != nil {
		return err
	}

	passwordService := password.New()
	if err := postgres.Seed(ctx, db, passwordService); err != nil {
		return err
	}

	logger.Info("seed completed")
	return nil
}
