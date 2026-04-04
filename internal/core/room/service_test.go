package room_test

import (
	"context"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/testutil"
)

func TestService_CreateRoom(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	service := room.NewService(memory.NewRoomRepository(store))

	createdRoom, err := service.CreateRoom(context.Background(), shared.Actor{
		UserID: "admin-id",
		Role:   shared.RoleAdmin,
	}, room.CreateInput{
		Name:        "Room A",
		Description: "Main room",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if createdRoom.ID == "" {
		t.Fatal("expected room ID to be assigned")
	}
	if createdRoom.Name != "Room A" {
		t.Fatalf("expected room name to be preserved, got %q", createdRoom.Name)
	}
}

func TestService_CreateRoomForbiddenForUser(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	service := room.NewService(memory.NewRoomRepository(store))

	_, err := service.CreateRoom(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, room.CreateInput{Name: "Room A"})
	if err != shared.ErrForbidden {
		t.Fatalf("expected forbidden, got %v", err)
	}
}
