package booking_test

import (
	"context"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/testutil"
)

func TestService_CreateBookingRejectsPastSlot(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 10, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	slotRepository := memory.NewSlotRepository(store)
	bookingRepository := memory.NewBookingRepository(store)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "Room A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	_, err = scheduleRepository.Create(context.Background(), schedule.Schedule{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 8, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 9, Minute: 0},
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	if err := slotGenerator.GenerateForRange(context.Background(), schedule.Schedule{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 8, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 9, Minute: 0},
	}, clock.Now(), clock.Now()); err != nil {
		t.Fatalf("generate slots: %v", err)
	}

	slots, err := slotRepository.ListAvailableByRoomAndDate(context.Background(), createdRoom.ID, clock.Now())
	if err != nil {
		t.Fatalf("list slots: %v", err)
	}

	service := booking.NewService(bookingRepository, slotRepository, nil, clock)
	_, err = service.CreateBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, booking.CreateInput{SlotID: slots[0].ID})
	if err != shared.ErrInvalidInput {
		t.Fatalf("expected invalid input for past slot, got %v", err)
	}
}

func TestService_CancelBookingIsIdempotent(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	slotRepository := memory.NewSlotRepository(store)
	bookingRepository := memory.NewBookingRepository(store)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "Room A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	generatedSchedule, err := scheduleRepository.Create(context.Background(), schedule.Schedule{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	if err := slotGenerator.GenerateForRange(context.Background(), generatedSchedule, clock.Now(), clock.Now()); err != nil {
		t.Fatalf("generate slots: %v", err)
	}

	slots, err := slotRepository.ListAvailableByRoomAndDate(context.Background(), createdRoom.ID, clock.Now())
	if err != nil {
		t.Fatalf("list slots: %v", err)
	}
	if len(slots) == 0 {
		t.Fatal("expected generated slots")
	}

	service := booking.NewService(bookingRepository, slotRepository, nil, clock)
	createdBooking, err := service.CreateBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, booking.CreateInput{SlotID: slots[0].ID})
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}

	firstCancel, err := service.CancelBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, createdBooking.ID)
	if err != nil {
		t.Fatalf("first cancel: %v", err)
	}

	secondCancel, err := service.CancelBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, createdBooking.ID)
	if err != nil {
		t.Fatalf("second cancel: %v", err)
	}

	if firstCancel.Status != booking.StatusCancelled || secondCancel.Status != booking.StatusCancelled {
		t.Fatalf("expected cancelled status, got %s and %s", firstCancel.Status, secondCancel.Status)
	}
}
