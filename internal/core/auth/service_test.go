package auth_test

import (
	"context"
	"errors"
	"testing"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/shared"
)

type fakeTokenIssuer struct{}

func (fakeTokenIssuer) Issue(_ context.Context, actor shared.Actor) (auth.Token, error) {
	return auth.Token{Value: actor.UserID + ":" + string(actor.Role)}, nil
}

type fakeUserRepository struct {
	users  map[string]auth.User
	hashes map[string]string
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		users:  make(map[string]auth.User),
		hashes: make(map[string]string),
	}
}

func (r *fakeUserRepository) Create(_ context.Context, user auth.User, passwordHash string) (auth.User, error) {
	if _, exists := r.users[user.Email]; exists {
		return auth.User{}, shared.ErrInvalidInput
	}

	user.ID = "user-id"
	r.users[user.Email] = user
	r.hashes[user.Email] = passwordHash
	return user, nil
}

func (r *fakeUserRepository) GetByEmail(_ context.Context, email string) (auth.User, string, error) {
	user, ok := r.users[email]
	if !ok {
		return auth.User{}, "", shared.ErrNotFound
	}

	return user, r.hashes[email], nil
}

type fakePasswordManager struct{}

func (fakePasswordManager) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (fakePasswordManager) Compare(password string, passwordHash string) error {
	if "hashed:"+password != passwordHash {
		return errors.New("invalid password")
	}

	return nil
}

func TestService_Register(t *testing.T) {
	service := auth.NewService(fakeTokenIssuer{}, newFakeUserRepository(), fakePasswordManager{})

	createdUser, err := service.Register(context.Background(), auth.RegisterInput{
		Email:    "test@example.com",
		Password: "secret",
		Role:     shared.RoleUser,
	})
	if err != nil {
		t.Fatalf("register returned error: %v", err)
	}

	if createdUser.ID == "" || createdUser.Email != "test@example.com" || createdUser.Role != shared.RoleUser {
		t.Fatalf("unexpected registered user: %+v", createdUser)
	}
}

func TestService_Login(t *testing.T) {
	repo := newFakeUserRepository()
	service := auth.NewService(fakeTokenIssuer{}, repo, fakePasswordManager{})

	if _, err := service.Register(context.Background(), auth.RegisterInput{
		Email:    "test@example.com",
		Password: "secret",
		Role:     shared.RoleUser,
	}); err != nil {
		t.Fatalf("register returned error: %v", err)
	}

	token, err := service.Login(context.Background(), auth.LoginInput{
		Email:    "test@example.com",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("login returned error: %v", err)
	}

	if token.Value == "" {
		t.Fatal("expected token")
	}
}

func TestService_LoginInvalidPassword(t *testing.T) {
	repo := newFakeUserRepository()
	service := auth.NewService(fakeTokenIssuer{}, repo, fakePasswordManager{})

	if _, err := service.Register(context.Background(), auth.RegisterInput{
		Email:    "test@example.com",
		Password: "secret",
		Role:     shared.RoleUser,
	}); err != nil {
		t.Fatalf("register returned error: %v", err)
	}

	_, err := service.Login(context.Background(), auth.LoginInput{
		Email:    "test@example.com",
		Password: "wrong",
	})
	if err != shared.ErrUnauthorized {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}

func TestService_DummyLoginRejectsInvalidRole(t *testing.T) {
	service := auth.NewService(fakeTokenIssuer{}, nil, nil)

	_, err := service.DummyLogin(context.Background(), shared.Role("nope"))
	if err != shared.ErrInvalidInput {
		t.Fatalf("expected invalid input, got %v", err)
	}
}
