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
