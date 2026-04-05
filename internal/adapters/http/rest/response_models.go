package rest

type tokenResponse struct {
	Token string `json:"token"`
}

type roomResponse struct {
	Room roomDTO `json:"room"`
}

type userResponse struct {
	User userDTO `json:"user"`
}

type roomsResponse struct {
	Rooms []roomDTO `json:"rooms"`
}

type scheduleResponse struct {
	Schedule scheduleDTO `json:"schedule"`
}

type slotsResponse struct {
	Slots []slotDTO `json:"slots"`
}

type bookingResponse struct {
	Booking bookingDTO `json:"booking"`
}

type bookingsResponse struct {
	Bookings []bookingDTO `json:"bookings"`
}

type bookingsPaginatedResponse struct {
	Bookings   []bookingDTO  `json:"bookings"`
	Pagination paginationDTO `json:"pagination"`
}

type roomDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Capacity    *int   `json:"capacity,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type userDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt,omitempty"`
}

type scheduleDTO struct {
	ID         string `json:"id,omitempty"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type slotDTO struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type bookingDTO struct {
	ID             string `json:"id"`
	SlotID         string `json:"slotId"`
	UserID         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

type paginationDTO struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
