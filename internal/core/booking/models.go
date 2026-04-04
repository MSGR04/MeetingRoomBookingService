package booking

import "time"

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         Status
	ConferenceLink string
	CreatedAt      time.Time
}

type CreateInput struct {
	SlotID               string
	CreateConferenceLink bool
}
