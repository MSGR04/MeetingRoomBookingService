package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, entity auth.User, passwordHash string) (auth.User, error) {
	query := `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, email, role, created_at
	`

	var created auth.User
	err := r.db.QueryRowContext(ctx, query, entity.Email, passwordHash, entity.Role).Scan(
		&created.ID,
		&created.Email,
		&created.Role,
		&created.CreatedAt,
	)
	if isPQCode(err, "23505") {
		return auth.User{}, shared.ErrInvalidInput
	}
	if err != nil {
		return auth.User{}, fmt.Errorf("create user: %w", err)
	}

	return created, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (auth.User, string, error) {
	var entity auth.User
	var passwordHash string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, role, created_at, password_hash
		FROM users
		WHERE email = $1
	`, email).Scan(&entity.ID, &entity.Email, &entity.Role, &entity.CreatedAt, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, "", shared.ErrNotFound
	}
	if err != nil {
		return auth.User{}, "", fmt.Errorf("get user by email: %w", err)
	}

	return entity, passwordHash, nil
}

type RoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, entity room.Room) (room.Room, error) {
	query := `
		INSERT INTO rooms (name, description, capacity)
		VALUES ($1, NULLIF($2, ''), $3)
		RETURNING id, name, COALESCE(description, ''), capacity, created_at
	`

	var created room.Room
	if err := r.db.QueryRowContext(ctx, query, entity.Name, entity.Description, entity.Capacity).Scan(
		&created.ID,
		&created.Name,
		&created.Description,
		&created.Capacity,
		&created.CreatedAt,
	); err != nil {
		return room.Room{}, fmt.Errorf("create room: %w", err)
	}

	return created, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]room.Room, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, COALESCE(description, ''), capacity, created_at
		FROM rooms
		ORDER BY created_at, id
	`)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var rooms []room.Room
	for rows.Next() {
		var entity room.Room
		if err := rows.Scan(&entity.ID, &entity.Name, &entity.Description, &entity.Capacity, &entity.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}

		rooms = append(rooms, entity)
	}

	return rooms, rows.Err()
}

func (r *RoomRepository) GetByID(ctx context.Context, roomID string) (room.Room, error) {
	var entity room.Room
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(description, ''), capacity, created_at
		FROM rooms
		WHERE id = $1
	`, roomID).Scan(&entity.ID, &entity.Name, &entity.Description, &entity.Capacity, &entity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return room.Room{}, shared.ErrRoomNotFound
	}
	if err != nil {
		return room.Room{}, fmt.Errorf("get room by id: %w", err)
	}

	return entity, nil
}

func (r *RoomRepository) Exists(ctx context.Context, roomID string) (bool, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)`, roomID).Scan(&exists); err != nil {
		return false, fmt.Errorf("room exists: %w", err)
	}

	return exists, nil
}

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, entity schedule.Schedule) (schedule.Schedule, error) {
	query := `
		INSERT INTO schedules (room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		RETURNING id, room_id, days_of_week, start_time, end_time
	`

	var created schedule.Schedule
	var rawDays string
	var startTime time.Time
	var endTime time.Time
	err := r.db.QueryRowContext(
		ctx,
		query,
		entity.RoomID,
		pq.Array(toInt64Days(entity.DaysOfWeek)),
		toSQLTime(entity.StartTime),
		toSQLTime(entity.EndTime),
	).Scan(&created.ID, &created.RoomID, &rawDays, &startTime, &endTime)
	if isPQCode(err, "23505") {
		return schedule.Schedule{}, shared.ErrScheduleExists
	}
	if err != nil {
		return schedule.Schedule{}, fmt.Errorf("create schedule: %w", err)
	}

	created.DaysOfWeek = parseDaysArray(rawDays)
	created.StartTime = fromSQLTime(startTime)
	created.EndTime = fromSQLTime(endTime)
	return created, nil
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (schedule.Schedule, error) {
	var entity schedule.Schedule
	var rawDays string
	var startTime time.Time
	var endTime time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT id, room_id, days_of_week, start_time, end_time
		FROM schedules
		WHERE room_id = $1
	`, roomID).Scan(&entity.ID, &entity.RoomID, &rawDays, &startTime, &endTime)
	if errors.Is(err, sql.ErrNoRows) {
		return schedule.Schedule{}, shared.ErrNotFound
	}
	if err != nil {
		return schedule.Schedule{}, fmt.Errorf("get schedule by room: %w", err)
	}

	entity.DaysOfWeek = parseDaysArray(rawDays)
	entity.StartTime = fromSQLTime(startTime)
	entity.EndTime = fromSQLTime(endTime)
	return entity, nil
}

func (r *ScheduleRepository) ExistsByRoomID(ctx context.Context, roomID string) (bool, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)`, roomID).Scan(&exists); err != nil {
		return false, fmt.Errorf("schedule exists: %w", err)
	}

	return exists, nil
}

