package room

import "time"

type Room struct {
	ID          string
	Name        string
	Description string
	Capacity    *int
	CreatedAt   time.Time
}

type CreateInput struct {
	Name        string
	Description string
	Capacity    *int
}
