package slot_test

import (
	"context"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
	"test-backend-msgr04/internal/testutil"
)

func TestService_ListAvailableSlotsReturnsEmptyWithoutSchedule(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	slotRepository := memory.NewSlotRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	service := slot.NewService(slotRepository, roomRepository, scheduleRepository, slotGenerator)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "Room A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	slots, err := service.ListAvailableSlots(context.Background(), shared.Actor{Role: shared.RoleUser}, createdRoom.ID, clock.Now())
	if err != nil {
		t.Fatalf("list available slots: %v", err)
	}

	if len(slots) != 0 {
		t.Fatalf("expected 0 slots, got %d", len(slots))
	}
}

func TestService_ListAvailableSlotsSuccess(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	slotRepository := memory.NewSlotRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	service := slot.NewService(slotRepository, roomRepository, scheduleRepository, slotGenerator)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "Room A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	savedSchedule, err := scheduleRepository.Create(context.Background(), schedule.Schedule{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	if err := slotGenerator.GenerateForRange(context.Background(), savedSchedule, clock.Now(), clock.Now()); err != nil {
		t.Fatalf("generate slots: %v", err)
	}

	slots, err := service.ListAvailableSlots(context.Background(), shared.Actor{Role: shared.RoleUser}, createdRoom.ID, clock.Now())
	if err != nil {
		t.Fatalf("list available slots: %v", err)
	}

	if len(slots) == 0 {
		t.Fatal("expected generated slots")
	}
}
