package mock_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/conference/mock"
	"test-backend-msgr04/internal/core/slot"
)

func TestClient_CreateLink(t *testing.T) {
	client := mock.New()

	link, err := client.CreateLink(context.Background(), slot.Slot{
		ID:     "slot-id",
		RoomID: "room-id",
		Start:  time.Now().UTC(),
		End:    time.Now().UTC().Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	if !strings.HasPrefix(link, "https://conference.local/") {
		t.Fatalf("unexpected link: %s", link)
	}
}
