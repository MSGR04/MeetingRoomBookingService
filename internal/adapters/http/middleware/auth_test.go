package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/shared"
)

type fakeTokenParser struct {
	actor shared.Actor
	err   error
}

func (p fakeTokenParser) Parse(_ context.Context, token string) (shared.Actor, error) {
	if p.err != nil {
		return shared.Actor{}, p.err
	}

	return p.actor, nil
}

func TestAuthMiddleware_RejectsMissingHeader(t *testing.T) {
	authMiddleware := middleware.NewAuth(fakeTokenParser{})
	handler := authMiddleware.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
}

func TestAuthMiddleware_PassesActorToContext(t *testing.T) {
	authMiddleware := middleware.NewAuth(fakeTokenParser{
		actor: shared.Actor{UserID: "user-id", Role: shared.RoleUser},
	})

	handler := authMiddleware.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := middleware.ActorFromContext(r.Context())
		if !ok || actor.UserID != "user-id" {
			t.Fatalf("expected actor in context, got %+v", actor)
		}
		w.WriteHeader(http.StatusOK)
	}))

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	request.Header.Set("Authorization", "Bearer token")
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}
