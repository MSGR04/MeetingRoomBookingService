package memory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
)

type Store struct {
	mu sync.RWMutex

	clock shared.Clock

	users           map[string]auth.User
	usersByEmail    map[string]string
	passwords       map[string]string
	rooms           map[string]room.Room
	roomOrder       []string
	schedulesByRoom map[string]schedule.Schedule
	slots           map[string]slot.Slot
	slotsByKey      map[string]string
	slotsByRoomDate map[string][]string
	bookings        map[string]booking.Booking
	bookingOrder    []string
	activeBySlot    map[string]string
}

func NewStore(clock shared.Clock) *Store {
	return &Store{
		clock:           clock,
		users:           make(map[string]auth.User),
		usersByEmail:    make(map[string]string),
		passwords:       make(map[string]string),
		rooms:           make(map[string]room.Room),
		schedulesByRoom: make(map[string]schedule.Schedule),
		slots:           make(map[string]slot.Slot),
		slotsByKey:      make(map[string]string),
		slotsByRoomDate: make(map[string][]string),
		bookings:        make(map[string]booking.Booking),
		activeBySlot:    make(map[string]string),
	}
}

type UserRepository struct {
	store *Store
}

func NewUserRepository(store *Store) *UserRepository {
	return &UserRepository{store: store}
}

func (r *UserRepository) Create(_ context.Context, entity auth.User, passwordHash string) (auth.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	email := strings.ToLower(entity.Email)
	if _, exists := r.store.usersByEmail[email]; exists {
		return auth.User{}, shared.ErrInvalidInput
	}

	entity.ID = NewUUID()
	entity.Email = email
	entity.CreatedAt = r.store.clock.Now()
	r.store.users[entity.ID] = entity
	r.store.usersByEmail[email] = entity.ID
	r.store.passwords[entity.ID] = passwordHash
	return entity, nil
}

func (r *UserRepository) GetByEmail(_ context.Context, email string) (auth.User, string, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	userID, ok := r.store.usersByEmail[strings.ToLower(email)]
	if !ok {
		return auth.User{}, "", shared.ErrNotFound
	}

	return r.store.users[userID], r.store.passwords[userID], nil
}

type RoomRepository struct {
	store *Store
}

func NewRoomRepository(store *Store) *RoomRepository {
	return &RoomRepository{store: store}
}

func (r *RoomRepository) Create(_ context.Context, entity room.Room) (room.Room, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	entity.ID = NewUUID()
	entity.CreatedAt = r.store.clock.Now()
	r.store.rooms[entity.ID] = entity
	r.store.roomOrder = append(r.store.roomOrder, entity.ID)
	return entity, nil
}

func (r *RoomRepository) List(_ context.Context) ([]room.Room, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]room.Room, 0, len(r.store.roomOrder))
	for _, roomID := range r.store.roomOrder {
		result = append(result, r.store.rooms[roomID])
	}

	return result, nil
}

func (r *RoomRepository) GetByID(_ context.Context, roomID string) (room.Room, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	entity, ok := r.store.rooms[roomID]
	if !ok {
		return room.Room{}, shared.ErrRoomNotFound
	}

	return entity, nil
}

func (r *RoomRepository) Exists(_ context.Context, roomID string) (bool, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	_, ok := r.store.rooms[roomID]
	return ok, nil
}

type ScheduleRepository struct {
	store *Store
}

func NewScheduleRepository(store *Store) *ScheduleRepository {
	return &ScheduleRepository{store: store}
}

func (r *ScheduleRepository) Create(_ context.Context, entity schedule.Schedule) (schedule.Schedule, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	if _, exists := r.store.schedulesByRoom[entity.RoomID]; exists {
		return schedule.Schedule{}, shared.ErrScheduleExists
	}

	entity.ID = NewUUID()
	r.store.schedulesByRoom[entity.RoomID] = entity
	return entity, nil
}

func (r *ScheduleRepository) GetByRoomID(_ context.Context, roomID string) (schedule.Schedule, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	entity, ok := r.store.schedulesByRoom[roomID]
	if !ok {
		return schedule.Schedule{}, shared.ErrNotFound
	}

	return entity, nil
}

func (r *ScheduleRepository) ExistsByRoomID(_ context.Context, roomID string) (bool, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	_, ok := r.store.schedulesByRoom[roomID]
	return ok, nil
}

type SlotRepository struct {
	store *Store
}

func NewSlotRepository(store *Store) *SlotRepository {
	return &SlotRepository{store: store}
}

func (r *SlotRepository) ListAvailableByRoomAndDate(_ context.Context, roomID string, date time.Time) ([]slot.Slot, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	dateKey := slotsByRoomDateKey(roomID, normalizeDate(date))
	slotIDs := r.store.slotsByRoomDate[dateKey]
	result := make([]slot.Slot, 0, len(slotIDs))
	for _, slotID := range slotIDs {
		if _, booked := r.store.activeBySlot[slotID]; booked {
			continue
		}

		result = append(result, r.store.slots[slotID])
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Start.Before(result[j].Start)
	})

	return result, nil
}

func (r *SlotRepository) GetByID(_ context.Context, slotID string) (slot.Slot, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	entity, ok := r.store.slots[slotID]
	if !ok {
		return slot.Slot{}, shared.ErrSlotNotFound
	}

	return entity, nil
}

