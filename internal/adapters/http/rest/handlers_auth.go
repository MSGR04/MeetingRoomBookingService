package rest

import (
	"encoding/json"
	"net/http"

	"test-backend-msgr04/internal/core/shared"
)

func (s *Server) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var request dummyLoginRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	token, err := s.authService.DummyLogin(r.Context(), shared.Role(request.Role))
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tokenResponse{Token: token.Value})
}

func decodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}
