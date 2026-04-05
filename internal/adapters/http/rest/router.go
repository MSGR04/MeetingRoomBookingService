package rest

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "test-backend-msgr04/docs"
	"test-backend-msgr04/internal/adapters/http/middleware"
)

func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	server := &Server{
		logger:          deps.Logger,
		authService:     deps.AuthService,
		roomService:     deps.RoomService,
		scheduleService: deps.ScheduleService,
		slotService:     deps.SlotService,
		bookingService:  deps.BookingService,
	}
	handler := NewInfoHandler(deps.Logger)
	authMiddleware := middleware.NewAuth(deps.TokenParser)

	mux.Handle("GET /", handler.Root())
	mux.Handle("GET /_info", handler.Info())
	mux.Handle("GET /swagger/{path...}", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	mux.Handle("POST /register", http.HandlerFunc(server.Register))
	mux.Handle("POST /login", http.HandlerFunc(server.Login))
	mux.Handle("POST /dummyLogin", http.HandlerFunc(server.DummyLogin))
	mux.Handle("GET /rooms/list", authMiddleware.Require(http.HandlerFunc(server.ListRooms)))
	mux.Handle("POST /rooms/create", authMiddleware.Require(http.HandlerFunc(server.CreateRoom)))
	mux.Handle("POST /rooms/{roomId}/schedule/create", authMiddleware.Require(http.HandlerFunc(server.CreateSchedule)))
	mux.Handle("GET /rooms/{roomId}/slots/list", authMiddleware.Require(http.HandlerFunc(server.ListAvailableSlots)))
	mux.Handle("POST /bookings/create", authMiddleware.Require(http.HandlerFunc(server.CreateBooking)))
	mux.Handle("GET /bookings/list", authMiddleware.Require(http.HandlerFunc(server.ListBookings)))
	mux.Handle("GET /bookings/my", authMiddleware.Require(http.HandlerFunc(server.ListMyBookings)))
	mux.Handle("POST /bookings/{bookingId}/cancel", authMiddleware.Require(http.HandlerFunc(server.CancelBooking)))

	return mux
}
