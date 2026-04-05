package rest

import (
	"encoding/json"
	"net/http"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/shared"
)

// Register godoc
// @Summary Register user
// @Description Creates a new user with the specified role and returns its profile.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body registerRequest true "Registration payload"
// @Success 201 {object} userResponse
// @Failure 400 {object} errorResponse
// @Router /register [post]
func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	createdUser, err := s.authService.Register(r.Context(), auth.RegisterInput{
		Email:    request.Email,
		Password: request.Password,
		Role:     shared.Role(request.Role),
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, userResponse{User: toUserDTO(createdUser)})
}

// Login godoc
// @Summary Login user
// @Description Authenticates a user and returns a JWT access token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body loginRequest true "Login payload"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Router /login [post]
func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	token, err := s.authService.Login(r.Context(), auth.LoginInput{
		Email:    request.Email,
		Password: request.Password,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tokenResponse{Token: token.Value})
}

// DummyLogin godoc
// @Summary Issue test JWT
// @Description Returns a test JWT for the requested role.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dummyLoginRequest true "Dummy login payload"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} errorResponse
// @Router /dummyLogin [post]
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
