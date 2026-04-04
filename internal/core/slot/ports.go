package slot

import (
	"context"
	"time"

	"test-backend-msgr04/internal/core/schedule"
)

type Repository interface {
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]Slot, error)
	GetByID(ctx context.Context, slotID string) (Slot, error)
}

type RoomReader interface {
	Exists(ctx context.Context, roomID string) (bool, error)
}

type ScheduleReader interface {
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
	GetByRoomID(ctx context.Context, roomID string) (schedule.Schedule, error)
}

type Generator interface {
	GenerateForRange(ctx context.Context, schedule schedule.Schedule, dateFrom time.Time, dateTo time.Time) error
}
