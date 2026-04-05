package app_test

import (
	"testing"

	"test-backend-msgr04/internal/app"
)

func TestNewContainerRequiresLogger(t *testing.T) {
	_, err := app.NewContainer(app.Config{}, nil)
	if err == nil {
		t.Fatal("expected error when logger is nil")
	}
}
