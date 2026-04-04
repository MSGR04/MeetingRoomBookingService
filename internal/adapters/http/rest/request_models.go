package rest

type dummyLoginRequest struct {
	Role string `json:"role"`
}

type createRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    *int   `json:"capacity"`
}

type createScheduleRequest struct {
	ID         string `json:"id,omitempty"`
	RoomID     string `json:"roomId,omitempty"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type createBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}
