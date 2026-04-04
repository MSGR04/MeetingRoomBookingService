package schedule

type DayOfWeek int

type TimeOfDay struct {
	Hour   int
	Minute int
}

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []DayOfWeek
	StartTime  TimeOfDay
	EndTime    TimeOfDay
}

type CreateInput struct {
	RoomID     string
	DaysOfWeek []DayOfWeek
	StartTime  TimeOfDay
	EndTime    TimeOfDay
}