type SlotRepository struct {
	db *sql.DB
}

func NewSlotRepository(db *sql.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]slot.Slot, error) {
	startOfDay := normalizeDate(date)
	endOfDay := startOfDay.Add(24 * time.Hour)

	rows, err := r.db.QueryContext(ctx, `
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
	`, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var slots []slot.Slot
	for rows.Next() {
		var entity slot.Slot
		if err := rows.Scan(&entity.ID, &entity.RoomID, &entity.Start, &entity.End); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}

		slots = append(slots, entity)
	}

	return slots, rows.Err()
}

func (r *SlotRepository) GetByID(ctx context.Context, slotID string) (slot.Slot, error) {
	var entity slot.Slot
	err := r.db.QueryRowContext(ctx, `
		SELECT id, room_id, start_at, end_at
		FROM slots
		WHERE id = $1
	`, slotID).Scan(&entity.ID, &entity.RoomID, &entity.Start, &entity.End)
	if errors.Is(err, sql.ErrNoRows) {
		return slot.Slot{}, shared.ErrSlotNotFound
	}
	if err != nil {
		return slot.Slot{}, fmt.Errorf("get slot by id: %w", err)
	}

	return entity, nil
}

type SlotGenerator struct {
	db *sql.DB
}

func NewSlotGenerator(db *sql.DB) *SlotGenerator {
	return &SlotGenerator{db: db}
}

