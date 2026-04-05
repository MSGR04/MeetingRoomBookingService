package rest

import (
	"net/http"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/shared"
)

// ListRooms godoc
// @Summary List rooms
// @Description Returns all meeting rooms.
// @Tags rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} roomsResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /rooms/list [get]
func (s *Server) ListRooms(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	rooms, err := s.roomService.ListRooms(r.Context(), actor)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := roomsResponse{Rooms: make([]roomDTO, 0, len(rooms))}
	for _, entity := range rooms {
		response.Rooms = append(response.Rooms, toRoomDTO(entity))
	}

	writeJSON(w, http.StatusOK, response)
}

// CreateRoom godoc
// @Summary Create room
// @Description Creates a new meeting room. Available only to admins.
// @Tags rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createRoomRequest true "Room payload"
// @Success 201 {object} roomResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /rooms/create [post]
func (s *Server) CreateRoom(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	var request createRoomRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	createdRoom, err := s.roomService.CreateRoom(r.Context(), actor, room.CreateInput{
		Name:        request.Name,
		Description: request.Description,
		Capacity:    request.Capacity,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, roomResponse{Room: toRoomDTO(createdRoom)})
}
