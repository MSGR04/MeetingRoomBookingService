package system_test

import (
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/clock/system"
)

func TestClock_NowReturnsUTC(t *testing.T) {
	clock := system.New()

	if clock.Now().Location() != time.UTC {
		t.Fatalf("expected UTC location, got %v", clock.Now().Location())
	}
}