func (g *SlotGenerator) GenerateForRange(ctx context.Context, entity schedule.Schedule, dateFrom time.Time, dateTo time.Time) error {
	startDate := normalizeDate(dateFrom)
	endDate := normalizeDate(dateTo)
	if endDate.Before(startDate) {
		startDate, endDate = endDate, startDate
	}

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin slot generation tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	for current := startDate; !current.After(endDate); current = current.AddDate(0, 0, 1) {
		if !matchesScheduleDay(entity, current) {
			continue
		}

		for startMinutes := toMinutes(entity.StartTime); startMinutes < toMinutes(entity.EndTime); startMinutes += 30 {
			slotStart := atMinutes(current, startMinutes)
			slotEnd := slotStart.Add(30 * time.Minute)
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO slots (room_id, start_at, end_at)
				VALUES ($1, $2, $3)
				ON CONFLICT (room_id, start_at, end_at) DO NOTHING
			`, entity.RoomID, slotStart, slotEnd); err != nil {
				return fmt.Errorf("insert slot: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit slot generation tx: %w", err)
	}

	return nil
}

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, entity booking.Booking) (booking.Booking, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Booking{}, fmt.Errorf("begin booking create tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var created booking.Booking
	err = tx.QueryRowContext(ctx, `
		INSERT INTO bookings (slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, NULLIF($4, ''))
		RETURNING id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
	`, entity.SlotID, entity.UserID, entity.Status, entity.ConferenceLink).Scan(
		&created.ID,
		&created.SlotID,
		&created.UserID,
		&created.Status,
		&created.ConferenceLink,
		&created.CreatedAt,
	)
	if isPQCode(err, "23505") {
		return booking.Booking{}, shared.ErrSlotAlreadyBooked
	}
	if isPQCode(err, "23503") {
		return booking.Booking{}, shared.ErrSlotNotFound
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("create booking: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return booking.Booking{}, fmt.Errorf("commit booking create tx: %w", err)
	}

	return created, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, bookingID string) (booking.Booking, error) {
	var entity booking.Booking
	err := r.db.QueryRowContext(ctx, `
		SELECT id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
		FROM bookings
		WHERE id = $1
	`, bookingID).Scan(&entity.ID, &entity.SlotID, &entity.UserID, &entity.Status, &entity.ConferenceLink, &entity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Booking{}, shared.ErrBookingNotFound
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("get booking by id: %w", err)
	}

	return entity, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, bookingID string) (booking.Booking, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Booking{}, fmt.Errorf("begin booking cancel tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var entity booking.Booking
	err = tx.QueryRowContext(ctx, `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
	`, bookingID).Scan(&entity.ID, &entity.SlotID, &entity.UserID, &entity.Status, &entity.ConferenceLink, &entity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Booking{}, shared.ErrBookingNotFound
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("cancel booking: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return booking.Booking{}, fmt.Errorf("commit booking cancel tx: %w", err)
	}

	return entity, nil
}

func (r *BookingRepository) ListByUserFuture(ctx context.Context, userID string) ([]booking.Booking, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT b.id, b.slot_id, b.user_id, b.status, COALESCE(b.conference_link, ''), b.created_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1
			AND s.start_at >= $2
		ORDER BY s.start_at, b.created_at
	`, userID, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("list user future bookings: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var bookings []booking.Booking
	for rows.Next() {
		var entity booking.Booking
		if err := rows.Scan(&entity.ID, &entity.SlotID, &entity.UserID, &entity.Status, &entity.ConferenceLink, &entity.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}

		bookings = append(bookings, entity)
	}

	return bookings, rows.Err()
}

func (r *BookingRepository) ListAll(ctx context.Context, page int, pageSize int) ([]booking.Booking, shared.Pagination, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, shared.Pagination{}, fmt.Errorf("count bookings: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, slot_id, user_id, status, COALESCE(conference_link, ''), created_at
		FROM bookings
		ORDER BY created_at, id
		LIMIT $1 OFFSET $2
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, shared.Pagination{}, fmt.Errorf("list bookings: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var bookings []booking.Booking
	for rows.Next() {
		var entity booking.Booking
		if err := rows.Scan(&entity.ID, &entity.SlotID, &entity.UserID, &entity.Status, &entity.ConferenceLink, &entity.CreatedAt); err != nil {
			return nil, shared.Pagination{}, fmt.Errorf("scan paginated booking: %w", err)
		}

		bookings = append(bookings, entity)
	}

	return bookings, shared.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, rows.Err()
}

func normalizeDate(value time.Time) time.Time {
	utcValue := value.UTC()
	return time.Date(utcValue.Year(), utcValue.Month(), utcValue.Day(), 0, 0, 0, 0, time.UTC)
}

func toInt64Days(days []schedule.DayOfWeek) []int64 {
	result := make([]int64, 0, len(days))
	for _, day := range days {
		result = append(result, int64(day))
	}

	return result
}

func parseDaysArray(raw string) []schedule.DayOfWeek {
	trimmed := strings.Trim(strings.TrimSpace(raw), "{}")
	if trimmed == "" {
		return []schedule.DayOfWeek{}
	}

	parts := strings.Split(trimmed, ",")
	result := make([]schedule.DayOfWeek, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			continue
		}

		result = append(result, schedule.DayOfWeek(value))
	}

	return result
}

func toSQLTime(value schedule.TimeOfDay) string {
	return fmt.Sprintf("%02d:%02d:00", value.Hour, value.Minute)
}

func fromSQLTime(value time.Time) schedule.TimeOfDay {
	return schedule.TimeOfDay{
		Hour:   value.UTC().Hour(),
		Minute: value.UTC().Minute(),
	}
}

func toMinutes(value schedule.TimeOfDay) int {
	return value.Hour*60 + value.Minute
}

func atMinutes(day time.Time, minutes int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), minutes/60, minutes%60, 0, 0, time.UTC)
}

func matchesScheduleDay(entity schedule.Schedule, day time.Time) bool {
	targetDay := weekdayToDomain(day.Weekday())
	for _, allowedDay := range entity.DaysOfWeek {
		if allowedDay == targetDay {
			return true
		}
	}

	return false
}

func weekdayToDomain(weekday time.Weekday) schedule.DayOfWeek {
	switch weekday {
	case time.Monday:
		return 1
	case time.Tuesday:
		return 2
	case time.Wednesday:
		return 3
	case time.Thursday:
		return 4
	case time.Friday:
		return 5
	case time.Saturday:
		return 6
	default:
		return 7
	}
}

func isPQCode(err error, code string) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return string(pqErr.Code) == code
	}

	return false
}

var _ room.Repository = (*RoomRepository)(nil)
var _ auth.UserRepository = (*UserRepository)(nil)
var _ schedule.Repository = (*ScheduleRepository)(nil)
var _ slot.Repository = (*SlotRepository)(nil)
var _ slot.Generator = (*SlotGenerator)(nil)
var _ schedule.SlotGenerator = (*SlotGenerator)(nil)
var _ booking.Repository = (*BookingRepository)(nil)
