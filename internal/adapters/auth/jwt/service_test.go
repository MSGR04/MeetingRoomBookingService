package jwt_test

import (
	"context"
	"testing"

	"test-backend-msgr04/internal/adapters/auth/jwt"
	"test-backend-msgr04/internal/core/shared"
)

func TestService_IssueAndParse(t *testing.T) {
	service := jwt.NewService("secret")

	token, err := service.Issue(context.Background(), shared.Actor{
		UserID: "user-id",
		Role:   shared.RoleUser,
	})
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	actor, err := service.Parse(context.Background(), token.Value)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if actor.UserID != "user-id" || actor.Role != shared.RoleUser {
		t.Fatalf("unexpected actor: %+v", actor)
	}
}

func TestService_ParseRejectsInvalidToken(t *testing.T) {
	service := jwt.NewService("secret")

	_, err := service.Parse(context.Background(), "bad-token")
	if err != shared.ErrUnauthorized {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}
