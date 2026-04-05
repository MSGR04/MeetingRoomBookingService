package password_test

import (
	"testing"

	"test-backend-msgr04/internal/adapters/auth/password"
)

func TestService_HashAndCompare(t *testing.T) {
	service := password.New()

	hash, err := service.Hash("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if err := service.Compare("secret", hash); err != nil {
		t.Fatalf("compare password: %v", err)
	}
}
