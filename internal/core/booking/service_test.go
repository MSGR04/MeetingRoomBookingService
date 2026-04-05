package booking_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
	"test-backend-msgr04/internal/testutil"
)

type fakeConferenceProvider struct {
	link string
	err  error
}

func (p fakeConferenceProvider) CreateLink(context.Context, slot.Slot) (string, error) {
	if p.err != nil {
		return "", p.err
	}

	return p.link, nil
}

type fakeRepository struct {
	createFn func(ctx context.Context, entity booking.Booking) (booking.Booking, error)
}

func (r fakeRepository) Create(ctx context.Context, entity booking.Booking) (booking.Booking, error) {
	return r.createFn(ctx, entity)
}

func (fakeRepository) GetByID(context.Context, string) (booking.Booking, error) {
	return booking.Booking{}, nil
}

func (fakeRepository) Cancel(context.Context, string) (booking.Booking, error) {
	return booking.Booking{}, nil
}

func (fakeRepository) ListByUserFuture(context.Context, string) ([]booking.Booking, error) {
	return nil, nil
}

func (fakeRepository) ListAll(context.Context, int, int) ([]booking.Booking, shared.Pagination, error) {
	return nil, shared.Pagination{}, nil
}

type fakeSlotReader struct {
	slot slot.Slot
	err  error
}

func (r fakeSlotReader) GetByID(context.Context, string) (slot.Slot, error) {
	if r.err != nil {
		return slot.Slot{}, r.err
	}

	return r.slot, nil
}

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

func TestService_CreateBookingWithConferenceLink(t *testing.T) {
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

	service := booking.NewService(bookingRepository, slotRepository, fakeConferenceProvider{link: "https://conference.local/test"}, clock)
	createdBooking, err := service.CreateBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, booking.CreateInput{
		SlotID:               slots[0].ID,
		CreateConferenceLink: true,
	})
	if err != nil {
		t.Fatalf("create booking with conference link: %v", err)
	}

	if createdBooking.ConferenceLink != "https://conference.local/test" {
		t.Fatalf("expected conference link to be stored, got %q", createdBooking.ConferenceLink)
	}
}

func TestService_CreateBookingFailsWhenConferenceProviderReturnsError(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	service := booking.NewService(
		fakeRepository{
			createFn: func(_ context.Context, _ booking.Booking) (booking.Booking, error) {
				t.Fatal("repository must not be called when conference provider fails")
				return booking.Booking{}, nil
			},
		},
		fakeSlotReader{
			slot: slot.Slot{
				ID:    "slot-id",
				Start: time.Date(2026, time.April, 6, 9, 0, 0, 0, time.UTC),
				End:   time.Date(2026, time.April, 6, 9, 30, 0, 0, time.UTC),
			},
		},
		fakeConferenceProvider{err: errors.New("provider unavailable")},
		clock,
	)

	_, err := service.CreateBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, booking.CreateInput{
		SlotID:               "slot-id",
		CreateConferenceLink: true,
	})
	if err != shared.ErrConferenceProvider {
		t.Fatalf("expected conference provider error, got %v", err)
	}
}

func TestService_CreateBookingReturnsRepositoryErrorAfterConferenceLinkSuccess(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	expectedErr := errors.New("repository failure after provider success")
	capturedLink := ""

	service := booking.NewService(
		fakeRepository{
			createFn: func(_ context.Context, entity booking.Booking) (booking.Booking, error) {
				capturedLink = entity.ConferenceLink
				return booking.Booking{}, expectedErr
			},
		},
		fakeSlotReader{
			slot: slot.Slot{
				ID:    "slot-id",
				Start: time.Date(2026, time.April, 6, 9, 0, 0, 0, time.UTC),
				End:   time.Date(2026, time.April, 6, 9, 30, 0, 0, time.UTC),
			},
		},
		fakeConferenceProvider{link: "https://conference.local/test"},
		clock,
	)

	_, err := service.CreateBooking(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	}, booking.CreateInput{
		SlotID:               "slot-id",
		CreateConferenceLink: true,
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if capturedLink != "https://conference.local/test" {
		t.Fatalf("expected generated conference link to be passed to repository, got %q", capturedLink)
	}
}
