package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/shared"
)

type contextKey string

const actorContextKey contextKey = "actor"

type Auth struct {
	parser auth.TokenParser
}

func NewAuth(parser auth.TokenParser) *Auth {
	return &Auth{parser: parser}
}

func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			writeUnauthorized(w)
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeUnauthorized(w)
			return
		}

		actor, err := a.parser.Parse(r.Context(), parts[1])
		if err != nil {
			writeUnauthorized(w)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), actorContextKey, actor)))
	})
}

func ActorFromContext(ctx context.Context) (shared.Actor, bool) {
	actor, ok := ctx.Value(actorContextKey).(shared.Actor)
	return actor, ok
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    "UNAUTHORIZED",
			"message": "unauthorized",
		},
	})
}
