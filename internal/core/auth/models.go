package auth

import (
	"test-backend-msgr04/internal/core/shared"
	"time"
)

type User struct {
	ID        string
	Email     string
	Role      shared.Role
	CreatedAt time.Time
}

type Token struct {
	Value string
}

type RegisterInput struct {
	Email    string
	Password string
	Role     shared.Role
}

type LoginInput struct {
	Email    string
	Password string
}
