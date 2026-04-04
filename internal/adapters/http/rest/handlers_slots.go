package rest

import (
	"net/http"
	"time"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/shared"
)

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
