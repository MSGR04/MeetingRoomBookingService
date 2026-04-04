package auth

import (
	"context"

	"test-backend-msgr04/internal/core/shared"
)

const (
	DummyAdminID = "11111111-1111-1111-1111-111111111111"
	DummyUserID  = "22222222-2222-2222-2222-222222222222"
)

type Service struct {
	tokenIssuer TokenIssuer
}

func NewService(tokenIssuer TokenIssuer) *Service {
	return &Service{tokenIssuer: tokenIssuer}
}

func (s *Service) DummyLogin(ctx context.Context, role shared.Role) (Token, error) {
	actor := shared.Actor{Role: role}

	switch role {
	case shared.RoleAdmin:
		actor.UserID = DummyAdminID
	case shared.RoleUser:
		actor.UserID = DummyUserID
	default:
		return Token{}, shared.ErrInvalidInput
	}

	return s.tokenIssuer.Issue(ctx, actor)
}
