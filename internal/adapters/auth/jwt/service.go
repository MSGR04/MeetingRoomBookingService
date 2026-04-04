package jwt

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/shared"
)

type Service struct {
	secret []byte
}

type claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp,omitempty"`
}

func NewService(secret string) *Service {
	return &Service{secret: []byte(secret)}
}

func (s *Service) Issue(_ context.Context, actor shared.Actor) (auth.Token, error) {
	headerBytes, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return auth.Token{}, err
	}

	payloadBytes, err := json.Marshal(claims{
		UserID: actor.UserID,
		Role:   string(actor.Role),
		Exp:    time.Now().UTC().Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		return auth.Token{}, err
	}

	header := base64.RawURLEncoding.EncodeToString(headerBytes)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	unsignedToken := header + "." + payload
	signature := sign(unsignedToken, s.secret)

	return auth.Token{Value: unsignedToken + "." + signature}, nil
}

func (s *Service) Parse(_ context.Context, token string) (shared.Actor, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	unsignedToken := parts[0] + "." + parts[1]
	expectedSignature := sign(unsignedToken, s.secret)
	if subtle.ConstantTimeCompare([]byte(expectedSignature), []byte(parts[2])) != 1 {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	var payload claims
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	if payload.Exp != 0 && time.Now().UTC().Unix() > payload.Exp {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	role := shared.Role(payload.Role)
	if payload.UserID == "" || (role != shared.RoleAdmin && role != shared.RoleUser) {
		return shared.Actor{}, shared.ErrUnauthorized
	}

	return shared.Actor{
		UserID: payload.UserID,
		Role:   role,
	}, nil
}

func sign(value string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

var _ auth.TokenIssuer = (*Service)(nil)
var _ auth.TokenParser = (*Service)(nil)
