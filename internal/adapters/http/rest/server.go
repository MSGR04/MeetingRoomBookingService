package rest

import (
	"log/slog"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/slot"
)

type Dependencies struct {
	Logger          *slog.Logger
	TokenParser     auth.TokenParser
	AuthService     *auth.Service
	RoomService     *room.Service
	ScheduleService *schedule.Service
	SlotService     *slot.Service
	BookingService  *booking.Service
}

type Server struct {
	logger          *slog.Logger
	authService     *auth.Service
	roomService     *room.Service
	scheduleService *schedule.Service
	slotService     *slot.Service
	bookingService  *booking.Service
}
