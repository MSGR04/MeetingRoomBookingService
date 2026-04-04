package room

import (
	"context"
	"strings"

	"test-backend-msgr04/internal/core/shared"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateRoom(ctx context.Context, actor shared.Actor, input CreateInput) (Room, error) {
	if actor.Role != shared.RoleAdmin {
		return Room{}, shared.ErrForbidden
	}

	if strings.TrimSpace(input.Name) == "" {
		return Room{}, shared.ErrInvalidInput
	}

	return s.repository.Create(ctx, Room{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		Capacity:    input.Capacity,
	})
}

func (s *Service) ListRooms(ctx context.Context, actor shared.Actor) ([]Room, error) {
	if actor.Role != shared.RoleAdmin && actor.Role != shared.RoleUser {
		return nil, shared.ErrForbidden
	}

	return s.repository.List(ctx)
}
