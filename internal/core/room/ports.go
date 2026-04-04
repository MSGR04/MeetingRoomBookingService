package room

import "context"

type Repository interface {
	Create(ctx context.Context, room Room) (Room, error)
	List(ctx context.Context) ([]Room, error)
	GetByID(ctx context.Context, roomID string) (Room, error)
	Exists(ctx context.Context, roomID string) (bool, error)
}
