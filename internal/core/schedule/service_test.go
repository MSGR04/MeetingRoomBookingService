package schedule_test

import (
	"context"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/testutil"
)

func TestService_CreateSchedule(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	slotRepository := memory.NewSlotRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	service := schedule.NewService(memory.NewScheduleRepository(store), roomRepository, slotGenerator, clock)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "room"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	createdSchedule, err := service.CreateSchedule(context.Background(), shared.Actor{
		UserID: "admin-id",
		Role:   shared.RoleAdmin,
	}, schedule.CreateInput{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	slots, err := slotRepository.ListAvailableByRoomAndDate(context.Background(), createdRoom.ID, clock.Now())
	if err != nil {
		t.Fatalf("list slots: %v", err)
	}

	if createdSchedule.ID == "" {
		t.Fatal("expected schedule ID to be assigned")
	}
	if len(slots) != 2 {
		t.Fatalf("expected 2 generated slots, got %d", len(slots))
	}
}

func TestService_CreateScheduleOnlyOnce(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	service := schedule.NewService(memory.NewScheduleRepository(store), roomRepository, slotGenerator, clock)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "room"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	input := schedule.CreateInput{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	}

	if _, err := service.CreateSchedule(context.Background(), shared.Actor{Role: shared.RoleAdmin}, input); err != nil {
		t.Fatalf("first create should succeed: %v", err)
	}

	if _, err := service.CreateSchedule(context.Background(), shared.Actor{Role: shared.RoleAdmin}, input); err != shared.ErrScheduleExists {
		t.Fatalf("expected schedule exists error, got %v", err)
	}
}
