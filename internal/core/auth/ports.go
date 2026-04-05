package auth

import (
	"context"

	"test-backend-msgr04/internal/core/shared"
)

type TokenIssuer interface {
	Issue(ctx context.Context, actor shared.Actor) (Token, error)
}

type TokenParser interface {
	Parse(ctx context.Context, token string) (shared.Actor, error)
}

type UserRepository interface {
	Create(ctx context.Context, user User, passwordHash string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, string, error)
}

type PasswordManager interface {
	Hash(password string) (string, error)
	Compare(password string, passwordHash string) error
}
