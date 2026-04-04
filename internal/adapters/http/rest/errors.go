package rest

import (
	"errors"
	"net/http"

	"test-backend-msgr04/internal/core/shared"
)

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, shared.ErrInvalidInput):
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: errorBody{Code: "INVALID_REQUEST", Message: "invalid request"},
		})
	case errors.Is(err, shared.ErrUnauthorized):
		writeJSON(w, http.StatusUnauthorized, errorResponse{
			Error: errorBody{Code: "UNAUTHORIZED", Message: "unauthorized"},
		})
	case errors.Is(err, shared.ErrForbidden):
		writeJSON(w, http.StatusForbidden, errorResponse{
			Error: errorBody{Code: "FORBIDDEN", Message: "forbidden"},
		})
	case errors.Is(err, shared.ErrRoomNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "ROOM_NOT_FOUND", Message: "room not found"},
		})
	case errors.Is(err, shared.ErrSlotNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "SLOT_NOT_FOUND", Message: "slot not found"},
		})
	case errors.Is(err, shared.ErrBookingNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "BOOKING_NOT_FOUND", Message: "booking not found"},
		})
	case errors.Is(err, shared.ErrScheduleExists):
		writeJSON(w, http.StatusConflict, errorResponse{
			Error: errorBody{Code: "SCHEDULE_EXISTS", Message: "schedule for this room already exists and cannot be changed"},
		})
	case errors.Is(err, shared.ErrSlotAlreadyBooked):
		writeJSON(w, http.StatusConflict, errorResponse{
			Error: errorBody{Code: "SLOT_ALREADY_BOOKED", Message: "slot is already booked"},
		})
	default:
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "INTERNAL_ERROR", Message: "internal server error"},
		})
	}
}
