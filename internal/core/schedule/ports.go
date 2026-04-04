package schedule

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, schedule Schedule) (Schedule, error)
	GetByRoomID(ctx context.Context, roomID string) (Schedule, error)
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
}

type SlotGenerator interface {
	GenerateForRange(ctx context.Context, schedule Schedule, dateFrom time.Time, dateTo time.Time) error
}

type RoomReader interface {
	Exists(ctx context.Context, roomID string) (bool, error)
}
