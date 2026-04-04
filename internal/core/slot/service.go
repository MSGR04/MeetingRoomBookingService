package slot

import (
	"context"
	"time"

	"test-backend-msgr04/internal/core/shared"
)

type Service struct {
	repository     Repository
	roomReader     RoomReader
	scheduleReader ScheduleReader
	generator      Generator
}

func NewService(repository Repository, roomReader RoomReader, scheduleReader ScheduleReader, generator Generator) *Service {
	return &Service{
		repository:     repository,
		roomReader:     roomReader,
		scheduleReader: scheduleReader,
		generator:      generator,
	}
}

func (s *Service) ListAvailableSlots(ctx context.Context, actor shared.Actor, roomID string, date time.Time) ([]Slot, error) {
	if actor.Role != shared.RoleAdmin && actor.Role != shared.RoleUser {
		return nil, shared.ErrForbidden
	}

	if roomID == "" || date.IsZero() {
		return nil, shared.ErrInvalidInput
	}

	exists, err := s.roomReader.Exists(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, shared.ErrRoomNotFound
	}

	scheduleExists, err := s.scheduleReader.ExistsByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !scheduleExists {
		return []Slot{}, nil
	}

	roomSchedule, err := s.scheduleReader.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	if err := s.generator.GenerateForRange(ctx, roomSchedule, normalizeDate(date), normalizeDate(date)); err != nil {
		return nil, err
	}

	return s.repository.ListAvailableByRoomAndDate(ctx, roomID, date)
}

func normalizeDate(value time.Time) time.Time {
	utcValue := value.UTC()
	return time.Date(utcValue.Year(), utcValue.Month(), utcValue.Day(), 0, 0, 0, 0, time.UTC)
}
