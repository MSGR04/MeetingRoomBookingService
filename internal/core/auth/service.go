package auth

import (
	"context"
	"net/mail"
	"strings"

	"test-backend-msgr04/internal/core/shared"
)

const (
	DummyAdminID = "11111111-1111-1111-1111-111111111111"
	DummyUserID  = "22222222-2222-2222-2222-222222222222"
)

type Service struct {
	tokenIssuer     TokenIssuer
	userRepository  UserRepository
	passwordManager PasswordManager
}

func NewService(tokenIssuer TokenIssuer, userRepository UserRepository, passwordManager PasswordManager) *Service {
	return &Service{
		tokenIssuer:     tokenIssuer,
		userRepository:  userRepository,
		passwordManager: passwordManager,
	}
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

func (s *Service) Register(ctx context.Context, input RegisterInput) (User, error) {
	if s.userRepository == nil || s.passwordManager == nil {
		return User{}, shared.ErrInvalidInput
	}

	email := strings.TrimSpace(strings.ToLower(input.Email))
	password := strings.TrimSpace(input.Password)
	if !isValidEmail(email) || password == "" {
		return User{}, shared.ErrInvalidInput
	}
	if input.Role != shared.RoleAdmin && input.Role != shared.RoleUser {
		return User{}, shared.ErrInvalidInput
	}

	passwordHash, err := s.passwordManager.Hash(password)
	if err != nil {
		return User{}, err
	}

	user, err := s.userRepository.Create(ctx, User{
		Email: email,
		Role:  input.Role,
	}, passwordHash)
	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (Token, error) {
	if s.userRepository == nil || s.passwordManager == nil {
		return Token{}, shared.ErrUnauthorized
	}

	email := strings.TrimSpace(strings.ToLower(input.Email))
	password := strings.TrimSpace(input.Password)
	if !isValidEmail(email) || password == "" {
		return Token{}, shared.ErrInvalidInput
	}

	user, passwordHash, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return Token{}, shared.ErrUnauthorized
	}

	if err := s.passwordManager.Compare(password, passwordHash); err != nil {
		return Token{}, shared.ErrUnauthorized
	}

	return s.tokenIssuer.Issue(ctx, shared.Actor{
		UserID: user.ID,
		Role:   user.Role,
	})
}

func isValidEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	return strings.EqualFold(parsed.Address, email)
}
