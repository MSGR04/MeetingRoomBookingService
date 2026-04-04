package booking

import (
	"context"

	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
)

type Repository interface {
	Create(ctx context.Context, booking Booking) (Booking, error)
	GetByID(ctx context.Context, bookingID string) (Booking, error)
	Cancel(ctx context.Context, bookingID string) (Booking, error)
	ListByUserFuture(ctx context.Context, userID string) ([]Booking, error)
	ListAll(ctx context.Context, page int, pageSize int) ([]Booking, shared.Pagination, error)
}

type SlotReader interface {
	GetByID(ctx context.Context, slotID string) (slot.Slot, error)
}

type ConferenceLinkProvider interface {
	CreateLink(ctx context.Context, reservedSlot slot.Slot) (string, error)
}
