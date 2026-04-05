package memory_test

import (
	"context"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/testutil"
)

func TestUserRepository_CreateAndGetByEmail(t *testing.T) {
	store := memory.NewStore(testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC)))
	repository := memory.NewUserRepository(store)

	user, err := repository.Create(context.Background(), auth.User{
		Email: "test@example.com",
		Role:  shared.RoleUser,
	}, "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if user.ID == "" {
		t.Fatal("expected user ID")
	}

	loadedUser, passwordHash, err := repository.GetByEmail(context.Background(), "test@example.com")
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}
	if loadedUser.Email != "test@example.com" || passwordHash != "hash" {
		t.Fatalf("unexpected user data: %+v %s", loadedUser, passwordHash)
	}
}

func TestRepositories_BookingFlow(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotRepository := memory.NewSlotRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	bookingRepository := memory.NewBookingRepository(store)

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{Name: "Room A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	rooms, err := roomRepository.List(context.Background())
	if err != nil || len(rooms) != 1 {
		t.Fatalf("list rooms failed: %v %v", rooms, err)
	}

	exists, err := roomRepository.Exists(context.Background(), createdRoom.ID)
	if err != nil || !exists {
		t.Fatalf("room exists failed: %v %v", exists, err)
	}

	createdSchedule, err := scheduleRepository.Create(context.Background(), schedule.Schedule{
		RoomID:     createdRoom.ID,
		DaysOfWeek: []schedule.DayOfWeek{1},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	scheduleExists, err := scheduleRepository.ExistsByRoomID(context.Background(), createdRoom.ID)
	if err != nil || !scheduleExists {
		t.Fatalf("schedule exists failed: %v %v", scheduleExists, err)
	}

	loadedSchedule, err := scheduleRepository.GetByRoomID(context.Background(), createdRoom.ID)
	if err != nil || loadedSchedule.ID != createdSchedule.ID {
		t.Fatalf("get schedule failed: %+v %v", loadedSchedule, err)
	}

	if err := slotGenerator.GenerateForRange(context.Background(), createdSchedule, clock.Now(), clock.Now()); err != nil {
		t.Fatalf("generate slots: %v", err)
	}

	slots, err := slotRepository.ListAvailableByRoomAndDate(context.Background(), createdRoom.ID, clock.Now())
	if err != nil || len(slots) == 0 {
		t.Fatalf("list available slots failed: %v %v", slots, err)
	}

	loadedSlot, err := slotRepository.GetByID(context.Background(), slots[0].ID)
	if err != nil || loadedSlot.ID != slots[0].ID {
		t.Fatalf("get slot failed: %+v %v", loadedSlot, err)
	}

	createdBooking, err := bookingRepository.Create(context.Background(), booking.Booking{
		SlotID: slots[0].ID,
		UserID: "user-id",
		Status: booking.StatusActive,
	})
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}

	loadedBooking, err := bookingRepository.GetByID(context.Background(), createdBooking.ID)
	if err != nil || loadedBooking.ID != createdBooking.ID {
		t.Fatalf("get booking failed: %+v %v", loadedBooking, err)
	}

	futureBookings, err := bookingRepository.ListByUserFuture(context.Background(), "user-id")
	if err != nil || len(futureBookings) != 1 {
		t.Fatalf("list future bookings failed: %v %v", futureBookings, err)
	}

	bookings, pagination, err := bookingRepository.ListAll(context.Background(), 1, 20)
	if err != nil || len(bookings) != 1 || pagination.Total != 1 {
		t.Fatalf("list bookings failed: %v %+v %v", bookings, pagination, err)
	}

	cancelledBooking, err := bookingRepository.Cancel(context.Background(), createdBooking.ID)
	if err != nil || cancelledBooking.Status != booking.StatusCancelled {
		t.Fatalf("cancel booking failed: %+v %v", cancelledBooking, err)
	}
}
