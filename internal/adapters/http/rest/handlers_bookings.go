package rest

import (
	"net/http"
	"strconv"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/shared"
)

// CreateBooking godoc
// @Summary Create booking
// @Description Creates a booking for the current user and the selected slot.
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createBookingRequest true "Booking payload"
// @Success 201 {object} bookingResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 409 {object} errorResponse
// @Router /bookings/create [post]
func (s *Server) CreateBooking(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	var request createBookingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	createdBooking, err := s.bookingService.CreateBooking(r.Context(), actor, booking.CreateInput{
		SlotID:               request.SlotID,
		CreateConferenceLink: request.CreateConferenceLink,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, bookingResponse{Booking: toBookingDTO(createdBooking)})
}

// ListBookings godoc
// @Summary List all bookings
// @Description Returns paginated bookings list. Available only to admins.
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} bookingsPaginatedResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /bookings/list [get]
func (s *Server) ListBookings(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	page, pageSize, err := parsePagination(r)
	if err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	bookings, pagination, err := s.bookingService.ListAllBookings(r.Context(), actor, page, pageSize)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := bookingsPaginatedResponse{
		Bookings:   make([]bookingDTO, 0, len(bookings)),
		Pagination: toPaginationDTO(pagination),
	}
	for _, entity := range bookings {
		response.Bookings = append(response.Bookings, toBookingDTO(entity))
	}

	writeJSON(w, http.StatusOK, response)
}

// ListMyBookings godoc
// @Summary List my bookings
// @Description Returns future bookings of the current user.
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} bookingsResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /bookings/my [get]
func (s *Server) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	bookings, err := s.bookingService.ListMyBookings(r.Context(), actor)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := bookingsResponse{Bookings: make([]bookingDTO, 0, len(bookings))}
	for _, entity := range bookings {
		response.Bookings = append(response.Bookings, toBookingDTO(entity))
	}

	writeJSON(w, http.StatusOK, response)
}

// CancelBooking godoc
// @Summary Cancel booking
// @Description Cancels a booking. The operation is idempotent.
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} bookingResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (s *Server) CancelBooking(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	cancelledBooking, err := s.bookingService.CancelBooking(r.Context(), actor, r.PathValue("bookingId"))
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, bookingResponse{Booking: toBookingDTO(cancelledBooking)})
}

func parsePagination(r *http.Request) (int, int, error) {
	page := 0
	pageSize := 0

	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil {
			return 0, 0, err
		}
		page = parsedPage
	}

	if pageSizeValue := r.URL.Query().Get("pageSize"); pageSizeValue != "" {
		parsedPageSize, err := strconv.Atoi(pageSizeValue)
		if err != nil {
			return 0, 0, err
		}
		pageSize = parsedPageSize
	}

	return page, pageSize, nil
}
