package schedule

import (
	"context"
	"time"

	"test-backend-msgr04/internal/core/shared"
)

const slotDurationMinutes = 30
const defaultSlotGenerationHorizonDays = 90

type Service struct {
	repository    Repository
	roomReader    RoomReader
	slotGenerator SlotGenerator
	clock         shared.Clock
}

func NewService(repository Repository, roomReader RoomReader, slotGenerator SlotGenerator, clock shared.Clock) *Service {
	return &Service{
		repository:    repository,
		roomReader:    roomReader,
		slotGenerator: slotGenerator,
		clock:         clock,
	}
}

func (s *Service) CreateSchedule(ctx context.Context, actor shared.Actor, input CreateInput) (Schedule, error) {
	if actor.Role != shared.RoleAdmin {
		return Schedule{}, shared.ErrForbidden
	}

	if input.RoomID == "" || len(input.DaysOfWeek) == 0 {
		return Schedule{}, shared.ErrInvalidInput
	}

	exists, err := s.roomReader.Exists(ctx, input.RoomID)
	if err != nil {
		return Schedule{}, err
	}
	if !exists {
		return Schedule{}, shared.ErrRoomNotFound
	}

	scheduleExists, err := s.repository.ExistsByRoomID(ctx, input.RoomID)
	if err != nil {
		return Schedule{}, err
	}
	if scheduleExists {
		return Schedule{}, shared.ErrScheduleExists
	}

	for _, day := range input.DaysOfWeek {
		if day < 1 || day > 7 {
			return Schedule{}, shared.ErrInvalidInput
		}
	}

	startMinutes := input.StartTime.Hour*60 + input.StartTime.Minute
	endMinutes := input.EndTime.Hour*60 + input.EndTime.Minute
	if startMinutes >= endMinutes {
		return Schedule{}, shared.ErrInvalidInput
	}

	if (endMinutes-startMinutes)%slotDurationMinutes != 0 {
		return Schedule{}, shared.ErrInvalidInput
	}

	created, err := s.repository.Create(ctx, Schedule{
		RoomID:     input.RoomID,
		DaysOfWeek: input.DaysOfWeek,
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
	})
	if err != nil {
		return Schedule{}, err
	}

	startDate := s.clock.Now().UTC().Truncate(24 * time.Hour)
	endDate := startDate.AddDate(0, 0, defaultSlotGenerationHorizonDays)

	if err := s.slotGenerator.GenerateForRange(ctx, created, startDate, endDate); err != nil {
		return Schedule{}, err
	}

	return created, nil
}
