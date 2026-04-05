package rest

import (
	"net/http"
	"time"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/shared"
)

// ListAvailableSlots godoc
// @Summary List available slots
// @Description Returns available booking slots for a room on the specified UTC date.
// @Tags slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID"
// @Param date query string true "UTC date in YYYY-MM-DD format"
// @Success 200 {object} slotsResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (s *Server) ListAvailableSlots(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	dateValue := r.URL.Query().Get("date")
	if dateValue == "" {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	slots, err := s.slotService.ListAvailableSlots(r.Context(), actor, r.PathValue("roomId"), date.UTC())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := slotsResponse{Slots: make([]slotDTO, 0, len(slots))}
	for _, entity := range slots {
		response.Slots = append(response.Slots, toSlotDTO(entity))
	}

	writeJSON(w, http.StatusOK, response)
}