type SlotGenerator struct {
	store *Store
}

func NewSlotGenerator(store *Store) *SlotGenerator {
	return &SlotGenerator{store: store}
}

func (g *SlotGenerator) GenerateForRange(_ context.Context, entity schedule.Schedule, dateFrom time.Time, dateTo time.Time) error {
	startDate := normalizeDate(dateFrom)
	endDate := normalizeDate(dateTo)
	if endDate.Before(startDate) {
		startDate, endDate = endDate, startDate
	}

	g.store.mu.Lock()
	defer g.store.mu.Unlock()

	for current := startDate; !current.After(endDate); current = current.AddDate(0, 0, 1) {
		if !matchesScheduleDay(entity, current) {
			continue
		}

		for startMinutes := toMinutes(entity.StartTime); startMinutes < toMinutes(entity.EndTime); startMinutes += 30 {
			slotStart := atMinutes(current, startMinutes)
			slotEnd := slotStart.Add(30 * time.Minute)
			uniqueKey := slotKey(entity.RoomID, slotStart, slotEnd)
			if _, exists := g.store.slotsByKey[uniqueKey]; exists {
				continue
			}

			slotID := NewUUID()
			g.store.slotsByKey[uniqueKey] = slotID
			g.store.slots[slotID] = slot.Slot{
				ID:     slotID,
				RoomID: entity.RoomID,
				Start:  slotStart,
				End:    slotEnd,
			}

			dateKey := slotsByRoomDateKey(entity.RoomID, current)
			g.store.slotsByRoomDate[dateKey] = append(g.store.slotsByRoomDate[dateKey], slotID)
		}
	}

	return nil
}

type BookingRepository struct {
	store *Store
}

func NewBookingRepository(store *Store) *BookingRepository {
	return &BookingRepository{store: store}
}

func (r *BookingRepository) Create(_ context.Context, entity booking.Booking) (booking.Booking, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	if _, exists := r.store.slots[entity.SlotID]; !exists {
		return booking.Booking{}, shared.ErrSlotNotFound
	}
	if _, booked := r.store.activeBySlot[entity.SlotID]; booked {
		return booking.Booking{}, shared.ErrSlotAlreadyBooked
	}

	entity.ID = NewUUID()
	entity.CreatedAt = r.store.clock.Now()
	r.store.bookings[entity.ID] = entity
	r.store.bookingOrder = append(r.store.bookingOrder, entity.ID)
	r.store.activeBySlot[entity.SlotID] = entity.ID
	return entity, nil
}

func (r *BookingRepository) GetByID(_ context.Context, bookingID string) (booking.Booking, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	entity, ok := r.store.bookings[bookingID]
	if !ok {
		return booking.Booking{}, shared.ErrBookingNotFound
	}

	return entity, nil
}

func (r *BookingRepository) Cancel(_ context.Context, bookingID string) (booking.Booking, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	entity, ok := r.store.bookings[bookingID]
	if !ok {
		return booking.Booking{}, shared.ErrBookingNotFound
	}

	entity.Status = booking.StatusCancelled
	r.store.bookings[bookingID] = entity
	delete(r.store.activeBySlot, entity.SlotID)
	return entity, nil
}

func (r *BookingRepository) ListByUserFuture(_ context.Context, userID string) ([]booking.Booking, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	now := r.store.clock.Now()
	result := make([]booking.Booking, 0)
	for _, bookingID := range r.store.bookingOrder {
		entity := r.store.bookings[bookingID]
		if entity.UserID != userID {
			continue
		}

		slotEntity, ok := r.store.slots[entity.SlotID]
		if !ok || slotEntity.Start.Before(now) {
			continue
		}

		result = append(result, entity)
	}

	return result, nil
}

func (r *BookingRepository) ListAll(_ context.Context, page int, pageSize int) ([]booking.Booking, shared.Pagination, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	all := make([]booking.Booking, 0, len(r.store.bookingOrder))
	for _, bookingID := range r.store.bookingOrder {
		all = append(all, r.store.bookings[bookingID])
	}

	total := len(all)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return all[start:end], shared.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func normalizeDate(value time.Time) time.Time {
	utcValue := value.UTC()
	return time.Date(utcValue.Year(), utcValue.Month(), utcValue.Day(), 0, 0, 0, 0, time.UTC)
}

func slotKey(roomID string, start time.Time, end time.Time) string {
	return fmt.Sprintf("%s|%s|%s", roomID, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
}

func slotsByRoomDateKey(roomID string, day time.Time) string {
	return fmt.Sprintf("%s|%s", roomID, normalizeDate(day).Format("2006-01-02"))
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

func NewUUID() string {
	buffer := make([]byte, 16)
	_, _ = rand.Read(buffer)

	buffer[6] = (buffer[6] & 0x0f) | 0x40
	buffer[8] = (buffer[8] & 0x3f) | 0x80

	encoded := hex.EncodeToString(buffer)
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32])
}

var _ room.Repository = (*RoomRepository)(nil)
var _ auth.UserRepository = (*UserRepository)(nil)
var _ schedule.Repository = (*ScheduleRepository)(nil)
var _ slot.Repository = (*SlotRepository)(nil)
var _ slot.Generator = (*SlotGenerator)(nil)
var _ schedule.SlotGenerator = (*SlotGenerator)(nil)
var _ booking.Repository = (*BookingRepository)(nil)
