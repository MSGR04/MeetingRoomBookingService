package testutil

import "time"

type Clock struct {
	NowValue time.Time
}

func NewClock(now time.Time) Clock {
	return Clock{NowValue: now.UTC()}
}

func (c Clock) Now() time.Time {
	return c.NowValue
}
