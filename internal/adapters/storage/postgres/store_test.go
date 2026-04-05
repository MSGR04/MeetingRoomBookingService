package postgres

import (
	"context"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
)

func TestUserRepository_CreateAndGetByEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repository := NewUserRepository(db)
	createdAt := time.Now().UTC()

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, email, role, created_at
	`)).
		WithArgs("aboba@chkibriki.com", "hash", shared.RoleUser).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "role", "created_at"}).
			AddRow("user-id", "aboba@chkibriki.com", "user", createdAt))

	user, err := repository.Create(context.Background(), auth.User{
		Email: "aboba@chkibriki.com",
		Role:  shared.RoleUser,
	}, "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID != "user-id" {
		t.Fatalf("unexpected user: %+v", user)
	}

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, email, role, created_at, password_hash
		FROM users
		WHERE email = $1
	`)).
		WithArgs("aboba@chkibriki.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "role", "created_at", "password_hash"}).
			AddRow("user-id", "aboba@chkibriki.com", "user", createdAt, "hash"))

	user, hash, err := repository.GetByEmail(context.Background(), "aboba@chkibriki.com")
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if hash != "hash" || user.Email != "aboba@chkibriki.com" {
		t.Fatalf("unexpected user/hash: %+v %s", user, hash)
	}
}

func TestRoomAndScheduleRepositories(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	roomRepository := NewRoomRepository(db)
	scheduleRepository := NewScheduleRepository(db)
	createdAt := time.Now().UTC()

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO rooms (name, description, capacity)
		VALUES ($1, NULLIF($2, ''), $3)
		RETURNING id, name, COALESCE(description, ''), capacity, created_at
	`)).
		WithArgs("Room A", "Meeting room", 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "capacity", "created_at"}).
			AddRow("room-id", "Room A", "Meeting room", 5, createdAt))

	createdRoom, err := roomRepository.Create(context.Background(), room.Room{
		Name:        "Room A",
		Description: "Meeting room",
		Capacity:    intPtr(5),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if createdRoom.ID != "room-id" {
		t.Fatalf("unexpected room: %+v", createdRoom)
	}

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)
	`)).
		WithArgs("room-id").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := roomRepository.Exists(context.Background(), "room-id")
	if err != nil || !exists {
		t.Fatalf("expected room exists, got %v %v", exists, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO schedules (room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		RETURNING id, room_id, days_of_week, start_time, end_time
	`)).
		WithArgs("room-id", pq.Array([]int64{1, 2}), "09:00:00", "10:00:00").
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "days_of_week", "start_time", "end_time"}).
			AddRow("schedule-id", "room-id", "{1,2}", time.Date(1, 1, 1, 9, 0, 0, 0, time.UTC), time.Date(1, 1, 1, 10, 0, 0, 0, time.UTC)))

	createdSchedule, err := scheduleRepository.Create(context.Background(), schedule.Schedule{
		RoomID:     "room-id",
		DaysOfWeek: []schedule.DayOfWeek{1, 2},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 10, Minute: 0},
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}
	if createdSchedule.ID != "schedule-id" {
		t.Fatalf("unexpected schedule: %+v", createdSchedule)
	}
}

func TestSlotAndBookingRepositories(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	slotRepository := NewSlotRepository(db)
	bookingRepository := NewBookingRepository(db)
	start := time.Date(2026, time.April, 6, 9, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)
	createdAt := time.Now().UTC()

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT s.id, s.room_id, s.start_at, s.end_at
		FROM slots s
		LEFT JOIN bookings b
			ON b.slot_id = s.id
			AND b.status = 'active'
		WHERE s.room_id = $1
			AND s.start_at >= $2
			AND s.start_at < $3
			AND b.id IS NULL
		ORDER BY s.start_at, s.id
	`)).
		WithArgs("room-id", normalizeDate(start), normalizeDate(start).Add(24*time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "start_at", "end_at"}).
			AddRow("slot-id", "room-id", start, end))

	slots, err := slotRepository.ListAvailableByRoomAndDate(context.Background(), "room-id", start)
	if err != nil || len(slots) != 1 {
		t.Fatalf("list available slots failed: %v %v", slots, err)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO bookings (slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, NULLIF($4, ''))
		RETURNING id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
	`)).
		WithArgs("slot-id", "user-id", booking.StatusActive, "").
		WillReturnRows(sqlmock.NewRows([]string{"id", "slot_id", "user_id", "status", "conference_link", "created_at"}).
			AddRow("booking-id", "slot-id", "user-id", "active", "", createdAt))
	mock.ExpectCommit()

	createdBooking, err := bookingRepository.Create(context.Background(), booking.Booking{
		SlotID: "slot-id",
		UserID: "user-id",
		Status: booking.StatusActive,
	})
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}
	if createdBooking.ID != "booking-id" {
		t.Fatalf("unexpected booking: %+v", createdBooking)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
	`)).
		WithArgs("booking-id").
		WillReturnRows(sqlmock.NewRows([]string{"id", "slot_id", "user_id", "status", "conference_link", "created_at"}).
			AddRow("booking-id", "slot-id", "user-id", "cancelled", "", createdAt))
	mock.ExpectCommit()

	cancelledBooking, err := bookingRepository.Cancel(context.Background(), "booking-id")
	if err != nil {
		t.Fatalf("cancel booking: %v", err)
	}
	if cancelledBooking.Status != booking.StatusCancelled {
		t.Fatalf("unexpected booking status: %+v", cancelledBooking)
	}
}

func TestHelperFunctions(t *testing.T) {
	if len(toInt64Days([]schedule.DayOfWeek{1, 2})) != 2 {
		t.Fatal("expected day conversion")
	}
	if fromSQLTime(time.Date(1, 1, 1, 9, 30, 0, 0, time.UTC)).Minute != 30 {
		t.Fatal("expected SQL time conversion")
	}
	if !matchesScheduleDay(schedule.Schedule{DaysOfWeek: []schedule.DayOfWeek{1}}, time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected weekday to match")
	}
	if !isPQCode(&pq.Error{Code: "23505"}, "23505") {
		t.Fatal("expected pq code match")
	}
}

func intPtr(value int) *int {
	return &value
}
