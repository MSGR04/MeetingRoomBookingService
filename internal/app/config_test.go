package app_test

import (
	"os"
	"testing"

	"test-backend-msgr04/internal/app"
)

func TestMustLoadConfigDefaults(t *testing.T) {
	t.Setenv("HTTP_PORT", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATABASE_URL", "")

	cfg := app.MustLoadConfig()
	if cfg.HTTPPort != "8080" || cfg.JWTSecret == "" || cfg.DatabaseURL == "" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestMustLoadConfigOverrides(t *testing.T) {
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("JWT_SECRET", "secret")
	t.Setenv("DATABASE_URL", "postgres://custom")

	cfg := app.MustLoadConfig()
	if cfg.HTTPPort != "9090" || cfg.JWTSecret != "secret" || cfg.DatabaseURL != "postgres://custom" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	_ = os.Unsetenv("HTTP_PORT")
}
